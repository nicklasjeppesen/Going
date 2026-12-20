package db

import (
	"context"

	. "github.com/nicklasjeppesen/going_internal/super/db"
	. "github.com/nicklasjeppesen/going_internal/super/db/types"
)

// Session is a login in one browser. Token_hash is the SHA-256 of the token
// in the cookie, so a copy of the database gives no access; the times are
// RFC 3339 text in UTC (a TIMESTAMP column would break the row).
type Session struct {
	ActiveRecord[*Session] `json:"-" swaggerignore:"true"`
	User_id                int64  `json:"user_id"`
	Token_hash             string `json:"-"`
	User_agent             string `json:"user_agent"`
	Last_seen              string `json:"last_seen"`
	Expires_at             string `json:"expires_at"`
}

func (_session Session) DB(ctx context.Context) *Session {
	session := &_session
	session.Table = "sessions"
	session.Columns = session.columns()
	session.ParentDB = CreateORM(ctx, session)
	return session
}

func (session *Session) columns() Columns {
	return Columns{
		"user_id":    &session.User_id,
		"token_hash": &session.Token_hash,
		"user_agent": &session.User_agent,
		"last_seen":  &session.Last_seen,
		"expires_at": &session.Expires_at,
	}
}
