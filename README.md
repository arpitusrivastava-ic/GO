# Structured Go Project

A well-organized Go project demonstrating modules, dependency management, and best practices.

## Project Structure

```
.
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Go module checksums
├── .env.example           # Example environment configuration
├── .gitignore             # Git ignore rules
├── README.md              # This file
├── config/                # Configuration package
│   └── config.go          # Application configuration
├── models/                # Data models
│   └── user.go            # User model
└── utils/                 # Utility functions
    └── logger.go          # Logging utilities
```

## Features

- **HTTP Server**: Gin web framework for routing
- **Environment Management**: godotenv for loading .env files
- **Modular Structure**: Organized packages (config, models, utils)
- **Configuration Management**: Centralized configuration handling
- **Custom Logger**: Simple logging wrapper

## Go Modules

### What are Go Modules?

Go modules are a way to manage dependencies in Go projects. They:
- Track all external dependencies in `go.mod`
- Ensure reproducibility with version pinning
- Support semantic versioning
- Enable dependency caching via the Go module cache

### Key Files

- **go.mod**: Defines the module name and required dependencies with versions
- **go.sum**: Contains cryptographic checksums of all direct and indirect dependencies

### Module Cache

The Go module cache is located at `$GOPATH/pkg/mod` (default: `~/go/pkg/mod`). This cache:
- Stores downloaded modules locally
- Improves build performance by avoiding re-downloads
- Is read-only to prevent accidental modifications
- Can be cleaned with `go clean -modcache`

## Installation & Setup

1. **Install Dependencies**
   ```bash
   go mod tidy
   ```
   This command:
   - Downloads required packages
   - Removes unused dependencies
   - Updates go.sum with package checksums

2. **View Installed Dependencies**
   ```bash
   go mod graph
   ```

3. **Update Dependencies**
   ```bash
   go get -u  # Update all direct and transitive dependencies
   ```

4. **Environment Configuration**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

## Running the Project

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Available Endpoints

- `GET /` - Welcome message
- `GET /health` - Health status check
- `POST /data` - Submit JSON data

### Example Requests

```bash
# Health check
curl http://localhost:8080/health

# Home
curl http://localhost:8080/

# Post data
curl -X POST http://localhost:8080/data \
  -H "Content-Type: application/json" \
  -d '{"name":"John","age":30}'
```

## Commonly Used Go Libraries in This Project

| Library | Purpose | Import |
|---------|---------|--------|
| gin-gonic/gin | Web framework | `github.com/gin-gonic/gin` |
| joho/godotenv | Environment variables | `github.com/joho/godotenv` |
| standard lib | HTTP, logging, time | Built-in |

## Building & Deployment

```bash
# Build binary
go build -o bin/app main.go

# Run the binary
./bin/app

# Build for specific OS/Arch
GOOS=linux GOARCH=amd64 go build -o bin/app main.go
```

## Go Module Commands

| Command | Purpose |
|---------|---------|
| `go mod init` | Initialize a new module |
| `go mod tidy` | Clean up dependencies |
| `go mod download` | Download modules (populate cache) |
| `go mod verify` | Verify dependencies haven't been modified |
| `go mod graph` | Display dependency graph |
| `go get -u` | Update dependencies |
| `go clean -modcache` | Clear module cache |

## Development Workflow

1. Add new dependencies: `go get github.com/user/package`
2. Run code: `go run main.go`
3. Build binary: `go build`
4. Run tests: `go test ./...`
5. Clean up: `go mod tidy`

## Learning Resources

- [Go Modules Documentation](https://golang.org/ref/mod)
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [Go Best Practices](https://golang.org/doc/effective_go)
