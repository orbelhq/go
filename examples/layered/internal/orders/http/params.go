package http

import "app/internal/orders/domain"

// PlaceParams are what a request that places an order gives.
type PlaceParams struct {
	Customer string       `json:"customer" validate:"required,min=1,max=80"`
	Lines    []LineParams `json:"lines" validate:"required,min=1,max=50"`
}

// LineParams are what it orders of one product. The price of a unit is in cents.
type LineParams struct {
	Product   string `json:"product" validate:"required,min=1,max=80"`
	Quantity  int    `json:"quantity" validate:"required,min=1,max=1000"`
	UnitPrice int    `json:"unit_price" validate:"required,min=0,max=100000000"`
}

// OrderParams name an order.
type OrderParams struct {
	ID string `path:"id"`
}

func (p PlaceParams) lines() []domain.Line {
	lines := make([]domain.Line, len(p.Lines))
	for i, line := range p.Lines {
		lines[i] = domain.Line(line)
	}

	return lines
}
