package http

import (
	"strconv"

	"app/internal/orders/domain"
)

// Response is the JSON of an order, its public contract, whose ETag is the version of the order.
type Response struct {
	ID       string        `json:"id"`
	Customer string        `json:"customer"`
	Lines    []domain.Line `json:"lines"`
	Status   domain.Status `json:"status"`
	Total    int           `json:"total"`

	version int
}

// NewResponse is what the API shows of an order.
func NewResponse(order domain.Order) Response {
	return Response{
		ID: order.ID, Customer: order.Customer, Lines: order.Lines, Status: order.Status, Total: order.Total(),
		version: order.Version,
	}
}

// ResourceVersion is the ETag of the order.
func (r Response) ResourceVersion() string {
	return strconv.Itoa(r.version)
}
