package routes

import (
	"myapp/internal/app/http/controller/api"

	web "github.com/nicklasjeppesen/going_internal/super/customrouter"
)

/*
|--------------------------------------------------------------------------
| API Routes
|--------------------------------------------------------------------------
|
| Here is where you can register API routes for your application. They are
| registered on the group /api (see web.go), need a login like every page,
| and answer JSON. Their names start with "api.".
|
*/
func Apirouter(apiRouter *web.MyRouter) *web.MyRouter {

	apiRouter.Get("/users", new(api.UserController), "Index").Name("api.users.index")

	return apiRouter
}
