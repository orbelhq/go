// Package application is the use cases of the users. It knows nothing of HTTP.
package application

import (
	"context"

	"github.com/orbelhq/go-framework/store"

	"app/internal/users/domain"
)

// Service holds the use cases of the users, one per method.
// An unknown id is a *store.NotFoundError, which the API answers with 404.
type Service struct {
	table *store.Table[domain.User]
}

// NewService reads and changes the users of the table.
func NewService(table *store.Table[domain.User]) *Service {
	return &Service{table: table}
}

// filter holds the fields of ListParams that select users; Sort orders them instead.
type filter struct {
	Name string `json:"name,omitempty"`
}

// List is a page of the users of that name, if any, sorted by the field of params.Sort, or by id.
func (s *Service) List(
	ctx context.Context, page store.PageRequest, params ListParams,
) (store.Page[domain.User], error) {
	return s.table.Paginate(ctx, page, filter{Name: params.Name}, store.SortBy(params.Sort))
}

// Find is the user of the id.
func (s *Service) Find(ctx context.Context, id int) (domain.User, error) {
	return s.table.Find(ctx, id)
}

// Create stores a user made of the params.
func (s *Service) Create(ctx context.Context, params CreateParams) (domain.User, error) {
	return s.table.Create(ctx, params)
}

// Update changes the fields of the user that the params hold.
func (s *Service) Update(ctx context.Context, id int, params UpdateParams) (domain.User, error) {
	return s.table.Update(ctx, id, params)
}

// Delete deletes the user of the id.
func (s *Service) Delete(ctx context.Context, id int) error {
	return s.table.Delete(ctx, id)
}
