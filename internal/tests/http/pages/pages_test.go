// Package pages_test opens every page of the app, so a page that is broken (a
// template missing a key, a read that fails, a panic) is found without anyone
// looking at it. A new page is covered by itself.
package pages_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"myapp/internal/app/forms"
	"myapp/internal/app/http/middleware"
	usermodel "myapp/internal/app/models/user"
	providerRoute "myapp/internal/app/providers/route"
	"myapp/internal/tests/testdb"

	"github.com/nicklasjeppesen/going_internal/super/route"
)

// addresses has the address to open for a route with a {field}, by the route's
// path: "/posts/{id}": "/posts/1". What it shows is made in seed.
var addresses = map[string]string{
	"/": "/no-such-page", // everything no other route matches
}

// otherAnswers are the pages that rightly answer something else than 200, by
// the route's path. Say why.
var otherAnswers = map[string]int{
	"/": http.StatusNotFound, // there is no such page
}

// seed makes what the pages show, so lists have rows and an address in
// addresses finds its thing. It gives the token of a user who may see it all.
func seed(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	user, err := usermodel.Register(ctx, forms.RegistrationForm{Name: "Ada", Email: "ada@example.com", Password: "Hemmelig1"})
	if err != nil {
		t.Fatal(err)
	}
	token, err := user.StartSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// errorLog keeps the errors the app logs. A read that fails gives an empty list
// and a page that looks fine, so the log is the only place that says so.
type errorLog struct {
	slog.Handler
	mutex  sync.Mutex
	errors []string
}

var logged = &errorLog{Handler: slog.NewTextHandler(os.Stderr, nil)}

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(logged))
	os.Exit(m.Run())
}

// Handle writes the record as usual, and keeps it when it is an error.
func (log *errorLog) Handle(ctx context.Context, record slog.Record) error {
	if record.Level >= slog.LevelError {
		text := record.Message
		record.Attrs(func(attribute slog.Attr) bool {
			text += " " + attribute.String()
			return true
		})
		log.mutex.Lock()
		log.errors = append(log.errors, text)
		log.mutex.Unlock()
	}
	return log.Handler.Handle(ctx, record)
}

// take gives the errors since the last time.
func (log *errorLog) take() []string {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	errors := log.errors
	log.errors = nil
	return errors
}

// app is the app's pages, as the server has them.
func app(t *testing.T) (http.Handler, []route.Info) {
	t.Helper()
	testdb.Open(t)
	t.Chdir(testdb.Root())        // the views are read from there
	t.Setenv("APP_DEBUG", "true") // an error page says what is wrong
	router, mux := providerRoute.WebRouter(), http.NewServeMux()
	router.RegisterRoutes(mux)

	var pages []route.Info
	for _, info := range router.Routes() {
		if info.Method == http.MethodGet {
			pages = append(pages, info)
		}
	}
	if len(pages) == 0 {
		t.Fatal("the app has no pages")
	}
	return mux, pages
}

// addressOf is where to open the page, or "" when addresses lacks it.
func addressOf(page route.Info) string {
	if address, found := addresses[page.Path]; found {
		return address
	}
	if len(page.Fields()) > 0 {
		return ""
	}
	return strings.TrimSuffix(page.Path, "{$}")
}

// answerOf is the status the page should answer with.
func answerOf(page route.Info) int {
	if status, listed := otherAnswers[page.Path]; listed {
		return status
	}
	return http.StatusOK
}

// open gets address, logged in when token isn't empty. A panic is an error, so
// the other pages are opened too, and so is an error in the app's log.
func open(handler http.Handler, address, token string) (answer *httptest.ResponseRecorder, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("it panics: %v", recovered)
		}
	}()
	page := httptest.NewRequest(http.MethodGet, address, nil)
	if token != "" {
		page.AddCookie(&http.Cookie{Name: middleware.SessionCookie, Value: token})
	}
	answer = httptest.NewRecorder()
	logged.take()
	handler.ServeHTTP(answer, page)
	if errors := logged.take(); len(errors) > 0 {
		return answer, fmt.Errorf("the app logs an error: %s", strings.Join(errors, "; "))
	}
	return answer, nil
}

func isRedirect(status int) bool {
	return status == http.StatusFound || status == http.StatusSeeOther
}

var title = regexp.MustCompile(`<title>\s*[^\s<]`)

// wrongWith says what is wrong with the answer, or "".
func wrongWith(answer *httptest.ResponseRecorder, want int) string {
	body := answer.Body.String()
	if answer.Code != want {
		return fmt.Sprintf("status %d, want %d: %.300s", answer.Code, want, strings.TrimSpace(body))
	}
	if strings.Contains(body, "<html") && !title.MatchString(body) {
		return "the page has no title"
	}
	return ""
}

func TestEveryPageOpens(t *testing.T) {
	handler, pages := app(t)
	token := seed(t)

	for _, page := range pages {
		t.Run(page.Path, func(t *testing.T) {
			address := addressOf(page)
			if address == "" {
				t.Fatalf("the route has a field: add an address for %q to addresses, and what it shows to seed", page.Path)
			}
			want := answerOf(page)
			answer, err := open(handler, address, token)
			if err == nil && isRedirect(answer.Code) && !isRedirect(want) {
				// The login page sends someone who is logged in on, so see it without.
				answer, err = open(handler, address, "")
			}
			if err != nil {
				t.Fatal(err)
			}
			if wrong := wrongWith(answer, want); wrong != "" {
				t.Error(wrong)
			}
		})
	}
}

// Without a login a page is public or sends to the login. It never fails
// because there is nobody.
func TestEveryPageWithoutALogin(t *testing.T) {
	handler, pages := app(t)
	seed(t)
	login := route.MustURL("login")

	for _, page := range pages {
		address := addressOf(page)
		if address == "" {
			continue // TestEveryPageOpens says so
		}
		t.Run(page.Path, func(t *testing.T) {
			answer, err := open(handler, address, "")
			if err != nil {
				t.Fatal(err)
			}
			if isRedirect(answer.Code) {
				if location := answer.Header().Get("Location"); !strings.HasPrefix(location, login) {
					t.Errorf("it sends to %q, want the login", location)
				}
				return
			}
			if wrong := wrongWith(answer, answerOf(page)); wrong != "" {
				t.Error(wrong)
			}
		})
	}
}

// A route that was renamed or removed leaves nothing behind in the lists above.
func TestTheListsNameRealPages(t *testing.T) {
	_, pages := app(t)
	real := map[string]bool{}
	for _, page := range pages {
		real[page.Path] = true
	}
	for path := range addresses {
		if !real[path] {
			t.Errorf("addresses has %q, which is not a page", path)
		}
	}
	for path := range otherAnswers {
		if !real[path] {
			t.Errorf("otherAnswers has %q, which is not a page", path)
		}
	}
}
