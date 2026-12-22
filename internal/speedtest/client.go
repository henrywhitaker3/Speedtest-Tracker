package speedtest

import (
	"context"
	"fmt"

	"github.com/henrywhitaker3/windowframe/v2/francis"
	"github.com/italypaleale/francis/actor"
)

type Client struct {
	invoker francis.Invoker
}

func NewClient(i francis.Invoker) *Client {
	return &Client{
		invoker: i,
	}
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
