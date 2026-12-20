package controller

import (
	"net/http"

	godb "github.com/nicklasjeppesen/going_internal/super/db"
)

// HealthController answers the server's check that the app runs (/health,
// without login).
type HealthController struct {
	ControllerBase
}

// Show answers "ok" when the app and the database run.
func (c *HealthController) Show() Result {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := godb.Pool().PingContext(r.Context()); err != nil {
			http.Error(w, "database", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("ok"))
	}
}
