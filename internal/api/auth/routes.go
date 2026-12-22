// Package auth
package auth

import (
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/config"
	"github.com/henrywhitaker3/windowframe/v2/http"
	"gorm.io/gorm"
)

type AuthClient interface {
	loginClient
	callbackClient
	sessionClient
}

func RegisterRoutes(
	h *http.HTTP,
	client AuthClient,
	db *gorm.DB,
	conf *config.Config,
) error {
	if !conf.Auth.Enabled {
		return nil
	}

	h.Register(&loginHandler{
		service: client,
	})
	h.Register(&callbackHandler{
		service:            client,
		successRedirectURL: conf.App.UIURL,
	})
	h.Register(&sessionHandler{service: client})

	tokenRepo := auth.NewRepo(db)
	h.Register(&listTokensHandler{repo: tokenRepo})
	h.Register(&createHandler{repo: tokenRepo})
	h.Register(&deleteHandler{repo: tokenRepo})
	return nil
}
