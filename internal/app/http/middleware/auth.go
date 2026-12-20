package middleware

import (
	"net/http"

	"myapp/internal/app/current"
	usermodel "myapp/internal/app/models/user"

	"github.com/nicklasjeppesen/going_internal/super/request"
	"github.com/nicklasjeppesen/going_internal/super/route"
)

// SessionCookie is the cookie with the login session's token.
const SessionCookie = "myapp_session"

// publicRoutes are the routes that open without login, by name. Every other
// page needs a login, so a new route is protected unless it is listed here.
// Keep the list short.
var publicRoutes = []string{"home", "health", "login", "login.store", "register", "register.store"}

// publicPath reports whether path is one of the public routes.
func publicPath(path string) bool {
	for _, name := range publicRoutes {
		if url, err := route.URL(name); err == nil && url == path {
			return true
		}
	}
	return false
}

// AuthMiddleware puts the logged-in user in the context (current.User) and
// requires a login for every page that isn't public. Without one, a page
// sends the user to log in and back (?next=), a call from our own JS gets 401
// JSON, and htmx gets an HX-Redirect.
func AuthMiddleware(next request.Handler) request.Handler {
	return func(req *request.Requestbase) {
		ctx := req.R.Context()
		if cookie, err := req.R.Cookie(SessionCookie); err == nil {
			if user, err := usermodel.FromSession(ctx, cookie.Value); err == nil {
				next(req.Withcontext(current.With(ctx, user.User)))
				return
			}
		}
		if publicPath(req.R.URL.Path) {
			next(req)
			return
		}
		login := route.To("login")
		if req.R.Method == http.MethodGet {
			login = login.Query("next", req.R.URL.RequestURI())
		}
		switch {
		case req.R.Header.Get("X-Requested-With") == "fetch":
			req.W.Header().Set("Content-Type", "application/json; charset=utf-8")
			req.W.WriteHeader(http.StatusUnauthorized)
			req.W.Write([]byte(`{"error":"Log ind igen"}`))
		case req.R.Header.Get("HX-Request") == "true":
			req.W.Header().Set("HX-Redirect", login.String())
			req.W.WriteHeader(http.StatusUnauthorized)
		default:
			http.Redirect(req.W, req.R, login.String(), http.StatusSeeOther)
		}
	}
}
