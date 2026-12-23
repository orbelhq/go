package users

// Response is the JSON of a user, its public contract. A stored field that is not here is never sent.
type Response struct {
	ID     int    `json:"id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// NewResponse is what the API shows of a user. The conversion holds while both types have the same fields: once the
// response hides or adds one, fill it field by field.
func NewResponse(user User) Response {
	return Response(user)
}
