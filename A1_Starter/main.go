package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	book, exists := f.Lookup(id)
	if !exists {
		return fmt.Sprintf("%d MISSING", id)
	}
	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", id, book.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", id, book.Title, book.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	books := c.Books()
	total := len(books)
	var available int
	var onloan int
	for _, b := range books {
		if b.LoanDays == 0 {
			available++
		} else {
			onloan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", total, available, onloan)
}

func main() {
	var c catalog.Catalog
	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	fmt.Println("ADD 42", c.Add(42, "Dune"))
	fmt.Println("ADD 7", c.Add(7, "Solaris"))
	fmt.Println("ADD 42", c.Add(42, "Other"))
	fmt.Println("ADD 0", c.Add(0, "Dune"))

	type Request struct {
		id   int
		days int
	}
	requests := []Request{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}
	for _, b := range requests {
		fmt.Printf("BORROW %d %d %s\n", b.id, b.days, c.Borrow(b.id, b.days))
	}
	fmt.Println("RETURN 42", c.Return(42))
	for _, b := range c.Books() {
		fmt.Println(describe(&c, b.ID))
	}
	fmt.Println(describe(&c, 99))
}
