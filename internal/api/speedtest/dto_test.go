package speedtest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/labstack/echo/v5"
	"gorm.io/datatypes"
)

func TestConvertWeather(t *testing.T) {
	id := uuid.MustOrdered()
	data := &weather.Weather{
		ResultID: id,
		Code:     61, Temperature: 3.5, Precipitation: 1.2, WindSpeed: 4.5,
	}
	for _, tt := range []struct {
		name    string
		weather *weather.Weather
	}{
		{name: "with weather", weather: data},
		{name: "without weather"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			response := convert(testContext(t), results.Result{Weather: tt.weather})
			encoded, err := json.Marshal(response)
			require.NoError(t, err)
			var body map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(encoded, &body))
			if tt.weather == nil {
				assert.NotContains(t, body, "weather")
				return
			}
			assert.JSONEq(
				t,
				`{"code":{"name":"Slight rain","emoji":"🌧️"},"temperature":3.5,"precipitation":1.2,"wind_speed":4.5}`,
				string(body["weather"]),
			)
		})
	}
}

func TestConvertWeatherForUnauthenticatedUsers(t *testing.T) {
	result := results.Result{Weather: &weather.Weather{
		Code: 61, Temperature: 3.5, Precipitation: 1.2, WindSpeed: 4.5,
	}}

	for _, tt := range []struct {
		name          string
		authEnabled   bool
		authorization string
		wantWeather   string
	}{
		{
			name:        "anonymous users receive only the weather code",
			authEnabled: true,
			wantWeather: `{"code":{"name":"Slight rain","emoji":"🌧️"}}`,
		},
		{
			name:          "authenticated users receive all weather data",
			authEnabled:   true,
			authorization: "Bearer valid-token",
			wantWeather:   `{"code":{"name":"Slight rain","emoji":"🌧️"},"temperature":3.5,"precipitation":1.2,"wind_speed":4.5}`,
		},
		{
			name:        "all weather data is returned when authentication is disabled",
			wantWeather: `{"code":{"name":"Slight rain","emoji":"🌧️"},"temperature":3.5,"precipitation":1.2,"wind_speed":4.5}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.Use(authapi.Middleware(authapi.MiddlewareOpts{
				Enabled: tt.authEnabled, TokenRepo: dtoTokenRepo{},
			})...)
			e.GET("/v1/speedtest/latest", func(c *echo.Context) error {
				return c.JSON(http.StatusOK, convert(c, result))
			})

			req := httptest.NewRequest(http.MethodGet, "/v1/speedtest/latest", nil)
			if tt.authorization != "" {
				req.Header.Set(echo.HeaderAuthorization, tt.authorization)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code)
			var body map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			require.Contains(t, body, "weather")
			assert.JSONEq(t, tt.wantWeather, string(body["weather"]))
		})
	}
}

func TestConvertSanitisesRawOutputForUnauthenticatedUsers(t *testing.T) {
	isp := "Example ISP"
	raw := datatypes.NewJSONType(results.SpeedtestOutput{
		Type:       "result",
		PacketLoss: 1.5,
		Isp:        &isp,
		Interface: &results.Interface{
			InternalIP: "192.168.1.2",
			ExternalIP: "203.0.113.1",
		},
		Server: &results.Server{Host: "speedtest.example.com"},
		Result: &results.OoklaResult{URL: "https://www.speedtest.net/result/1"},
	})
	result := results.Result{Raw: &raw}

	tests := []struct {
		name          string
		authEnabled   bool
		authorization string
		wantPII       bool
	}{
		{name: "removes PII from anonymous users", authEnabled: true},
		{
			name:          "includes PII for authenticated users",
			authEnabled:   true,
			authorization: "Bearer valid-token",
			wantPII:       true,
		},
		{name: "includes PII when authentication is disabled", wantPII: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.Use(authapi.Middleware(authapi.MiddlewareOpts{
				Enabled:   tt.authEnabled,
				TokenRepo: dtoTokenRepo{},
			})...)

			var got Result
			e.GET("/v1/speedtest/latest", func(c *echo.Context) error {
				got = convert(c, result)
				return c.NoContent(http.StatusNoContent)
			})

			req := httptest.NewRequest(http.MethodGet, "/v1/speedtest/latest", nil)
			if tt.authorization != "" {
				req.Header.Set(echo.HeaderAuthorization, tt.authorization)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equalf(
				t,
				http.StatusNoContent,
				rec.Code,
				"status = %d, want %d",
				rec.Code,
				http.StatusNoContent,
			)
			require.NotNilf(t, got.Raw, "raw output was omitted")
			assert.Equal(t, "result", got.Raw.Type)
			assert.Equal(t, 1.5, got.Raw.PacketLoss)
			if !tt.wantPII {
				assert.Nil(t, got.Raw.Isp)
				assert.Nil(t, got.Raw.Interface)
				assert.Nil(t, got.Raw.Server)
				assert.Nil(t, got.URL)
				assert.Nil(t, got.ServerHost)
				assert.Nil(t, got.ServerID)
				assert.Nil(t, got.ServerName)
			}
		})
	}
}

func TestConvertRedactsInfoWhenRawIsNull(t *testing.T) {
	serverID := 123
	serverHost := "speedtest.example.com"
	serverName := "Example Server"
	url := "https://www.speedtest.net/result/1"
	result := results.Result{
		ServerID:   &serverID,
		ServerHost: &serverHost,
		ServerName: &serverName,
		URL:        &url,
	}

	e := echo.New()
	e.Use(authapi.AddContext(true))

	var got Result
	e.GET("/v1/speedtest/latest", func(c *echo.Context) error {
		got = convert(c, result)
		return c.NoContent(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/speedtest/latest", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	assert.Nil(t, got.Raw)
	assert.Nil(t, got.URL)
	assert.Nil(t, got.ServerHost)
	assert.Nil(t, got.ServerID)
	assert.Nil(t, got.ServerName)
}

type dtoTokenRepo struct{}

func (dtoTokenRepo) Validate(context.Context, string) error {
	return nil
}
