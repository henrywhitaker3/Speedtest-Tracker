package restore

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	whttp "github.com/henrywhitaker3/windowframe/v2/http"
	"github.com/labstack/echo/v5"
)

func TestRestoreHandlerSkipsResultsWithZeroCreatedAt(t *testing.T) {
	createdAt := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	repo := &restoreRepoStub{restored: 1}
	handler := (&restoreHandler{repo: repo}).Handler()

	got, err := handler(testContext(t), []LegacyResult{
		{CreatedAt: LegcayTime{}},
		{CreatedAt: LegcayTime(createdAt)},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, got.Restored)
	assert.Equal(t, 1, got.Skipped)
	require.Equal(t, 1, repo.restored)
	assert.Equal(t, createdAt, repo.results[0].CreatedAt)
}

func TestItRestoresBackups(t *testing.T) {
	db, err := database.Sqlite(filepath.Join(t.TempDir(), "results.db"))
	require.NoError(t, err)
	require.NoError(t, results.Register(db))

	handler := (&restoreHandler{repo: results.NewRepo(db)})
	api := whttp.New(whttp.HTTPOpts{})
	api.Register(handler)

	req := httptest.NewRequest(
		http.MethodPost,
		"/v1/restore/json",
		bytes.NewReader(
			[]byte(
				`[{"id":1,"ping":"10.017","download":"90.125648","upload":"93.86808","created_at":"2025-01-22T18:15:50.000000Z","updated_at":"2025-01-22T18:15:50.000000Z","server_id":"26773","server_name":"Wolfpaw Datacentres","server_host":"speedtest.wolfpaw.net:8080","url":"https://www.speedtest.net/result/c/2e4f2d58-5260-4826-8753-2499b064283a","scheduled":"0","failed":"0"}]`,
			),
		),
	)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var response RestoreResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	assert.Equal(t, RestoreResponse{Restored: 1}, response)
	var stored results.Result
	require.NoError(t, db.First(&stored).Error)
	require.NotNil(t, stored.Ping)
	assert.Equal(t, 10.017, *stored.Ping)
	require.NotNil(t, stored.Download)
	assert.EqualValues(t, 11265706, *stored.Download)
	require.NotNil(t, stored.Upload)
	assert.EqualValues(t, 11733510, *stored.Upload)
	require.NotNil(t, stored.ServerID)
	assert.Equal(t, 26773, *stored.ServerID)
	assert.Nil(t, stored.Error)
}

func TestLegacyResultNumericFields(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "numbers", input: `{"id":1,"ping":10.5,"download":90.25,"upload":25.5,"server_id":42,"failed":1}`},
		{name: "numeric strings", input: `{"id":"1","ping":"10.5","download":"90.25","upload":"25.5","server_id":"42","failed":"1"}`},
		{name: "mixed formats", input: `{"id":1,"ping":"10.5","download":90.25,"upload":"25.5","server_id":42,"failed":"1"}`},
		{name: "invalid numeric string", input: `{"ping":"invalid"}`, wantErr: true},
		{name: "null numeric string", input: `{"ping":"null"}`, wantErr: true},
		{name: "non-integer ID", input: `{"server_id":"1.5"}`, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got LegacyResult
			err := json.Unmarshal([]byte(tt.input), &got)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, 1, got.ID)
			assert.Equal(t, 10.5, got.Ping)
			assert.Equal(t, 90.25, got.Download)
			assert.Equal(t, 25.5, got.Upload)
			assert.Equal(t, 42, got.ServerID)
			assert.Equal(t, 1, got.Failed)
		})
	}
}

type restoreRepoStub struct {
	restored int
	skipped  int
	err      error
	results  []results.Result
}

func (r *restoreRepoStub) Restore(_ context.Context, got []results.Result) (int, int, error) {
	r.results = got
	return r.restored, r.skipped, r.err
}

func testContext(t *testing.T) *echo.Context {
	t.Helper()
	return echo.NewContext(
		httptest.NewRequest(http.MethodPost, "/v1/restore/json", nil),
		httptest.NewRecorder(),
	)
}
