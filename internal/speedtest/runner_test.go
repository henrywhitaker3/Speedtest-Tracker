package speedtest

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/testutils"
	"github.com/italypaleale/francis/actor"
	"github.com/italypaleale/francis/host/local"
	"github.com/prometheus/client_golang/prometheus"
	metricspb "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
)

func TestOoklaOutputUnmarshalsFractionalPacketLoss(t *testing.T) {
	const packetLoss = 0.43859649122807015

	var output results.SpeedtestOutput
	require.NoError(t, json.Unmarshal([]byte(`{"packetLoss":0.43859649122807015}`), &output))
	assert.Equal(t, packetLoss, output.PacketLoss)
}

func TestPickServerSelectsConfiguredServer(t *testing.T) {
	serverIDs := []int{101, 202, 303}
	ookla := Runner{server: serverIDs}

	picked := []int{}
	for range 100 {
		serverID, err := ookla.PickServer(t.Context())
		require.NoError(t, err)
		assert.Contains(t, serverIDs, serverID)
		if !slices.Contains(picked, serverID) {
			picked = append(picked, serverID)
		}
	}
	require.NotEqual(t, 1, len(picked))
}

func TestNewFiltersConfiguredServers(t *testing.T) {
	servers := []int{7, 8, 9}
	runner := New(t.Context(), servers, []int{7}, nil, nil)
	require.Equal(t, []int{8, 9}, runner.server)
	require.Equal(t, []int{7, 8, 9}, servers)
}

func TestPickServerExclusions(t *testing.T) {
	for _, tt := range []struct {
		name       string
		configured []int
		blocked    []int
		nearby     []Server
		want       int
		wantErr    bool
	}{
		{name: "no exclusions", nearby: []Server{{ID: 7}}, want: 7},
		{name: "exclude nearby", blocked: []int{7, 8}, nearby: []Server{{ID: 7}, {ID: 8}, {ID: 9}}, want: 9},
		{name: "all nearby blocked", blocked: []int{7}, nearby: []Server{{ID: 7}}, wantErr: true},
		{name: "exclude explicit", configured: []int{7, 8}, blocked: []int{7}, want: 8},
		{name: "no discovery fallback", configured: []int{7}, blocked: []int{7}, wantErr: true},
		{name: "zero alone", configured: []int{0}, want: 0},
		{name: "no CLI fallback", configured: []int{0}, blocked: []int{7}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stub := &callerStub{serverLists: []ServerEnvelope{{Timestamp: time.Now(), Servers: tt.nearby}}}
			host := serverListerHost(t, stub)
			runner := New(t.Context(), tt.configured, tt.blocked, stub, host.Service())
			for range 2 {
				id, err := runner.PickServer(t.Context())
				if tt.wantErr {
					require.ErrorContains(t, err, "no eligible servers after applying the blocklist")
				} else {
					require.NoError(t, err)
					require.Equal(t, tt.want, id)
				}
			}
			if len(tt.configured) > 0 {
				require.Zero(t, stub.listServersCalls)
			}
		})
	}
}

func TestListServersCachesFreshServerList(t *testing.T) {
	servers := []Server{{ID: 1, Name: "nearest"}}
	caller := &callerStub{
		serverLists: []ServerEnvelope{{
			Timestamp: time.Now().Add(-29 * time.Minute),
			Servers:   servers,
		}},
	}
	host := serverListerHost(t, caller)
	ookla := &Runner{client: host.Service()}
	otherInstance := &Runner{client: host.Service()}

	first, err := ookla.ListServers(t.Context())
	require.NoError(t, err)
	second, err := otherInstance.ListServers(t.Context())
	require.NoError(t, err)

	assert.Equal(t, servers, first)
	assert.Equal(t, servers, second)
	assert.Equal(t, 1, caller.listServersCalls)
}

func TestListServersRefreshesExpiredServerList(t *testing.T) {
	expiredServers := []Server{{ID: 1, Name: "expired"}}
	refreshedServers := []Server{{ID: 2, Name: "refreshed"}}
	caller := &callerStub{
		serverLists: []ServerEnvelope{
			{Timestamp: time.Now().Add(-31 * time.Minute), Servers: expiredServers},
			{Timestamp: time.Now(), Servers: refreshedServers},
		},
	}
	ookla := &Runner{client: serverListerHost(t, caller).Service()}

	first, err := ookla.ListServers(t.Context())
	require.NoError(t, err)
	second, err := ookla.ListServers(t.Context())
	require.NoError(t, err)

	assert.Equal(t, expiredServers, first)
	assert.Equal(t, refreshedServers, second)
	assert.Equal(t, 2, caller.listServersCalls)
}

func TestListServersDoesNotCacheFailedRefreshes(t *testing.T) {
	want := errors.New("list servers")
	servers := []Server{{ID: 1, Name: "nearest"}}
	caller := &callerStub{
		listServersErrors: []error{want},
		serverLists: []ServerEnvelope{
			{},
			{Timestamp: time.Now(), Servers: servers},
		},
	}
	ookla := &Runner{client: serverListerHost(t, caller).Service()}

	_, err := ookla.ListServers(t.Context())
	require.ErrorIs(t, err, want)
	got, err := ookla.ListServers(t.Context())
	require.NoError(t, err)

	assert.Equal(t, servers, got)
	assert.Equal(t, 2, caller.listServersCalls)
}

func TestRunRejectsNewlyBlockedServer(t *testing.T) {
	for _, id := range []int{7, 0} {
		stub := &callerStub{speedtestOutput: speedtestOutput(id)}
		original := New(t.Context(), []int{id}, nil, stub, nil)
		saved, err := original.PickServer(t.Context())
		require.NoError(t, err)

		resumed := New(t.Context(), nil, []int{7}, stub, nil)
		err = resumed.Run(t.Context(), saved, &results.Result{})
		assert.Zero(t, stub.runTestCalls, "provider called for saved server %d", saved)
		require.ErrorIs(t, err, actor.ErrJobPermanentFailure)
		require.ErrorContains(t, err, "blocklist")
	}
}

func TestRunUpdatesResult(t *testing.T) {
	output := speedtestOutput(10)
	ookla := &Runner{caller: &callerStub{speedtestOutput: output}}
	result := &results.Result{}

	require.NoError(t, ookla.Run(t.Context(), output.Server.ID, result))

	assert.Equal(t, output.Ping.Latency, *result.Ping)
	assert.Equal(t, int64(output.Download.Bandwidth), *result.Download)
	assert.Equal(t, int64(output.Upload.Bandwidth), *result.Upload)
	assert.Equal(t, output.Server.ID, *result.ServerID)
	assert.Equal(t, "speedtest.example:8080", *result.ServerHost)
	assert.Equal(t, output.Server.Name, *result.ServerName)
	assert.Equal(t, output.Result.URL, *result.URL)
	assert.True(t, result.Complete)
	require.NotNil(t, result.Raw)
	assert.Equal(t, output, result.Raw.Data())
}

func TestRunWithoutResultURL(t *testing.T) {
	output := speedtestOutput(10)
	output.Result = nil
	runner := &Runner{caller: &callerStub{speedtestOutput: output}}
	result := &results.Result{URL: new("old URL")}

	require.NoError(t, runner.Run(t.Context(), output.Server.ID, result))
	assert.Nil(t, result.URL)
	assert.True(t, result.Complete)
	require.NotNil(t, result.Raw)
	assert.Equal(t, output, result.Raw.Data())
}

func TestRunRejectsMissingServer(t *testing.T) {
	output := speedtestOutput(10)
	output.Server = nil
	runner := &Runner{caller: &callerStub{speedtestOutput: output}}
	result := &results.Result{}

	err := runner.Run(t.Context(), 10, result)
	require.ErrorContains(t, err, "missing server")
	assert.False(t, result.Complete)
}

func TestRunUpdatesPrometheusMetrics(t *testing.T) {
	output := speedtestOutput(987654321)
	ookla := &Runner{caller: &callerStub{speedtestOutput: output}}
	labels := []string{"987654321"}
	runsBefore := metricValue(t, speedtestsRun.WithLabelValues(labels...)).GetCounter().GetValue()
	durationCountBefore := metricValue(
		t,
		metricWithLabels(t, speedtestDurationSeconds.MetricVec, labels...),
	).GetHistogram().
		GetSampleCount()

	require.NoError(t, ookla.Run(t.Context(), output.Server.ID, &results.Result{}))

	assert.Equal(
		t,
		runsBefore+1,
		metricValue(t, speedtestsRun.WithLabelValues(labels...)).GetCounter().GetValue(),
	)
	assert.Equal(
		t,
		durationCountBefore+1,
		metricValue(
			t,
			metricWithLabels(t, speedtestDurationSeconds.MetricVec, labels...),
		).GetHistogram().
			GetSampleCount(),
	)
	assert.Equal(
		t,
		output.Ping.Latency,
		metricValue(t, speedtestPingMilliseconds.WithLabelValues(labels...)).GetGauge().GetValue(),
	)
	assert.Equal(
		t,
		float64(output.Download.Bandwidth),
		metricValue(
			t,
			speedtestDownloadBytesPerSecond.WithLabelValues(labels...),
		).GetGauge().
			GetValue(),
	)
	assert.Equal(
		t,
		float64(output.Upload.Bandwidth),
		metricValue(
			t,
			speedtestUploadBytesPerSecond.WithLabelValues(labels...),
		).GetGauge().
			GetValue(),
	)
}

func speedtestOutput(serverID int) results.SpeedtestOutput {
	return results.SpeedtestOutput{
		Ping:     results.Ping{Latency: 10.5},
		Download: results.Measurement{Bandwidth: 1_000_000},
		Upload:   results.Measurement{Bandwidth: 500_000},
		Server: &results.Server{
			ID:   serverID,
			Host: "speedtest.example",
			Port: 8080,
			Name: "Speedtest",
		},
		Result: &results.OoklaResult{URL: "https://www.speedtest.net/result/1"},
	}
}

func metricValue(t *testing.T, metric prometheus.Metric) *metricspb.Metric {
	t.Helper()
	value := &metricspb.Metric{}
	require.NoError(t, metric.Write(value))
	return value
}

func metricWithLabels(
	t *testing.T,
	vector *prometheus.MetricVec,
	labels ...string,
) prometheus.Metric {
	t.Helper()
	metric, err := vector.GetMetricWithLabelValues(labels...)
	require.NoError(t, err)
	return metric
}

type callerStub struct {
	serverLists       []ServerEnvelope
	listServersErrors []error
	listServersCalls  int
	runTestCalls      int
	speedtestOutput   results.SpeedtestOutput
}

func (c *callerStub) ListServers(context.Context) (ServerEnvelope, error) {
	call := c.listServersCalls
	c.listServersCalls++

	if call < len(c.listServersErrors) && c.listServersErrors[call] != nil {
		return ServerEnvelope{}, c.listServersErrors[call]
	}
	if call < len(c.serverLists) {
		return c.serverLists[call], nil
	}
	return ServerEnvelope{}, nil
}

func serverListerHost(t *testing.T, lister lister) *local.Host {
	t.Helper()
	return testutils.Host(t, func(t testing.TB, host *local.Host) {
		require.NoError(t, host.RegisterSingletonActor(
			Actor,
			func(actorID string, service *actor.Service) actor.Actor {
				return &serverListerActor{
					client: actor.NewActorClient[serverListerState](Actor, actorID, service),
					lister: lister,
				}
			},
		))
	})
}

func (c *callerStub) RunTest(context.Context, int) (results.SpeedtestOutput, error) {
	c.runTestCalls++
	return c.speedtestOutput, nil
}
