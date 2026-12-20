package admin

import (
	. "myapp/internal/app/http/controller"
)

// UserController lists the users (/admin/users).
type UserController struct {
	ControllerBase
}

// Index lists the users.
func (c *UserController) Index() Result {
	return Response.Print("Brugere")
}
