// Package admin holds the controllers under /admin, the template's example of
// nested route groups (see web.go). Controller packages dot-import controller,
// so a name here must not be one it already has (HomeController,
// DashboardController, …).
package admin

import (
	. "myapp/internal/app/http/controller"
)

// OverviewController is the admin front page (/admin/).
type OverviewController struct {
	ControllerBase
}

// Show is the admin front page.
func (c *OverviewController) Show() Result {
	return Response.Print("Admin")
}
