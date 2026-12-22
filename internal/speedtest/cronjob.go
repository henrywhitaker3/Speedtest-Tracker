package speedtest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/italypaleale/francis/builtin/cronjob"
)

type runClient interface {
	Run(context.Context) (*results.Result, error)
}

func newTestCronjob(
	client runClient,
	schedule string,
	logger audit.Logger,
) (*cronjob.CronJob, error) {
	job, err := cronjob.New(
		"speedtest",
		cronjob.WithCron(schedule),
		cronjob.WithJob(runScheduleTest(client, logger)),
	)
	if err != nil {
		return nil, fmt.Errorf("build speedtest cronjob: %w", err)
	}
	return job, nil
}

func runScheduleTest(
	client runClient,
	logger audit.Logger,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		slog.InfoContext(ctx, "triggering scheduled speedtest")

		result, err := client.Run(ctx)
		if err != nil {
			return fmt.Errorf("run test: %w", err)
		}

		ctx = audit.SetTarget(ctx, result)
		if _, err := logger.Log(ctx, audit.RunTest); err != nil {
			slog.WarnContext(ctx, "log system-initiated speedtest", "error", err)
		}

		return nil
	}
}
