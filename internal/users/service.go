// Package users is the domain of the users: routes, use cases and model.
package users

import (
	"context"

	"github.com/orbelhq/go-framework/v2/store"
)

// Service reads and changes the users. Every other domain goes through it.
// An unknown id is a *domain.NotFoundError, which the API answers with 404, and an email already used a
// *domain.TakenError, answered with 422.
type Service struct {
	table *store.Table[User]
}

// NewService reads and changes the users of the storage.
func NewService(storage *store.Storage) *Service {
	return &Service{table: store.NewTable[User](storage)}
}

// filter holds the fields of ListParams that select users.
type filter struct {
	Name string `json:"name,omitempty"`
}

// List is a page of the users.
func (s *Service) List(ctx context.Context, page store.PageRequest, in ListParams) (store.Page[User], error) {
	return s.table.Paginate(ctx, page, filter{Name: in.Name}, store.SortBy(in.Sort))
}

// Find is a user, by its id.
func (s *Service) Find(ctx context.Context, id int) (User, error) {
	return s.table.Find(ctx, id)
}

// Create stores a user, active.
func (s *Service) Create(ctx context.Context, in CreateParams) (User, error) {
	return s.table.Create(ctx, User{Email: in.Email, Name: in.Name, Active: true})
}

// Update changes the fields given, once the checks accept what is stored.
func (s *Service) Update(ctx context.Context, in UpdateParams, checks ...store.Check[User]) (User, error) {
	return s.table.Update(ctx, in.ID, in, checks...)
}

// Delete deletes the user, once the checks accept what is stored.
func (s *Service) Delete(ctx context.Context, id int, checks ...store.Check[User]) error {
	return s.table.Delete(ctx, id, checks...)
}

// Deactivate deactivates the user in one step: of two requests at once, the second is refused.
func (s *Service) Deactivate(ctx context.Context, id int) (User, error) {
	return s.table.Change(ctx, id, (*User).Deactivate)
}
