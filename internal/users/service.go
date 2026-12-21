package users

import (
	"context"

	"github.com/orbelhq/go-framework/store"
)

// Service is the façade of the users: the interface layer and the other packages read and change them through it
// only. An unknown id is a *store.NotFoundError, which the API answers with 404.
type Service struct {
	table *store.Table[User]
}

// NewService keeps the users in the table users of the storage: storage/data/users.json, enough to prototype
// without a database.
func NewService(storage *store.Storage) *Service {
	return &Service{table: store.NewTable[User](storage)}
}

// filter holds the fields of ListParams that select users; Sort orders them instead.
type filter struct {
	Name string `json:"name,omitempty"`
}

// List is a page of the users of that name, if any, sorted by the field of params.Sort, or by id.
func (s *Service) List(ctx context.Context, page store.PageRequest, params ListParams) (store.Page[User], error) {
	return s.table.Paginate(ctx, page, filter{Name: params.Name}, store.SortBy(params.Sort))
}

// Find is the user of the id.
func (s *Service) Find(ctx context.Context, id int) (User, error) {
	return s.table.Find(ctx, id)
}

// Create stores a user made of the params.
func (s *Service) Create(ctx context.Context, params CreateParams) (User, error) {
	return s.table.Create(ctx, params)
}

// Update changes the fields of the user that the params hold.
func (s *Service) Update(ctx context.Context, id int, params UpdateParams) (User, error) {
	return s.table.Update(ctx, id, params)
}

// Delete deletes the user of the id.
func (s *Service) Delete(ctx context.Context, id int) error {
	return s.table.Delete(ctx, id)
}
