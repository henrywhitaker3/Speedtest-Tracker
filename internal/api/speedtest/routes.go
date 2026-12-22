// Package speedtest
package speedtest

import (
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/http"
	"gorm.io/gorm"
)

type SpeedtestClient interface {
	runClient
	getClient
}

func Register(
	h *http.HTTP,
	db *gorm.DB,
	client SpeedtestClient,
) error {

	repo := results.NewRepo(db)
	h.Register(&runHandler{
		client: client,
	})
	h.Register(&getHandler{
		repo:   repo,
		client: client,
	})
	h.Register(&listHandler{repo: repo})
	h.Register(&latestHandler{repo: repo})
	h.Register(&timeseriesHandler{repo: repo})
	h.Register(&purgeHandler{repo: repo})
	h.Register(&deleteHandler{repo: repo})

	return nil
}
