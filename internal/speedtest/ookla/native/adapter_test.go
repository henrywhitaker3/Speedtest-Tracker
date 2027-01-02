package native

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	native "github.com/showwin/speedtest-go/speedtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAdapter(t *testing.T) {
	wantErr := errors.New("lookup failed")
	for _, tt := range []struct {
		name    string
		enabled bool
		failAt  int
		calls   int
	}{
		{name: "fallback disabled", calls: 2},
		{name: "fallback enabled", enabled: true, calls: 2},
		{name: "user lookup fails", failAt: 1, calls: 1},
		{name: "primary server lookup fails", failAt: 2, calls: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			calls := 0
			http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls == tt.failAt {
					return nil, wantErr
				}
				body := `<settings><client ip="192.0.2.1" isp="Example"/></settings>`
				if strings.Contains(req.URL.Path, "ios-config") {
					assert.Equal(t, "123", req.URL.Query().Get("serverid"))
					body = `<settings><servers><server id="123" host="example.com:8080"/></servers></settings>`
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(body)),
					Request:    req,
				}, nil
			})
			got, err := newAdapter(t.Context(), NativeOpts{AutoFallback: tt.enabled}, 123)
			if tt.failAt != 0 {
				require.ErrorIs(t, err, wantErr)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.NotNil(t, got.primaryServer)
				assert.Nil(t, got.secondaryServer)
				assert.Nil(t, got.secondaryClient)
				assert.Equal(t, 123, got.serverID)
			}
			assert.Equal(t, tt.calls, calls)
		})
	}
}

type phaseServerStub struct {
	serverAdapter
	pingErr, downloadErr, uploadErr       error
	pingCalls, downloadCalls, uploadCalls int
	downloadSpeed, uploadSpeed            native.ByteRate
	noPingSamples                         bool
}

func (s *phaseServerStub) PingTestContext(_ context.Context, callback func(time.Duration)) error {
	s.pingCalls++
	if s.pingErr == nil && !s.noPingSamples {
		callback(0)
	}
	return s.pingErr
}

func (s *phaseServerStub) DownloadTestContext(context.Context) error {
	s.downloadCalls++
	return s.downloadErr
}

func (s *phaseServerStub) UploadTestContext(context.Context) error {
	s.uploadCalls++
	return s.uploadErr
}

func (s *phaseServerStub) DLSpeed() native.ByteRate { return s.downloadSpeed }
func (s *phaseServerStub) ULSpeed() native.ByteRate { return s.uploadSpeed }

func TestPingWithoutSamples(t *testing.T) {
	for _, tt := range []struct {
		name           string
		enabled        bool
		secondaryEmpty bool
		wantErr        bool
		secondaryCalls int
	}{
		{name: "fallback disabled", wantErr: true},
		{name: "fallback succeeds", enabled: true, secondaryCalls: 1},
		{name: "fallback also has no samples", enabled: true, secondaryEmpty: true, wantErr: true, secondaryCalls: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			primary := &phaseServerStub{
				serverAdapter: serverAdapter{&native.Server{}},
				noPingSamples: true,
			}
			secondary := &phaseServerStub{
				serverAdapter: serverAdapter{&native.Server{}},
				noPingSamples: tt.secondaryEmpty,
			}
			a := &adapter{
				primaryServer:   primary,
				secondaryServer: secondary,
				secondaryClient: &runClientStub{},
				opts:            NativeOpts{PingMode: native.TCP, AutoFallback: tt.enabled},
			}
			_, mode, err := a.ping(t.Context())
			if tt.wantErr {
				require.ErrorContains(t, err, "ping measurement unavailable")
			} else {
				require.NoError(t, err)
				assert.Equal(t, native.HTTP, mode)
			}
			assert.Equal(t, 1, primary.pingCalls)
			assert.Equal(t, tt.secondaryCalls, secondary.pingCalls)
		})
	}
}

func TestPingAcceptsZeroDurationSample(t *testing.T) {
	server := &phaseServerStub{serverAdapter: serverAdapter{&native.Server{}}}
	result, err := runPing(t.Context(), server)
	require.NoError(t, err)
	assert.Zero(t, result.Latency)
}

func TestAdapterBuildsAndReusesFallback(t *testing.T) {
	originalTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	lookups := 0
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.Contains(req.URL.Path, "ios-config") {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("ok")),
				Request:    req,
			}, nil
		}
		lookups++
		assert.Equal(t, "123", req.URL.Query().Get("serverid"))
		body := `<settings><servers><server id="123" url="http://example.com:8080/speedtest/upload.php" host="example.com:8080"/></servers></settings>`
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    req,
		}, nil
	})
	primaryErr := errors.New("primary failed")
	primary := &phaseServerStub{
		serverAdapter: serverAdapter{&native.Server{}},
		pingErr:       primaryErr,
		uploadErr:     primaryErr,
	}
	a := &adapter{
		primaryClient: &runClientStub{},
		primaryServer: primary,
		serverID:      123,
		opts:          NativeOpts{PingMode: native.TCP, Mode: native.HTTPTest, AutoFallback: true},
	}
	_, pingMode, err := a.ping(t.Context())
	require.NoError(t, err)
	assert.Equal(t, native.HTTP, pingMode)
	require.Equal(t, 1, lookups)
	require.NotNil(t, a.secondaryClient)
	require.NotNil(t, a.secondaryServer)
	secondaryClient := a.secondaryClient
	secondary := &phaseServerStub{serverAdapter: serverAdapter{&native.Server{}}, uploadSpeed: 22}
	a.secondaryServer = secondary
	result, mode, err := a.upload(t.Context())
	require.NoError(t, err)
	assert.Equal(t, native.TCPTest, mode)
	assert.Equal(t, 22, result.Bandwidth)
	assert.Equal(t, 1, secondary.uploadCalls)
	assert.Same(t, secondaryClient, a.secondaryClient)
	assert.Equal(t, 1, lookups)
}

func TestAdapterFallbackLookupFailure(t *testing.T) {
	wantErr := errors.New("fallback lookup failed")
	for _, phase := range []string{"ping", "download", "upload"} {
		t.Run(phase, func(t *testing.T) {
			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			calls := 0
			http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				assert.Equal(t, "123", req.URL.Query().Get("serverid"))
				return nil, wantErr
			})
			primaryErr := errors.New("primary failed")
			primary := &phaseServerStub{
				serverAdapter: serverAdapter{&native.Server{}},
				pingErr:       primaryErr,
				downloadErr:   primaryErr,
				uploadErr:     primaryErr,
			}
			a := &adapter{
				primaryClient: &runClientStub{},
				primaryServer: primary,
				serverID:      123,
				opts:          NativeOpts{AutoFallback: true},
			}
			var err error
			switch phase {
			case "ping":
				_, _, err = a.ping(t.Context())
			case "download":
				_, _, err = a.download(t.Context())
			case "upload":
				_, _, err = a.upload(t.Context())
			}
			require.ErrorIs(t, err, wantErr)
			assert.Equal(t, 1, calls)
			assert.Nil(t, a.secondaryClient)
			assert.Nil(t, a.secondaryServer)
		})
	}
}

func TestAdapterFallback(t *testing.T) {
	primaryErr := errors.New("primary failed")
	secondaryErr := errors.New("secondary failed")
	for _, phase := range []string{"ping", "download", "upload"} {
		for _, tt := range []struct {
			name                     string
			enabled                  bool
			primaryErr, secondaryErr error
			secondaryCalls           int
			wantErr                  error
			fallback                 bool
		}{
			{name: "primary succeeds", enabled: true},
			{name: "disabled", primaryErr: primaryErr, wantErr: primaryErr},
			{name: "fallback succeeds", enabled: true, primaryErr: primaryErr, secondaryCalls: 1, fallback: true},
			{name: "both fail", enabled: true, primaryErr: primaryErr, secondaryErr: secondaryErr, secondaryCalls: 1, wantErr: primaryErr},
		} {
			t.Run(phase+"/"+tt.name, func(t *testing.T) {
				primary := &phaseServerStub{
					serverAdapter: serverAdapter{&native.Server{}},
					downloadSpeed: 11,
					uploadSpeed:   12,
				}
				secondary := &phaseServerStub{
					serverAdapter: serverAdapter{&native.Server{}},
					downloadSpeed: 21,
					uploadSpeed:   22,
				}
				a := &adapter{
					primaryClient:   &runClientStub{},
					secondaryClient: &runClientStub{},
					primaryServer:   primary,
					secondaryServer: secondary,
					opts: NativeOpts{
						PingMode:     native.TCP,
						Mode:         native.HTTPTest,
						AutoFallback: tt.enabled,
					},
				}
				switch phase {
				case "ping":
					primary.pingErr, secondary.pingErr = tt.primaryErr, tt.secondaryErr
					_, mode, err := a.ping(t.Context())
					assert.ErrorIs(t, err, tt.wantErr)
					wantMode := native.TCP
					if tt.fallback {
						wantMode = native.HTTP
					}
					assert.Equal(t, wantMode, mode)
					assert.Equal(t, 1, primary.pingCalls)
					assert.Equal(t, tt.secondaryCalls, secondary.pingCalls)
				case "download":
					primary.downloadErr, secondary.downloadErr = tt.primaryErr, tt.secondaryErr
					result, mode, err := a.download(t.Context())
					assert.ErrorIs(t, err, tt.wantErr)
					wantMode := native.HTTPTest
					if tt.fallback {
						wantMode = native.TCPTest
						assert.Equal(t, 21, result.Bandwidth)
					}
					assert.Equal(t, wantMode, mode)
					assert.Equal(t, 1, primary.downloadCalls)
					assert.Equal(t, tt.secondaryCalls, secondary.downloadCalls)
				case "upload":
					primary.uploadErr, secondary.uploadErr = tt.primaryErr, tt.secondaryErr
					result, mode, err := a.upload(t.Context())
					assert.ErrorIs(t, err, tt.wantErr)
					wantMode := native.HTTPTest
					if tt.fallback {
						wantMode = native.TCPTest
						assert.Equal(t, 22, result.Bandwidth)
					}
					assert.Equal(t, wantMode, mode)
					assert.Equal(t, 1, primary.uploadCalls)
					assert.Equal(t, tt.secondaryCalls, secondary.uploadCalls)
				}
			})
		}
	}
}

func TestAdapterFallbackForUnavailableMeasurements(t *testing.T) {
	primary := &phaseServerStub{
		serverAdapter: serverAdapter{&native.Server{}},
		downloadSpeed: -1,
		uploadSpeed:   -1,
	}
	secondary := &phaseServerStub{
		serverAdapter: serverAdapter{&native.Server{}},
		downloadSpeed: 21,
		uploadSpeed:   22,
	}
	a := &adapter{
		primaryClient:   &runClientStub{},
		secondaryClient: &runClientStub{},
		primaryServer:   primary,
		secondaryServer: secondary,
		opts:            NativeOpts{Mode: native.HTTPTest, AutoFallback: true},
	}
	download, mode, err := a.download(t.Context())
	require.NoError(t, err)
	assert.Equal(t, native.TCPTest, mode)
	assert.Equal(t, 21, download.Bandwidth)
	upload, mode, err := a.upload(t.Context())
	require.NoError(t, err)
	assert.Equal(t, native.TCPTest, mode)
	assert.Equal(t, 22, upload.Bandwidth)
}

func TestSecondaryModes(t *testing.T) {
	for _, tt := range []struct{ primary, secondary native.Proto }{{native.TCP, native.HTTP}, {native.HTTP, native.TCP}, {native.ICMP, native.TCP}} {
		assert.Equal(t, tt.secondary, (NativeOpts{PingMode: tt.primary}).secondaryPingMode())
	}
	assert.Equal(t, native.TCPTest, (NativeOpts{Mode: native.HTTPTest}).secondaryMode())
	assert.Equal(t, native.HTTPTest, (NativeOpts{Mode: native.TCPTest}).secondaryMode())
}
