package main

import (
	"fmt"
	"runtime/debug"

	"github.com/joydumply/go-library/internal/catalog"
)

func safeRun(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("scenario %q panicked: %v\n", name, r)
			fmt.Printf("%s\n", debug.Stack())
		}
	}()
	fn()
}

func main() {

	lib := seedLibrary()
	dune, _ := lib.Find("9780441013593")
	mag := catalog.NewMagazine("Wired", 42)

	safeRun("json", func() { demoJSON(dune) })
	safeRun("checkout", func() { demoCheckout(dune) })
	safeRun("panic", demoPanic)
	safeRun("catalog", func() { demoCatalog(lib, mag) })
	safeRun("queue", func() { demoQueue() })
	safeRun("filter", func() { demoFilter(lib) })
	safeRun("stats", func() { demoStats(lib) })
	safeRun("kinds", func() { demoKinds(dune, mag) })
	safeRun("borrow", func() { demoBorrow(lib) })
	safeRun("validation", func() { demoValidation(lib) })
}
