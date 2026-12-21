package auth

import (
	"context"
	"fmt"
	"net/http"

	authactor "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/labstack/echo/v5"
)

type loginClient interface {
	BeginLogin(ctx context.Context, sessionID string) (authactor.LoginResponse, error)
}

type loginHandler struct {
	service loginClient
}

func (l *loginHandler) Handler() handlers.Handler[any, any] {
	return func(c *echo.Context, _ any) (*any, error) {
		sessionID, err := cookieValue(c, SessionCookieName)
		if err != nil {
			return nil, err
		}

		response, err := l.service.BeginLogin(c.Request().Context(), sessionID)
		if err != nil {
			return nil, fmt.Errorf("start login transaction: %w", err)
		}
		if response.RedirectURL == "" {
			return nil, fmt.Errorf("decode login response: redirect URL is required")
		}

		c.Response().Header().Set(echo.HeaderLocation, response.RedirectURL)
		return nil, nil
	}
}

func (l *loginHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (l *loginHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Auth login",
		Tag:          "Auth",
		Path:         "/v1/auth/login",
		Code:         http.StatusFound,
		Method:       http.MethodGet,
		GenerateSpec: false,
	}
}
