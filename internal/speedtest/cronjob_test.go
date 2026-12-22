package speedtest

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/italypaleale/francis/builtin/workflow"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScheduledSpeedtestAudit(t *testing.T) {
	db, err := database.Sqlite(filepath.Join(t.TempDir(), "speedtest.db"))
	require.NoError(t, err)
	require.NoError(t, results.Register(db))
	require.NoError(t, audit.Register(db))
	repo := results.NewRepo(db)
	runner := &scheduledWorkflowStub{}

	client := NewClient(nil, nil, runner, repo)
	err = runScheduleTest(client, audit.NewService(db))(t.Context())
	require.NoError(t, err)
	require.True(t, runner.called)
	input, ok := runner.input.(RunWorkflow)
	require.True(t, ok)
	assert.NotEmpty(t, input.Result.ID)

	var logs []audit.Log
	require.NoError(t, db.Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, audit.RunTest, logs[0].Action)
	assert.Equal(t, audit.System, logs[0].ActorType)
	assert.Nil(t, logs[0].Actor)
	require.NotNil(t, logs[0].Target)
	var target results.Result
	require.NoError(t, json.Unmarshal(*logs[0].Target, &target))
	assert.Equal(t, input.Result.ID, target.ID)
	assert.False(t, target.Complete)

	var stored results.Result
	require.NoError(t, db.First(&stored, "id = ?", input.Result.ID).Error)
}

func TestScheduledSpeedtestDoesNotAuditFailedWorkflow(t *testing.T) {
	db, err := database.Sqlite(filepath.Join(t.TempDir(), "speedtest.db"))
	require.NoError(t, err)
	require.NoError(t, results.Register(db))
	require.NoError(t, audit.Register(db))
	startErr := errors.New("workflow start failed")
	runner := &scheduledWorkflowStub{err: startErr}

	client := NewClient(nil, nil, runner, results.NewRepo(db))
	err = runScheduleTest(client, audit.NewService(db))(t.Context())
	require.ErrorIs(t, err, startErr)
	input, ok := runner.input.(RunWorkflow)
	require.True(t, ok)
	var count int64
	require.NoError(t, db.Model(&audit.Log{}).Count(&count).Error)
	assert.Zero(t, count)
	require.NoError(
		t,
		db.Model(&results.Result{}).Where("id = ?", input.Result.ID).Count(&count).Error,
	)
	assert.Zero(t, count)
}

type scheduledWorkflowStub struct {
	called bool
	input  any
	err    error
}

func (s *scheduledWorkflowStub) Start(
	_ context.Context, input any, _ ...workflow.StartOption,
) (string, bool, error) {
	s.called = true
	s.input = input
	return "", false, s.err
}

func (s *scheduledWorkflowStub) GetStatus(
	context.Context,
	string,
) (workflow.InstanceStatus, error) {
	return workflow.InstanceStatus{}, nil
}
