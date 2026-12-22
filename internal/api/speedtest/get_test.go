package speedtest

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/builtin/workflow"
)

func TestGetHandler(t *testing.T) {
	result := &results.Result{BaseModel: database.BaseModel{ID: uuid.MustOrdered()}, Complete: true}
	repoErr := errors.New("get failed")

	tests := []struct {
		name       string
		result     *results.Result
		repoErr    error
		status     workflow.InstanceStatus
		statusErr  error
		wantResult *GetResponse
		wantErr    error
	}{
		{
			name:       "returns result",
			result:     result,
			wantResult: &GetResponse{Result: Result{ID: result.ID, Complete: true}},
		},
		{
			name:   "returns workflow status",
			result: result,
			status: workflow.InstanceStatus{
				Version: 3,
				Steps: []workflow.StepStatusView{
					{Name: "run test", Status: workflow.StepCompleted, Attempts: 1},
				},
			},
			wantResult: &GetResponse{
				Result: Result{ID: result.ID, Complete: true},
				Status: &WorkflowStatus{
					Version: 3,
					Steps: []WorkflowStep{
						{
							Name:     "run test",
							Status:   workflow.StepCompleted,
							Attempts: 1,
							Error:    new(""),
						},
					},
				},
			},
		},
		{
			name:       "returns result when status is unavailable",
			result:     result,
			statusErr:  errors.New("status unavailable"),
			wantResult: &GetResponse{Result: Result{ID: result.ID, Complete: true}},
		},
		{
			name:    "wraps repository error",
			repoErr: repoErr,
			wantErr: repoErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &getRepoStub{result: tt.result, err: tt.repoErr}
			status := &workflowCheckerStub{status: tt.status, err: tt.statusErr}
			handler := (&getHandler{repo: repo, client: status}).Handler()
			request := GetRequest{ID: uuid.MustOrdered()}

			got, err := handler(testContext(t), request)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantResult, got)
			if tt.repoErr == nil {
				assert.Equal(t, result.ID, status.id)
				assert.True(t, status.called)
			} else {
				assert.False(t, status.called)
			}
			assert.Equalf(
				t,
				request.ID,
				repo.id,
				"repository ID = %q, want %q",
				repo.id,
				request.ID,
			)
		})
	}
}

type workflowCheckerStub struct {
	status workflow.InstanceStatus
	err    error
	id     uuid.UUID
	called bool
}

func (w *workflowCheckerStub) Status(
	_ context.Context,
	id uuid.UUID,
) (workflow.InstanceStatus, error) {
	w.id = id
	w.called = true
	return w.status, w.err
}

type getRepoStub struct {
	result *results.Result
	err    error
	id     uuid.UUID
}

func (r *getRepoStub) Get(_ context.Context, id uuid.UUID) (*results.Result, error) {
	r.id = id
	return r.result, r.err
}
