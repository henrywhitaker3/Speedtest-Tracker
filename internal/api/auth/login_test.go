package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authactor "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	windowhttp "github.com/henrywhitaker3/windowframe/v2/http"
	"github.com/labstack/echo/v5"
)

func TestLoginRedirectsToActorProvidedURL(t *testing.T) {
	service := &actorInvokerStub{envelope: loginEnvelope{value: authactor.LoginResponse{
		RedirectURL: "https://issuer.example/authorize",
	}}}
	handler := (&loginHandler{service: service}).Handler()
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/login", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "session-id"})
	ctx := echo.NewContext(req, recorder)

	response, err := handler(ctx, nil)
	require.Equalf(t, nil, err, "Handler() error = %v", err)
	assert.Nilf(t, response, "Handler() response = %#v, want nil", response)
	echoResponse, err := echo.UnwrapResponse(ctx.Response())
	require.NoError(t, err)
	assert.False(t, echoResponse.Committed)
	assert.Equal(t, "https://issuer.example/authorize", recorder.Header().Get(echo.HeaderLocation))
	assert.Equal(t, authactor.Actor, service.actorType)
	assert.Equal(t, authactor.BeginLogin, service.method)
	assert.Equal(t, "session-id", service.actorID)
}

func TestAuthRedirectResponses(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		status   int
		location string
	}{
		{"login", "/v1/auth/login", http.StatusFound, "https://issuer.example/authorize"},
		{"callback", "/v1/auth/callback?code=code&state=state", http.StatusSeeOther, "https://speedtest.example/"},
	}
	service := &actorInvokerStub{envelope: loginEnvelope{value: authactor.LoginResponse{
		RedirectURL: "https://issuer.example/authorize",
	}}}
	h := windowhttp.New(windowhttp.HTTPOpts{})
	h.Register(&loginHandler{service: service})
	h.Register(&callbackHandler{service: service, successRedirectURL: "https://speedtest.example/"})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "session-id"})
			recorder := httptest.NewRecorder()
			h.ServeHTTP(recorder, req)
			assert.Equal(t, tt.status, recorder.Code)
			assert.Equal(t, tt.location, recorder.Header().Get(echo.HeaderLocation))
		})
	}
}

func TestLoginWrapsActorError(t *testing.T) {
	actorErr := errors.New("actor unavailable")
	handler := (&loginHandler{service: &actorInvokerStub{err: actorErr}}).Handler()
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/login", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "session-id"})
	ctx := echo.NewContext(req, recorder)

	_, err := handler(ctx, nil)
	assert.ErrorIs(t, err, actorErr)
}

type loginEnvelope struct {
	value authactor.LoginResponse
}

func (e loginEnvelope) Decode(into any) error {
	*into.(*authactor.LoginResponse) = e.value
	return nil
}
