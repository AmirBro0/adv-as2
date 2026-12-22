package catalog_test

import (
	"example.com/assignment1/catalog"
	"testing"
)

func TestAddAndLookup(t *testing.T) {
	var c catalog.Catalog
	if !c.Add(42, "Dune") || c.Add(42, "Other") {
		t.Fatal("add 42 once and reject its duplicate")
	}
	b, ok := c.Lookup(42)
	if !ok || b != (catalog.Book{ID: 42, Title: "Dune"}) {
		t.Fatalf("first record changed or missing: %v %v", b, ok)
	}
	if b, ok := c.Lookup(99); ok || b != (catalog.Book{}) {
		t.Fatalf("lookup miss returned %v %v", b, ok)
	}
}

func TestPeriod(t *testing.T) {
	for _, tc := range []struct {
		days int
		want bool
	}{{-1, false}, {0, false}, {1, true}, {14, true}, {30, true}, {31, false}} {
		if catalog.ValidPeriod(tc.days) != tc.want {
			t.Errorf("ValidPeriod(%d) should be %v", tc.days, tc.want)
		}
	}
}

func TestLoanCycle(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	if got := c.Borrow(7, 30); got != "OK" {
		t.Fatalf("first loan: %s", got)
	}
	if got := c.Borrow(7, 14); got != "ON_LOAN" {
		t.Fatalf("repeat loan: %s", got)
	}
	if b, ok := c.Lookup(7); !ok || b.LoanDays != 30 {
		t.Fatal("the first loan must remain active for 30 days")
	}
	if got := c.Return(7); got != "OK" {
		t.Fatalf("return: %s", got)
	}
	if b, ok := c.Lookup(7); !ok || b.LoanDays != 0 {
		t.Fatal("returned book should be available")
	}
}

func TestOrderAndCopy(t *testing.T) {
	var c catalog.Catalog
	c.Add(42, "Dune")
	c.Add(7, "Solaris")
	view := c.Books()
	if len(view) != 2 || view[0].ID != 42 || view[1].ID != 7 {
		t.Fatal("expected 42, then 7")
	}
	view[0].Title = "Edited"
	if b, _ := c.Lookup(42); b.Title != "Dune" {
		t.Fatal("Books exposed internal data")
	}
}
