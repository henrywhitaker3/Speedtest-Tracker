package native

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	native "github.com/showwin/speedtest-go/speedtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type serverClientStub struct {
	userErr    error
	serversErr error
	servers    native.Servers
	calls      []string
}

func (s *serverClientStub) FetchUserInfoContext(context.Context) (*native.User, error) {
	s.calls = append(s.calls, "user")
	return &native.User{}, s.userErr
}

func (s *serverClientStub) FetchServerListContext(context.Context) (native.Servers, error) {
	s.calls = append(s.calls, "servers")
	return s.servers, s.serversErr
}

func TestListServers(t *testing.T) {
	client := &serverClientStub{servers: native.Servers{
		{ID: "123", Host: "near.example:8080", Sponsor: "Provider", Name: "London", Country: "United Kingdom"},
		{ID: "456", Host: "[::1]:80", Sponsor: "Other", Name: "Paris", Country: "France"},
	}}
	before := time.Now()
	got, err := listServers(t.Context(), client)
	require.NoError(t, err)
	assert.Equal(t, []string{"user", "servers"}, client.calls)
	assert.Equal(t, "native", got.Type)
	assert.False(t, got.Timestamp.Before(before))
	assert.False(t, got.Timestamp.After(time.Now()))
	assert.Equal(t, []speedtest.Server{
		{ID: 123, Host: "near.example", Port: 8080, Name: "Provider", Location: "London", Country: "United Kingdom"},
		{ID: 456, Host: "::1", Port: 80, Name: "Other", Location: "Paris", Country: "France"},
	}, got.Servers)
}

func TestListServersErrors(t *testing.T) {
	userErr := errors.New("user failed")
	serversErr := errors.New("servers failed")
	for _, tt := range []struct {
		name   string
		client serverClientStub
		want   error
		calls  []string
	}{
		{name: "user", client: serverClientStub{userErr: userErr}, want: userErr, calls: []string{"user"}},
		{name: "servers", client: serverClientStub{serversErr: serversErr}, want: serversErr, calls: []string{"user", "servers"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := listServers(t.Context(), &tt.client)
			assert.ErrorIs(t, err, tt.want)
			assert.Equal(t, tt.calls, tt.client.calls)
		})
	}
}

func TestListServersRejectsInvalidServer(t *testing.T) {
	for _, server := range (native.Servers{
		{ID: "invalid", Host: "example.com:8080"},
		{ID: "1", Host: "example.com"},
		{ID: "1", Host: "example.com:invalid"},
		{ID: "1", Host: "example.com:65536"},
	}) {
		t.Run(server.ID+"/"+server.Host, func(t *testing.T) {
			_, err := listServers(t.Context(), &serverClientStub{servers: native.Servers{server}})
			assert.Error(t, err)
		})
	}
}
