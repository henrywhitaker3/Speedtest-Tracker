// Package speedtest
package speedtest

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"slices"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/francis"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/italypaleale/francis/actor"
	"github.com/prometheus/client_golang/prometheus"
	"gorm.io/datatypes"
)

var (
	speedtestsRun = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "speedtest_run_total",
		},
		[]string{"server_id"},
	)
	speedtestErrors = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "speedtest_errors_total",
		},
	)
	speedtestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:                           "speedtest_duration_seconds",
			NativeHistogramBucketFactor:    1.1,
			NativeHistogramMaxBucketNumber: 160,
		},
		[]string{"server_id"},
	)
	speedtestDownloadBytesPerSecond = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "speedtest_download_bytes_per_second",
		},
		[]string{"server_id"},
	)
	speedtestUploadBytesPerSecond = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "speedtest_upload_bytes_per_second",
		},
		[]string{"server_id"},
	)
	speedtestPingMilliseconds = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "speedtest_ping_milliseconds",
		},
		[]string{"server_id"},
	)
)

func init() {
	prometheus.MustRegister(speedtestsRun)
	prometheus.MustRegister(speedtestErrors)
	prometheus.MustRegister(speedtestDurationSeconds)
	prometheus.MustRegister(speedtestDownloadBytesPerSecond)
	prometheus.MustRegister(speedtestUploadBytesPerSecond)
	prometheus.MustRegister(speedtestPingMilliseconds)
}

type Provider interface {
	caller
	lister
}

type Runner struct {
	caller  caller
	client  francis.Invoker
	server  []int
	blocked map[int]bool
}

type caller interface {
	RunTest(ctx context.Context, server int) (results.SpeedtestOutput, error)
}

func New(
	ctx context.Context,
	serverID, blockedIDs []int,
	c caller,
	client francis.Invoker,
) *Runner {
	blocked := make(map[int]bool, len(blockedIDs))
	for _, id := range blockedIDs {
		blocked[id] = true
	}
	return &Runner{
		blocked: blocked,
		server:  serverID,
		client:  client,
		caller:  c,
	}
}

type ServerEnvelope struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Servers   []Server  `json:"servers"`
}

type Server struct {
	ID       int    `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Country  string `json:"country"`
}

func (o *Runner) isBlocked(id int) bool {
	// Zero delegates selection to the CLI, which cannot enforce exclusions.
	return len(o.blocked) > 0 && (id <= 0 || o.blocked[id])
}

func (o *Runner) PickServer(ctx context.Context) (int, error) {
	if len(o.server) > 0 {
		ids := o.server
		if len(o.blocked) > 0 {
			ids = slices.DeleteFunc(slices.Clone(ids), o.isBlocked)
		}
		return randomSliceValue(ids)
	}

	servers, err := o.ListServers(ctx)
	if err != nil {
		return 0, fmt.Errorf("list server: %w", err)
	}

	if len(servers) == 0 {
		return 0, fmt.Errorf("no servers listed")
	}
	if len(o.blocked) > 0 {
		servers = slices.DeleteFunc(servers, func(s Server) bool { return o.isBlocked(s.ID) })
	}
	pick, err := randomSliceValue(servers)
	if err != nil {
		return 0, err
	}
	slog.DebugContext(ctx, "picked server from list", "server", pick)

	return pick.ID, nil
}

func (o *Runner) ListServers(ctx context.Context) ([]Server, error) {
	data, err := o.client.Invoke(ctx, Actor, actor.SingletonActorID, ListServers, nil)
	if err != nil {
		return nil, fmt.Errorf("invoke list servers: %w", err)
	}
	var servers []Server
	if err := data.Decode(&servers); err != nil {
		return nil, fmt.Errorf("decode list servers data: %w", err)
	}
	return servers, nil
}

func randomSliceValue[T any](s []T) (T, error) {
	if len(s) == 0 {
		var empty T
		return empty, fmt.Errorf("no eligible servers after applying BLOCKED_TEST_SERVERS")
	}

	return s[rand.Intn(len(s))], nil
}

func (o *Runner) Run(ctx context.Context, server int, result *results.Result) error {
	ctx, span := tracing.NewSpan(ctx, "Run speedtest")
	defer span.End()

	// A resumed workflow can replay a server picked before the blocklist changed.
	if o.isBlocked(server) {
		return fmt.Errorf("%w: server %d excluded by BLOCKED_TEST_SERVERS", actor.ErrJobPermanentFailure, server)
	}

	start := time.Now()

	output, err := o.caller.RunTest(ctx, server)
	if err != nil {
		speedtestErrors.Inc()
		return err
	}

	if output.Server == nil {
		speedtestErrors.Inc()
		return fmt.Errorf("speedtest result missing server")
	}

	labels := []string{fmt.Sprint(output.Server.ID)}
	speedtestsRun.WithLabelValues(labels...).Inc()
	speedtestDurationSeconds.WithLabelValues(labels...).
		Observe(time.Since(start).Seconds())
	speedtestPingMilliseconds.WithLabelValues(labels...).Set(output.Ping.Latency)
	speedtestDownloadBytesPerSecond.WithLabelValues(labels...).
		Set(float64(output.Download.Bandwidth))
	speedtestUploadBytesPerSecond.WithLabelValues(labels...).
		Set(float64(output.Upload.Bandwidth))

	result.Ping = new(output.Ping.Latency)
	result.Download = new(int64(output.Download.Bandwidth))
	result.Upload = new(int64(output.Upload.Bandwidth))
	result.ServerID = new(output.Server.ID)
	result.ServerName = new(output.Server.Name)
	result.ServerHost = new(fmt.Sprintf("%s:%d", output.Server.Host, output.Server.Port))
	result.URL = nil
	if output.Result != nil {
		result.URL = new(output.Result.URL)
	}
	result.Complete = true
	result.Raw = new(datatypes.NewJSONType(output))

	return nil
}
