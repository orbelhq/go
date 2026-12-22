// Package seeds fills the tables for development: a file per domain. orbel db seed runs those of routes/api.go.
package seeds

import (
	"context"
	"fmt"

	"github.com/orbelhq/go-framework/store"

	"app/internal/users"
)

// Users adds 20 fake users.
func Users(ctx context.Context, seed *store.Seeder) error {
	return seed.Table(ctx, "users", 20, fakeUser)
}

// fakeUser is the n-th fake user, with an email of its own.
func fakeUser(fake *store.Fake, n int) any {
	return users.CreateParams{Email: fmt.Sprintf("user%d@example.com", n), Name: fake.Name()}
}
