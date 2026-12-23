// Package seeds fills the tables for development: a file per domain. orbel db seed runs those of bootstrap/routes.go.
package seeds

import (
	"context"
	"fmt"

	"github.com/orbelhq/go-framework/v2/store"

	"app/internal/users"
)

// Users adds 20 fake users.
func Users(ctx context.Context, seeder *store.Seeder) error {
	service := users.NewService(seeder.Storage())

	return seeder.Add("users", 20, func(fake *store.Fake, n int) error {
		_, err := service.Create(ctx, users.CreateParams{Email: fmt.Sprintf("user%d@example.com", n), Name: fake.Name()})

		return err
	})
}
