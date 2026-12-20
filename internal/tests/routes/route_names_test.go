package routes_test

import (
	"net/http"
	"path/filepath"
	"runtime"
	"testing"

	providerRoute "myapp/internal/app/providers/route"

	"github.com/nicklasjeppesen/going_internal/super/route"
)

// root er repoets rod (tre mapper op fra denne fil).
func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// Hvert rutenavn i Go-koden (route.MustURL, route.To, c.Route, RedirectRoute) og
// i skabelonerne ({{route …}}) skal findes og få det rigtige antal værdier, så
// en fejl fanges her og ikke som en panik på en side.
func TestRouteNamesExist(t *testing.T) {
	providerRoute.RegisterMaps(http.NewServeMux())
	if err := route.VerifyTemplates(filepath.Join(root(), "internal/resources/views")); err != nil {
		t.Error(err)
	}
	if err := route.VerifyGoFiles(filepath.Join(root(), "internal/app")); err != nil {
		t.Error(err)
	}
}
