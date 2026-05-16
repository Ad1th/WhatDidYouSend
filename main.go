package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("🚀 Starting WhatDidYouSend server on http://localhost:8080")
	fmt.Println("Press Ctrl+C to stop\n")

	// Register a catch-all handler for all paths
	http.HandleFunc("/", inspectRequest)

	// Start the server
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("❌ Error starting server:", err)
	}
}

// inspectRequest handles incoming HTTP requests and logs details about them
func inspectRequest(w http.ResponseWriter, r *http.Request) {
	// Log the request details
	fmt.Printf("📦 WHAT DID YOU SEND???\n\n")
	fmt.Printf("Method: %s\n", r.Method)
	fmt.Printf("Path: %s\n", r.URL.Path)
	fmt.Printf("IP: %s\n", r.RemoteAddr)
	fmt.Printf("\n")

	// Send a simple response back to the client
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "Got your request! Check the terminal for details.\n")
}
