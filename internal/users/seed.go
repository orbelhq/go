package users

import (
	"fmt"

	"github.com/orbelhq/go-framework/data"
)

// Seed adds 20 fake users for orbel db:seed.
func Seed(seed *data.Seeder) {
	seed.Table("users", 20, func(fake *data.Fake, n int) data.Row {
		return data.Row{"name": fake.Name(), "email": fmt.Sprintf("user%d@example.com", n)}
	})
}
