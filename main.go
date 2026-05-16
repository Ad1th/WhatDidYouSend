package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// ANSI color codes for terminal output
const (
	colorReset = "\033[0m"
	colorBold  = "\033[1m"
	colorGreen = "\033[32m"
	colorCyan  = "\033[36m"
	colorGray  = "\033[90m"
)

// Request holds parsed details about an HTTP request
type Request struct {
	Timestamp   string
	Method      string
	Path        string
	IP          string
	QueryParams map[string][]string
	Headers     map[string][]string
	Cookies     []*http.Cookie
	ContentType string
	Body        string
}

func main() {
	fmt.Printf("%s🚀 Starting WhatDidYouSend server on http://localhost:8080%s\n", colorGreen, colorReset)
	fmt.Printf("%sPress Ctrl+C to stop%s\n\n", colorGray, colorReset)

	// Register a catch-all handler for all paths
	http.HandleFunc("/", inspectRequest)

	// Start the server
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("%s❌ Error starting server: %v%s\n", colorReset, err, colorReset)
	}
}

// inspectRequest handles incoming HTTP requests and logs details about them
func inspectRequest(w http.ResponseWriter, r *http.Request) {
	// Parse the incoming request
	req := parseRequest(r)

	// Print the request details
	printRequest(req)

	// Send a simple response back to the client
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "✅ Got your request! Check the terminal for details.\n")
}

// parseRequest extracts all relevant details from an HTTP request
func parseRequest(r *http.Request) *Request {
	bodyBytes, _ := io.ReadAll(r.Body)

	// Extract just the IP address (remove port)
	ip := r.RemoteAddr
	if idx := lastIndexByte(ip, ':'); idx != -1 {
		ip = ip[:idx]
	}

	return &Request{
		Timestamp:   time.Now().Format("2006-01-02 15:04:05"),
		Method:      r.Method,
		Path:        r.URL.Path,
		IP:          ip,
		QueryParams: r.URL.Query(),
		Headers:     r.Header,
		Cookies:     r.Cookies(),
		ContentType: r.Header.Get("Content-Type"),
		Body:        string(bodyBytes),
	}
}

// lastIndexByte finds the last occurrence of a byte in a string
func lastIndexByte(s string, b byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// printRequest prints the request details in a formatted way
func printRequest(req *Request) {
	fmt.Printf("%s📦 WHAT DID YOU SEND???%s\n", colorBold, colorReset)
	fmt.Printf("%sTimestamp: %s%s\n\n", colorCyan, req.Timestamp, colorReset)

	// Basic info
	fmt.Printf("Method: %s\n", req.Method)
	fmt.Printf("Path: %s\n", req.Path)
	fmt.Printf("IP: %s\n", req.IP)

	// Query Parameters
	if len(req.QueryParams) > 0 {
		fmt.Printf("\n%sQuery Parameters:%s\n", colorBold, colorReset)
		for key, values := range req.QueryParams {
			for _, value := range values {
				fmt.Printf("  %s: %s\n", key, value)
			}
		}
	}

	// Headers
	if len(req.Headers) > 0 {
		fmt.Printf("\n%sHeaders:%s\n", colorBold, colorReset)
		for key, values := range req.Headers {
			for _, value := range values {
				fmt.Printf("  %s: %s\n", key, value)
			}
		}
	}

	// Cookies
	if len(req.Cookies) > 0 {
		fmt.Printf("\n%sCookies:%s\n", colorBold, colorReset)
		for _, cookie := range req.Cookies {
			fmt.Printf("  %s: %s\n", cookie.Name, cookie.Value)
		}
	}

	// Content Type
	if req.ContentType != "" {
		fmt.Printf("\n%sContent-Type:%s %s\n", colorBold, colorReset, req.ContentType)
	}

	// Body
	if req.Body != "" {
		fmt.Printf("\n%sBody:%s\n%s\n", colorBold, colorReset, req.Body)
	}

	fmt.Printf("\n%s---%s\n\n", colorGray, colorReset)
}
