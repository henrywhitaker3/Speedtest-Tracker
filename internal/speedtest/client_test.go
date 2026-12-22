package speedtest

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/testutils"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/builtin/ratelimit"
	"github.com/italypaleale/francis/builtin/workflow"
	"github.com/italypaleale/francis/host/local"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientListServersWithRuntime(t *testing.T) {
	servers := []Server{{ID: 1, Name: "First"}, {ID: 2, Name: "Second"}}
	provider := &callerStub{
		serverLists: []ServerEnvelope{{Servers: servers, Timestamp: time.Now()}},
	}
	host := serverListerHost(t, provider)
	client := NewClient(host.Service(), nil, nil, nil)

	for range 2 {
		got, err := client.ListServers(t.Context())
		require.NoError(t, err)
		assert.Equal(t, servers, got)
	}
	assert.Equal(t, 1, provider.listServersCalls)
}

func TestClientRunWithRuntime(t *testing.T) {
	db, err := database.Sqlite(filepath.Join(t.TempDir(), "results.db"))
	require.NoError(t, err)
	require.NoError(t, results.Register(db))
	repo := results.NewRepo(db)
	wf, err := buildWorkflow(WorkflowOpts{
		Repo: repo, Runner: &workflowRunnerStub{pickedServerID: 42},
		Notifier: &workflowNotifierStub{},
	})
	require.NoError(t, err)
	limiter, err := ratelimit.New(
		"client-test",
		ratelimit.WithPer(time.Minute),
		ratelimit.WithRate(3),
	)
	require.NoError(t, err)
	host := testutils.Host(t, testutils.WithWorkflow(wf), func(t testing.TB, h *local.Host) {
		require.NoError(t, h.RegisterBuiltInActor(limiter))
	})
	workflowService := wf.Service(host.Service())
	client := NewClient(host.Service(), limiter.Service(host.Service()), workflowService, repo)

	assert.True(t, client.Allowed(t.Context()))
	assert.False(t, client.Allowed(t.Context()))
	result, err := client.Run(t.Context())
	require.NoError(t, err)
	require.NotNil(t, result)
	status := awaitWorkflowStatus(t, workflowService, result.ID.String())
	assert.Equal(t, workflow.StatusCompleted, status.Status)
	clientStatus, err := client.Status(t.Context(), result.ID)
	require.NoError(t, err)
	assert.Equal(t, result.ID.String(), clientStatus.InstanceID)
	assert.Equal(t, workflow.StatusCompleted, clientStatus.Status)
	_, err = client.Status(t.Context(), uuid.MustOrdered())
	assert.Error(t, err)
	stored, err := repo.Get(t.Context(), result.ID)
	require.NoError(t, err)
	assert.True(t, stored.Complete)
}

func TestClientRunErrors(t *testing.T) {
	createErr := errors.New("create failed")
	startErr := errors.New("start failed")
	result := &results.Result{ID: uuid.MustOrdered()}
	for _, tt := range []struct {
		name       string
		createErr  error
		startErr   error
		wantErr    error
		wantStart  bool
		wantDelete bool
	}{
		{name: "creation fails", createErr: createErr, wantErr: createErr},
		{name: "workflow fails", startErr: startErr, wantErr: startErr, wantStart: true, wantDelete: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &clientResultStub{result: result, err: tt.createErr}
			runner := &scheduledWorkflowStub{err: tt.startErr}
			client := NewClient(nil, nil, runner, repo)
			got, err := client.Run(t.Context())
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, got)
			assert.Equal(t, tt.wantStart, runner.called)
			assert.Equal(t, tt.wantDelete, repo.deleted)
			if tt.wantDelete {
				assert.Equal(t, result.ID, repo.deletedID)
				input, ok := runner.input.(RunWorkflow)
				require.True(t, ok)
				assert.Equal(t, result.ID, input.Result.ID)
			}
		})
	}
}

func TestClientAllowedLimiterError(t *testing.T) {
	limiter := &clientLimiterStub{err: errors.New("limiter unavailable")}
	client := NewClient(nil, limiter, nil, nil)
	assert.False(t, client.Allowed(t.Context()))
	assert.Equal(t, "test", limiter.key)
}

type clientResultStub struct {
	result    *results.Result
	err       error
	deleted   bool
	deletedID uuid.UUID
}

func (s *clientResultStub) Create(context.Context) (*results.Result, error) {
	return s.result, s.err
}

func (s *clientResultStub) Delete(_ context.Context, id uuid.UUID) error {
	s.deleted = true
	s.deletedID = id
	return nil
}

type clientLimiterStub struct {
	err error
	key string
}

func (s *clientLimiterStub) Allow(_ context.Context, key string) (bool, time.Duration, error) {
	s.key = key
	return false, 0, s.err
}

func TestClientListServersRuntimeError(t *testing.T) {
	provider := &callerStub{listServersErrors: []error{errors.New("server listing failed")}}
	host := serverListerHost(t, provider)
	client := NewClient(host.Service(), nil, nil, nil)

	_, err := client.ListServers(context.Background())
	require.ErrorContains(t, err, "server listing failed")
}
