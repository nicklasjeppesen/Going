// Package architecture_test keeps the conventions in AGENTS.md by reading the
// code. When a rule changes, change the test, AGENTS.md and project-rules together.
package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"myapp/internal/tests/testdb"
)

// crudActions are the only exported methods a controller may have (Loader
// is how Going hands it its dependencies).
var crudActions = map[string]bool{
	"Index": true, "Create": true, "Store": true, "Show": true, "Edit": true, "Update": true, "Destroy": true,
	"Loader": true,
}

// Controllers have only CRUD actions: anything else is a new controller for
// that resource.
func TestControllersHaveOnlyCRUDActions(t *testing.T) {
	dir := filepath.Join(testdb.Root(), "internal", "app", "http", "controller")
	files := token.NewFileSet()
	filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv == nil || !function.Name.IsExported() {
				continue
			}
			receiver := receiverName(function.Recv.List[0].Type)
			if strings.HasSuffix(receiver, "Controller") && !crudActions[function.Name.Name] {
				t.Errorf("%s: %s.%s is not a CRUD action; make it a new controller", files.Position(function.Pos()), receiver, function.Name.Name)
			}
		}
		return nil
	})
}

// receiverName is the type name of a method's receiver (T or *T).
func receiverName(expression ast.Expr) string {
	if star, ok := expression.(*ast.StarExpr); ok {
		expression = star.X
	}
	if ident, ok := expression.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

// There are no services, repositories or commands: behaviour is the model's.
func TestNoServiceLayer(t *testing.T) {
	for _, folder := range []string{"service", "services", "repositories", "commands"} {
		if _, err := os.Stat(filepath.Join(testdb.Root(), "internal", "app", folder)); err == nil {
			t.Errorf("internal/app/%s exists: put the behaviour in a model (internal/app/models/<area>)", folder)
		}
	}
}
