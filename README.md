# WhatDidYouSend 📦

A funny but useful HTTP request inspector written in Go.

## What It Does

Starts an HTTP server on `localhost:8080` that **inspects and logs all incoming HTTP requests** with:

- HTTP Method (GET, POST, etc.)
- Request Path
- Client IP address
- Query parameters
- HTTP headers
- Cookies
- Content-Type
- Request body
- Timestamp

## Getting Started

### Prerequisites

- Go 1.21 or later
- macOS, Linux, or Windows

### Installation & Running

```bash
# Clone or navigate to the project
cd WhatDidYouSend

# Run the server
go run main.go
```

The server will start on `http://localhost:8080`.

### Testing

Send requests to test it:

```bash
# Simple GET request
curl http://localhost:8080/test

# POST with body
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"john","password":"secret"}'

# With query params, headers, and cookies
curl -X POST "http://localhost:8080/webhook?event=purchase&id=123" \
  -H "Authorization: Bearer token123" \
  -H "User-Agent: MyApp/1.0" \
  -H "Cookie: session=abc123" \
  -d "amount=99.99"
```

The server will log all details to the terminal.

## Project Structure

```
main.go          # Main server code
go.mod          # Module definition
README.md       # This file
```

## Code Overview

### Key Components

- **`main()`** — Starts the HTTP server and registers the handler
- **`inspectRequest()`** — HTTP handler that processes incoming requests
- **`parseRequest()`** — Extracts request details into a struct
- **`printRequest()`** — Formats and displays request info
- **`Request` struct** — Holds parsed request data

### Why This Structure?

The code is **modular** and easy to extend:

- Want to save requests to JSON? Add a `saveRequestToJSON()` function
- Want a web dashboard? Add a new handler route
- Want to filter requests? Add logic to `inspectRequest()`

## Learning Concepts

This project teaches:

- Go HTTP servers (`net/http`)
- Request parsing (method, path, headers, body)
- Handling different content types
- Basic routing
- Terminal formatting with ANSI colors
- Modular code structure
- Go struct and function organization

## Future Ideas

- Save requests to JSON file
- Web dashboard showing request history
- Pretty HTML inspector page
- Request filtering and search
- Webhook testing support
- Better request body formatting for JSON/XML

## Building a Standalone Binary

To create an executable:

```bash
go build -o whatdidyousend main.go
./whatdidyousend
```

## License

MIT - Feel free to use, modify, and extend!
