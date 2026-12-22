# Assignment 1. Library loans in Go

- Name: Amir Romanov
- Group: SE-2519
- Repository: https://github.com/AmirBro0/adv-as2

## How to run

Requires Go 1.26 or later. Run from the folder containing `go.mod`:

```
go run .
go test -v ./...
```

The output of `go run .` should match `expected.txt`.

## Structure

- `catalog` holds the data and the business rules. It prints nothing.
- `main` runs the demonstration and does all console output.

`Book.LoanDays` represents the loan: 0 means available, 1 to 30 is the agreed period.

## Why both a slice and a map

The slice stores the books in arrival order, but finding an ID in it would mean scanning it. The map goes from ID to slice position, so a lookup is direct, but Go does not guarantee map iteration order. The slice is therefore used for listing and the map for finding. Books are never removed or reordered inside the catalog, so stored positions stay correct.

## Recognising a missing key

Reading an absent key from a `map[int]int` gives 0, which is also the valid position of the first book. The code uses the two-value form `pos, ok := c.index[id]` and checks `ok`, not `pos`.

## Why the deferred summary prints the final counts

`main` defers `fmt.Println("CLOSED")` first and `printSummary(&c)` second. Deferred calls run last in, first out, so the summary is printed before `CLOSED`.

Arguments are evaluated when `defer` is executed, but here the argument is a pointer to the catalog. `printSummary` calls `Books()` only when `main` returns, so it reads the final state through that pointer.

## Two additional checks

Both are automated in `catalog/extra_test.go`.

| | Check 1: invalid period on a loaned book | Check 2: second return |
|---|---|---|
| Starting state | `{ID:7 Title:Solaris LoanDays:30}` | `{ID:42 Title:Dune LoanDays:0}`, already borrowed and returned once |
| Request | `Borrow(7, 31)` | `Return(42)` |
| Expected result | `INVALID_DAYS` (the period is checked before the active loan), book unchanged | `AVAILABLE`, book unchanged |
| Actual result | `INVALID_DAYS` | `AVAILABLE` |
| Actual state afterwards | `{ID:7 Title:Solaris LoanDays:30}` | `{ID:42 Title:Dune LoanDays:0}` |

## Sources and AI assistance

- Assignment brief and the supplied starter project.
