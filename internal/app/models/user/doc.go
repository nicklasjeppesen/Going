// Package usermodel is the user: the row in users plus what a user can do.
// It is the template's example of a rich model ("Vanilla Rails is plenty"):
// no service or repository, the model saves itself and reads are plain
// functions here that return the model.
//
// Start here: Register (a new account from forms.RegistrationForm), Find, and
// the login in sessions.go: CheckLogin, StartSession, FromSession (used by
// middleware.AuthMiddleware), EndSession and Current (the logged-in user).
//
// Watch out:
//   - Save() on a Going row always inserts; change a loaded user with Update().
//   - The email is stored as forms.RegistrationForm.EmailKey (lower case,
//     trimmed), so CheckLogin looks it up with forms.LoginForm.EmailKey.
//   - The password is hashed here, never in a controller, and never logged.
//   - A session token is only ever stored as its hash (tokenHash); the token
//     itself lives in the cookie. Times are RFC 3339 text in UTC.
//   - Going's own login (r.Auth().Attempt, middleware.JWTMiddleware) is not
//     used: it needs the users.sessiontoken column, which the sessions
//     migration drops.
package usermodel
