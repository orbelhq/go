// Package domain is the model of the users: it uses no other layer.
package domain

// User is a user as it is stored. The API shows it as an interfaces.Response, its public contract.
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
