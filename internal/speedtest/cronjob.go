package speedtest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/builtin/cronjob"
	"github.com/italypaleale/francis/builtin/workflow"
)

type resultCreator interface {
	Create(context.Context) (*results.Result, error)
	Delete(context.Context, uuid.UUID) error
}

type worflowRunner interface {
	Start(context.Context, any, ...workflow.StartOption) (string, bool, error)
}

func newTestCronjob(
	repo resultCreator,
	runner worflowRunner,
	schedule string,
	logger audit.Logger,
) (*cronjob.CronJob, error) {
	job, err := cronjob.New(
		"speedtest",
		cronjob.WithCron(schedule),
		cronjob.WithJob(runScheduleTest(repo, runner, logger)),
	)
	if err != nil {
		return nil, fmt.Errorf("build speedtest cronjob: %w", err)
	}
	return job, nil
}

func runScheduleTest(
	repo resultCreator,
	runner worflowRunner,
	logger audit.Logger,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		slog.InfoContext(ctx, "triggering scheduled speedtest")

		result, err := repo.Create(ctx)
		if err != nil {
			return fmt.Errorf("create initial result record: %w", err)
		}

		if _, _, err := runner.Start(
			ctx,
			RunWorkflow{
				Result: *result,
			},
			workflow.WithInstanceID(result.ID.String()),
		); err != nil {
			_ = repo.Delete(ctx, result.ID)
			return fmt.Errorf("start workflow: %w", err)
		}

		ctx = audit.SetTarget(ctx, result)
		if _, err := logger.Log(ctx, audit.RunTest); err != nil {
			slog.WarnContext(ctx, "log system-initiated speedtest", "error", err)
		}

		return nil
	}
}
