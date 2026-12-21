package auth

import (
	"context"
	"net/http"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/labstack/echo/v5"
)

type deleteRepo interface {
	Get(ctx context.Context, id uuid.UUID) (auth.Token, error)
	Delete(context.Context, uuid.UUID) error
}

type deleteHandler struct {
	repo deleteRepo
}

type DeleteRequest struct {
	ID uuid.UUID `path:"id" param:"id"`
}

func (d *deleteHandler) Handler() handlers.Handler[DeleteRequest, any] {
	return func(c *echo.Context, req DeleteRequest) (*any, error) {
		ctx, span := tracing.NewSpan(c.Request().Context(), "Delete auth token")
		defer span.End()

		token, err := d.repo.Get(ctx, req.ID)
		if err != nil {
			return nil, httperrors.Stack(err)
		}

		if err := d.repo.Delete(ctx, token.ID); err != nil {
			return nil, httperrors.Stack(err)
		}

		c.SetRequest(c.Request().WithContext(audit.SetTarget(c.Request().Context(), token)))

		return nil, nil
	}
}

func (d *deleteHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (d *deleteHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Delete token",
		Tag:          "Auth",
		ID:           new("deleteToken"),
		Path:         "/v1/auth/tokens/:id",
		Method:       http.MethodDelete,
		Code:         http.StatusOK,
		GenerateSpec: true,
		Auths: []handlers.Auth{
			{
				Enabled: true,
				Name:    SessionSecurityScheme,
			},
		},
	}
}
