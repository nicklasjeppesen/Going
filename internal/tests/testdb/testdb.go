// Package testdb gives tests an empty SQLite database with all the app's
// migrations, in a temp folder, with Going's ORM pointed at it.
package testdb

import (
	"context"
	"database/sql"
	"net/http"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	providerRoute "myapp/internal/app/providers/route"

	_ "github.com/mattn/go-sqlite3"
	"github.com/nicklasjeppesen/going_internal/super/db/drivers"
)

// Root is the repo's root, found from this file's place, so it works from any
// test folder.
func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// Open makes a new test database with every migration and points the ORM
// (db.X{}.DB(ctx)) at it through DB_CONNECTION and DB_PATH. It is closed when
// the test ends. The routes are registered too, so models can build URLs.
func Open(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	conn, err := sql.Open("sqlite3", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	t.Setenv("DB_CONNECTION", "sqlite")
	t.Setenv("DB_PATH", "file:"+path)

	// Going runs them, as art migrate does: it knows which part of a file to run.
	scripts := filepath.Join(Root(), "internal", "database", "migrations", "scripts")
	if files, _ := filepath.Glob(filepath.Join(scripts, "*.sql")); len(files) == 0 {
		t.Fatal("no migrations in " + scripts)
	}
	if err := drivers.DefaultDBConnection(context.Background()).Driver.Migrate(scripts); err != nil {
		t.Fatal(err)
	}

	Routes()
	return conn
}

var routesOnce sync.Once

// Routes registers the app's routes once (a route name used twice panics).
func Routes() {
	routesOnce.Do(func() { providerRoute.RegisterMaps(http.NewServeMux()) })
}
