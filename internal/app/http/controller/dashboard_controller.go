package controller

import (
	usermodel "myapp/internal/app/models/user"
)

// DashboardController is the page a user sees after logging in. Like every
// page that isn't in middleware.publicRoutes, it needs a login.
type DashboardController struct {
	ControllerBase
}

// Show greets the logged-in user.
func (c *DashboardController) Show(r Request) Result {
	user := usermodel.Current(r.R.Context())
	return View("dashboard.show", Params{"Title": "Forside", "User": user})
}
