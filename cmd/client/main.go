package main

import (
	"flag"
	"log"
)

func main() {
	baseURL := flag.String("url", "http://localhost:8080", "Base URL of the Note Service")
	flag.Parse()

	client := NewAPIClient(*baseURL)
	app := NewTUIApp(client)

	if err := app.Run(); err != nil {
		log.Fatalf("TUI Error: %v", err)
	}
}
