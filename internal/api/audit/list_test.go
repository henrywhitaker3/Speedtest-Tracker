package audit

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	internalaudit "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/ctxgen"
	windowhttp "github.com/henrywhitaker3/windowframe/v2/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListAuditLogs(t *testing.T) {
	db, err := database.Sqlite(filepath.Join(t.TempDir(), "audit.db"))
	require.NoError(t, err)
	require.NoError(t, internalaudit.Register(db))
	service := internalaudit.NewService(db)
	first, err := service.Log(
		ctxgen.WithValue(t.Context(), "actor", "user"),
		internalaudit.CreateToken,
	)
	require.NoError(t, err)
	second, err := service.Log(
		ctxgen.WithValue(t.Context(), "actor", "token"),
		internalaudit.DeleteToken,
	)
	require.NoError(t, err)
	third, err := service.Log(t.Context(), internalaudit.RunTest)
	require.NoError(t, err)

	h := windowhttp.New(windowhttp.HTTPOpts{})
	RegisterRoutes(h, service)

	tests := []struct {
		name       string
		query      string
		page       int
		limit      int
		totalPages int
		total      int64
		want       []internalaudit.Log
	}{
		{
			name:       "default pagination",
			page:       1,
			limit:      25,
			totalPages: 1,
			total:      3,
			want:       []internalaudit.Log{third, second, first},
		},
		{
			name:       "first page",
			query:      "?page=1&limit=2",
			page:       1,
			limit:      2,
			totalPages: 2,
			total:      3,
			want:       []internalaudit.Log{third, second},
		},
		{
			name:       "second page",
			query:      "?page=2&limit=2",
			page:       2,
			limit:      2,
			totalPages: 2,
			total:      3,
			want:       []internalaudit.Log{first},
		},
		{
			name:       "past last page",
			query:      "?page=3&limit=2",
			page:       3,
			limit:      2,
			totalPages: 2,
			total:      3,
			want:       []internalaudit.Log{},
		},
		{
			name: "filter actor types", query: "?actor_types=user&actor_types=token",
			page: 1, limit: 25, total: 2, totalPages: 1,
			want: []internalaudit.Log{second, first},
		},
		{
			name: "combine action and actor type", query: "?actions=Delete+Token&actor_types=token",
			page: 1, limit: 25, total: 1, totalPages: 1,
			want: []internalaudit.Log{second},
		},
		{
			name: "combined filters do not match", query: "?actions=Delete+Token&actor_types=user",
			page: 1, limit: 25, total: 0, totalPages: 0,
			want: []internalaudit.Log{},
		},
		{
			name:       "paginate filtered actors",
			query:      "?actor_types=user&actor_types=token&page=2&limit=1",
			page:       2,
			limit:      1,
			total:      2,
			totalPages: 2,
			want:       []internalaudit.Log{first},
		},
		{
			name: "unknown actor type", query: "?actor_types=unknown",
			page: 1, limit: 25, total: 0, totalPages: 0,
			want: []internalaudit.Log{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/audit"+tt.query, nil))
			require.Equal(t, http.StatusOK, rec.Code)

			var got database.Pagination[internalaudit.Log]
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
			assert.Equal(t, tt.page, got.Page)
			assert.Equal(t, tt.limit, got.Limit)
			assert.Equal(t, tt.total, got.Total)
			assert.Equal(t, tt.totalPages, got.TotalPages)
			require.Len(t, got.Data, len(tt.want))
			for i, want := range tt.want {
				assert.Equal(t, want.ID, got.Data[i].ID)
				assert.Equal(t, want.Action, got.Data[i].Action)
				assert.Equal(t, want.ActorType, got.Data[i].ActorType)
				assert.Equal(t, want.Actor, got.Data[i].Actor)
			}
		})
	}
}

func TestListAuditLogsRejectsInvalidPagination(t *testing.T) {
	lister := &listStub{}
	h := windowhttp.New(windowhttp.HTTPOpts{})
	RegisterRoutes(h, lister)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/audit?page=invalid", nil))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.False(t, lister.called)
}

func TestListAuditLogsPropagatesListerError(t *testing.T) {
	wantErr := errors.New("list failed")
	lister := &listStub{err: wantErr}
	h := windowhttp.New(windowhttp.HTTPOpts{})
	RegisterRoutes(h, lister)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/audit?page=2&limit=10", nil))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.True(t, lister.called)
	assert.Equal(t, internalaudit.ListOpts{Page: 2, Limit: 10}, lister.opts)
}

type listStub struct {
	called bool
	opts   internalaudit.ListOpts
	err    error
}

func (l *listStub) List(
	_ context.Context,
	opts internalaudit.ListOpts,
) (*database.Pagination[internalaudit.Log], error) {
	l.called = true
	l.opts = opts
	return nil, l.err
}
