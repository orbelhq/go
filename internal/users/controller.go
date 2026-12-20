package users

import (
	orbel "github.com/orbelhq/go-framework"
	"github.com/orbelhq/go-framework/data"
)

// Controller holds one action per route of routes/v1.go. An unknown id answers 404 by itself.
type Controller struct {
	users *data.Repository[User]
}

// NewController stores the users in storage/data/users.json: enough to prototype without a database.
func NewController(app *orbel.App) *Controller {
	return &Controller{users: data.NewRepository[User](app.Storage)}
}

// Index answers GET /v1/users: the users, 20 per page (?page=2), filtered and sorted (?name=Ada&sort=-id).
func (c *Controller) Index(r *orbel.Request) (any, error) {
	users, err := c.users.Paginate(r.Page(), r.Input())

	return orbel.Collection(users, Resource), err
}

// Show answers GET /v1/users/1: one user.
func (c *Controller) Show(r *orbel.Request) (any, error) {
	user, err := c.users.Get(r.ID())

	return Resource(user), err
}

// Store answers POST /v1/users: creates a user from the validated body, answers 201 with its Location.
func (c *Controller) Store(r *orbel.Request) (any, error) {
	user, err := c.users.Create(r.Input())

	return Resource(user), err
}

// Update answers PATCH /v1/users/1: changes the fields sent.
func (c *Controller) Update(r *orbel.Request) (any, error) {
	user, err := c.users.Update(r.ID(), r.Input())

	return Resource(user), err
}

// Destroy answers DELETE /v1/users/1: deletes the user, answers 204.
func (c *Controller) Destroy(r *orbel.Request) (any, error) {
	return nil, c.users.Delete(r.ID())
}
