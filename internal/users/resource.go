package users

import orbel "github.com/orbelhq/go-framework"

// Resource is the JSON shape of a user.
func Resource(user User) orbel.JSON {
	return orbel.JSON{
		"id":    user.ID,
		"email": user.Email,
		"name":  user.Name,
	}
}

// Example is a user as the API shows it, for the documentation of the routes.
var Example = Resource(User{ID: 1, Email: "ada@example.com", Name: "Ada Lovelace"})
