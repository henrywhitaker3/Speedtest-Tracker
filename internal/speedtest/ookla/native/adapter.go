package native

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/httpclient"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	native "github.com/showwin/speedtest-go/speedtest"
)

type adapter struct {
	primaryClient   testClient
	secondaryClient testClient

	primaryServer   serverRunner
	secondaryServer serverRunner

	serverID int

	opts NativeOpts

	user *native.User
}

func newAdapter(ctx context.Context, opts NativeOpts, serverID int) (*adapter, error) {
	primary := native.New(
		native.WithUserConfig(&native.UserConfig{
			PingMode:       opts.PingMode,
			TestMode:       opts.Mode,
			MaxConnections: opts.MaxConnections,
		}),
		native.WithDoer(httpclient.NewClient()),
	)

	user, err := primary.FetchUserInfoContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch user info: %w", err)
	}

	primaryServer, err := primary.FetchServerByIDContext(ctx, strconv.Itoa(serverID))
	if err != nil {
		return nil, fmt.Errorf("fetch server info: %w", err)
	}
	out := &adapter{
		primaryClient: primary,
		primaryServer: serverAdapter{primaryServer},
		opts:          opts,
		serverID:      serverID,
		user:          user,
	}

	return out, nil
}

func (a *adapter) buildFallback(ctx context.Context, serverID int) error {
	if a.secondaryClient != nil && a.secondaryServer != nil {
		return nil
	}
	secondary := native.New(
		native.WithUserConfig(&native.UserConfig{
			PingMode:       a.opts.secondaryPingMode(),
			TestMode:       a.opts.secondaryMode(),
			MaxConnections: a.opts.MaxConnections,
		}),
		native.WithDoer(httpclient.NewClient()),
	)
	secondaryServer, err := secondary.FetchServerByIDContext(ctx, strconv.Itoa(serverID))
	if err != nil {
		return fmt.Errorf("fetch fallback server info: %w", err)
	}
	a.secondaryClient = secondary
	a.secondaryServer = serverAdapter{secondaryServer}
	return nil
}

func (a *adapter) ping(ctx context.Context) (results.Ping, native.Proto, error) {
	result, err := runPing(ctx, a.primaryServer)
	if err == nil {
		return result, a.opts.PingMode, nil
	}
	if !a.opts.AutoFallback {
		return result, a.opts.PingMode, err
	}
	slog.WarnContext(ctx, "primary ping protocol failed, trying fallback", "error", err)
	if err := a.buildFallback(ctx, a.serverID); err != nil {
		return results.Ping{}, a.opts.PingMode, err
	}
	secondaryResult, secondaryErr := runPing(ctx, a.secondaryServer)
	if secondaryErr == nil {
		return secondaryResult, a.opts.secondaryPingMode(), nil
	}
	return results.Ping{}, a.opts.PingMode, err
}

type pinger interface {
	PingTestContext(context.Context, func(time.Duration)) error
	Latency() time.Duration
	Jitter() time.Duration
	MinLatency() time.Duration
	MaxLatency() time.Duration
}

func runPing(ctx context.Context, p pinger) (results.Ping, error) {
	samples := 0
	if err := p.PingTestContext(ctx, func(time.Duration) { samples++ }); err != nil {
		return results.Ping{}, err
	}
	if samples == 0 {
		return results.Ping{}, fmt.Errorf("ping measurement unavailable")
	}
	return results.Ping{
		Latency: millis(p.Latency()),
		Jitter:  millis(p.Jitter()),
		Low:     millis(p.MinLatency()),
		High:    millis(p.MaxLatency()),
	}, nil
}

func (a *adapter) download(ctx context.Context) (results.Measurement, native.TestMode, error) {
	result, err := runDownload(ctx, a.primaryClient, a.primaryServer)
	if err == nil {
		return result, a.opts.Mode, nil
	}
	if !a.opts.AutoFallback {
		return result, a.opts.Mode, err
	}
	slog.WarnContext(ctx, "primary download protocol failed, trying fallback", "error", err)
	if err := a.buildFallback(ctx, a.serverID); err != nil {
		return results.Measurement{}, a.opts.Mode, err
	}
	secondaryResult, secondaryErr := runDownload(ctx, a.secondaryClient, a.secondaryServer)
	if secondaryErr == nil {
		return secondaryResult, a.opts.secondaryMode(), nil
	}
	return results.Measurement{}, a.opts.Mode, err
}

type downloader interface {
	DownloadTestContext(context.Context) error
	DLSpeed() native.ByteRate
	DLDuration() *time.Duration
}

func runDownload(ctx context.Context, c testClient, d downloader) (results.Measurement, error) {
	if err := d.DownloadTestContext(ctx); err != nil {
		return results.Measurement{}, err
	}
	if d.DLSpeed() < 0 {
		return results.Measurement{}, fmt.Errorf("download measurement unavailable")
	}
	return results.Measurement{
		Bandwidth: int(d.DLSpeed()),
		Bytes:     int(c.GetTotalDownload()),
		Elapsed:   elapsed(d.DLDuration()),
	}, nil
}

func (a *adapter) upload(ctx context.Context) (results.Measurement, native.TestMode, error) {
	result, err := runUpload(ctx, a.primaryClient, a.primaryServer)
	if err == nil {
		return result, a.opts.Mode, nil
	}
	if !a.opts.AutoFallback {
		return result, a.opts.Mode, err
	}
	slog.WarnContext(ctx, "primary upload protocol failed, trying fallback", "error", err)
	if err := a.buildFallback(ctx, a.serverID); err != nil {
		return results.Measurement{}, a.opts.Mode, err
	}
	secondaryResult, secondaryErr := runUpload(ctx, a.secondaryClient, a.secondaryServer)
	if secondaryErr == nil {
		return secondaryResult, a.opts.secondaryMode(), nil
	}
	return results.Measurement{}, a.opts.Mode, err
}

type uploader interface {
	UploadTestContext(context.Context) error
	ULSpeed() native.ByteRate
	ULDuration() *time.Duration
}

func runUpload(ctx context.Context, c testClient, u uploader) (results.Measurement, error) {
	if err := u.UploadTestContext(ctx); err != nil {
		return results.Measurement{}, err
	}
	if u.ULSpeed() < 0 {
		return results.Measurement{}, fmt.Errorf("upload measurement unavailable")
	}
	return results.Measurement{
		Bandwidth: int(u.ULSpeed()),
		Bytes:     int(c.GetTotalUpload()),
		Elapsed:   elapsed(u.ULDuration()),
	}, nil
}

type serverAdapter struct {
	*native.Server
}

func (s serverAdapter) DLSpeed() native.ByteRate {
	return s.Server.DLSpeed
}

func (s serverAdapter) ULSpeed() native.ByteRate {
	return s.Server.ULSpeed
}

func (s serverAdapter) DLDuration() *time.Duration {
	return s.TestDuration.Download
}

func (s serverAdapter) ULDuration() *time.Duration {
	return s.TestDuration.Upload
}

func (s serverAdapter) Latency() time.Duration {
	return s.Server.Latency
}

func (s serverAdapter) Jitter() time.Duration {
	return s.Server.Jitter
}

func (s serverAdapter) MinLatency() time.Duration {
	return s.Server.MinLatency
}

func (s serverAdapter) MaxLatency() time.Duration {
	return s.Server.MaxLatency
}

func (s serverAdapter) nativeServer() *native.Server {
	return s.Server
}

type serverRunner interface {
	pinger
	downloader
	uploader
	nativeServer() *native.Server
}

var _ serverRunner = &serverAdapter{}
