package audit

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

type Logger interface {
	Log(context.Context, Action) (Log, error)
}

type Route struct {
	Method string
	Path   string
}

func LogAction(logger Logger, calls map[Route]Action) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			route := Route{
				Method: c.Request().Method,
				Path:   c.Path(),
			}
			action, ok := calls[route]
			if !ok {
				return next(c)
			}

			err := next(c)
			response, responseErr := echo.UnwrapResponse(c.Response())
			if err == nil && responseErr == nil && response.Status < http.StatusBadRequest {
				if _, err := logger.Log(c.Request().Context(), action); err != nil {
					slog.WarnContext(
						context.WithoutCancel(c.Request().Context()),
						"could not persist audit log",
						"error",
						err,
					)
				}
			}
			return err
		}
	}
}
