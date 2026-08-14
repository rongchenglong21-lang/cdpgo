package main

import (
	"fmt"
	"log"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/page"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

func main() {
	handle, err := browser.Launch(browser.WithHeadless(true))
	if err != nil {
		log.Fatal(err)
	}
	defer handle.Close()

	b, err := handle.Attach()
	if err != nil {
		log.Fatal(err)
	}
	defer b.Close()

	t, err := tab.Open(b, "https://example.com")
	if err != nil {
		log.Fatal(err)
	}
	defer tab.Close(b, t.TargetID())

	if err := tab.WaitLoad(t); err != nil {
		log.Fatal(err)
	}
	title, err := page.Title(t)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(title)
}
