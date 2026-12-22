package application

import (
	"context"
	"fmt"

	"github.com/orbelhq/go-framework/store"
)

// Seed adds 20 fake users for orbel db seed.
func Seed(ctx context.Context, seed *store.Seeder) error {
	return seed.Table(ctx, "users", 20, fakeUser)
}

// fakeUser is the n-th fake user, with an email of its own.
func fakeUser(fake *store.Fake, n int) any {
	return CreateParams{Email: fmt.Sprintf("user%d@example.com", n), Name: fake.Name()}
}
