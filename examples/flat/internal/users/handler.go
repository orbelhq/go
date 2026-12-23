package users

import (
	orbel "github.com/orbelhq/go-framework/v2"
	"github.com/orbelhq/go-framework/v2/store"
)

// Handler answers the routes of the users. An unknown id answers 404 by itself.
type Handler struct {
	service *Service
}

// NewHandler answers with the users of the service.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List answers a page of the users, filtered and sorted: ?page=2&name=Ada&sort=-id.
func (h *Handler) List(r *orbel.Request, in ListParams) (store.Page[Response], error) {
	page, err := h.service.List(r.Context(), r.Page(), in)

	return store.MapPage(page, NewResponse), err
}

// Show answers a user.
func (h *Handler) Show(r *orbel.Request, in ShowParams) (Response, error) {
	user, err := h.service.Find(r.Context(), in.ID)

	return NewResponse(user), err
}

// Create creates a user, and answers 201 with its location.
func (h *Handler) Create(r *orbel.Request, in CreateParams) (orbel.Created[Response], error) {
	user, err := h.service.Create(r.Context(), in)

	return orbel.Created[Response]{Body: NewResponse(user)}, err
}

// Update changes the fields sent, unless If-Match names another version of the user.
func (h *Handler) Update(r *orbel.Request, in UpdateParams) (Response, error) {
	user, err := h.service.Update(r.Context(), in, orbel.Precondition(r, NewResponse))

	return NewResponse(user), err
}

// Delete deletes a user, unless If-Match names another version of it.
func (h *Handler) Delete(r *orbel.Request, in ShowParams) (orbel.None, error) {
	return orbel.None{}, h.service.Delete(r.Context(), in.ID, orbel.Precondition(r, NewResponse))
}

// Deactivate deactivates a user, once: the second time answers 409.
func (h *Handler) Deactivate(r *orbel.Request, in ShowParams) (Response, error) {
	user, err := h.service.Deactivate(r.Context(), in.ID)

	return NewResponse(user), err
}
