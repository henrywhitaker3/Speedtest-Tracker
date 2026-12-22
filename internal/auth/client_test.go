package auth

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/testutils"
	"github.com/italypaleale/francis/actor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientWithRuntime(t *testing.T) {
	authorizer := &runtimeAuthorizer{}
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	exchanger := &tokenExchangerStub{response: OIDCResponse{
		Subject:   "user-123",
		Email:     "user@example.com",
		Name:      "Example User",
		Groups:    []string{"admins"},
		ExpiresAt: expiresAt,
	}}
	host := testutils.Host(
		t,
		testutils.WithActor(Actor, func(id string, service *actor.Service) actor.Actor {
			return &Auth{
				client:     actor.NewActorClient[authState](Actor, id, service),
				authorizer: authorizer,
				exchanger:  exchanger,
			}
		}),
	)
	client := NewClient(host.Service())
	ctx := t.Context()

	login, err := client.BeginLogin(ctx, "session-1")
	require.NoError(t, err)
	redirect, err := url.Parse(login.RedirectURL)
	require.NoError(t, err)
	state := redirect.Query().Get("state")
	require.NotEmpty(t, state)

	_, err = client.Session(ctx, "session-1")
	require.Error(t, err)
	require.Error(
		t,
		client.CompleteLogin(ctx, "session-1", CompleteLoginRequest{Code: "code", State: "wrong"}),
	)
	require.NoError(
		t,
		client.CompleteLogin(ctx, "session-1", CompleteLoginRequest{Code: "code", State: state}),
	)

	session, err := client.Session(ctx, "session-1")
	require.NoError(t, err)
	assert.Equal(t, AuthenticateResult{
		Subject: "user-123", Email: "user@example.com", Name: "Example User",
		Groups: []string{"admins"}, ExpiresAt: expiresAt,
	}, session)
	assert.Equal(t, "code", exchanger.code)
	assert.NotEmpty(t, exchanger.verifier)
	assert.NotEmpty(t, exchanger.nonce)
	_, err = client.Session(ctx, "session-2")
	assert.Error(t, err)
}

type runtimeAuthorizer struct{}

func (*runtimeAuthorizer) AuthorizationURL(
	_ context.Context,
	transaction LoginTransaction,
) (string, error) {
	return "https://issuer.example/authorize?state=" + url.QueryEscape(transaction.State), nil
}
