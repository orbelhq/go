package http

import (
	"strconv"

	"app/internal/orders/domain"
)

// Response is the JSON of an order, its public contract, whose ETag is the version of the order.
type Response struct {
	ID       string         `json:"id"`
	Customer string         `json:"customer"`
	Lines    []LineResponse `json:"lines"`
	Status   domain.Status  `json:"status"`
	Total    int            `json:"total"`

	version int
}

// LineResponse is what the order holds of one product. The price of a unit is in cents.
type LineResponse struct {
	Product   string `json:"product"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"`
}

// NewResponse is what the API shows of an order.
func NewResponse(order domain.Order) Response {
	lines := make([]LineResponse, len(order.Lines))
	for i, line := range order.Lines {
		lines[i] = LineResponse(line)
	}

	return Response{
		ID: order.ID, Customer: order.Customer, Lines: lines, Status: order.Status, Total: order.Total(),
		version: order.Version,
	}
}

// ResourceVersion is the ETag of the order.
func (r Response) ResourceVersion() string {
	return strconv.Itoa(r.version)
}
