package application

// ListParams is the query of GET /v1/users: ?name=Ada&sort=-id.
type ListParams struct {
	Name string `json:"name,omitempty"`
	Sort string `json:"sort,omitempty" validate:"oneof=id -id name -name"`
}

// CreateParams is the body of POST /v1/users.
type CreateParams struct {
	Email string `json:"email" validate:"required,email,lowercase,max=254,unique=users"`
	Name  string `json:"name" validate:"required,max=80"`
}

// UpdateParams is the body of PATCH /v1/users/1: only the fields sent change.
type UpdateParams struct {
	Email *string `json:"email,omitempty" validate:"email,lowercase,max=254,unique=users"`
	Name  *string `json:"name,omitempty" validate:"min=1,max=80"`
}
