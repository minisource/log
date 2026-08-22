//go:build e2e

package e2e_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/minisource/go-common/testing/e2e"
)

func TestLog_SwaggerRouteSmoke(t *testing.T) {
	c := e2e.NewClient(e2e.BaseURLFromEnv("LOG_BASE_URL", "http://127.0.0.1:5002"), nil)
	c.RequireUp(t, "/health")
	_, file, _, _ := runtime.Caller(0)
	doc := filepath.Join(filepath.Dir(file), "..", "..", "docs", "swagger.json")
	e2e.RunSwaggerSmoke(t, c, doc, nil, false)
}
