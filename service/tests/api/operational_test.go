//go:build api_blackbox

package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestOperationalEndpoints(t *testing.T) {
	client := newAPIClient()

	t.Run("liveness", func(t *testing.T) {
		result := client.raw(t, http.MethodGet, "/livez", "", "", nil)
		assertStatus(t, result, http.StatusOK)
		var payload map[string]interface{}
		if err := json.Unmarshal(result.body, &payload); err != nil {
			t.Fatalf("decode liveness JSON: %v", err)
		}
		if payload["status"] != "alive" {
			t.Fatalf("liveness status=%v, want alive", payload["status"])
		}
	})

	t.Run("readiness", func(t *testing.T) {
		result := client.raw(t, http.MethodGet, "/readyz", "", "", nil)
		assertStatus(t, result, http.StatusOK)
		var payload struct {
			Status       string            `json:"status"`
			Dependencies map[string]string `json:"dependencies"`
		}
		if err := json.Unmarshal(result.body, &payload); err != nil {
			t.Fatalf("decode readiness JSON: %v", err)
		}
		if payload.Status != "ready" || payload.Dependencies["db"] != "ready" || payload.Dependencies["redis"] != "ready" {
			t.Fatalf("unexpected readiness payload: %#v", payload)
		}
	})

	t.Run("metrics", func(t *testing.T) {
		result := client.raw(t, http.MethodGet, "/metrics", "", "", nil)
		assertStatus(t, result, http.StatusOK)
		for _, metric := range []string{
			"wallet_http_requests_total",
			"wallet_http_request_duration_seconds",
			"wallet_db_pool_connections",
			"wallet_redis_pool",
		} {
			if !strings.Contains(string(result.body), metric) {
				t.Errorf("metrics output does not contain %q", metric)
			}
		}
	})
}
