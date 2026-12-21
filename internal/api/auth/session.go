package auth

import (
	"context"
	"net/http"

	authactor "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/labstack/echo/v5"
)

type sessionClient interface {
	Session(ctx context.Context, sessionID string) (authactor.AuthenticateResult, error)
}

type sessionHandler struct {
	service sessionClient
}

func (s *sessionHandler) Handler() handlers.Handler[any, authactor.AuthenticateResult] {
	return func(ctx *echo.Context, _ any) (*authactor.AuthenticateResult, error) {
		sessionID, err := cookieValue(ctx, SessionCookieName)
		if err != nil {
			return nil, err
		}

		response, err := s.service.Session(ctx.Request().Context(), sessionID)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired session")
		}

		return &response, nil
	}
}

func (s *sessionHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (s *sessionHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Auth session",
		Tag:          "Auth",
		Path:         "/v1/auth/session",
		Code:         http.StatusOK,
		Method:       http.MethodGet,
		GenerateSpec: false,
	}
}
