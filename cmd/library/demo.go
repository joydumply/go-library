package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/joydumply/go-library/internal/catalog"
	"github.com/joydumply/go-library/internal/collections"
)

func seedLibrary() *catalog.Library {
	lib := catalog.New()

	dune := catalog.NewBook("Dune", "9780441013593", 1965,
		catalog.Author{FirstName: "Frank", LastName: "Herbert", Country: "USA"})

	crime := catalog.NewBook("Crime and Punishment", "9780143058144", 1866,
		catalog.Author{FirstName: "Fyodor", LastName: "Dostoevsky", Country: "Russia"})

	orwell := catalog.NewBook("1984", "9780451524935", 1949,
		catalog.Author{FirstName: "George", LastName: "Orwell", Country: "UK"})

	gopl := catalog.NewBook("The Go Programming Language", "9780134190440", 2015,
		catalog.Author{FirstName: "Alan", LastName: "Donovan", Country: "USA"})

	master := catalog.NewBook("The Master and Margarita", "9780141180144", 1967,
		catalog.Author{FirstName: "Mikhail", LastName: "Bulgakov", Country: "Russia"})

	kobzar := catalog.NewBook("Kobzar", "9789660353005", 1840,
		catalog.Author{FirstName: "Taras", LastName: "Shevchenko", Country: "Ukraine"})
	kobzar.Notes = "First edition reprint"

	for _, b := range []*catalog.Book{dune, crime, orwell, gopl, master, kobzar} {
		if err := lib.AddBook(b); err != nil {
			panic(err)
		}
	}

	_ = orwell.CheckOut()
	_ = master.CheckOut()

	return lib
}

func demoJSON(b *catalog.Book) {
	fmt.Println("== json ==")
	j, err := json.MarshalIndent(b, "", " ")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(j))
}

func demoCheckout(b *catalog.Book) {
	fmt.Println("== checkout ==")
	b.PrintStatus()
	if err := b.CheckOut(); err != nil {
		fmt.Println(err)
	}
	b.PrintStatus()
	if err := b.CheckOut(); err != nil {
		fmt.Println(err)
	}
	b.Return()
	b.PrintStatus()
}

func demoCatalog(lib *catalog.Library, mag *catalog.Magazine) {
	fmt.Println("== catalog ==")
	books := lib.Books()

	items := make([]catalog.Item, 0, len(books)+1)
	for _, b := range books {
		items = append(items, b)
	}
	items = append(items, mag)

	catalog.PrintCatalog(items)
}

func demoQueue() {
	fmt.Println("== queue ==")
	q := collections.Queue[string]{}
	q.Enqueue("Nik")
	q.Enqueue("Vlad")
	q.Enqueue("Vitos")

	for {
		name, ok := q.Dequeue()
		if !ok {
			break
		}
		fmt.Println(name)
	}
	fmt.Println("queue is empty, len:", q.Len())
}

func demoFilter(lib *catalog.Library) {
	fmt.Println("== filter ==")
	available := collections.Filter(lib.Books(), func(b *catalog.Book) bool {
		return b.IsAvailable()
	})

	for _, b := range available {
		fmt.Println(b.Describe())
	}
}

func demoStats(l *catalog.Library) {
	fmt.Println("== stats ==")
	t, a := l.Stats()
	fmt.Printf("total: %d, available: %d\n", t, a)

	fmt.Println(l.CountByDecade())

	for _, b := range l.Books() {
		fmt.Printf("%q is %s\n", b.Title, b.AgeCategory())
	}
}

func demoKinds(b *catalog.Book, mag *catalog.Magazine) {
	fmt.Println("== kinds ==")
	fmt.Println(catalog.Kind(*b))
	fmt.Println(catalog.Kind(b))
	fmt.Println(catalog.Kind(mag))
	fmt.Println(catalog.Kind(42))
}

func demoBorrow(lib *catalog.Library) {
	fmt.Println("== borrow ==")
	const dune = "9780441013593"
	waitlist := collections.Queue[string]{}

	for _, reader := range []string{"Nik", "Anna", "Vlad"} {
		err := lib.Borrow(dune, reader)
		switch {
		case err == nil:
			fmt.Println(reader, "borrowed Dune")
		case errors.Is(err, catalog.ErrNotAvailable):
			waitlist.Enqueue(reader)
			fmt.Println(reader, "is waiting for Dune")
		default:
			fmt.Println("error", err)
		}
	}

	if err := lib.Borrow("000000", "Nik"); errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("no such book: ", err)
	}

	for range 4 {
		if err := lib.Return(dune); err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("Dune returned")

		if next, ok := waitlist.Dequeue(); ok {
			if err := lib.Borrow(dune, next); err == nil {
				fmt.Println(next, "borrowed Dune")
			}
		}
	}
}

func demoValidation(lib *catalog.Library) {
	fmt.Println("== validation ==")
	bad := catalog.NewBook("", "12-3", 3000, catalog.Author{})

	err := lib.AddBook(bad)
	fmt.Println(err)

	if ve, ok := errors.AsType[*catalog.ValidationError](err); ok {
		fmt.Println("first invalid field:", ve.Field)
	}
}

func demoPanic() {
	var lib *catalog.Library // no constructor: nil pointer
	lib.Borrow("9780441013593", "Nik")
}
