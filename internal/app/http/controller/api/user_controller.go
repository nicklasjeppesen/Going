// Package api holds the JSON controllers under /api (see routes/api.go).
package api

import (
	. "myapp/internal/app/http/controller"
	"myapp/internal/app/models/db"
)

// UserController lists the users as JSON.
type UserController struct {
	ControllerBase
}

// Index lists the users, 20 per page (?page=2 …), with links to the next page.
//
// @Tags     Users
// @Summary  List users
// @Produce  json
// @Param    page query int false "page number"
// @Router   /api/users [get]
func (c *UserController) Index(r Request) Result {
	users := db.User{}.DB(r.R.Context()).OrderBy("id").Paginate(r.PageNumber(), 20)
	return Response.PrintJson(r.Paginated(users))
}
