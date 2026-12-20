// Package current is the logged-in user of a request (like Rails'
// Current.user): middleware.AuthMiddleware puts the user in the context with
// With, and every layer reads it with User and UserID. It imports only the
// rows, so models, listeners and controllers can all use it.
package current

import (
	"context"

	"myapp/internal/app/models/db"
)

// key is the context key.
type key struct{}

// With is ctx with user as the logged-in user (the auth middleware, or a job
// or listener that acts as a given user).
func With(ctx context.Context, user *db.User) context.Context {
	return context.WithValue(ctx, key{}, user)
}

// User is the logged-in user; an empty row (id 0) when nobody is logged in,
// e.g. on a public page or in a job.
func User(ctx context.Context) *db.User {
	if user, ok := ctx.Value(key{}).(*db.User); ok && user != nil {
		return user
	}
	return &db.User{}
}

// UserID is the logged-in user's id, 0 if nobody.
func UserID(ctx context.Context) int64 { return User(ctx).Id }
