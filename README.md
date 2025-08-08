# Go HTTP Server

This project is a simple HTTP server written in Go, created as a learning exercise to understand the basics of building web servers in Go.

## Features

- Serves static files (HTML, CSS, JS, images) from the `public/` directory
- Handles GET and POST requests via endpoints defined in the `api/` directory
- Uses Go templates for dynamic HTML rendering (see `template/`)
- Organizes data and business logic in the `data/` directory

## Project Structure

```
go.mod           # Go module definition
main.go          # Entry point for the server
api/             # HTTP handler functions (GET, POST)
data/            # Data models and logic
public/          # Static files (HTML, CSS, JS, images)
template/        # Go HTML templates
```

## Getting Started

1. **Install Go** (if not already installed): https://golang.org/dl/
2. **Clone this repository**
3. **Run the server:**
   ```sh
   go run main.go
   ```
4. **Open your browser:**
   Visit [http://localhost:8080](http://localhost:8080) (or the port specified in `main.go`)

## License

This project is for educational purposes.
