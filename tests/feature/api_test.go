package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/orbelhq/go-framework/v2/orbeltest"

	orbel "github.com/orbelhq/go-framework/v2"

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

func TestEveryRouteBelongsToAVersion(t *testing.T) {
	declared := slices.Collect(orbeltest.New(t, bootstrap.API).App().Endpoints())

	if slices.ContainsFunc(declared, func(route *orbel.Route) bool { return route.Version == 0 }) {
		t.Errorf("routes = %v, want each of them in a version", declared)
	}
}
