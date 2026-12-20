// Package users holds everything about users: the model, its params, its response and the handler of its routes.
package users

// User is a user as it is stored. The API shows it as a Response, its public contract.
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
