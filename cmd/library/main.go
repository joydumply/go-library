package main

import (
	"github.com/joydumply/go-library/internal/catalog"
)

func main() {

	lib := seedLibrary()
	dune, _ := lib.Find("9780441013593")
	mag := catalog.NewMagazine("Wired", 42)

	demoJSON(dune)
	demoCheckout(dune)
	demoCatalog(lib, mag)
	demoQueue()
	demoFilter(lib)
	demoStats(lib)
	demoKinds(dune, mag)
	demoBorrow(lib)
	demoValidation(lib)
}
