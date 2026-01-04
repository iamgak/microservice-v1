package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// 1. Get port from environment variable, default to 8080 if not set
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("env port not found ")
		port = "3002"
	}

	// 2. Define a simple handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		fmt.Fprintf(w, "Hello from order service! \nRunning on Host: %s\nPath: %s", hostname, r.URL.Path)
	})

	// 3. Start the server
	// Note: We use ":" + port to listen on all interfaces (0.0.0.0)
	address := ":" + port
	fmt.Printf("Starting server on order %s...\n", address)

	if err := http.ListenAndServe(address, nil); err != nil {
		log.Fatalf("Could not start server: %s\n", err)
	}
}
