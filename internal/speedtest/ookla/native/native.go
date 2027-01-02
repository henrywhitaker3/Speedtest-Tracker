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
	AutoFallback   bool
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

func (n *Native) ListServers(ctx context.Context) (speedtest.ServerEnvelope, error) {
	return listServers(ctx, native.New(native.WithDoer(httpclient.NewClient())))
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

type testClient interface {
	GetTotalDownload() int64
	GetTotalUpload() int64
}

func (n *Native) RunTest(ctx context.Context, server int) (results.SpeedtestOutput, error) {
	adapter, err := newAdapter(ctx, n.opts, server)
	if err != nil {
		return results.SpeedtestOutput{}, err
	}
	return n.runTest(ctx, adapter)
}

func (n *Native) runTest(ctx context.Context, runner *adapter) (results.SpeedtestOutput, error) {
	parsed, err := parseServer(runner.primaryServer.nativeServer())
	if err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("parse server info: %w", err)
	}

	ping, pingProto, err := runner.ping(ctx)
	if err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("run ping test: %w", err)
	}
	download, dlProto, err := runner.download(ctx)
	if err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("run download test: %w", err)
	}
	upload, ulProto, err := runner.upload(ctx)
	if err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("run upload test: %w", err)
	}

	out := results.SpeedtestOutput{
		Provider: new("ookla-native"),
		Metadata: map[string]any{
			"ping_mode":       pingModeString(pingProto),
			"download_mode":   modeString(dlProto),
			"upload_mode":     modeString(ulProto),
			"max_connections": n.opts.MaxConnections,
		},
		Type:      "result",
		Timestamp: time.Now().UTC(),
		Ping:      ping,
		Download:  download,
		Upload:    upload,
		Server: &results.Server{
			ID:       parsed.ID,
			Host:     parsed.Host,
			Port:     parsed.Port,
			Name:     parsed.Name,
			Location: parsed.Location,
			Country:  parsed.Country,
		},
	}
	populateInterface(runner.user, &out)

	return out, nil
}

func elapsed(duration *time.Duration) int {
	if duration == nil {
		return 0
	}
	return int(duration.Milliseconds())
}

func millis(duration time.Duration) float64 {
	return float64(duration) / float64(time.Millisecond)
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

func pingModeString(mode native.Proto) string {
	switch mode {
	case native.HTTP:
		return "http"
	case native.TCP:
		return "tcp"
	case native.ICMP:
		return "icmp"
	default:
		return fmt.Sprint(mode)
	}
}

func (n NativeOpts) secondaryPingMode() native.Proto {
	switch n.PingMode {
	case native.TCP:
		return native.HTTP
	case native.HTTP:
		return native.TCP
	case native.ICMP:
		return native.TCP
	default:
		return n.PingMode
	}
}

func (n NativeOpts) secondaryMode() native.TestMode {
	switch n.Mode {
	case native.HTTPTest:
		return native.TCPTest
	case native.TCPTest:
		return native.HTTPTest
	default:
		return n.Mode
	}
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
