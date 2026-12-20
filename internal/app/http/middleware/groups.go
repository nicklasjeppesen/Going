package middleware

import (
	stdlibmiddleware "github.com/nicklasjeppesen/going_internal/super/middleware"
)

// WebMiddlewareGroup is the middleware of every web route, in this order.
// AuthMiddleware comes last, so the CSRF check runs before anything reads the
// session.
func WebMiddlewareGroup() stdlibmiddleware.MiddlewareGroup {
	return stdlibmiddleware.Chain(
		MiddlewareCors,
		LoggingMiddleware,
		CsrfCookieMiddleware,
		stdlibmiddleware.CsrfMiddleware,
		CsrfContextMiddleware,
		AuthMiddleware,
	)
}
