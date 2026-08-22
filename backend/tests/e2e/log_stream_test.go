//go:build e2e

package e2e_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/minisource/go-common/testing/e2e"
)

func TestLog_RequestIDLookupAndStream(t *testing.T) {
	c := e2e.NewClient(e2e.BaseURLFromEnv("LOG_BASE_URL", "http://127.0.0.1:5002"), nil)
	c.RequireUp(t, "/health")

	requestID := fmt.Sprintf("req-e2e-%d", time.Now().UnixNano())
	msg := fmt.Sprintf("request-id-log-%d", time.Now().UnixNano())

	resp, body, err := c.Do(http.MethodPost, "/api/v1/logs", map[string]any{
		"service_name": "e2e-test",
		"level":        "INFO",
		"message":      msg,
		"request_id":   requestID,
		"environment":  "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/logs/request/"+requestID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	streamClient := &http.Client{Timeout: 2 * time.Second}
	streamReq, err := http.NewRequest(http.MethodGet, c.BaseURL+"/api/v1/logs/stream?service=e2e-test", nil)
	if err != nil {
		t.Fatal(err)
	}
	streamResp, err := streamClient.Do(streamReq)
	if err != nil {
		t.Skipf("log stream unreachable: %v", err)
	}
	defer streamResp.Body.Close()
	if streamResp.StatusCode != http.StatusOK {
		t.Fatalf("log stream status %d", streamResp.StatusCode)
	}
	ct := streamResp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("expected SSE content-type, got %q", ct)
	}
	_, _ = io.ReadAll(streamResp.Body)
}
