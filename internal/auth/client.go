package auth

import (
	"context"
	"fmt"

	"github.com/henrywhitaker3/windowframe/v2/francis"
)

type Client struct {
	invoker francis.Invoker
}

func NewClient(i francis.Invoker) *Client {
	return &Client{
		invoker: i,
	}
}

func (c *Client) BeginLogin(ctx context.Context, sessionID string) (LoginResponse, error) {
	data, err := c.invoker.Invoke(ctx, Actor, sessionID, BeginLogin, nil)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("invoke begin: %w", err)
	}

	var resp LoginResponse
	if err := data.Decode(&resp); err != nil {
		return LoginResponse{}, fmt.Errorf("decode response: %w", err)
	}

	return resp, nil
}

func (c *Client) CompleteLogin(ctx context.Context, sessionID string, req CompleteLoginRequest) error {
	if _, err := c.invoker.Invoke(ctx, Actor, sessionID, CompleteLogin, req); err != nil {
		return fmt.Errorf("invoke complete: %w", err)
	}
	return nil
}

func (c *Client) Session(ctx context.Context, sessionID string) (AuthenticateResult, error) {
	data, err := c.invoker.Invoke(ctx, Actor, sessionID, Session, nil)
	if err != nil {
		return AuthenticateResult{}, fmt.Errorf("invoke session: %w", err)
	}

	var resp AuthenticateResult
	if err := data.Decode(&resp); err != nil {
		return AuthenticateResult{}, fmt.Errorf("decode response: %w", err)
	}

	return resp, nil
}
