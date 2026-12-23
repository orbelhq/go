package users

import "github.com/orbelhq/go-framework/v2/domain"

// User is a user as it is stored. The API shows it as a Response, its public contract.
type User struct {
	ID     int    `json:"id"`
	Email  string `json:"email" store:"unique"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// Deactivate makes the user inactive. A user is deactivated once: the API answers 409 to the second time.
func (u *User) Deactivate() error {
	if !u.Active {
		return domain.Refused("The user is already deactivated.")
	}

	u.Active = false

	return nil
}
