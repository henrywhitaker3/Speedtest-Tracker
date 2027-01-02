// Package config
package config

import (
	"fmt"
	"os"
	"runtime"
	"slices"

	"github.com/adhocore/gronx"
	"github.com/henrywhitaker3/windowframe/v2/config"
	"github.com/henrywhitaker3/windowframe/v2/duration"
	"github.com/henrywhitaker3/windowframe/v2/log"
	"github.com/joho/godotenv"
	native "github.com/showwin/speedtest-go/speedtest"
	"github.com/swaggest/jsonschema-go"
)

type App struct {
	URL string `env:"URL,default=http://localhost:8080"`
	// Only used for local dev where the ui and api are on different ports
	UIURL string `env:"UI_URL"`
	UIDir string `env:"UI_DIR,default=ui"`
}

type Database struct {
	Driver string                `env:"DRIVER, default=sqlite"`
	URL    config.RedactedString `env:"URL, default=db.sqlite"`
}

type Runtime struct {
	Hostname                 string                  `env:"HOSTNAME"`
	PSK                      config.RedactedString   `env:"PSK"`
	ManagementTokens         []config.RedactedString `env:"MANAGEMENT_TOKENS"`
	ManagementAllowedOrigins []string                `env:"MANAGEMENT_ALLOWED_ORIGINS,default=http://localhost:7402"`
}

type Auth struct {
	Enabled bool `env:"ENABLED"`

	IssuerURL    string                `env:"ISSUER_URL"`
	ClientID     string                `env:"CLIENT_ID"`
	ClientSecret config.RedactedString `env:"CLIENT_SECRET"`
	Scopes       string                `env:"SCOPES, default=openid profile email groups offline_access"`
	GroupsClaim  string                `env:"GROUPS_CLAIM, default=groups"`
	AdminGroup   string                `env:"ADMIN_GROUP, default=admin"`
}

func (a Auth) vaildate() error {
	if !a.Enabled {
		return nil
	}

	if a.IssuerURL != "" && a.ClientID != "" && a.ClientSecret != "" && a.Scopes != "" &&
		a.GroupsClaim != "" &&
		a.AdminGroup != "" {
		return nil
	}

	return fmt.Errorf("incomplete auth config")
}

type HistoricalWeather struct {
	Enabled  bool                      `env:"ENABLED"`
	Provider HistoricalWeatherProvider `env:"PROVIDER"`
	APIKey   config.RedactedString     `env:"API_KEY"`
}

type WeatherProvider string

const (
	Openweathermap WeatherProvider = "openweathermap"
)

func (w WeatherProvider) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	schema.Enum = append(schema.Enum, string(Openweathermap))
	return schema, nil
}

type HistoricalWeatherProvider string

const (
	APIFreaks HistoricalWeatherProvider = "apifreaks"
)

func (h HistoricalWeatherProvider) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	schema.Enum = append(schema.Enum, string(APIFreaks))
	return schema, nil
}

type Weather struct {
	Enabled    bool                  `env:"ENABLED"`
	Provider   WeatherProvider       `env:"PROVIDER"`
	APIKey     config.RedactedString `env:"API_KEY"`
	Longitude  float64               `env:"LON"`
	Latitude   float64               `env:"LAT"`
	Historical HistoricalWeather     `env:",prefix=HISTORICAL_"`
}

func (w Weather) validate() error {
	if !w.Enabled {
		return nil
	}

	if !slices.Contains([]WeatherProvider{Openweathermap}, w.Provider) {
		return fmt.Errorf("invalid provider %s", w.Provider)
	}

	return nil
}

type Provider string

var (
	validProviders = []Provider{OoklaCLIProvider, OoklaNativeProvider}
)

const (
	OoklaCLIProvider    Provider = "ookla-cli"
	OoklaNativeProvider Provider = "ookla-native"
)

func (p Provider) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	for _, provider := range validProviders {
		schema.Enum = append(schema.Enum, string(provider))
	}
	return schema, nil
}

type PingMode string

const (
	HTTPPing PingMode = "http"
	TCPPing  PingMode = "tcp"
	ICMPPing PingMode = "icmp"
)

func (p PingMode) Mode() native.Proto {
	switch p {
	case HTTPPing:
		return native.HTTP
	case ICMPPing:
		return native.ICMP
	case TCPPing:
		fallthrough
	default:
		return native.TCP
	}
}

func (p PingMode) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	schema.Enum = append(
		schema.Enum,
		string(HTTPPing),
		string(TCPPing),
		string(ICMPPing),
	)
	return schema, nil
}

type TestMode string

const (
	HTTPMode TestMode = "http"
	TCPMode  TestMode = "tcp"
)

func (t TestMode) Mode() native.TestMode {
	switch t {
	case TCPMode:
		return native.TCPTest
	case HTTPMode:
		fallthrough
	default:
		return native.HTTPTest
	}
}

func (t TestMode) JSONSchema() (jsonschema.Schema, error) {
	schema := jsonschema.Schema{}
	schema.AddType(jsonschema.String)
	schema.Enum = append(
		schema.Enum,
		string(HTTPMode),
		string(TCPMode),
	)
	return schema, nil
}

type Native struct {
	PingMode       PingMode `env:"PING_MODE,default=tcp"`
	TestMode       TestMode `env:"TEST_MODE,default=http"`
	MaxConnections int      `env:"MAX_CONNECTIONS"`
	AutoFallback   bool     `env:"AUTO_FALLBACK,default=true"`
}

type ServerBlocklist []int

func (b ServerBlocklist) Blocks(id int) bool {
	// Zero delegates selection to the CLI, which cannot enforce exclusions.
	return len(b) > 0 && (id <= 0 || slices.Contains(b, id))
}

type Config struct {
	App App `env:",prefix=APP_"`

	Auth Auth `env:",prefix=AUTH_"`

	LogLevel   string `env:"LOG_LEVEL"`
	AcceptUELA bool   `env:"ACCEPT_EULA"`

	Database Database `env:",prefix=DB_"`
	Runtime  Runtime  `env:",prefix=RUNTIME_"`

	Schedule       string          `env:"TEST_SCHEDULE, default=5 */2 * * *"`
	Server         []int           `env:"TEST_SERVERS,default=$TEST_SERVER"`
	BlockedServers ServerBlocklist `env:"BLOCKED_TEST_SERVERS"`
	// If 0, then retention is turned off
	RetentionDays duration.StringDuration `env:"RETENTION_DAYS"`

	Notifications Notifications

	Weather Weather `env:",prefix=WEATHER_"`

	Provider Provider `env:"PROVIDER,default=ookla-cli"`
	Native   Native   `env:",prefix=NATIVE_"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	conf, err := config.NewParser[Config]().WithExtractors(
		config.NewEnvExtractor[Config](),
		notificationExtractor{},
	).Parse()
	if err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}

	if conf.App.UIURL == "" {
		conf.App.UIURL = conf.App.URL
	}

	log.Setup(log.SlogLevel(conf.LogLevel))

	if !conf.AcceptUELA {
		return nil, fmt.Errorf("must accep eula")
	}
	if !slices.Contains([]string{"sqlite", "postgres"}, conf.Database.Driver) {
		return nil, fmt.Errorf("unknown db driver %s", conf.Database.Driver)
	}
	if !gronx.IsValid(conf.Schedule) {
		return nil, fmt.Errorf("invalid cron schedule %s", conf.Schedule)
	}
	if len(conf.Server) > 0 && !slices.ContainsFunc(conf.Server, func(id int) bool {
		return !conf.BlockedServers.Blocks(id)
	}) {
		return nil, fmt.Errorf("the blocklist excludes all configured servers")
	}
	if err := conf.Auth.vaildate(); err != nil {
		return nil, err
	}
	if healthcheck := os.Getenv("NOTIFICATIONS_HEALTHCHECKS"); healthcheck != "" {
		conf.Notifications = append(conf.Notifications, Notification{
			Kind:   Healthcheck,
			Phases: []NotificationPhase{PreRun, PostRun},
			URL:    healthcheck,
		})
	}
	if err := conf.Weather.validate(); err != nil {
		return nil, fmt.Errorf("invalid weather config: %w", err)
	}
	if !slices.Contains(validProviders, conf.Provider) {
		return nil, fmt.Errorf("invalid provider %s", string(conf.Provider))
	}
	if conf.Native.MaxConnections == 0 {
		conf.Native.MaxConnections = runtime.NumCPU()
	}

	return &conf, nil
}
