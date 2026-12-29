package route

import (
	"net/http"

	middleware "myapp/internal/app/http/middleware"
	"myapp/internal/app/providers/container"
	webrouter "myapp/internal/routes"

	webstdlib "github.com/nicklasjeppesen/going_internal/super/customrouter"
	"github.com/nicklasjeppesen/going_internal/super/socket"
)

// RegisterMaps registers the http and websocket routes. Naming a route
// registers its name, so tests call this once before they build URLs.
func RegisterMaps(r *http.ServeMux) {
	registerHttpRoutes(r)
	registerSocketRoutes(r)
}

func registerSocketRoutes(r *http.ServeMux) {
	socketRouter := socket.NewSocketRouter()
	socketRouter.UseContainer(container.GetContainer())
	var socket = webrouter.Socketrouter(socketRouter)
	socket.RegisterRoutes(r)
}

func registerHttpRoutes(r *http.ServeMux) {
	WebRouter().RegisterRoutes(r)
}

// WebRouter is the "web" router: every page and the API, behind the web
// middleware group. The test in internal/tests/http/pages opens every page on
// it. Use groups (webrouter.Group("/prefix").Middleware(…)) for
// a part with its own prefix and middleware, so its routes are named with
// their whole path.
func WebRouter() *webstdlib.MyRouter {
	_webrouter := webstdlib.NewMyRouter().UseContainer(container.GetContainer())
	return webrouter.Webrouter(_webrouter).
		AddmiddlewareGroup(middleware.WebMiddlewareGroup())
}
