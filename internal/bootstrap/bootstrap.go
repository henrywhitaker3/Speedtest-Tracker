// Package bootstrap
package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-telegram/bot"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/config"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/httpclient"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/notifications"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	ooklacli "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest/ookla/cli"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest/ookla/native"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/henrywhitaker3/windowframe/v2/http"
	"github.com/henrywhitaker3/windowframe/v2/otel"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/italypaleale/francis/components/postgres"
	"github.com/italypaleale/francis/components/sqlite"
	"github.com/italypaleale/francis/host/local"
	"gorm.io/gorm"
)

func Bootstrap(
	ctx context.Context,
	conf *config.Config,
	version, ooklaVersion string,
) (*http.HTTP, *gorm.DB, *local.Host, error) {
	_, err := otel.Init(otel.Opts{
		Tracing: tracing.TracingOpts{
			ServiceName: "Speedtest-Tracker",
		},
		Version: version,
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("init otel: %w", err)
	}

	slog.Debug("loaded config", "config", conf)

	db, err := database.Open(conf.Database.Driver, string(conf.Database.URL))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("connect to db: %w", err)
	}
	if err := results.Register(db); err != nil {
		return nil, nil, nil, fmt.Errorf("register results model: %w", err)
	}
	if err := auth.Register(db); err != nil {
		return nil, nil, nil, fmt.Errorf("register auth models: %w", err)
	}
	if err := weather.RegisterDB(db); err != nil {
		return nil, nil, nil, fmt.Errorf("register weather models: %w", err)
	}
	if err := audit.Register(db); err != nil {
		return nil, nil, nil, fmt.Errorf("register audit models: %w", err)
	}

	host, err := runtime(conf.Database, conf.Runtime)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("init runtime: %w", err)
	}

	provider, err := speedtestProvider(ctx, conf.Provider, conf.Native, ooklaVersion)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("init provider: %w", err)
	}
	tester := speedtest.New(ctx, conf.Server, conf.BlockedServers, provider, host.Service())

	resultsRepo := results.NewRepo(db)

	notifierOpts, err := notifier(conf, host)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("build notifier opts: %w", err)
	}
	if err := notifications.RegisterActors(notifierOpts); err != nil {
		return nil, nil, nil, fmt.Errorf("register notifications actors: %w", err)
	}

	var weatherProvider weather.Provider
	if conf.Weather.Enabled {
		var err error
		weatherProvider, err = weather.BuildProvider(
			string(conf.Weather.Provider),
			string(conf.Weather.APIKey),
			conf.Weather.Longitude,
			conf.Weather.Latitude,
		)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("build weather provider: %w", err)
		}
	}
	var weatherHistoricalProvider weather.HistoricalProvider
	if conf.Weather.Historical.Enabled {
		var err error
		weatherHistoricalProvider, err = weather.BuildHistoricalProvider(
			string(conf.Weather.Historical.Provider),
			string(conf.Weather.Historical.APIKey),
			conf.Weather.Longitude,
			conf.Weather.Latitude,
		)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("build historical weather provider: %w", err)
		}
	}
	if err := weather.RegisterActor(
		host,
		weatherHistoricalProvider,
		weather.NewRepo(db),
	); err != nil {
		return nil, nil, nil, fmt.Errorf("register weather actors: %w", err)
	}

	logger := audit.NewService(db)
	workflow, limiter, err := speedtest.RegisterActor(speedtest.RegisterActorOpts{
		Host:         host,
		Runner:       tester,
		Lister:       provider,
		WorkflowRepo: resultsRepo,
		Schedule:     conf.Schedule,
		Notifier:     host.Service(),
		Weather:      weatherProvider,
		Logger:       logger,
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("register ookla actors: %w", err)
	}
	if err := results.RegisterActors(
		host,
		resultsRepo,
		conf.RetentionDays.Duration(),
		logger,
	); err != nil {
		return nil, nil, nil, fmt.Errorf("register results actors: %w", err)
	}
	if conf.Auth.Enabled {
		pctx, cancel := context.WithTimeout(ctx, time.Second*30)
		defer cancel()
		pctx = oidc.ClientContext(pctx, httpclient.DefaultClient)
		provider, err := oidc.NewProvider(pctx, conf.Auth.IssuerURL)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("build oidc provider: %w", err)
		}
		if err := auth.RegisterActor(
			conf.Auth,
			auth.CallbackURL(conf.App.URL),
			host,
			provider,
		); err != nil {
			return nil, nil, nil, fmt.Errorf("register auth actor: %w", err)
		}
	}

	speedtestClient := speedtest.NewClient(
		host.Service(),
		limiter.Service(host.Service()),
		workflow,
		resultsRepo,
	)
	if err := speedtest.RegisterCronjob(host, speedtestClient, conf.Schedule, logger); err != nil {
		return nil, nil, nil, fmt.Errorf("register speedtest cronjob: %w", err)
	}

	http, err := api.New(
		version,
		conf,
		db,
		auth.NewClient(host.Service()),
		weather.NewClient(host.Service(), host.Service()),
		speedtestClient,
		provider,
		logger,
	)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create api handler: %w", err)
	}

	return http, db, host, nil
}

func notifier(conf *config.Config, host *local.Host) (notifications.NotifierOpts, error) {
	opts := notifications.NotifierOpts{
		Notifications: conf.Notifications,
		UIURL:         conf.App.UIURL,
		Host:          host,
	}

	for _, n := range conf.Notifications {
		if n.Kind == config.Telegram {
			bot, err := bot.New(string(n.BotToken), bot.WithSkipGetMe())
			if err != nil {
				return notifications.NotifierOpts{}, fmt.Errorf("build telegram bot: %w", err)
			}
			opts.Telegram = bot
			break
		}
	}

	return opts, nil
}

func runtime(db config.Database, conf config.Runtime) (*local.Host, error) {
	hostname, err := hostname(conf)
	if err != nil {
		return nil, err
	}

	var dbOpt local.HostOption
	switch db.Driver {
	case "sqlite":
		dbOpt = local.WithSQLiteProvider(sqlite.SQLiteProviderOptions{
			ConnectionString: string(db.URL),
		})
	case "postgres":
		dbOpt = local.WithPostgresProvider(postgres.PostgresProviderOptions{
			ConnectionString: string(db.URL),
		})
	}

	hostOptions := []local.HostOption{
		local.WithAddress(net.JoinHostPort(hostname, "7157")),
		local.WithRuntimePSKs([]byte(conf.PSK)),
		local.WithLogger(slog.With("component", "runtime")),
		dbOpt,
	}
	if len(conf.ManagementTokens) > 0 {
		mgmtToken := []string{}
		for _, t := range conf.ManagementTokens {
			mgmtToken = append(mgmtToken, string(t))
		}
		hostOptions = append(hostOptions, local.WithManagementAPI(local.ManagementOptions{
			Bind:             ":7401",
			ManagementTokens: mgmtToken,
			AllowedOrigins:   conf.ManagementAllowedOrigins,
		}))
	}

	host, err := local.NewHost(hostOptions...)
	if err != nil {
		return nil, fmt.Errorf("init host: %w", err)
	}
	return host, nil
}

func hostname(conf config.Runtime) (string, error) {
	if conf.Hostname != "" {
		return conf.Hostname, nil
	}
	hostname, err := os.Hostname()
	if err != nil {
		return "", fmt.Errorf("get hostname: %w", err)
	}
	return hostname, nil
}

func speedtestProvider(
	ctx context.Context,
	prov config.Provider,
	opts config.Native,
	ooklaVersion string,
) (speedtest.Provider, error) {
	switch prov {
	case config.OoklaCLIProvider:
		return ooklacli.NewProvider(ctx, ooklaVersion)
	case config.OoklaNativeProvider:
		return native.NewProvider(native.NativeOpts{
			PingMode:       opts.PingMode.Mode(),
			Mode:           opts.TestMode.Mode(),
			MaxConnections: opts.MaxConnections,
			AutoFallback:   opts.AutoFallback,
		})
	default:
		return nil, fmt.Errorf("invalid provider %s", string(prov))
	}
}
