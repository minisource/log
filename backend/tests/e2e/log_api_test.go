//go:build e2e

package e2e_test

import (
	"net/http"
	"testing"

	"github.com/minisource/go-common/testing/e2e"
)

func TestLog_API(t *testing.T) {
	c := e2e.NewClient(e2e.BaseURLFromEnv("LOG_BASE_URL", "http://127.0.0.1:5002"), nil)
	c.RequireUp(t, "/health")

	c.RunCases(t, []e2e.Case{
		{Name: "health", Method: http.MethodGet, Path: "/health", WantCode: []int{http.StatusOK}},
		{Name: "ready", Method: http.MethodGet, Path: "/ready", WantCode: []int{http.StatusOK}},
		{Name: "live", Method: http.MethodGet, Path: "/live", WantCode: []int{http.StatusOK}},
		{Name: "ingest", Method: http.MethodPost, Path: "/api/v1/logs", Body: map[string]any{
			"service_name": "e2e", "level": "INFO", "message": "e2e log entry",
		}, WantCode: []int{http.StatusOK, http.StatusCreated}},
		{Name: "list", Method: http.MethodGet, Path: "/api/v1/logs", WantCode: []int{http.StatusOK}},
		{Name: "stats", Method: http.MethodGet, Path: "/api/v1/logs/stats", WantCode: []int{http.StatusOK}},
		{Name: "services", Method: http.MethodGet, Path: "/api/v1/logs/services", WantCode: []int{http.StatusOK}},
		{Name: "retention_list", Method: http.MethodGet, Path: "/api/v1/retention", WantCode: []int{http.StatusOK}},
		{Name: "alerts_list", Method: http.MethodGet, Path: "/api/v1/alerts", WantCode: []int{http.StatusOK}},
		{Name: "logs_query", Method: http.MethodPost, Path: "/api/v1/logs/query", Body: map[string]any{
			"service_name": "e2e", "page_size": 10,
		}, WantCode: []int{http.StatusOK, http.StatusBadRequest}},
		{Name: "logs_storage", Method: http.MethodGet, Path: "/api/v1/logs/storage", WantCode: []int{http.StatusOK}},
		{Name: "logs_aggregate", Method: http.MethodPost, Path: "/api/v1/logs/aggregate", Body: map[string]any{
			"service_name": "e2e",
		}, WantCode: []int{http.StatusOK, http.StatusBadRequest}},
	})
}
