package main

import (
	"fmt"
	"log"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/network"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

func main() {
	b, err := browser.Attach("http://127.0.0.1:9222")
	if err != nil {
		log.Fatal(err)
	}
	defer b.Close()

	t, err := tab.Open(b, "about:blank")
	if err != nil {
		log.Fatal(err)
	}
	defer tab.Close(b, t.TargetID())

	listener, err := network.Listen(t, match.Prefix("/api/"))
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Stop()

	if err := tab.Navigate(t, "https://example.com"); err != nil {
		log.Fatal(err)
	}
	for item := range listener.C() {
		fmt.Println(item.Response.Status, item.Response.URL)
	}
	if err := listener.Err(); err != nil {
		log.Printf("listener stopped: %v", err)
	}
}
