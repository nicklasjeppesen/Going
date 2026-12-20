package usermodel_test

import (
	"context"
	"errors"
	"testing"

	"myapp/internal/app/forms"
	usermodel "myapp/internal/app/models/user"
	"myapp/internal/tests/testdb"

	"github.com/nicklasjeppesen/going_internal/super/security"
)

func TestRegisterStoresTheUser(t *testing.T) {
	testdb.Open(t)
	ctx := context.Background()

	user, err := usermodel.Register(ctx, forms.RegistrationForm{Name: " Ada Lovelace ", Email: " Ada@Example.com ", Password: "Hemmelig1"})
	if err != nil {
		t.Fatal(err)
	}

	found, err := usermodel.Find(ctx, user.Id)
	if err != nil {
		t.Fatal(err)
	}
	if found.Name != "Ada Lovelace" || found.Email != "ada@example.com" {
		t.Errorf("stored %q <%s>, want the name trimmed and the email as its key", found.Name, found.Email)
	}
	if found.Password == "Hemmelig1" || !security.CheckPasswordhash("Hemmelig1", found.Password) {
		t.Error("the password must be stored as a hash of what was sent")
	}
	if found.FirstName() != "Ada" {
		t.Errorf("FirstName() = %q, want Ada", found.FirstName())
	}
}

func TestRegisterRefusesATakenEmail(t *testing.T) {
	testdb.Open(t)
	ctx := context.Background()
	form := forms.RegistrationForm{Name: "Ada", Email: "ada@example.com", Password: "Hemmelig1"}
	if _, err := usermodel.Register(ctx, form); err != nil {
		t.Fatal(err)
	}

	form.Email = "ADA@example.com"
	if _, err := usermodel.Register(ctx, form); !errors.Is(err, usermodel.ErrEmailTaken) {
		t.Errorf("second account with the same email: err = %v, want ErrEmailTaken", err)
	}
}

func TestFindAnUnknownUser(t *testing.T) {
	testdb.Open(t)
	if _, err := usermodel.Find(context.Background(), 404); !errors.Is(err, usermodel.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
