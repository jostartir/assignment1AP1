package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	books []Book
	byID  map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	if id < 0 {
		return false
	}
	if title == "" {
		return false
	}
	if c.byID == nil {
		c.byID = make(map[int]int)
	}
	if _, exists := c.byID[id]; exists {
		return false
	}
	c.byID[id] = len(c.books)
	c.books = append(c.books, Book{ID: id, Title: title, LoanDays: 0})

	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	index, exists := c.byID[id]
	if !exists {
		return Book{}, false
	}
	return c.books[index], true

}

func (c *Catalog) Books() []Book {
	copybooks := make([]Book, len(c.books))
	copy(copybooks, c.books)
	return copybooks
}

func ValidPeriod(days int) bool {
	return days >= 1 && days <= 30
}

func (c *Catalog) Borrow(id, days int) string {
	index, exists := c.byID[id]
	if !exists {
		return "MISSING"
	}
	if !ValidPeriod(days) {
		return "INVALID_DAYS"
	}
	if c.books[index].LoanDays != 0 {
		return "ON_LOAN"
	}
	c.books[index].LoanDays = days

	return "OK"
}

func (c *Catalog) Return(id int) string {
	index, exists := c.byID[id]
	if !exists {
		return "MISSING"
	}
	if c.books[index].LoanDays == 0 {
		return "AVAILABLE"
	} else {
		c.books[index].LoanDays = 0
		return "OK"
	}
}
