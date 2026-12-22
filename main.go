package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	b, ok := f.Lookup(id)
	if !ok {
		return fmt.Sprintf("%d MISSING", id)
	}
	if b.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", b.ID, b.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	available, onLoan := 0, 0
	for _, b := range c.Books() {
		if b.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", available+onLoan, available, onLoan)
}

func main() {
	var c catalog.Catalog

	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	additions := []struct {
		id    int
		title string
	}{{42, "Dune"}, {7, "Solaris"}, {42, "Other"}, {0, "Dune"}}
	for _, a := range additions {
		fmt.Println("ADD", a.id, c.Add(a.id, a.title))
	}

	loans := []struct{ id, days int }{{42, 14}, {42, 7}, {7, 0}, {99, 10}, {7, 30}}
	for _, l := range loans {
		fmt.Println("BORROW", l.id, l.days, c.Borrow(l.id, l.days))
	}

	fmt.Println("RETURN", 42, c.Return(42))

	for _, b := range c.Books() {
		fmt.Println(describe(&c, b.ID))
	}
	fmt.Println(describe(&c, 99))
}
