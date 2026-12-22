package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authactor "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/labstack/echo/v5"
)

func TestCallbackInvokesAuthenticateForCookieSession(t *testing.T) {
	service := &authClientStub{}
	handler := (&callbackHandler{
		service:            service,
		successRedirectURL: "https://speedtest.example/",
	}).Handler()

	ctx := callbackContext(t, "session-id")
	got, err := handler(
		ctx,
		CallbackRequest{Code: "authorization-code", State: "state"},
	)
	require.Equalf(t, nil, err, "Handler() error = %v", err)
	assert.Nilf(t, got, "Handler() result = %#v, want nil", got)
	response, err := echo.UnwrapResponse(ctx.Response())
	require.NoError(t, err)
	assert.False(t, response.Committed)
	assert.Equal(t, "https://speedtest.example/", ctx.Response().Header().Get(echo.HeaderLocation))
	assert.Equal(t, "session-id", service.sessionID)
	require.Equal(
		t,
		authactor.CompleteLoginRequest{Code: "authorization-code", State: "state"},
		service.data,
	)
}

func TestCallbackRejectsMissingSessionCookie(t *testing.T) {
	service := &authClientStub{}
	handler := (&callbackHandler{service: service}).Handler()

	_, err := handler(
		callbackContext(t, ""),
		CallbackRequest{Code: "authorization-code", State: "state"},
	)
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.False(t, service.invoked)
}

func TestCallbackWrapsActorError(t *testing.T) {
	invokeErr := errors.New("actor unavailable")
	service := &authClientStub{err: invokeErr}
	handler := (&callbackHandler{service: service}).Handler()

	_, err := handler(
		callbackContext(t, "session-id"),
		CallbackRequest{Code: "authorization-code", State: "state"},
	)
	assert.ErrorIs(t, err, invokeErr)
}

func TestCallbackReturnsIssuerErrorWithoutInvokingActor(t *testing.T) {
	service := &authClientStub{}
	handler := (&callbackHandler{service: service}).Handler()

	_, err := handler(
		callbackContext(t, "session-id"),
		CallbackRequest{Error: "access_denied"},
	)
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
	assert.False(t, service.invoked)
}

func callbackContext(t *testing.T, sessionID string) *echo.Context {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback", nil)
	if sessionID != "" {
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: sessionID})
	}
	return echo.NewContext(req, httptest.NewRecorder())
}

type authClientStub struct {
	login     authactor.LoginResponse
	session   authactor.AuthenticateResult
	err       error
	sessionID string
	data      authactor.CompleteLoginRequest
	invoked   bool
}

func (s *authClientStub) BeginLogin(
	_ context.Context,
	sessionID string,
) (authactor.LoginResponse, error) {
	s.invoked = true
	s.sessionID = sessionID
	return s.login, s.err
}

func (s *authClientStub) CompleteLogin(
	_ context.Context,
	sessionID string,
	data authactor.CompleteLoginRequest,
) error {
	s.invoked = true
	s.sessionID = sessionID
	s.data = data
	return s.err
}

func (s *authClientStub) Session(
	_ context.Context,
	sessionID string,
) (authactor.AuthenticateResult, error) {
	s.invoked = true
	s.sessionID = sessionID
	return s.session, s.err
}
