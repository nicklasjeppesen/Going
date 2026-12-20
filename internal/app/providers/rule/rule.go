package rule

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var (
	upperLetter = regexp.MustCompile(`[A-Z]`)
	lowerLetter = regexp.MustCompile(`[a-z]`)
	digit       = regexp.MustCompile(`[0-9]`)
)

// PasswordStrength (password_strength) wants an upper-case letter, a
// lower-case letter and a digit.
func PasswordStrength(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	return upperLetter.MatchString(password) && lowerLetter.MatchString(password) && digit.MatchString(password)
}

// RegisterCustomRule is every custom validation rule by its tag name; its
// message goes in rules.json under default_messages.
func RegisterCustomRule() map[string]func(fl validator.FieldLevel) bool {
	return map[string]func(fl validator.FieldLevel) bool{
		"password_strength": PasswordStrength,
	}
}
