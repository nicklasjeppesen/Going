package routes

import (
	"myapp/internal/app/http/hubs"

	socket "github.com/nicklasjeppesen/going_internal/super/socket"
)

/*
|--------------------------------------------------------------------------
| Websocket routes
|--------------------------------------------------------------------------
|
| Here is where you can register websocket routes for your application.
*/
func Socketrouter(socketRouter socket.Router) socket.Router {

	// Example: a websocket route for a hub. Socket routes are not behind the
	// web middleware group, so a hub that needs a login checks it itself.
	socketRouter.MapHub("/ws/example", &hubs.SampleHub{})
	return socketRouter
}
