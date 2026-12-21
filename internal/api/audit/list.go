// Package audit
package audit

import (
	"context"
	"net/http"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/labstack/echo/v5"
)

type lister interface {
	List(context.Context, audit.ListOpts) (*database.Pagination[audit.Log], error)
}

type listHandler struct {
	lister lister
}

type ListRequest struct {
	Page       int               `query:"page"        default:"1"  description:"The page number of the results"`
	Limit      int               `query:"limit"       default:"25" description:"The number of rows per page"`
	Actions    []audit.Action    `query:"actions"                  description:"Filter the logs based on action"     required:"false"`
	ActorTypes []audit.ActorType `query:"actor_types"              description:"Filter the logs based on actor type" required:"false"`
}

func (l *listHandler) Handler() handlers.Handler[ListRequest, database.Pagination[audit.Log]] {
	return func(c *echo.Context, req ListRequest) (*database.Pagination[audit.Log], error) {
		ctx, span := tracing.NewSpan(c.Request().Context(), "List audit logs")
		defer span.End()

		logs, err := l.lister.List(ctx, audit.ListOpts{
			Page:       req.Page,
			Limit:      req.Limit,
			Actions:    req.Actions,
			ActorTypes: req.ActorTypes,
		})
		if err != nil {
			return nil, httperrors.Stack(err)
		}

		return logs, nil
	}
}

func (l *listHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (l *listHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "List Audit Logs",
		Tag:          "Audit",
		ID:           new("listAuditLogs"),
		Path:         "/v1/audit",
		Method:       http.MethodGet,
		Code:         http.StatusOK,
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
