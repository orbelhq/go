// Package interfaces answers the routes of the users: the typed handlers and the JSON they give.
// It is in the plural since interface is a keyword of Go.
package interfaces

import (
	orbel "github.com/orbelhq/go-framework"
	"github.com/orbelhq/go-framework/store"

	"app/internal/users/application"
)

// Handler answers the routes of users. An unknown id answers 404 by itself.
type Handler struct {
	service *application.Service
}

// NewHandler answers with the users of the service.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// List answers GET /v1/users: the users, 20 per page (?page=2), filtered and sorted (?name=Ada&sort=-id).
func (h *Handler) List(r *orbel.Request, params application.ListParams) (store.Page[Response], error) {
	page, err := h.service.List(r.Context(), r.Page(), params)

	return store.MapPage(page, NewResponse), err
}

// Get answers GET /v1/users/1: one user.
func (h *Handler) Get(r *orbel.Request, _ orbel.None) (Response, error) {
	user, err := h.service.Find(r.Context(), r.ID())

	return NewResponse(user), err
}

// Create answers POST /v1/users: creates a user from the validated body, answers 201 with its Location.
func (h *Handler) Create(r *orbel.Request, params application.CreateParams) (*orbel.Response, error) {
	user, err := h.service.Create(r.Context(), params)
	if err != nil {
		return nil, err
	}

	return orbel.Created(r.Location(user.ID), NewResponse(user)), nil
}

// Update answers PATCH /v1/users/1: changes the fields sent, unless If-Match names another version.
func (h *Handler) Update(r *orbel.Request, params application.UpdateParams) (Response, error) {
	if err := h.unchanged(r); err != nil {
		return Response{}, err
	}

	user, err := h.service.Update(r.Context(), r.ID(), params)

	return NewResponse(user), err
}

// Delete answers DELETE /v1/users/1: deletes the user, answers 204.
func (h *Handler) Delete(r *orbel.Request, _ orbel.None) (orbel.None, error) {
	if err := h.unchanged(r); err != nil {
		return orbel.None{}, err
	}

	return orbel.None{}, h.service.Delete(r.Context(), r.ID())
}

// unchanged answers 412 when the If-Match of the request does not name the user as GET answers it now.
func (h *Handler) unchanged(r *orbel.Request) error {
	user, err := h.service.Find(r.Context(), r.ID())
	if err != nil {
		return err
	}

	return r.CheckPrecondition(NewResponse(user))
}
