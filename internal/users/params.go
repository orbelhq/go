package users

// ListParams are how a list of users is filtered and sorted: ?name=Ada&sort=-id.
type ListParams struct {
	Name string `query:"name"`
	Sort string `query:"sort" validate:"oneof=id -id name -name"`
}

// ShowParams name a user.
type ShowParams struct {
	ID int `path:"id"`
}

// CreateParams are what a request that creates a user gives.
type CreateParams struct {
	Email string `json:"email" validate:"required,email,lowercase,max=254"`
	Name  string `json:"name" validate:"required,min=1,max=80"`
}

// UpdateParams are what a change of a user gives: only the fields sent change.
type UpdateParams struct {
	ID int `path:"id"`

	Email *string `json:"email,omitempty" validate:"email,lowercase,max=254"`
	Name  *string `json:"name,omitempty" validate:"min=1,max=80"`
}
