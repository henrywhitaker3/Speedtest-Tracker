package speedtest

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/francis"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/actor"
	"github.com/italypaleale/francis/builtin/workflow"
)

type resultCreator interface {
	Create(context.Context) (*results.Result, error)
	Delete(context.Context, uuid.UUID) error
}

type workflower interface {
	francis.Workflower
	GetStatus(context.Context, string) (workflow.InstanceStatus, error)
}

type Client struct {
	invoker  francis.Invoker
	limiter  francis.RateLimiter
	workflow workflower
	repo     resultCreator
}

func NewClient(
	i francis.Invoker,
	l francis.RateLimiter,
	w workflower,
	repo resultCreator,
) *Client {
	return &Client{
		invoker:  i,
		limiter:  l,
		workflow: w,
		repo:     repo,
	}
}

func (c *Client) Run(ctx context.Context) (*results.Result, error) {
	result, err := c.repo.Create(ctx)
	if err != nil {
		return nil, fmt.Errorf("create result: %w", err)
	}

	if _, _, err := c.workflow.Start(
		ctx,
		RunWorkflow{
			Result: *result,
		},
		workflow.WithInstanceID(result.ID.String()),
	); err != nil {
		_ = c.repo.Delete(ctx, result.ID)
		return nil, fmt.Errorf("trigger workflow: %w", err)
	}

	return result, nil
}

func (c *Client) Status(ctx context.Context, id uuid.UUID) (workflow.InstanceStatus, error) {
	return c.workflow.GetStatus(ctx, id.String())
}

func (c *Client) Allowed(ctx context.Context) bool {
	allowed, _, err := c.limiter.Allow(ctx, "test")
	if err != nil {
		slog.WarnContext(ctx, "try speedtest rate limiter", "error", err)
		return false
	}
	return allowed
}

func (c *Client) ListServers(ctx context.Context) ([]Server, error) {
	data, err := c.invoker.Invoke(ctx, Actor, actor.SingletonActorID, ListServers, nil)
	if err != nil {
		return nil, fmt.Errorf("invoke list servers: %w", err)
	}

	var servers []Server
	if err := data.Decode(&servers); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return servers, nil
}
