// Package seeds fills the tables for development: a file per domain.
package seeds

import (
	"context"

	"github.com/orbelhq/go-framework/v2/store"
)

// All runs every seed, in order, for orbel db seed: the rows of a domain come after those that they name.
func All(ctx context.Context, seeder *store.Seeder) error {
	return Users(ctx, seeder)
}
