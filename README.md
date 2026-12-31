# xttp

An HTTP server written from scratch in Go, using raw TCP connections.
I built it to learn what happens underneath a web server.

## Features

- Serves files from the `public` folder, with `index.html` as the home page
- Correct `Content-Type` for HTML, CSS and PNG, and a `404` for missing files
- Handles many clients at once, one goroutine per connection
- Keep alive: many requests over one connection
- Blocks path traversal (`/../main.go`)
- Disconnects clients that stay silent for 5 seconds

## Run it

```bash
go run .
```

Then open http://localhost:8080



