package speedtest

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/notifications"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/testutils"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/actor"
	"github.com/italypaleale/francis/builtin/workflow"
	"github.com/italypaleale/francis/host/local"
)

func TestSpeedtestWorkflowWeather(t *testing.T) {
	tests := []struct {
		name          string
		provider      bool
		providerErr   error
		wantCalls     int
		wantWeather   bool
		weatherStatus workflow.StepStatus
	}{
		{
			name:          "stores provider weather",
			provider:      true,
			wantCalls:     1,
			wantWeather:   true,
			weatherStatus: workflow.StepCompleted,
		},
		{name: "skips weather without a provider", weatherStatus: workflow.StepSkipped},
		{
			name:     "continues when provider fails",
			provider: true,
			providerErr: errors.Join(
				actor.ErrJobPermanentFailure,
				errors.New("weather unavailable"),
			),
			wantCalls:     1,
			weatherStatus: workflow.StepFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := database.Sqlite(
				filepath.Join(t.TempDir(), "results.db") + "?_pragma=foreign_keys(1)",
			)
			require.NoError(t, err)
			require.NoError(t, results.Register(db))
			repo := results.NewRepo(db)
			result, err := repo.Create(t.Context())
			require.NoError(t, err)
			data := weather.WeatherData{
				Code:          61,
				Temperature:   12.5,
				Precipitation: 1.2,
				WindSpeed:     3.4,
			}
			provider := &workflowWeatherStub{data: data, err: tt.providerErr}
			var configured weather.Provider
			if tt.provider {
				configured = provider
			}
			wf, err := buildWorkflow(WorkflowOpts{
				Repo: repo, Runner: &workflowRunnerStub{pickedServerID: 42},
				Notifier: &workflowNotifierStub{}, Weather: configured,
				InitialRetryBackoff: time.Millisecond,
				MaxRetryBackoff:     time.Millisecond,
			})
			require.NoError(t, err)
			host := startWorkflowHost(t, wf)
			service := wf.Service(host.Service())
			id, _, err := service.Start(t.Context(), RunWorkflow{Result: *result})
			require.NoError(t, err)
			status := awaitWorkflowStatus(t, service, id)
			assert.Equalf(
				t,
				workflow.StatusCompleted,
				status.Status,
				"workflow cause: %s",
				status.Cause,
			)
			assert.Equal(t, tt.weatherStatus, workflowStepStatus(t, status, "store weather data"))
			assert.Equal(t, tt.wantCalls, provider.callCount())
			stored, err := repo.Get(t.Context(), result.ID)
			require.NoError(t, err)
			assert.True(t, stored.Complete)
			if tt.wantWeather {
				require.NotNil(t, stored.Weather)
				assert.Equal(t, result.ID, stored.Weather.ResultID)
				assert.Equal(t, data, stored.Weather.WeatherData)
			} else {
				assert.Nil(t, stored.Weather)
			}
		})
	}
}

func TestSpeedtestWorkflowPersistsServerIDOnFailure(t *testing.T) {
	db, err := database.Sqlite(filepath.Join(t.TempDir(), "results.db"))
	require.NoError(t, err)
	require.NoError(t, results.Register(db))
	repo := results.NewRepo(db)
	result, err := repo.Create(t.Context())
	require.NoError(t, err)

	wf, err := buildWorkflow(WorkflowOpts{
		Repo: repo,
		Runner: &workflowRunnerStub{
			pickedServerID: 42,
			runErr:         errors.New("speedtest failed"),
		},
		Notifier:            &workflowNotifierStub{},
		InitialRetryBackoff: time.Millisecond,
		MaxRetryBackoff:     time.Millisecond,
	})
	require.NoError(t, err)
	host := startWorkflowHost(t, wf)
	service := wf.Service(host.Service())
	id, _, err := service.Start(t.Context(), RunWorkflow{Result: *result})
	require.NoError(t, err)
	status := awaitWorkflowStatus(t, service, id)
	require.Equalf(t, workflow.StatusCompleted, status.Status, "workflow cause: %s", status.Cause)

	stored, err := repo.Get(t.Context(), result.ID)
	require.NoError(t, err)
	assert.True(t, stored.Complete)
	require.NotNil(t, stored.Error)
	assert.Equal(t, "speedtest failed", *stored.Error)
	require.NotNil(t, stored.ServerID)
	assert.Equal(t, 42, *stored.ServerID)
}

type workflowWeatherStub struct {
	mu    sync.Mutex
	data  weather.WeatherData
	err   error
	calls int
}

func (p *workflowWeatherStub) Get(context.Context) (*weather.WeatherData, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return &p.data, p.err
}

func (p *workflowWeatherStub) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func TestSpeedtestWorkflow(t *testing.T) {
	tests := []struct {
		name                   string
		notifications          bool
		preNotificationErr     error
		postNotificationErr    error
		pickServerErr          error
		freshErr               error
		runnerErr              error
		runnerErrors           []error
		updateErr              error
		complete               bool
		wantStatus             workflow.Status
		wantPickServerCalls    int
		wantFreshCalls         int
		wantRunnerCalls        int
		wantUpdateCalls        int
		wantNotificationPhases []notifications.Phase
		wantResultError        string
		wantAttempts           map[string]int
		wantStepStatus         map[string]workflow.StepStatus
	}{
		{
			name:                "stores a successful result and sends notifications",
			notifications:       true,
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 1,
			wantFreshCalls:      2,
			wantRunnerCalls:     1,
			wantUpdateCalls:     1,
			wantNotificationPhases: []notifications.Phase{
				notifications.PreRun,
				notifications.PostRun,
			},
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  1,
				"run test":               1,
				"store result":           1,
				"post-run notifications": 1,
			},
		},
		{
			name:          "stores a successful result on the final attempt",
			notifications: true,
			runnerErrors: []error{
				errors.New("first failure"),
				errors.New("second failure"),
				nil,
			},
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 1,
			wantFreshCalls:      4,
			wantRunnerCalls:     maxRunAttempts,
			wantUpdateCalls:     1,
			wantNotificationPhases: []notifications.Phase{
				notifications.PreRun,
				notifications.PostRun,
			},
			wantAttempts: map[string]int{"run test": maxRunAttempts, "store result": 1},
			wantStepStatus: map[string]workflow.StepStatus{
				"run test": workflow.StepCompleted,
			},
		},
		{
			name:                "stores runner failures and sends post-run notifications",
			notifications:       true,
			runnerErr:           errors.New("speedtest failed"),
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 1,
			wantFreshCalls:      4,
			wantRunnerCalls:     3,
			wantUpdateCalls:     1,
			wantNotificationPhases: []notifications.Phase{
				notifications.PreRun,
				notifications.PostRun,
			},
			wantResultError: "speedtest failed",
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  1,
				"run test":               3,
				"store result":           1,
				"post-run notifications": 1,
			},
		},
		{
			name: "fails when refreshing the result fails",
			freshErr: errors.Join(
				actor.ErrJobPermanentFailure,
				errors.New("database unavailable"),
			),
			wantStatus:     workflow.StatusFailed,
			wantFreshCalls: 1,
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  0,
				"pick server":            1,
				"run test":               0,
				"store result":           0,
				"post-run notifications": 0,
			},
		},
		{
			name: "fails when storing the result fails",
			updateErr: errors.Join(
				actor.ErrJobPermanentFailure,
				errors.New("database unavailable"),
			),
			wantStatus:          workflow.StatusFailed,
			wantPickServerCalls: 1,
			wantFreshCalls:      2,
			wantRunnerCalls:     1,
			wantUpdateCalls:     1,
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  0,
				"run test":               1,
				"store result":           1,
				"post-run notifications": 0,
			},
		},
		{
			name:                "continues when pre-run notifications fail",
			notifications:       true,
			preNotificationErr:  errors.New("notification failed"),
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 1,
			wantFreshCalls:      2,
			wantRunnerCalls:     1,
			wantUpdateCalls:     1,
			wantNotificationPhases: []notifications.Phase{
				notifications.PreRun,
				notifications.PreRun,
				notifications.PreRun,
				notifications.PostRun,
			},
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  3,
				"run test":               1,
				"store result":           1,
				"post-run notifications": 1,
			},
			wantStepStatus: map[string]workflow.StepStatus{
				"pre-run notifications": workflow.StepFailed,
			},
		},
		{
			name:                "continues when post-run notifications fail",
			notifications:       true,
			postNotificationErr: errors.New("notification failed"),
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 1,
			wantFreshCalls:      2,
			wantRunnerCalls:     1,
			wantUpdateCalls:     1,
			wantNotificationPhases: []notifications.Phase{
				notifications.PreRun,
				notifications.PostRun,
				notifications.PostRun,
				notifications.PostRun,
			},
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  1,
				"run test":               1,
				"store result":           1,
				"post-run notifications": 3,
			},
			wantStepStatus: map[string]workflow.StepStatus{
				"post-run notifications": workflow.StepFailed,
			},
		},
		{
			name:                "skips notifications when none are configured",
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 1,
			wantFreshCalls:      2,
			wantRunnerCalls:     1,
			wantUpdateCalls:     1,
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  0,
				"run test":               1,
				"store result":           1,
				"post-run notifications": 0,
			},
		},
		{
			name:                "does not rerun an already complete result",
			notifications:       true,
			complete:            true,
			wantStatus:          workflow.StatusCompleted,
			wantPickServerCalls: 0,
			wantFreshCalls:      2,
			wantUpdateCalls:     1,
			wantNotificationPhases: []notifications.Phase{
				notifications.PreRun,
				notifications.PostRun,
			},
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  1,
				"run test":               1,
				"store result":           1,
				"post-run notifications": 1,
			},
		},
		{
			name: "fails when selecting a server fails",
			pickServerErr: errors.Join(
				actor.ErrJobPermanentFailure,
				errors.New("no nearby server available"),
			),
			wantStatus:          workflow.StatusFailed,
			wantPickServerCalls: 1,
			wantFreshCalls:      1,
			wantUpdateCalls:     1,
			wantResultError:     "job failed permanently\nno nearby server available",
			wantAttempts: map[string]int{
				"notify":                 1,
				"pre-run notifications":  0,
				"pick server":            1,
				"run test":               0,
				"store result":           0,
				"post-run notifications": 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &workflowRepoStub{freshErr: tt.freshErr, updateErr: tt.updateErr}
			runner := &workflowRunnerStub{
				pickErr:        tt.pickServerErr,
				runErr:         tt.runnerErr,
				runErrors:      tt.runnerErrors,
				pickedServerID: 42,
			}
			notifier := &workflowNotifierStub{
				shouldNotify: tt.notifications,
				errs: map[notifications.Phase]error{
					notifications.PreRun:  tt.preNotificationErr,
					notifications.PostRun: tt.postNotificationErr,
				},
			}

			wf, err := buildWorkflow(WorkflowOpts{
				Repo:                repo,
				Runner:              runner,
				Notifier:            notifier,
				InitialRetryBackoff: time.Millisecond,
				MaxRetryBackoff:     time.Millisecond,
			})
			require.NoError(t, err)
			host := startWorkflowHost(t, wf)
			service := wf.Service(host.Service())
			result := results.Result{
				Complete: tt.complete,
				ID:       uuid.MustOrdered(),
			}

			id, _, err := service.Start(t.Context(), RunWorkflow{Result: result})
			require.NoError(t, err)
			status := awaitWorkflowStatus(t, service, id)
			assert.Equalf(t, tt.wantStatus, status.Status, "workflow cause: %s", status.Cause)
			assert.Equal(t, tt.wantFreshCalls, repo.freshCallCount())
			assert.Equal(t, tt.wantRunnerCalls, runner.callCount())
			assert.Equal(t, tt.wantPickServerCalls, runner.pickServerCallCount())
			assert.Equal(t, tt.wantUpdateCalls, repo.updateCallCount())
			assert.Equal(t, tt.wantNotificationPhases, notifier.phases())
			for step, want := range tt.wantAttempts {
				assert.Equalf(t, want, workflowStepAttempts(t, status, step), "%s attempts", step)
			}
			for step, want := range tt.wantStepStatus {
				assert.Equalf(t, want, workflowStepStatus(t, status, step), "%s status", step)
			}

			if tt.wantRunnerCalls > 0 {
				assert.Equal(t, 42, runner.runServerID)
			}
			if repo.updateCallCount() > 0 {
				updated := repo.lastUpdatedResult()
				assert.Equal(t, result.ID, updated.ID)
				assert.True(t, updated.Complete)
				assert.Equal(t, tt.wantResultError, errorString(updated.Error))
				if len(tt.runnerErrors) > 0 {
					assert.Nil(t, updated.Error)
				}
			}
		})
	}
}

type workflowRepoStub struct {
	mu        sync.Mutex
	freshErr  error
	updateErr error
	freshes   int
	updates   []results.Result
}

func (r *workflowRepoStub) Fresh(_ context.Context, _ *results.Result) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.freshes++
	return r.freshErr
}

func (r *workflowRepoStub) Update(_ context.Context, result *results.Result) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updates = append(r.updates, *result)
	return r.updateErr
}

func (r *workflowRepoStub) freshCallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.freshes
}

func (r *workflowRepoStub) updateCallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.updates)
}

func (r *workflowRepoStub) lastUpdatedResult() results.Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.updates[len(r.updates)-1]
}

type workflowRunnerStub struct {
	mu             sync.Mutex
	pickErr        error
	runErr         error
	runErrors      []error
	pickCalls      int
	calls          int
	pickedServerID int
	runServerID    int
}

func (r *workflowRunnerStub) PickServer(context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pickCalls++
	return r.pickedServerID, r.pickErr
}

func (r *workflowRunnerStub) Run(_ context.Context, serverID int, _ *results.Result) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	r.runServerID = serverID
	if r.calls <= len(r.runErrors) {
		return r.runErrors[r.calls-1]
	}
	return r.runErr
}

func (r *workflowRunnerStub) callCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls
}

func (r *workflowRunnerStub) pickServerCallCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pickCalls
}

type workflowNotifierStub struct {
	mu           sync.Mutex
	shouldNotify bool
	errs         map[notifications.Phase]error
	calls        []notifications.Phase
}

func (n *workflowNotifierStub) Invoke(
	_ context.Context,
	_ string,
	_ string,
	method string,
	data any,
	_ ...actor.InvokeOption,
) (actor.Envelope, error) {
	switch method {
	case notifications.ShouldNotify:
		return workflowNotifierEnvelope{shouldNotify: n.shouldNotify}, nil
	case notifications.Notify:
		input, ok := data.(notifications.NotifyInput)
		if !ok {
			return nil, errors.New("unexpected notification input")
		}
		phase := input.Phase
		n.mu.Lock()
		n.calls = append(n.calls, phase)
		err := n.errs[phase]
		n.mu.Unlock()
		if err == nil {
			return workflowNotifierEnvelope{}, nil
		}
		return workflowNotifierEnvelope{
			notificationError: &notifications.NotificationError{Errors: []error{err}},
		}, nil
	default:
		return nil, errors.New("unexpected notifier method")
	}
}

func (n *workflowNotifierStub) phases() []notifications.Phase {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Clone(n.calls)
}

type workflowNotifierEnvelope struct {
	shouldNotify      bool
	notificationError *notifications.NotificationError
}

func (e workflowNotifierEnvelope) Decode(into any) error {
	switch value := into.(type) {
	case *bool:
		*value = e.shouldNotify
	case **notifications.NotificationError:
		*value = e.notificationError
	default:
		return errors.New("unexpected notification response target")
	}
	return nil
}

func startWorkflowHost(t *testing.T, wf *workflow.Workflow) *local.Host {
	t.Helper()

	host := testutils.Host(t, testutils.WithWorkflow(wf))
	return host
}

func awaitWorkflowStatus(
	t *testing.T,
	service *workflow.WorkflowService,
	id string,
) workflow.InstanceStatus {
	t.Helper()

	deadline := time.Now().Add(60 * time.Second)
	var last workflow.InstanceStatus
	for time.Now().Before(deadline) {
		status, err := service.GetStatus(t.Context(), id)
		if err == nil {
			last = status
			if status.Status == workflow.StatusCompleted || status.Status == workflow.StatusFailed {
				return status
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	require.FailNowf(t, "assertion failed",
		"workflow %q did not finish; last status %q on step %q (%s)",
		id,
		last.Status,
		last.CurrentStep,
		last.Cause,
	)
	return workflow.InstanceStatus{}
}

func workflowStepAttempts(t *testing.T, status workflow.InstanceStatus, name string) int {
	t.Helper()
	for _, step := range status.Steps {
		if step.Name == name {
			return step.Attempts
		}
	}
	require.FailNowf(t, "assertion failed", "workflow status has no %q step", name)
	return 0
}

func workflowStepStatus(
	t *testing.T,
	status workflow.InstanceStatus,
	name string,
) workflow.StepStatus {
	t.Helper()
	for _, step := range status.Steps {
		if step.Name == name {
			return step.Status
		}
	}
	require.FailNowf(t, "assertion failed", "workflow status has no %q step", name)
	return ""
}

func errorString(err *string) string {
	if err == nil {
		return ""
	}
	return *err
}
