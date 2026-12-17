package native

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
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
		{
			ID:      "123",
			Host:    "near.example:8080",
			Sponsor: "Provider",
			Name:    "London",
			Country: "United Kingdom",
		},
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
		{
			ID:       123,
			Host:     "near.example",
			Port:     8080,
			Name:     "Provider",
			Location: "London",
			Country:  "United Kingdom",
		},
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

func TestParseServerWithoutHost(t *testing.T) {
	for _, tt := range []struct {
		name string
		url  string
		host string
		port int
	}{
		{name: "explicit port", url: "http://server.example:8080/speedtest/upload.php", host: "server.example", port: 8080},
		{name: "http default", url: "http://server.example/speedtest/upload.php", host: "server.example", port: 80},
		{name: "https default", url: "https://server.example/speedtest/upload.php", host: "server.example", port: 443},
		{name: "ipv6", url: "http://[::1]:8080/speedtest/upload.php", host: "::1", port: 8080},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, err := parseServer(&native.Server{ID: "123", URL: tt.url})
			require.NoError(t, err)
			assert.Equal(t, 123, server.ID)
			assert.Equal(t, tt.host, server.Host)
			assert.Equal(t, tt.port, server.Port)
		})
	}
}

func TestRunTestHonoursCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	provider, err := NewProvider(NativeOpts{})
	require.NoError(t, err)
	_, err = provider.RunTest(ctx, 123)
	require.ErrorIs(t, err, context.Canceled)
}

func TestParseServerRejectsInvalidURL(t *testing.T) {
	for _, address := range []string{"", "/speedtest/upload.php", "ftp://server.example/upload", "http://server.example:invalid/upload"} {
		t.Run(address, func(t *testing.T) {
			_, err := parseServer(&native.Server{ID: "123", URL: address})
			assert.Error(t, err)
		})
	}
}

type runClientStub struct {
	serverClientStub
	user      *native.User
	server    *native.Server
	serverErr error
	serverID  string
}

func (s *runClientStub) FetchUserInfoContext(context.Context) (*native.User, error) {
	return s.user, s.userErr
}

func (s *runClientStub) FetchServerByIDContext(
	_ context.Context,
	id string,
) (*native.Server, error) {
	s.serverID = id
	return s.server, s.serverErr
}

func (s *runClientStub) GetTotalDownload() int64 { return 5000 }
func (s *runClientStub) GetTotalUpload() int64   { return 3000 }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestRunTestWithMockedTransfers(t *testing.T) {
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		time.Sleep(time.Millisecond)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("test data")),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	})
	speedClient := native.New(native.WithDoer(&http.Client{Transport: transport}))
	speedClient.SetNThread(1).
		SetCaptureTime(100 * time.Millisecond).
		SetRateCaptureFrequency(10 * time.Millisecond)
	server := &native.Server{
		ID:      "123",
		URL:     "http://server.example:8080/speedtest/upload.php",
		Sponsor: "Provider",
		Name:    "London",
		Country: "UK",
		Context: speedClient,
	}
	client := &runClientStub{
		user:   &native.User{IP: "192.0.2.1", Isp: "Example ISP"},
		server: server,
	}
	output, err := runTest(t.Context(), client, 123, NativeOpts{})
	require.NoError(t, err)
	assert.Equal(t, "123", client.serverID)
	assert.Equal(t, "result", output.Type)
	assert.Positive(t, output.Ping.Latency)
	assert.Positive(t, output.Download.Bandwidth)
	assert.Positive(t, output.Upload.Bandwidth)
	assert.Equal(t, 5000, output.Download.Bytes)
	assert.Equal(t, 3000, output.Upload.Bytes)
	assert.Positive(t, output.Download.Elapsed)
	assert.Positive(t, output.Upload.Elapsed)
	assert.Equal(t, "Example ISP", *output.Isp)
	assert.Equal(t, "192.0.2.1", output.Interface.ExternalIP)
	require.NotNil(t, output.Server)
	assert.Equal(t, 123, output.Server.ID)
	assert.Equal(t, "server.example", output.Server.Host)
	assert.Equal(t, 8080, output.Server.Port)
	assert.Equal(t, "Provider", output.Server.Name)
	assert.Equal(t, "London", output.Server.Location)
	assert.Equal(t, "UK", output.Server.Country)
	assert.Nil(t, output.Result)
}

func TestRunTestFetchErrors(t *testing.T) {
	want := errors.New("lookup failed")
	for _, tt := range []struct {
		name     string
		client   *runClientStub
		serverID string
	}{
		{name: "user", client: &runClientStub{userErr: want}},
		{name: "server", client: &runClientStub{user: &native.User{}, serverErr: want}, serverID: "123"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runTest(t.Context(), tt.client, 123, NativeOpts{})
			assert.ErrorIs(t, err, want)
			assert.Equal(t, tt.serverID, tt.client.serverID)
		})
	}
}

func TestRunTestRejectsInvalidServer(t *testing.T) {
	client := &runClientStub{user: &native.User{}, server: &native.Server{ID: "123"}}
	_, err := runTest(t.Context(), client, 123, NativeOpts{})
	require.ErrorContains(t, err, "invalid server URL")
}

func TestRunTestStopsWhenPingFails(t *testing.T) {
	transport := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, context.Canceled
	})
	speedClient := native.New(native.WithDoer(&http.Client{Transport: transport}))
	client := &runClientStub{
		user: &native.User{},
		server: &native.Server{
			ID: "123", URL: "http://server.example:8080/speedtest/upload.php", Context: speedClient,
		},
	}
	_, err := runTest(t.Context(), client, 123, NativeOpts{})
	require.ErrorIs(t, err, context.Canceled)
	assert.ErrorContains(t, err, "run ping test")
	assert.Nil(t, client.server.TestDuration.Download)
	assert.Nil(t, client.server.TestDuration.Upload)
}

func TestNativeClientDoesNotChangeDefaultTransport(t *testing.T) {
	transport := http.DefaultClient.Transport
	nativeClient()
	assert.True(t, transport == http.DefaultClient.Transport)
	nativeClient(native.WithUserConfig(&native.UserConfig{PingMode: native.TCP}))
	assert.True(t, transport == http.DefaultClient.Transport)
}
