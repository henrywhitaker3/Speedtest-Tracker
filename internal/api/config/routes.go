package config

import (
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/config"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/henrywhitaker3/windowframe/v2/http"
)

type WeatherClient interface {
	backfillDispatchClient
	backfillStatusClient
}

type ListServerClient interface {
	listServersClient
}

func RegisterRoutes(
	h *http.HTTP,
	conf *config.Config,
	weatherClient WeatherClient,
	listServersClient ListServerClient,
	provider weather.Provider,
) {
	h.Register(&configHandler{conf: *conf})
	h.Register(&notificationsHandler{conf: conf.Notifications})
	h.Register(&listServersHandler{client: listServersClient})
	h.Register(&getCurrentWeatherHandler{p: provider})
	h.Register(&historicalWeatherStatusHandler{client: weatherClient})
	h.Register(&historicalWeatherBackfillHandler{client: weatherClient})
}
