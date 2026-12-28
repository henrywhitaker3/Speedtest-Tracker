package speedtest

import (
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type Weather struct {
	// WMO weather interpretation code.
	Code weather.WeatherCode `json:"code"`
	// Degrees Celsius.
	Temperature *float64 `json:"temperature,omitempty"`
	// Millimetres of rain and snow over the past hour.
	Precipitation *float64 `json:"precipitation,omitempty"`
	// Metres per second.
	WindSpeed *float64 `json:"wind_speed,omitempty"`
}

type Result struct {
	ID         uuid.UUID                `json:"id"`
	CreatedAt  time.Time                `json:"created_at"`
	UpdatedAt  time.Time                `json:"updated_at"`
	DeletedAt  gorm.DeletedAt           `json:"deleted_at"`
	Ping       *float64                 `json:"ping"`
	Download   *int64                   `json:"download"`
	Upload     *int64                   `json:"upload"`
	ServerID   *int                     `json:"server_id"`
	ServerHost *string                  `json:"server_host"`
	ServerName *string                  `json:"server_name"`
	URL        *string                  `json:"url"`
	Error      *string                  `json:"error,omitempty"`
	Complete   bool                     `json:"complete"`
	Raw        *results.SpeedtestOutput `json:"raw,omitempty"`
	Weather    *Weather                 `json:"weather,omitempty"`
}

func convert(c *echo.Context, r results.Result) Result {
	out := Result{
		ID:         r.ID,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
		DeletedAt:  r.DeletedAt,
		Ping:       r.Ping,
		Download:   r.Download,
		Upload:     r.Upload,
		ServerID:   r.ServerID,
		ServerHost: r.ServerHost,
		ServerName: r.ServerName,
		URL:        r.URL,
		Error:      r.Error,
		Complete:   r.Complete,
		Weather:    anonymiseWeather(c, r.Weather),
	}

	var output *results.SpeedtestOutput
	if r.Raw != nil {
		output = new(r.Raw.Data())
	}

	if !auth.IsAuthenticated(c) {
		out.URL = nil
		out.ServerHost = nil
		out.ServerID = nil
		out.ServerName = nil
		if output != nil {
			output.Sanitise()
		}
	}

	out.Raw = output

	return out
}

func anonymiseWeather(c *echo.Context, w *weather.Weather) *Weather {
	if w == nil {
		return nil
	}
	out := &Weather{
		Code:          w.Code,
		Temperature:   &w.Temperature,
		Precipitation: &w.Precipitation,
		WindSpeed:     &w.WindSpeed,
	}

	if !auth.IsAuthenticated(c) {
		out.Temperature = nil
		out.Precipitation = nil
		out.WindSpeed = nil
	}

	return out
}
