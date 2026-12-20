package forms

import "strings"

// LoginForm is what a user sends to log in. Wrong credentials are not a
// validation error: SessionController answers them itself. Next is the page
// the user wanted before they were sent to log in.
type LoginForm struct {
	Email    string `form:"email" json:"email" validate:"required,max=200"`
	Password string `form:"password" json:"password" validate:"required,max=200"`
	Next     string `form:"next" json:"next" validate:"max=500"`
}

// EmailKey is the email as it is stored (see RegistrationForm.EmailKey).
func (form LoginForm) EmailKey() string { return emailKey(form.Email) }

// NextPath is Next when it is a path in this app, or "" (the caller picks a
// page). It never sends the user to another site ("//evil.example" or
// "/\evil.example" would).
func (form LoginForm) NextPath() string {
	next := form.Next
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return ""
	}
	return next
}
