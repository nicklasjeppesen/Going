package auth

import (
	"errors"

	"myapp/internal/app/forms"
	. "myapp/internal/app/http/controller"
	usermodel "myapp/internal/app/models/user"
)

// RegistrationController creates an account (/register).
type RegistrationController struct {
	ControllerBase
}

// Create is the page with the form.
func (c *RegistrationController) Create() Result {
	return View("auth.register", Params{"Title": "Opret konto"})
}

// Store creates the account and sends the user on to log in.
func (c *RegistrationController) Store(r RequestBody[forms.RegistrationForm]) Result {
	if result := r.Validate(); result.HasError {
		return Response.WithErrors(result.Errors).Back()
	}
	_, err := usermodel.Register(r.R.Context(), r.Body)
	if errors.Is(err, usermodel.ErrEmailTaken) {
		return Response.WithErrors(map[string]string{"email": "Der findes allerede en konto med den e-mail"}).Back()
	}
	if err != nil {
		return ServerError(err)
	}
	return Response.With(map[string]string{"success": "Kontoen er oprettet. Log ind."}).RedirectRoute("login")
}
