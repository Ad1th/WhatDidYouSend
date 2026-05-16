package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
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
	// Capture timestamp
	timestamp := time.Now().Format("2006-01-02 15:04:05")

	// Read request body
	bodyBytes, _ := io.ReadAll(r.Body)
	bodyStr := string(bodyBytes)

	// Log the request details
	fmt.Printf("📦 WHAT DID YOU SEND???\n")
	fmt.Printf("Timestamp: %s\n\n", timestamp)
	fmt.Printf("Method: %s\n", r.Method)
	fmt.Printf("Path: %s\n", r.URL.Path)
	fmt.Printf("IP: %s\n", r.RemoteAddr)

	// Query Parameters
	if r.URL.RawQuery != "" {
		fmt.Printf("\nQuery Parameters:\n")
		for key, values := range r.URL.Query() {
			for _, value := range values {
				fmt.Printf("  %s: %s\n", key, value)
			}
		}
	}

	// Headers
	if len(r.Header) > 0 {
		fmt.Printf("\nHeaders:\n")
		for key, values := range r.Header {
			for _, value := range values {
				fmt.Printf("  %s: %s\n", key, value)
			}
		}
	}

	// Cookies
	if len(r.Cookies()) > 0 {
		fmt.Printf("\nCookies:\n")
		for _, cookie := range r.Cookies() {
			fmt.Printf("  %s: %s\n", cookie.Name, cookie.Value)
		}
	}

	// Content Type
	contentType := r.Header.Get("Content-Type")
	if contentType != "" {
		fmt.Printf("\nContent-Type: %s\n", contentType)
	}

	// Body
	if bodyStr != "" {
		fmt.Printf("\nBody:\n%s\n", bodyStr)
	}

	fmt.Printf("\n---\n\n")

	// Send a simple response back to the client
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "✅ Got your request! Check the terminal for details.\n")
}
