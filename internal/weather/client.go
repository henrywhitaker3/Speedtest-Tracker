package weather

import (
	"context"
	"fmt"

	"github.com/henrywhitaker3/windowframe/v2/francis"
	"github.com/italypaleale/francis/actor"
	"github.com/labstack/echo/v5"
)

type Client struct {
	dispatcher francis.Dispatcher
	lister     francis.JobLister
}

func NewClient(d francis.Dispatcher, l francis.JobLister) *Client {
	return &Client{
		dispatcher: d,
		lister:     l,
	}
}

func (c *Client) Backfill(ctx context.Context) (string, bool, error) {
	return c.dispatcher.Dispatch(
		ctx,
		Actor,
		actor.SingletonActorID,
		Backfill,
		nil,
		actor.WithIdempotencyKey(Backfill),
	)
}

func (c *Client) BackfillStatus(ctx context.Context) (actor.JobInfo, error) {
	jobs, err := c.lister.ListJobs(ctx, Actor, actor.SingletonActorID)
	if err != nil {
		return actor.JobInfo{}, fmt.Errorf("list jobs: %w", err)
	}

	for _, j := range jobs {
		if j.Method == Backfill {
			return j, nil
		}
	}

	return actor.JobInfo{}, echo.ErrNotFound
}
