package main

import (
	"log"
	"net/http"

	"v8_cache_cleaner/internal/app"
)

func main() {
	server := app.New()

	log.Printf("v8_cache_cleaner started on http://localhost%s\n", server.Addr())
	if err := http.ListenAndServe(server.Addr(), server.Handler()); err != nil {
		log.Fatal(err)
	}
}
