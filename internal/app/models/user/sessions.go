package usermodel

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"myapp/internal/app/current"
	"myapp/internal/app/forms"
	"myapp/internal/app/models/db"

	"github.com/nicklasjeppesen/going_internal/super/security"
)

// SessionTTL is how long a login lasts.
const SessionTTL = 30 * 24 * time.Hour

// seenEvery is how often a session's last activity is written.
const seenEvery = 5 * time.Minute

// userAgentLength is how much of the browser's name a session keeps.
const userAgentLength = 200

// ErrBadLogin is returned by CheckLogin when the email and password don't
// match a user. It never says which of the two was wrong.
var ErrBadLogin = errors.New("wrong email or password")

// ErrNoSession is returned by FromSession for a token without a valid session.
var ErrNoSession = errors.New("no valid session")

// CheckLogin is the user with the email and password in form, or ErrBadLogin.
// A wrong email takes as long as a wrong password, so the answer doesn't tell
// which emails exist.
func CheckLogin(ctx context.Context, form forms.LoginForm) (*User, error) {
	row := db.User{}.DB(ctx).Where("email", form.EmailKey()).First()
	if row.IsEmpty() || row.Password == "" {
		security.CheckPasswordAgainstNothing(form.Password)
		return nil, ErrBadLogin
	}
	if !security.CheckPasswordhash(form.Password, row.Password) {
		return nil, ErrBadLogin
	}
	return &User{User: row}, nil
}

// StartSession logs the user in from the browser userAgent and gives the
// token for the cookie. Expired sessions are cleaned up at the same time.
func (user *User) StartSession(ctx context.Context, userAgent string) (string, error) {
	token := newToken()
	now := time.Now().UTC()
	if len(userAgent) > userAgentLength {
		userAgent = userAgent[:userAgentLength]
	}
	session := db.Session{User_id: user.Id, Token_hash: tokenHash(token), User_agent: userAgent,
		Last_seen: now.Format(time.RFC3339), Expires_at: now.Add(SessionTTL).Format(time.RFC3339)}
	if _, err := session.DB(ctx).Save(); err != nil {
		return "", err
	}
	for _, expired := range (db.Session{}).DB(ctx).Where("expires_at", "<", now.Format(time.RFC3339)).Get() {
		expired.Delete()
	}
	return token, nil
}

// FromSession is the user for a session token, if the session is valid;
// ErrNoSession otherwise. The session's last activity is written at most
// every seenEvery.
func FromSession(ctx context.Context, token string) (*User, error) {
	if token == "" {
		return nil, ErrNoSession
	}
	now := time.Now().UTC()
	session := db.Session{}.DB(ctx).Where("token_hash", tokenHash(token)).Where("expires_at", ">", now.Format(time.RFC3339)).First()
	if session.IsEmpty() {
		return nil, ErrNoSession
	}
	user, err := Find(ctx, session.User_id)
	if err != nil {
		return nil, ErrNoSession
	}
	if seen, err := time.Parse(time.RFC3339, session.Last_seen); err != nil || now.Sub(seen) > seenEvery {
		session.Last_seen = now.Format(time.RFC3339)
		session.Update()
	}
	return user, nil
}

// EndSession logs out the session with token (this browser only).
func EndSession(ctx context.Context, token string) error {
	for _, session := range (db.Session{}).DB(ctx).Where("token_hash", tokenHash(token)).Get() {
		if err := session.Delete(); err != nil {
			return err
		}
	}
	return nil
}

// Current is the logged-in user (current.User) as a model; its Id is 0 when
// nobody is logged in.
func Current(ctx context.Context) *User { return &User{User: current.User(ctx)} }

// newToken is a random token for a cookie or a link.
func newToken() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes)
}

// tokenHash is the SHA-256 of a token, as it is stored.
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
