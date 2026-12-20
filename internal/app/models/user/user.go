package usermodel

import (
	"context"
	"errors"
	"strings"

	"myapp/internal/app/forms"
	"myapp/internal/app/models/db"

	godb "github.com/nicklasjeppesen/going_internal/super/db"
	"github.com/nicklasjeppesen/going_internal/super/security"
)

// ErrEmailTaken is returned by Register when an account has the email.
var ErrEmailTaken = errors.New("email is taken")

// ErrNotFound is returned by Find when there is no such user.
var ErrNotFound = errors.New("user not found")

// User is a user of the app: the row plus its behaviour. Templates call its
// methods like fields ({{.User.FirstName}}).
type User struct {
	*db.User
}

// Register creates an account from form, which the controller has validated.
// The email check and the insert run in one transaction, so two requests with
// the same email can't both get through.
func Register(ctx context.Context, form forms.RegistrationForm) (*User, error) {
	user := &User{}
	err := godb.Transaction(ctx, func(ctx context.Context) error {
		taken, err := db.User{}.DB(ctx).Where("email", form.EmailKey()).Exists()
		if err != nil {
			return err
		}
		if taken {
			return ErrEmailTaken
		}
		row := db.User{
			Name:     strings.TrimSpace(form.Name),
			Email:    form.EmailKey(),
			Password: security.HashPassword(form.Password),
		}.DB(ctx)
		saved, err := row.Save()
		if err != nil {
			return err
		}
		user.User = saved
		return nil
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Find is the user with id.
func Find(ctx context.Context, id int64) (*User, error) {
	row := db.User{}.DB(ctx).Where("id", id).First()
	if row.IsEmpty() {
		return nil, ErrNotFound
	}
	return &User{User: row}, nil
}

// FirstName is the first word of the name, for greetings.
func (user *User) FirstName() string {
	name, _, _ := strings.Cut(user.Name, " ")
	return name
}
