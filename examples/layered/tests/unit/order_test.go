package unit_test

import (
	"errors"
	"testing"

	"app/internal/orders/domain"
)

// placed is a new order of two lines.
func placed() domain.Order {
	return domain.Place("Ada", []domain.Line{
		{Product: "Lamp", Quantity: 2, UnitPrice: 3550},
		{Product: "Desk", Quantity: 1, UnitPrice: 12000},
	})
}

func TestAnOrderCostsTheSumOfItsLines(t *testing.T) {
	order := placed()

	if total := order.Total(); total != 19100 {
		t.Errorf("Total = %d, want 19100", total)
	}
}

func TestARuleGivesTheNextVersion(t *testing.T) {
	order := placed()

	if err := order.Pay(); err != nil || order.Status != domain.Paid || order.Version != 2 {
		t.Errorf("Pay = %v, %+v, want the version 2, paid", err, order)
	}
}

func TestAClosedOrderChangesNoMore(t *testing.T) {
	order := placed()
	if err := order.Cancel(); err != nil {
		t.Fatal(err)
	}

	if err := order.Pay(); err == nil || err.Error() != "The order is already cancelled." || order.Version != 2 {
		t.Errorf("Pay = %v, %+v, want a refusal and the version 2", err, order)
	}
}

func TestAnOrderIsExpectedInTheVersionThatWasSeen(t *testing.T) {
	order := placed()

	for seen, isStale := range map[*int]bool{nil: false, new(1): false, new(2): true} {
		if err := order.Expect(seen); errors.Is(err, domain.ErrStale) != isStale {
			t.Errorf("Expect(%v) = %v on the version 1, want stale: %v", seen, err, isStale)
		}
	}
}
