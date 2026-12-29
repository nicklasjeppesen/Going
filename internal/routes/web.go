package routes

import (
	"net/http"
	"time"

	. "myapp/internal/app/http/controller"
	"myapp/internal/app/http/controller/admin"
	"myapp/internal/app/http/controller/auth"

	web "github.com/nicklasjeppesen/going_internal/super/customrouter"
	"github.com/nicklasjeppesen/going_internal/super/middleware"
)

/*
|--------------------------------------------------------------------------
| Web Routes
|--------------------------------------------------------------------------
|
| Here is where you can register web routes for your application. These
| routes are loaded by the RouteServiceProvider within a group which
| contains the "web" middleware group.
|
| Every route has a name (area.action), and every address is made from it:
| route.MustURL / route.To in models, RedirectRoute / c.Route in controllers
| and {{route "…"}} in templates. Controllers have only CRUD actions.
|
| Every route needs a login (middleware.AuthMiddleware in the web group),
| except the ones named in middleware.publicRoutes.
|
*/
func Webrouter(webrouter *web.MyRouter) *web.MyRouter {

	// Everything no other route matches.
	webrouter.Get("/", http.NotFound)

	webrouter.Get("/{$}", new(HomeController), "Index").Name("home")
	webrouter.Get("/health", new(HealthController), "Show").Name("health")

	// Login and accounts: at most 10 attempts per email and IP per 10 minutes.
	limitLogin := middleware.RateLimit(10, 10*time.Minute, middleware.ByIPAndFormValue("email"))
	sessions, registrations := new(auth.SessionController), new(auth.RegistrationController)
	webrouter.Get("/login", sessions, "Create").Name("login")
	webrouter.Post("/login", sessions, "Store").Name("login.store").AddMiddleware(limitLogin)
	webrouter.Post("/logout", sessions, "Destroy").Name("logout")
	webrouter.Get("/register", registrations, "Create").Name("register")
	webrouter.Post("/register", registrations, "Store").Name("register.store").AddMiddleware(limitLogin)

	// Pages after login.
	webrouter.Get("/dashboard", new(DashboardController), "Show").Name("dashboard")

	// Admin: nested groups share a prefix (and their middleware, with
	// .Middleware(…)).
	adminRouter := webrouter.Group("/admin")
	adminRouter.Get("/{$}", new(admin.OverviewController), "Show").Name("admin")
	adminRouter.Group("/users").Get("/{$}", new(admin.UserController), "Index").Name("admin.users")

	// JSON API (api.go).
	Apirouter(webrouter.Group("/api"))

	return webrouter
}
