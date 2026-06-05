//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/minisource/go-common/testing/e2e"
)

func TestLog_IngestQueryAndBatch(t *testing.T) {
	c := e2e.NewClient(e2e.BaseURLFromEnv("LOG_BASE_URL", "http://127.0.0.1:5002"), nil)
	c.RequireUp(t, "/health")

	traceID := fmt.Sprintf("trace-e2e-%d", time.Now().UnixNano())
	msg := fmt.Sprintf("e2e-log-%d", time.Now().UnixNano())

	resp, body, err := c.Do(http.MethodPost, "/api/v1/logs", map[string]any{
		"service_name": "e2e-test",
		"level":        "INFO",
		"message":      msg,
		"trace_id":     traceID,
		"environment":  "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	logID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/logs/"+logID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/logs/query", map[string]any{
		"service_name": "e2e-test",
		"search":       msg,
		"page":         1,
		"page_size":    10,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/logs/trace/"+traceID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/logs/batch", map[string]any{
		"entries": []map[string]any{
			{"service_name": "e2e-test", "level": "INFO", "message": "batch-1"},
			{"service_name": "e2e-test", "level": "ERROR", "message": "batch-2"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
}

func TestLog_RetentionAndAlerts(t *testing.T) {
	c := e2e.NewClient(e2e.BaseURLFromEnv("LOG_BASE_URL", "http://127.0.0.1:5002"), nil)
	c.RequireUp(t, "/health")

	tenantID := fmt.Sprintf("%08x-0000-4000-8000-%012x", time.Now().Unix()&0xffffffff, time.Now().UnixNano()&0xffffffffffff)
	resp, body, err := c.Do(http.MethodPost, "/api/v1/retention", map[string]any{
		"tenant_id":       tenantID,
		"retention_days":  14,
		"max_size_gb":     5,
		"archive_enabled": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	policyID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/retention/tenant/"+tenantID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPut, "/api/v1/retention/"+policyID, map[string]any{
		"tenant_id":      tenantID,
		"retention_days": 21,
		"max_size_gb":    5,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/alerts", map[string]any{
		"tenant_id":   tenantID,
		"name":        fmt.Sprintf("e2e-alert-%d", time.Now().UnixNano()),
		"description": "e2e alert rule",
		"enabled":     true,
		"filter":      map[string]any{"service_name": "e2e-test", "level": "ERROR"},
		"threshold":   1,
		"window_mins": 5,
		"severity":    "critical",
		"channels":    []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	alertID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/alerts/"+alertID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPut, "/api/v1/alerts/"+alertID, map[string]any{
		"tenant_id":   tenantID,
		"name":        fmt.Sprintf("e2e-alert-upd-%d", time.Now().UnixNano()),
		"description": "updated alert rule",
		"enabled":     true,
		"filter":      map[string]any{"service_name": "e2e-test", "level": "WARN"},
		"threshold":   2,
		"window_mins": 10,
		"severity":    "warning",
		"channels":    []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/alerts/"+alertID+"/disable", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/alerts/"+alertID+"/enable", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/alerts/"+alertID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/retention/"+policyID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)
}
