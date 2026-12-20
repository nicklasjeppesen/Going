// Package testdb gives tests an empty SQLite database with all the app's
// migrations, in a temp folder, with Going's ORM pointed at it.
package testdb

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"testing"

	providerRoute "myapp/internal/app/providers/route"

	_ "github.com/mattn/go-sqlite3"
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

	scripts := filepath.Join(Root(), "internal", "database", "migrations", "scripts")
	files, _ := filepath.Glob(filepath.Join(scripts, "*.sql"))
	if len(files) == 0 {
		t.Fatal("no migrations in " + scripts)
	}
	sort.Strings(files)
	for _, file := range files {
		sqlText, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(string(sqlText)); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}

	t.Setenv("DB_CONNECTION", "sqlite")
	t.Setenv("DB_PATH", "file:"+path)
	Routes()
	return conn
}

var routesOnce sync.Once

// Routes registers the app's routes once (a route name used twice panics).
func Routes() {
	routesOnce.Do(func() { providerRoute.RegisterMaps(http.NewServeMux()) })
}
