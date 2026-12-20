package db

import (
	"context"

	. "github.com/nicklasjeppesen/going_internal/super/db"
	. "github.com/nicklasjeppesen/going_internal/super/db/types"
)

// User is a row in users. A row has no rules: what a user may send is
// forms.RegistrationForm, and the behaviour is usermodel.User. Logins are
// Session rows.
type User struct {
	ActiveRecord[*User] `json:"-" swaggerignore:"true"`
	Name                string `json:"name"`
	Email               string `json:"email"`
	Password            string `json:"-" hidden:"true"`
}

func (_user User) DB(ctx context.Context) *User {
	user := &_user
	user.Table = "users"
	user.Columns = user.columns()
	user.ParentDB = CreateORM(ctx, user)
	return user
}

func (user *User) columns() Columns {
	return Columns{
		// Column		  "values"
		"name":     &user.Name,
		"email":    &user.Email,
		"password": &user.Password,
	}
}
