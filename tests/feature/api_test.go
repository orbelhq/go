package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/orbelhq/go-framework/v2/orbeltest"

	"app/bootstrap"
)

func TestTheAPIIsHealthy(t *testing.T) {
	for _, path := range []string{"/health", "/ready"} {
		res := orbeltest.New(t, bootstrap.API).Get(path)

		if res.Status != http.StatusOK || string(res.Body) != `{"data":{"status":"ok"}}` {
			t.Errorf("GET %s = %d %s, want 200 and the status ok", path, res.Status, res.Body)
		}
	}
}

func TestEachClientMaySend60RequestsAMinute(t *testing.T) {
	limit := orbeltest.New(t, bootstrap.API).Get("/v1").Header.Get("RateLimit")

	if !strings.HasPrefix(limit, `"60-per-60s";a=59`) {
		t.Errorf("RateLimit = %s, want 59 requests left of 60", limit)
	}
}
