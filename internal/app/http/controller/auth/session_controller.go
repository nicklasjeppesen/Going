// Package auth holds the controllers for logging in and out and for creating
// an account.
package auth

import (
	"net/http"

	"myapp/internal/app/current"
	"myapp/internal/app/forms"
	. "myapp/internal/app/http/controller"
	"myapp/internal/app/http/middleware"
	usermodel "myapp/internal/app/models/user"
)

// SessionController logs in (/login) and out (/logout) of this browser. A
// login is a row in sessions (usermodel.StartSession) and a cookie with its
// token, which middleware.AuthMiddleware reads on every request.
type SessionController struct {
	ControllerBase
}

// Create is the login page; Next is where the user was going (?next=).
func (c *SessionController) Create(r Request) Result {
	if current.UserID(r.R.Context()) != 0 {
		return Response.RedirectRoute("dashboard")
	}
	next := forms.LoginForm{Next: r.Param("next")}.NextPath()
	return View("auth.login", Params{"Title": "Log ind", "Next": next})
}

// Store logs in with email and password and goes on to Next (or the
// dashboard).
func (c *SessionController) Store(r RequestBody[forms.LoginForm]) Result {
	if result := r.Validate(); result.HasError {
		return Response.WithErrors(result.Errors).Back()
	}
	ctx := r.R.Context()
	user, err := usermodel.CheckLogin(ctx, r.Body)
	if err != nil {
		return Response.WithErrors(map[string]string{"email": "Forkert e-mail eller adgangskode"}).Back()
	}
	token, err := user.StartSession(ctx, r.R.UserAgent())
	if err != nil {
		return ServerError(err)
	}
	setSessionCookie(r.W, token, int(usermodel.SessionTTL.Seconds()))
	if next := r.Body.NextPath(); next != "" {
		return Response.Redirect(next)
	}
	return Response.With(map[string]string{"success": "Du er logget ind"}).RedirectRoute("dashboard")
}

// Destroy logs out in this browser; other browsers stay logged in.
func (c *SessionController) Destroy(r Request) Result {
	if cookie, err := r.R.Cookie(middleware.SessionCookie); err == nil {
		if err := usermodel.EndSession(r.R.Context(), cookie.Value); err != nil {
			return ServerError(err)
		}
	}
	setSessionCookie(r.W, "", -1)
	return Response.RedirectRoute("login")
}

// setSessionCookie sets the login cookie to token for maxAge seconds (a
// negative maxAge deletes it).
func setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: middleware.SessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}
