package speedtest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	authactor "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/labstack/echo/v5"
)

func TestRunHandler(t *testing.T) {
	result := &results.Result{ID: uuid.MustOrdered()}
	runErr := errors.New("run failed")
	tests := []struct {
		name    string
		allowed bool
		err     error
		wantErr error
		wantRun bool
	}{
		{name: "runs test", allowed: true, wantRun: true},
		{name: "wraps run error", allowed: true, err: runErr, wantErr: runErr, wantRun: true},
		{name: "rejects rate limited request", wantErr: echo.ErrTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &runClientStub{allowed: tt.allowed, result: result, err: tt.err}
			ctx := testContext(t)
			got, err := (&runHandler{client: client}).Handler()(ctx, nil)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.True(t, client.allowCalled)
			assert.Equal(t, tt.wantRun, client.runCalled)
			if tt.wantErr != nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, result.ID, got.ID)
		})
	}
}

func TestRunEndpointAuthentication(t *testing.T) {
	result := &results.Result{ID: uuid.MustOrdered()}
	tests := []struct {
		name            string
		withCookie      bool
		authorization   string
		sessionErr      error
		tokenErr        error
		wantStatus      int
		wantRunCall     bool
		wantSessionCall bool
		wantTokenCall   bool
	}{
		{
			name:       "rejects a request without a browser session cookie",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:            "rejects a browser session without authenticated state",
			withCookie:      true,
			sessionErr:      errors.New("no authenticated session"),
			wantStatus:      http.StatusUnauthorized,
			wantSessionCall: true,
		},
		{
			name:            "allows an authenticated session",
			withCookie:      true,
			wantStatus:      http.StatusOK,
			wantRunCall:     true,
			wantSessionCall: true,
		},
		{
			name:          "rejects an invalid API token",
			authorization: "Bearer invalid-token",
			tokenErr:      errors.New("token not found"),
			wantStatus:    http.StatusUnauthorized,
			wantTokenCall: true,
		},
		{
			name:          "allows a valid API token without a browser session",
			authorization: "Bearer valid-token",
			wantStatus:    http.StatusOK,
			wantRunCall:   true,
			wantTokenCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &runEndpointInvokerStub{sessionErr: tt.sessionErr}
			tokenRepo := &tokenRepoStub{err: tt.tokenErr}
			client := &runClientStub{allowed: true, result: result}
			run := (&runHandler{client: client}).Handler()

			e := echo.New()
			e.Use(authapi.Middleware(authapi.MiddlewareOpts{
				Enabled:   true,
				Service:   service,
				TokenRepo: tokenRepo,
				Routes: authapi.ProtectedRoutes{{
					Method: http.MethodPost,
					Path:   "/v1/speedtest/run",
				}},
			})...)
			e.POST("/v1/speedtest/run", func(c *echo.Context) error {
				response, err := run(c, nil)
				if err != nil {
					return err
				}
				return c.JSON(http.StatusOK, response)
			})

			req := httptest.NewRequest(http.MethodPost, "/v1/speedtest/run", nil)
			if tt.withCookie {
				req.AddCookie(&http.Cookie{Name: "__Host-speedtest-session", Value: "session-id"})
			}
			if tt.authorization != "" {
				req.Header.Set(echo.HeaderAuthorization, tt.authorization)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			assert.Equalf(
				t,
				tt.wantStatus,
				rec.Code,
				"status = %d, want %d",
				rec.Code,
				tt.wantStatus,
			)
			assert.Equalf(
				t,
				tt.wantRunCall,
				client.runCalled,
				"Run called = %t, want %t",
				client.runCalled,
				tt.wantRunCall,
			)
			assert.Equalf(
				t,
				tt.wantSessionCall,
				service.sessionCalled,
				"session actor called = %t, want %t",
				service.sessionCalled,
				tt.wantSessionCall,
			)
			assert.Equalf(
				t,
				tt.wantTokenCall,
				tokenRepo.called,
				"token repository called = %t, want %t",
				tokenRepo.called,
				tt.wantTokenCall,
			)
			if tt.wantTokenCall &&
				tokenRepo.token != strings.TrimPrefix(tt.authorization, "Bearer ") {
				assert.Failf(
					t,
					"assertion failed",
					"token = %q, want bearer token from request",
					tokenRepo.token,
				)
			}
		})
	}
}

type runClientStub struct {
	allowed     bool
	result      *results.Result
	err         error
	allowCalled bool
	runCalled   bool
}

func (s *runClientStub) Allowed(context.Context) bool {
	s.allowCalled = true
	return s.allowed
}

func (s *runClientStub) Run(context.Context) (*results.Result, error) {
	s.runCalled = true
	return s.result, s.err
}

type runEndpointInvokerStub struct {
	sessionErr    error
	sessionCalled bool
}

func (s *runEndpointInvokerStub) Session(
	context.Context,
	string,
) (authactor.AuthenticateResult, error) {
	s.sessionCalled = true
	return authactor.AuthenticateResult{}, s.sessionErr
}

type tokenRepoStub struct {
	err    error
	token  string
	called bool
}

func (s *tokenRepoStub) Validate(_ context.Context, token string) error {
	s.called = true
	s.token = token
	return s.err
}
