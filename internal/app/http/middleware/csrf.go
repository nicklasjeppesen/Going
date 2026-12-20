package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/nicklasjeppesen/going_internal/super/constants"
	"github.com/nicklasjeppesen/going_internal/super/request"
)

// csrfTTL is how long the CSRF cookie lives without activity; every page
// extends it.
const csrfTTL = 12 * time.Hour

// CsrfCookieMiddleware runs before Going's CsrfMiddleware (checked against
// v0.1.18). Going sets the cookie without Path, so the browser only sends it
// to the same "folder": a form on /admin/users/ posting to /logout got 401.
// Here the cookie is always set on Path=/ and extended while the app is used.
func CsrfCookieMiddleware(next request.Handler) request.Handler {
	return func(req *request.Requestbase) {
		if req.R.Method == http.MethodGet {
			token := ""
			if cookie, err := req.R.Cookie(constants.Csrf_token); err == nil && cookie.Valid() == nil && cookie.Value != "" {
				token = cookie.Value
			} else {
				token = newCsrfToken()
				// So Going's middleware uses the same token.
				req.R.AddCookie(&http.Cookie{Name: constants.Csrf_token, Value: token})
			}
			http.SetCookie(req.W, &http.Cookie{
				Name:     constants.Csrf_token,
				Value:    token,
				Path:     "/",
				Expires:  time.Now().Add(csrfTTL),
				Secure:   true,
				SameSite: http.SameSiteStrictMode,
			})
		}
		next(req)
	}
}

// CsrfContextMiddleware runs after Going's CsrfMiddleware and puts the token
// from the cookie in the context on other methods too. Going only does it on
// GET, so a page rendered straight from a POST failed in {{csrf_token .}}.
func CsrfContextMiddleware(next request.Handler) request.Handler {
	return func(req *request.Requestbase) {
		if req.R.Context().Value(constants.Csrf_token) == nil {
			if cookie, err := req.R.Cookie(constants.Csrf_token); err == nil && cookie.Value != "" {
				next(req.Withcontext(context.WithValue(req.R.Context(), constants.Csrf_token, cookie.Value)))
				return
			}
		}
		next(req)
	}
}

func newCsrfToken() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return base64.URLEncoding.EncodeToString(bytes)
}
