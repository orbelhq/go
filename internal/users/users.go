// Package users is the façade of the users:
// the routes and the other domains reach them through it only.
package users

import (
	"context"

	"github.com/orbelhq/go-framework/store"

	"app/internal/users/application"
	"app/internal/users/domain"
	"app/internal/users/infrastructure"
	"app/internal/users/interfaces"
)

type (
	// User is a user as it is stored.
	User = domain.User
	// Service reads and changes the users.
	Service = application.Service
	// CreateParams are the fields of a user to create.
	CreateParams = application.CreateParams
	// UpdateParams are the fields of a user to change: only those set change.
	UpdateParams = application.UpdateParams
	// ListParams are the filter and the sort of a list of users.
	ListParams = application.ListParams
	// Handler answers the routes of the users.
	Handler = interfaces.Handler
	// Response is the JSON of a user.
	Response = interfaces.Response
)

// Example is a user as the API shows it, for the documentation of the routes.
var Example = interfaces.Example

// Seed adds 20 fake users for orbel db seed.
func Seed(ctx context.Context, seed *store.Seeder) error {
	return application.Seed(ctx, seed)
}

// NewService is what another domain needs to use the users of the storage.
func NewService(storage *store.Storage) *Service {
	return application.NewService(infrastructure.NewTable(storage))
}

// NewHandler answers the routes with the users of the storage.
func NewHandler(storage *store.Storage) *Handler {
	return interfaces.NewHandler(NewService(storage))
}
