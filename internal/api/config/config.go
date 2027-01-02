// Package config
package config

import (
	"net/http"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/config"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/labstack/echo/v5"
)

type configHandler struct {
	conf config.Config
}

type AuthResponse struct {
	Enabled    bool   `json:"enabled"`
	AdminGroup string `json:"admin_group"`
}

type HistoricalWeatherResponse struct {
	Enabled  bool                             `json:"enabled"`
	Provider config.HistoricalWeatherProvider `json:"provider,omitempty"`
}

type WeatherResponse struct {
	Enabled    bool                      `json:"enabled"`
	Provider   config.WeatherProvider    `json:"provider,omitempty"`
	Longitude  *float64                  `json:"longitude"`
	Latitude   *float64                  `json:"latitude"`
	Historical HistoricalWeatherResponse `json:"historical"`
}

type NativeResponse struct {
	PingMode       config.PingMode `json:"ping_mode"`
	TestMode       config.TestMode `json:"test_mode"`
	MaxConnections int             `json:"max_connections"`
	AutoFallback   bool            `json:"auto_fallback"`
}

type ConfigResponse struct {
	Auth            AuthResponse    `json:"auth"`
	Provider        config.Provider `json:"provider"`
	Native          *NativeResponse `json:"native,omitempty"`
	Schedule        string          `json:"schedule"`
	ServerID        []int           `json:"server_id"`
	BlockedServerID []int           `json:"blocked_server_id"`
	Weather         WeatherResponse `json:"weather"`
}

func (h *configHandler) Handler() handlers.Handler[any, ConfigResponse] {
	return func(c *echo.Context, req any) (*ConfigResponse, error) {
		resp := &ConfigResponse{
			Auth: AuthResponse{
				Enabled:    h.conf.Auth.Enabled,
				AdminGroup: h.conf.Auth.AdminGroup,
			},
			Provider:        h.conf.Provider,
			Schedule:        h.conf.Schedule,
			ServerID:        h.conf.Server,
			BlockedServerID: h.conf.BlockedServers,
			Weather: WeatherResponse{
				Enabled:   h.conf.Weather.Enabled,
				Provider:  h.conf.Weather.Provider,
				Longitude: new(h.conf.Weather.Longitude),
				Latitude:  new(h.conf.Weather.Latitude),
				Historical: HistoricalWeatherResponse{
					Enabled:  h.conf.Weather.Historical.Enabled,
					Provider: h.conf.Weather.Historical.Provider,
				},
			},
		}

		if !auth.IsAuthenticated(c) {
			resp.ServerID = nil
			resp.BlockedServerID = nil
			resp.Weather.Latitude = nil
			resp.Weather.Longitude = nil
		}

		if resp.Provider == config.OoklaNativeProvider {
			resp.Native = &NativeResponse{
				PingMode:       h.conf.Native.PingMode,
				TestMode:       h.conf.Native.TestMode,
				MaxConnections: h.conf.Native.MaxConnections,
				AutoFallback:   h.conf.Native.AutoFallback,
			}
		}

		return resp, nil
	}
}

func (h *configHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (h *configHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Config",
		Tag:          "Config",
		ID:           new("getConfig"),
		Path:         "/v1/config",
		Method:       http.MethodGet,
		Code:         http.StatusOK,
		Description:  "Get the app config",
		GenerateSpec: true,
	}
}
