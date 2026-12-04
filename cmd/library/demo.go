package main

import (
	"encoding/json"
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
		lib.Add(b)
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
