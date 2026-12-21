package audit_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	apiauth "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	authactor "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/italypaleale/francis/actor"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLog(t *testing.T) {
	tests := []struct {
		name          string
		auth          string
		wantActorType audit.ActorType
		wantActor     *string
	}{
		{name: "system", wantActorType: audit.System},
		{name: "API token", auth: "token", wantActorType: audit.Token},
		{
			name:          "user session",
			auth:          "user",
			wantActorType: audit.User,
			wantActor:     new("user@example.com"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := database.Open("sqlite", filepath.Join(t.TempDir(), "audit.db"))
			require.NoError(t, err)
			require.NoError(t, audit.Register(db))
			service := audit.NewService(db)
			ctx := context.Background()

			if tt.auth != "" {
				e := echo.New()
				e.Use(apiauth.AuthMiddleware(apiauth.AuthMiddlewareOpts{
					Service:   auditSessionInvoker{},
					TokenRepo: auditTokenRepo{},
				}))
				e.GET("/", func(c *echo.Context) error {
					ctx = c.Request().Context()
					return c.NoContent(http.StatusNoContent)
				})
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				if tt.auth == "token" {
					req.Header.Set(echo.HeaderAuthorization, "Bearer test-token")
				} else {
					req.AddCookie(&http.Cookie{Name: apiauth.SessionCookieName, Value: "session"})
				}
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)
				require.Equal(t, http.StatusNoContent, rec.Code)
			}

			entry, err := service.Log(ctx, audit.Action("settings.updated"))
			require.NoError(t, err)
			assert.NotEmpty(t, entry.ID)
			assert.Equal(t, audit.Action("settings.updated"), entry.Action)
			assert.Equal(t, tt.wantActorType, entry.ActorType)
			assert.Equal(t, tt.wantActor, entry.Actor)

			var stored audit.Log
			require.NoError(t, db.First(&stored, "id = ?", entry.ID).Error)
			assert.Equal(t, entry.ID, stored.ID)
			assert.Equal(t, entry.Action, stored.Action)
			assert.Equal(t, entry.ActorType, stored.ActorType)
			assert.Equal(t, entry.Actor, stored.Actor)
		})
	}
}

func TestLogStorageError(t *testing.T) {
	db, err := database.Open("sqlite", filepath.Join(t.TempDir(), "audit.db"))
	require.NoError(t, err)
	service := audit.NewService(db)

	entry, err := service.Log(context.Background(), audit.Action("settings.updated"))
	require.ErrorContains(t, err, "store audit record")
	assert.Equal(t, audit.Log{}, entry)
}

func TestListFiltersActions(t *testing.T) {
	db, err := database.Open("sqlite", filepath.Join(t.TempDir(), "audit.db"))
	require.NoError(t, err)
	require.NoError(t, audit.Register(db))
	service := audit.NewService(db)

	var logs []audit.Log
	for _, action := range []audit.Action{
		audit.CreateToken, audit.RunTest, audit.CreateToken, audit.DeleteToken, audit.RunTest,
	} {
		entry, err := service.Log(t.Context(), action)
		require.NoError(t, err)
		logs = append(logs, entry)
	}

	tests := []struct {
		name       string
		opts       audit.ListOpts
		want       []audit.Log
		total      int64
		totalPages int
	}{
		{
			name:  "no filter",
			opts:  audit.ListOpts{Page: 1, Limit: 10},
			want:  []audit.Log{logs[4], logs[3], logs[2], logs[1], logs[0]},
			total: 5, totalPages: 1,
		},
		{
			name: "single action first page",
			opts: audit.ListOpts{Page: 1, Limit: 1, Actions: []audit.Action{audit.CreateToken}},
			want: []audit.Log{logs[2]}, total: 2, totalPages: 2,
		},
		{
			name: "single action second page",
			opts: audit.ListOpts{Page: 2, Limit: 1, Actions: []audit.Action{audit.CreateToken}},
			want: []audit.Log{logs[0]}, total: 2, totalPages: 2,
		},
		{
			name: "multiple actions",
			opts: audit.ListOpts{
				Page:    1,
				Limit:   10,
				Actions: []audit.Action{audit.CreateToken, audit.DeleteToken},
			},
			want:       []audit.Log{logs[3], logs[2], logs[0]},
			total:      3,
			totalPages: 1,
		},
		{
			name: "no matching action",
			opts: audit.ListOpts{Page: 1, Limit: 10, Actions: []audit.Action{"unknown"}},
			want: []audit.Log{}, total: 0, totalPages: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.List(t.Context(), tt.opts)
			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tt.opts.Page, result.Page)
			assert.Equal(t, tt.opts.Limit, result.Limit)
			assert.Equal(t, tt.total, result.Total)
			assert.Equal(t, tt.totalPages, result.TotalPages)
			require.Len(t, result.Data, len(tt.want))
			for i, want := range tt.want {
				assert.Equal(t, want.ID, result.Data[i].ID)
				assert.Equal(t, want.Action, result.Data[i].Action)
			}
		})
	}
}

type auditTokenRepo struct{}

func (auditTokenRepo) Validate(_ context.Context, token string) error {
	if token != "test-token" {
		return errors.New("invalid token")
	}
	return nil
}

type auditSessionInvoker struct{}

func (auditSessionInvoker) Invoke(
	context.Context, string, string, string, any, ...actor.InvokeOption,
) (actor.Envelope, error) {
	return auditSessionEnvelope{}, nil
}

type auditSessionEnvelope struct{}

func (auditSessionEnvelope) Decode(into any) error {
	*into.(*authactor.AuthenticateResult) = authactor.AuthenticateResult{Email: "user@example.com"}
	return nil
}
