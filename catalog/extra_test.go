package catalog_test

import (
	"testing"

	"example.com/assignment1/catalog"
)

var _ catalog.Finder = (*catalog.Catalog)(nil)

func TestInvalidPeriodOnLoanedBook(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	c.Borrow(7, 30)
	got := c.Borrow(7, 31)
	b, _ := c.Lookup(7)
	t.Logf("Borrow(7, 31) = %s, state afterwards %+v", got, b)
	if got != "INVALID_DAYS" || b.LoanDays != 30 {
		t.Fatal("want INVALID_DAYS and an unchanged 30-day loan")
	}
}

func TestSecondReturnThenBorrowAgain(t *testing.T) {
	var c catalog.Catalog
	c.Add(42, "Dune")
	c.Borrow(42, 14)
	c.Return(42)
	got := c.Return(42)
	b, _ := c.Lookup(42)
	t.Logf("second Return(42) = %s, state afterwards %+v", got, b)
	if got != "AVAILABLE" || b.LoanDays != 0 {
		t.Fatal("want AVAILABLE and a book still on the shelf")
	}
	if got := c.Borrow(42, 1); got != "OK" {
		t.Fatalf("borrow again: %s", got)
	}
}

func TestEmptyCatalogAndRejectedAdds(t *testing.T) {
	var c catalog.Catalog
	if len(c.Books()) != 0 || c.Borrow(1, 0) != "MISSING" || c.Return(1) != "MISSING" {
		t.Fatal("zero-value catalog should be empty and usable")
	}
	if c.Add(-1, "Dune") || c.Add(1, "") || len(c.Books()) != 0 {
		t.Fatal("invalid books must be rejected")
	}
	if !c.Add(0, "Dune") || !c.Add(1, "Dune") {
		t.Fatal("ID 0 and shared titles are valid")
	}
	if b, ok := c.Lookup(0); !ok || b.Title != "Dune" {
		t.Fatal("book at position 0 not found")
	}
}
