// Package infrastructure keeps the users: only the façade gives their table, to the application layer.
package infrastructure

import (
	"github.com/orbelhq/go-framework/store"

	"app/internal/users/domain"
)

// NewTable is the table users of the storage: storage/data/users.json, or the SQL table users with
// STORAGE_DRIVER=database.
func NewTable(storage *store.Storage) *store.Table[domain.User] {
	return store.NewTable[domain.User](storage)
}
