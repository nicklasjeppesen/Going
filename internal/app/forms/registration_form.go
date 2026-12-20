// Package forms holds what a user may send for a model (<Model>Form), with
// every input rule as a validate tag. It never imports models or HTTP.
package forms

import "strings"

// RegistrationForm is what a visitor sends to create an account.
type RegistrationForm struct {
	Name     string `form:"name" json:"name" validate:"required,max=100"`
	Email    string `form:"email" json:"email" validate:"required,email,max=200"`
	Password string `form:"password" json:"password" validate:"required,min=8,max=200,password_strength"`
}

// EmailKey is the email as it is stored and looked up: lower case, without
// spaces around it.
func (form RegistrationForm) EmailKey() string { return emailKey(form.Email) }

func emailKey(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
