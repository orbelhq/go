package users

import (
	"context"
	"fmt"

	"github.com/orbelhq/go-framework/data"
)

// Seed adds 20 fake users for orbel db:seed.
func Seed(ctx context.Context, seed *data.Seeder) {
	seed.Table(ctx, "users", 20, func(fake *data.Fake, n int) any {
		return CreateParams{Email: fmt.Sprintf("user%d@example.com", n), Name: fake.Name()}
	})
}
