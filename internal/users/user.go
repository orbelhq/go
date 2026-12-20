// Package users holds everything about users: the model, its resource and the actions of its routes.
package users

// User is a user. Its JSON shape is Resource, the public contract of the API.
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
