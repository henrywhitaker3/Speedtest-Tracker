package results

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/italypaleale/francis/builtin/cronjob"
	"github.com/italypaleale/francis/host/local"
)

type retentionRepo interface {
	Forget(context.Context, time.Duration) (int, error)
}

func RegisterActors(
	host *local.Host,
	repo retentionRepo,
	period time.Duration,
	logger audit.Logger,
) error {
	job, err := cronjob.New(
		"retention",
		cronjob.WithInterval(time.Hour),
		cronjob.WithJitter(time.Minute*5),
		cronjob.WithJob(func(ctx context.Context) error {
			if period <= 0 {
				slog.DebugContext(ctx, "skipping retention job", "reason", "zero retention period")
				return nil
			}
			rows, err := repo.Forget(ctx, period)
			if err != nil {
				return fmt.Errorf("forget results: %w", err)
			}
			slog.InfoContext(ctx, "deleted expired results", "count", rows)
			if _, err := logger.Log(ctx, audit.DeletePastRetention); err != nil {
				slog.WarnContext(ctx, "log expired results cleanup", "error", err)
			}
			return nil
		}),
	)
	if err != nil {
		return fmt.Errorf("init cronjob: %w", err)
	}
	return host.RegisterBuiltInActor(job)
}
