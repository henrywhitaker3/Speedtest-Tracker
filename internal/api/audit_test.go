package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuditRoutes(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		authenticated bool
		handlerStatus int
		handlerError  error
		wantStatus    int
		wantAction    audit.Action
	}{
		{
			name: "create token", method: http.MethodPost, path: "/v1/auth/tokens",
			authenticated: true, handlerStatus: http.StatusOK, wantStatus: http.StatusOK,
			wantAction: audit.CreateToken,
		},
		{
			name: "delete token", method: http.MethodDelete, path: "/v1/auth/tokens/123",
			authenticated: true, handlerStatus: http.StatusOK, wantStatus: http.StatusOK,
			wantAction: audit.DeleteToken,
		},
		{
			name: "run speedtest", method: http.MethodPost, path: "/v1/speedtest/run",
			authenticated: true, handlerStatus: http.StatusOK, wantStatus: http.StatusOK,
			wantAction: audit.RunTest,
		},
		{
			name: "unlisted method", method: http.MethodGet, path: "/v1/auth/tokens",
			authenticated: true, handlerStatus: http.StatusOK, wantStatus: http.StatusOK,
		},
		{
			name: "validation response", method: http.MethodPost, path: "/v1/auth/tokens",
			authenticated: true, handlerStatus: http.StatusUnprocessableEntity,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "handler error", method: http.MethodPost, path: "/v1/speedtest/run",
			authenticated: true, handlerError: echo.ErrTooManyRequests,
			wantStatus: http.StatusTooManyRequests,
		},
		{
			name: "unauthenticated", method: http.MethodDelete, path: "/v1/auth/tokens/123",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := database.Sqlite(filepath.Join(t.TempDir(), "audit.db"))
			require.NoError(t, err)
			require.NoError(t, audit.Register(db))

			e := echo.New()
			e.Use(authapi.Middleware(authapi.MiddlewareOpts{
				Enabled: true,
				Service: &notificationsSessionServiceStub{
					groups: []string{"admins"},
					email:  "user@example.com",
				},
				AdminGroup:  "admins",
				Routes:      authRoutes(),
				AdminRoutes: adminRoutes(),
			})...)
			e.Use(audit.LogAction(audit.NewService(db), auditLogRoutes()))
			handler := func(c *echo.Context) error {
				if tt.handlerError != nil {
					return tt.handlerError
				}
				return c.NoContent(tt.handlerStatus)
			}
			e.POST("/v1/auth/tokens", handler)
			e.GET("/v1/auth/tokens", handler)
			e.DELETE("/v1/auth/tokens/:id", handler)
			e.POST("/v1/speedtest/run", handler)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.authenticated {
				req.AddCookie(&http.Cookie{Name: authapi.SessionCookieName, Value: "session-id"})
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			require.Equal(t, tt.wantStatus, rec.Code)

			var logs []audit.Log
			require.NoError(t, db.Find(&logs).Error)
			if tt.wantAction == "" {
				assert.Empty(t, logs)
				return
			}
			require.Len(t, logs, 1)
			assert.NotEmpty(t, logs[0].ID)
			assert.Equal(t, tt.wantAction, logs[0].Action)
			assert.Equal(t, audit.User, logs[0].ActorType)
			require.NotNil(t, logs[0].Actor)
			assert.Equal(t, "user@example.com", *logs[0].Actor)
		})
	}
}
