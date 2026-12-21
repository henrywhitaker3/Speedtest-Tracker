package audit

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v5"
)

type Logger interface {
	Log(context.Context, Action) (Log, error)
}

func LogAction(logger Logger, action Action) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			err := next(c)
			if err == nil {
				if _, err := logger.Log(c.Request().Context(), action); err != nil {
					slog.WarnContext(c.Request().Context(), "could not persist audit log", "error", err)
				}
			}
			return err
		}
	}
}
