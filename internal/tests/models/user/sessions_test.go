package usermodel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"myapp/internal/app/forms"
	usermodel "myapp/internal/app/models/user"
	"myapp/internal/tests/testdb"
)

// registered is a new user with the password Hemmelig1.
func registered(t *testing.T, email string) *usermodel.User {
	t.Helper()
	user, err := usermodel.Register(context.Background(), forms.RegistrationForm{Name: "Ada", Email: email, Password: "Hemmelig1"})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestCheckLogin(t *testing.T) {
	testdb.Open(t)
	ctx := context.Background()
	user := registered(t, "ada@example.com")

	found, err := usermodel.CheckLogin(ctx, forms.LoginForm{Email: " ADA@example.com", Password: "Hemmelig1"})
	if err != nil || found.Id != user.Id {
		t.Fatalf("right email and password: user %v, err %v", found, err)
	}
	for _, form := range []forms.LoginForm{
		{Email: "ada@example.com", Password: "forkert"},
		{Email: "nobody@example.com", Password: "Hemmelig1"},
	} {
		if _, err := usermodel.CheckLogin(ctx, form); !errors.Is(err, usermodel.ErrBadLogin) {
			t.Errorf("%s / %s: err = %v, want ErrBadLogin", form.Email, form.Password, err)
		}
	}
}

func TestSessionLogsInUntilItEnds(t *testing.T) {
	testdb.Open(t)
	ctx := context.Background()
	user := registered(t, "ada@example.com")

	token, err := user.StartSession(ctx, "test browser")
	if err != nil {
		t.Fatal(err)
	}
	other, err := user.StartSession(ctx, "another browser")
	if err != nil {
		t.Fatal(err)
	}
	if found, err := usermodel.FromSession(ctx, token); err != nil || found.Id != user.Id {
		t.Fatalf("FromSession: user %v, err %v", found, err)
	}

	if err := usermodel.EndSession(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := usermodel.FromSession(ctx, token); !errors.Is(err, usermodel.ErrNoSession) {
		t.Errorf("after EndSession: err = %v, want ErrNoSession", err)
	}
	if _, err := usermodel.FromSession(ctx, other); err != nil {
		t.Errorf("logging out one browser must keep the other logged in: %v", err)
	}
}

func TestExpiredOrUnknownSession(t *testing.T) {
	conn := testdb.Open(t)
	ctx := context.Background()
	user := registered(t, "ada@example.com")
	token, err := user.StartSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := conn.Exec(`UPDATE sessions SET expires_at = ?`, time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{token, "", "not-a-token"} {
		if _, err := usermodel.FromSession(ctx, token); !errors.Is(err, usermodel.ErrNoSession) {
			t.Errorf("FromSession(%q): err = %v, want ErrNoSession", token, err)
		}
	}
}

func TestSessionTokenIsStoredAsAHash(t *testing.T) {
	conn := testdb.Open(t)
	token, err := registered(t, "ada@example.com").StartSession(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	var stored int
	conn.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token_hash = ?`, token).Scan(&stored)
	if stored != 0 {
		t.Error("the token itself is in the database; store only its hash")
	}
}
