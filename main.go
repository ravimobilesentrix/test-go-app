package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// webhook HandleFunc to read the request body and then print out the contents
func webhook(w http.ResponseWriter, req *http.Request) {
	// read the body content
	log.Printf("Received request: %s %s", req.Method, req.URL.Path)
	sentBody, err := io.ReadAll(req.Body)
	if err != nil {
		// if there was an error while reading the body return an error
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	defer req.Body.Close()
	// print out the read content
	fmt.Println(string(sentBody))
}

func main() {
	// get port from env or default to 8088
	port := os.Getenv("PORT")
	if port == "" {
		port = "8088"
	}
	// handle the HTTP call under "/webhook"
	log.Printf("Starting server on :%s", port)
	http.HandleFunc("/webhook", webhook)

	// start an HTTP server with the before defined function to handle the endpoint under "http://localhost:8090"
	http.ListenAndServe(":"+port, nil)
}
