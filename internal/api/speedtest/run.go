package speedtest

import (
	"context"
	"net/http"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/labstack/echo/v5"
)

type runClient interface {
	Allowed(context.Context) bool
	Run(ctx context.Context) (*results.Result, error)
}

type runHandler struct {
	client runClient
}

type RunResponse struct {
	ID uuid.UUID `json:"id"`
}

func (r *runHandler) Handler() handlers.Handler[any, RunResponse] {
	return func(c *echo.Context, req any) (*RunResponse, error) {
		ctx, span := tracing.NewSpan(c.Request().Context(), "Run speedtest")
		defer span.End()

		limitCtx, span := tracing.NewSpan(ctx, "Check rate limiter")
		defer span.End()
		if !r.client.Allowed(limitCtx) {
			return nil, echo.ErrTooManyRequests
		}
		span.End()

		runCtx, span := tracing.NewSpan(ctx, "Start speedtest workflow")
		defer span.End()
		result, err := r.client.Run(runCtx)
		if err != nil {
			return nil, httperrors.Stack(err)
		}
		span.End()

		c.SetRequest(c.Request().WithContext(audit.SetTarget(c.Request().Context(), result)))

		return &RunResponse{
			ID: result.ID,
		}, nil
	}
}

func (r *runHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (r *runHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Run speedtest",
		Tag:          "Speedtest",
		ID:           new("run"),
		Method:       http.MethodPost,
		Path:         "/v1/speedtest/run",
		Code:         http.StatusOK,
		Description:  "Run a new speedtest",
		GenerateSpec: true,
		Auths: []handlers.Auth{
			{
				Enabled: true,
				Name:    authapi.APITokenSecurityScheme,
			},
			{
				Enabled: true,
				Name:    authapi.SessionSecurityScheme,
			},
		},
	}
}
