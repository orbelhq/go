// Package users is the application layer of the users: the model, the params of its changes, its seed, and Service,
// the façade through which every other package reads and changes them.
package users

// User is a user as it is stored. The API shows it as a usersapi.Response, its public contract.
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
