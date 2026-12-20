package users

import (
	orbel "github.com/orbelhq/go-framework"
	"github.com/orbelhq/go-framework/data"
)

// Handler answers the routes of users in routes/users.go. An unknown id answers 404 by itself.
type Handler struct {
	users *data.Store[User]
}

// NewHandler keeps the users in the table users of the storage: storage/data/users.json, enough to prototype
// without a database.
func NewHandler(storage *data.Storage) *Handler {
	return &Handler{users: data.NewStore[User](storage)}
}

// List answers GET /v1/users: the users, 20 per page (?page=2), filtered and sorted (?name=Ada&sort=-id).
func (h *Handler) List(r *orbel.Request) (any, error) {
	users, err := h.users.Paginate(r.Context(), r.Page(), orbel.Input[ListParams](r))

	return data.MapPage(users, NewResponse), err
}

// Get answers GET /v1/users/1: one user.
func (h *Handler) Get(r *orbel.Request) (any, error) {
	user, err := h.users.Get(r.Context(), r.ID())

	return NewResponse(user), err
}

// Create answers POST /v1/users: creates a user from the validated body, answers 201 with its Location.
func (h *Handler) Create(r *orbel.Request) (any, error) {
	user, err := h.users.Create(r.Context(), orbel.Input[CreateParams](r))

	return NewResponse(user), err
}

// Update answers PATCH /v1/users/1: changes the fields sent.
func (h *Handler) Update(r *orbel.Request) (any, error) {
	user, err := h.users.Update(r.Context(), r.ID(), orbel.Input[UpdateParams](r))

	return NewResponse(user), err
}

// Delete answers DELETE /v1/users/1: deletes the user, answers 204.
func (h *Handler) Delete(r *orbel.Request) (any, error) {
	return nil, h.users.Delete(r.Context(), r.ID())
}
