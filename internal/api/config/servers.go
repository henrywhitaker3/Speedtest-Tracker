package config

import (
	"context"
	"net/http"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/labstack/echo/v5"
)

type listServersClient interface {
	ListServers(ctx context.Context) ([]speedtest.Server, error)
}

type listServersHandler struct {
	client listServersClient
}

func (l *listServersHandler) Handler() handlers.Handler[any, []speedtest.Server] {
	return func(c *echo.Context, req any) (*[]speedtest.Server, error) {
		ctx, span := tracing.NewSpan(c.Request().Context(), "List servers")
		defer span.End()

		servers, err := l.client.ListServers(ctx)
		if err != nil {
			return nil, httperrors.Stack(err)
		}

		return &servers, nil
	}
}

func (l *listServersHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (l *listServersHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "List servers",
		Description:  "List nearby Speedtest servers",
		ID:           new("listServers"),
		Tag:          "Config",
		Path:         "/v1/config/servers",
		Code:         http.StatusOK,
		Method:       http.MethodGet,
		GenerateSpec: true,
		Auths: []handlers.Auth{
			{
				Enabled: true,
				Name:    authapi.SessionSecurityScheme,
			},
		},
	}
}
