package config

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListServersHandlerListsServers(t *testing.T) {
	servers := []speedtest.Server{{ID: 1, Name: "Speedtest"}}
	client := &serverListerClientStub{servers: servers}

	got, err := (&listServersHandler{client: client}).Handler()(testContext(t), nil)

	require.NoError(t, err)
	assert.Equal(t, servers, *got)
	assert.True(t, client.called)
}

func TestListServersHandlerWrapsInvokeError(t *testing.T) {
	want := errors.New("invoke list servers")

	_, err := (&listServersHandler{client: &serverListerClientStub{err: want}}).Handler()(
		testContext(t),
		nil,
	)

	assert.ErrorIs(t, err, want)
}

type serverListerClientStub struct {
	servers []speedtest.Server
	err     error
	called  bool
}

func (s *serverListerClientStub) ListServers(context.Context) ([]speedtest.Server, error) {
	s.called = true
	return s.servers, s.err
}

func testContext(t *testing.T) *echo.Context {
	t.Helper()
	return echo.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
}
