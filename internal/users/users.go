// Package users is the façade of the users:
// the routes and the other domains reach them through it only.
package users

import (
	orbel "github.com/orbelhq/go-framework"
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
	// Response is the JSON of a user.
	Response = interfaces.Response
)

// NewService is what another domain needs to use the users of the storage.
func NewService(storage *store.Storage) *Service {
	return application.NewService(infrastructure.NewTable(storage))
}

// Routes declares the routes of the users: routes/api.go lists them in a version.
func Routes(r *orbel.Router, app *orbel.App) {
	interfaces.NewHandler(NewService(app.Storage())).Routes(r)
}
