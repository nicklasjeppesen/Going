package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"myapp/internal/app/current"
	"myapp/internal/app/forms"
	"myapp/internal/app/http/middleware"
	usermodel "myapp/internal/app/models/user"
	"myapp/internal/tests/testdb"

	"github.com/nicklasjeppesen/going_internal/super/request"
)

// serve runs request through AuthMiddleware and answers with the response
// and the user id the next handler saw (-1 if it didn't run).
func serve(r *http.Request) (*httptest.ResponseRecorder, int64) {
	recorder := httptest.NewRecorder()
	seen := int64(-1)
	handler := middleware.AuthMiddleware(func(req *request.Requestbase) {
		seen = current.UserID(req.R.Context())
	})
	handler(&request.Requestbase{W: recorder, R: r})
	return recorder, seen
}

func TestAPageNeedsALogin(t *testing.T) {
	testdb.Open(t)

	recorder, seen := serve(httptest.NewRequest(http.MethodGet, "/dashboard?tab=1", nil))
	if seen != -1 || recorder.Code != http.StatusSeeOther {
		t.Fatalf("without login: status %d, handler ran %v; want 303 to login", recorder.Code, seen != -1)
	}
	if location := recorder.Header().Get("Location"); location != "/login?next=%2Fdashboard%3Ftab%3D1" {
		t.Errorf("Location = %q, want the login page with next", location)
	}

	fetch := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	fetch.Header.Set("X-Requested-With", "fetch")
	if recorder, _ := serve(fetch); recorder.Code != http.StatusUnauthorized {
		t.Errorf("a fetch call without login: status %d, want 401", recorder.Code)
	}
}

func TestPublicPagesOpenWithoutLogin(t *testing.T) {
	testdb.Open(t)
	for _, path := range []string{"/", "/login", "/register", "/health"} {
		if _, seen := serve(httptest.NewRequest(http.MethodGet, path, nil)); seen != 0 {
			t.Errorf("%s without login: handler saw user %d, want it to run with nobody (0)", path, seen)
		}
	}
}

func TestASessionPutsTheUserInTheContext(t *testing.T) {
	testdb.Open(t)
	ctx := context.Background()
	user, err := usermodel.Register(ctx, forms.RegistrationForm{Name: "Ada", Email: "ada@example.com", Password: "Hemmelig1"})
	if err != nil {
		t.Fatal(err)
	}
	token, err := user.StartSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}

	page := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	page.AddCookie(&http.Cookie{Name: middleware.SessionCookie, Value: token})
	if _, seen := serve(page); seen != user.Id {
		t.Errorf("with a session: handler saw user %d, want %d", seen, user.Id)
	}
}
