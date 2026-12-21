# Assignment 1. Library loans in Go

## Student notes

### Student information

- Name: Alisher Kairov
- Group: SE-2519
- Repository link: https://github.com/jostartir/assignment1AP1

### How to run the program

Make sure you have Go 1.26 or later installed.
Open the terminal in the project folder containing go.mod.

To run the program:
`go run .`

To run all tests:
`go test -v ./...`

### Why the slice and the map serve different purposes

The slice stores books in the order they were added. Each book has an ID, a title and loan days.

The map stores the book ID as a key and its index in the slice as a value. It helps us find books quickly.

We need both because a map does not guarantee the order of books during iteration.

### How you distinguish a missing ID from position zero

If a book ID does not exist in the map, Go returns 0 and false. However, 0 can also be a valid index of the first book in the slice.

That is why I use the boolean variable exists to check if the book ID exists in the map.

### Which two calls you defer, when their arguments are evaluated and why the summary reflects the final state

I use two deferred calls: fmt.Println("CLOSED") and printSummary(&c).

Deferred calls run when the main function finishes.
They execute in reverse order (LIFO), so printSummary runs first and CLOSED is printed last.

The arguments are evaluated immediately. I pass a pointer to the catalog using &c, so printSummary reads the final state of the catalog when it runs.

### Two additional checks with inputs, expected results and observed results

#### Test 1. Returning an already returned book

Starting state: Book 42 (Dune) is available.

Request: Return(42)

Expected result: AVAILABLE

Actual result: AVAILABLE

Final state: Book 42 is still available. LoanDays is 0.

#### Test 2. Invalid loan period for a borrowed book

Starting state: Book 7 (Solaris) is on loan for 30 days.

Request: Borrow(7, 31)

Expected result: INVALID_DAYS

Actual result: INVALID_DAYS

Final state: Book 7 is still on loan for 30 days.

### Sources used and a written acknowledgement of any AI assistance

I used two lectures provided by my teacher. I used ChatGPT to find errors. I verified my program by comparing its output with the expected output in the assignment
and running the provided tests.
