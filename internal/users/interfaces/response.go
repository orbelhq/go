package interfaces

import "app/internal/users/domain"

// Response is the JSON of a user: the public contract of the API.
type Response struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// NewResponse is the response of a user. A conversion works while both types have the same fields: once the
// response hides or adds one, fill it field by field.
func NewResponse(user domain.User) Response {
	return Response(user)
}

// Example is a user as the API shows it, for the documentation of the routes.
var Example = Response{ID: 1, Email: "ada@example.com", Name: "Ada Lovelace"}
