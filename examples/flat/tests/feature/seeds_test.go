package feature_test

import (
	"testing"

	"github.com/orbelhq/go-framework/v2/orbeltest"

	"app/bootstrap"
)

func TestTheSeedsAdd20UsersOnce(t *testing.T) {
	app := orbeltest.New(t, bootstrap.API).App()

	if counts, err := app.Seed(t.Context()); err != nil || counts["users"] != 20 {
		t.Errorf("Seed = %v, %v, want 20 users", counts, err)
	}

	if _, err := app.Seed(t.Context()); err == nil {
		t.Error("Seed twice = nil, want the email already taken")
	}
}
