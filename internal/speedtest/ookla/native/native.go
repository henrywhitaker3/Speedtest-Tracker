// Package native
package native

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/httpclient"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	native "github.com/showwin/speedtest-go/speedtest"
)

type NativeOpts struct {
	PingMode       native.Proto
	Mode           native.TestMode
	MaxConnections int
}

type Native struct {
	opts NativeOpts
}

func NewProvider(opts NativeOpts) (*Native, error) {
	return &Native{
		opts: opts,
	}, nil
}

type serverClient interface {
	FetchUserInfoContext(context.Context) (*native.User, error)
	FetchServerListContext(context.Context) (native.Servers, error)
}

func nativeClient(opts ...native.Option) *native.Speedtest {
	client := &native.Speedtest{
		Manager: native.NewDataManager(),
	}
	native.WithDoer(httpclient.NewClient())(client)
	client.NewUserConfig(&native.UserConfig{UserAgent: native.DefaultUserAgent})
	for _, opt := range opts {
		opt(client)
	}
	return client
}

func (n *Native) ListServers(ctx context.Context) (speedtest.ServerEnvelope, error) {
	return listServers(ctx, nativeClient())
}

func listServers(ctx context.Context, client serverClient) (speedtest.ServerEnvelope, error) {
	if _, err := client.FetchUserInfoContext(ctx); err != nil {
		return speedtest.ServerEnvelope{}, fmt.Errorf("fetch user info: %w", err)
	}

	servers, err := client.FetchServerListContext(ctx)
	if err != nil {
		return speedtest.ServerEnvelope{}, fmt.Errorf("fetch server list: %w", err)
	}

	result := speedtest.ServerEnvelope{
		Type:      "native",
		Timestamp: time.Now().UTC(),
		Servers:   make([]speedtest.Server, 0, len(servers)),
	}
	for _, server := range servers {
		parsed, err := parseServer(server)
		if err != nil {
			return speedtest.ServerEnvelope{}, err
		}
		result.Servers = append(result.Servers, parsed)
	}
	return result, nil
}

func parseServer(server *native.Server) (speedtest.Server, error) {
	id, err := strconv.Atoi(server.ID)
	if err != nil {
		return speedtest.Server{}, fmt.Errorf("parse server ID %q: %w", server.ID, err)
	}
	address := server.Host
	if address == "" {
		serverURL, err := url.Parse(server.URL)
		if err != nil || serverURL.Hostname() == "" ||
			(serverURL.Scheme != "http" && serverURL.Scheme != "https") {
			return speedtest.Server{}, fmt.Errorf("invalid server URL %q", server.URL)
		}
		port := serverURL.Port()
		if port == "" {
			if serverURL.Scheme == "https" {
				port = "443"
			} else {
				port = "80"
			}
		}
		address = net.JoinHostPort(serverURL.Hostname(), port)
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return speedtest.Server{}, fmt.Errorf(
			"parse server host %q: %w",
			server.Host,
			err,
		)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return speedtest.Server{}, fmt.Errorf("invalid server port %q", portText)
	}
	return speedtest.Server{
		ID:       id,
		Host:     host,
		Port:     port,
		Name:     server.Sponsor,
		Location: server.Name,
		Country:  server.Country,
	}, nil
}

type testClient interface {
	serverClient
	FetchServerByIDContext(context.Context, string) (*native.Server, error)
	GetTotalDownload() int64
	GetTotalUpload() int64
}

func (n *Native) RunTest(ctx context.Context, server int) (results.SpeedtestOutput, error) {
	return runTest(
		ctx,
		nativeClient(
			native.WithUserConfig(&native.UserConfig{
				PingMode:       n.opts.PingMode,
				TestMode:       n.opts.Mode,
				MaxConnections: n.opts.MaxConnections,
			}),
		),
		server,
		n.opts,
	)
}

func runTest(
	ctx context.Context,
	client testClient,
	serverID int,
	opts NativeOpts,
) (results.SpeedtestOutput, error) {
	user, err := client.FetchUserInfoContext(ctx)
	if err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("fetch user info: %w", err)
	}
	server, err := client.FetchServerByIDContext(ctx, strconv.Itoa(serverID))
	if err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("fetch server %d: %w", serverID, err)
	}
	parsed, err := parseServer(server)
	if err != nil {
		return results.SpeedtestOutput{}, err
	}

	if err := server.PingTestContext(ctx, nil); err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("run ping test: %w", err)
	}
	if err := server.DownloadTestContext(ctx); err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("run download test: %w", err)
	}
	if server.DLSpeed < 0 {
		return results.SpeedtestOutput{}, fmt.Errorf("download measurement unavailable")
	}
	if err := server.UploadTestContext(ctx); err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("run upload test: %w", err)
	}
	if server.ULSpeed < 0 {
		return results.SpeedtestOutput{}, fmt.Errorf("upload measurement unavailable")
	}

	elapsed := func(duration *time.Duration) int {
		if duration == nil {
			return 0
		}
		return int(duration.Milliseconds())
	}
	millis := func(duration time.Duration) float64 { return float64(duration) / float64(time.Millisecond) }
	out := results.SpeedtestOutput{
		Provider: new("ookla-native"),
		Metadata: map[string]any{
			"mode":            modeString(opts.Mode),
			"max_connections": opts.MaxConnections,
		},
		Type:      "result",
		Timestamp: time.Now().UTC(),
		Ping: results.Ping{
			Latency: millis(server.Latency),
			Jitter:  millis(server.Jitter),
			Low:     millis(server.MinLatency),
			High:    millis(server.MaxLatency),
		},
		Download: results.Measurement{
			Bandwidth: int(server.DLSpeed),
			Bytes:     int(client.GetTotalDownload()),
			Elapsed:   elapsed(server.TestDuration.Download),
		},
		Upload: results.Measurement{
			Bandwidth: int(server.ULSpeed),
			Bytes:     int(client.GetTotalUpload()),
			Elapsed:   elapsed(server.TestDuration.Upload),
		},
		Server: &results.Server{
			ID:       parsed.ID,
			Host:     parsed.Host,
			Port:     parsed.Port,
			Name:     parsed.Name,
			Location: parsed.Location,
			Country:  parsed.Country,
		},
		Result: nil,
	}
	populateInterface(user, &out)

	return out, nil
}

func modeString(mode native.TestMode) string {
	switch mode {
	case native.HTTPTest:
		return "http"
	case native.TCPTest:
		return "tcp"
	default:
		return fmt.Sprint(mode)
	}
}
