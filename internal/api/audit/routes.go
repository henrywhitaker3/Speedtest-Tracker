// Package audit
package audit

import (
	"github.com/henrywhitaker3/windowframe/v2/http"
)

func RegisterRoutes(h *http.HTTP, lister lister) {
	h.Register(&listHandler{lister: lister})
}
