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
