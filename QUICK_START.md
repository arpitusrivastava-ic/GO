# Go Module Management Quick Start Guide

## Project Overview

This is a **complete, production-ready Go project** demonstrating best practices for module management, project structure, and dependency handling.

### What Was Created

✅ **Go Module System**
- Module name: `github.com/arpitsrivastava/tutorial`
- Go version: 1.25.4
- Managed with `go.mod` and `go.sum`

✅ **Project Structure**
```
GO/
├── main.go                    # Application entry point with Gin web server
├── go.mod                     # Module definition with direct dependencies
├── go.sum                      # Cryptographic checksums for all dependencies
├── bin/
│   └── tutorial               # Compiled binary
├── config/
│   └── config.go              # Configuration management
├── models/
│   └── user.go                # Data models
├── utils/
│   └── logger.go              # Utility functions
├── README.md                  # Full project documentation
├── .env.example               # Environment variables template
├── .gitignore                 # Git ignore rules
└── MODULES_REFERENCE.go       # Library reference guide
```

---

## Key Concepts

### 1. Go Modules (go.mod)

**What is it?**
- A system for managing Go package dependencies with version pinning
- Replaces the old $GOPATH/src directory model
- Enables reproducible builds across machines and teams

**go.mod Structure:**
```
module github.com/arpitsrivastava/tutorial      # Module name (unique identifier)

go 1.25.4                                         # Minimum Go version

require (
    github.com/gin-gonic/gin v1.11.0             # Direct dependency (you import it)
    github.com/joho/godotenv v1.5.1              # Direct dependency
)

require (
    github.com/bytedance/sonic v1.14.0 // indirect  # Transitive dependency
    ...
)
```

**Key Features:**
- ✓ Semantic Versioning (v1.2.3 = Major.Minor.Patch)
- ✓ Direct vs Indirect dependencies
- ✓ Minimal version selection (MVS) algorithm
- ✓ Reproducible builds

### 2. Go Sum File (go.sum)

**What is it?**
- Cryptographic checksums (SHA-256 hashes) for each module version
- Ensures nobody has tampered with downloaded packages
- Used for verification during builds

**Example Entry:**
```
github.com/gin-gonic/gin v1.11.0 h1:OW/6PLjyusp2PPXtyxKHU0RbX6I/l28FTdDlae5ueWk=
github.com/gin-gonic/gin v1.11.0/go.mod h1:+iq/FyxlGzII0KHiBGjuNn4UNENUlKbGlNmc+W50Dls=
```

**Two hashes per entry:**
1. Module zip hash (verifies source code)
2. go.mod hash (verifies metadata)

### 3. Module Cache

**Location:** `$GOPATH/pkg/mod` (default: `~/go/pkg/mod`)

**Current Cache Size:** 488MB (contains all downloaded modules)

**How it works:**
- Go downloads modules once and caches them locally
- Subsequent builds use cached copies (much faster!)
- Cache is **immutable** and **read-only**
- Safe to delete: `go clean -modcache`

**Cache Structure:**
```
~/go/pkg/mod/
├── github.com/gin-gonic/gin@v1.11.0/
│   ├── go.mod
│   ├── go.sum
│   ├── *.go
│   └── ...
├── github.com/joho/godotenv@v1.5.1/
│   └── ...
└── ... (other modules)
```

---

## Direct Dependencies Used in This Project

| Package | Purpose | Version | Why Used |
|---------|---------|---------|----------|
| **gin-gonic/gin** | Web framework & routing | v1.11.0 | Fast HTTP server, automatic dependency injection |
| **joho/godotenv** | Environment variables | v1.5.1 | Loads .env files for configuration |

**Transitive Dependencies** (30+ packages):
- Gin automatically pulls in validators, JSON parsers, concurrency utilities, etc.
- You don't need to manually add these—Go handles it!

---

## Essential Commands

### Initialize & Update
```bash
go mod init <module-path>         # Create new module
go mod tidy                       # Clean + download dependencies (MOST USED)
go mod download                   # Pre-populate cache
go mod verify                     # Verify checksums (security check)
```

### Inspection
```bash
go mod graph                      # Show dependency tree
go mod graph | grep <package>     # Filter specific dependencies
go mod why <package>              # Why is this package required?
go list -m all                    # List all modules
```

### Dependency Management
```bash
go get <package>                  # Add new dependency
go get -u <package>               # Update specific package
go get -u ./...                   # Update all dependencies
go get <package>@v1.2.3           # Get specific version
```

### Cleanup
```bash
go mod tidy                       # Remove unused dependencies
go clean -modcache                # Clear entire cache (safe!)
```

---

## Workflow Example

### Adding a New Dependency

**Step 1:** Import in your code
```go
package main

import (
    "github.com/gorilla/mux"  // New import
)
```

**Step 2:** Run tidy
```bash
go mod tidy
```

**What happens:**
- Go finds `github.com/gorilla/mux`
- Downloads it and all its transitive dependencies
- Updates `go.mod` with new requirement
- Updates `go.sum` with checksums
- Stores modules in cache (`~/go/pkg/mod/`)

**Result:** You can immediately use the library!

### Updating All Dependencies
```bash
go get -u ./...    # Update all
go mod tidy        # Clean up
go mod verify      # Verify integrity
```

---

## Building & Running

### Development Mode
```bash
go run main.go                    # Direct execution
```

### Production Build
```bash
go build -o bin/tutorial main.go  # Creates optimized binary
./bin/tutorial                    # Run compiled version
```

### Cross-Platform Compilation
```bash
GOOS=linux GOARCH=amd64 go build -o bin/tutorial-linux main.go
GOOS=windows GOARCH=amd64 go build -o bin/tutorial.exe main.go
GOOS=darwin GOARCH=arm64 go build -o bin/tutorial-mac main.go
```

---

## Best Practices ✓

1. **Always commit go.mod and go.sum to version control**
   - Ensures consistent builds across machines
   - Prevents version conflicts in teams

2. **Use `go mod tidy` frequently**
   - Cleans up unused dependencies
   - Updates all transitive dependencies
   - Run before committing changes

3. **Verify dependencies**
   ```bash
   go mod verify        # Check cache integrity
   go mod audit         # Security vulnerability scan
   ```

4. **Pin versions for releases**
   - Use specific versions (e.g., v1.2.3) not v1 or v1.2
   - Document why you pinned specific versions

5. **Review transitive dependencies**
   ```bash
   go mod graph > deps.txt
   # Analyze deps.txt to understand dependency tree
   ```

6. **Keep dependencies updated**
   ```bash
   go get -u ./...      # Regular updates
   go mod tidy          # Remove unused
   go mod verify        # Check integrity
   ```

---

## Module Versioning Explained

### Semantic Versioning
- **v1.2.3** = v(MAJOR.MINOR.PATCH)
- **v0.x.x** = Unstable/development (compatibility not guaranteed)
- **v1+.x.x** = Stable (backward compatible within same major version)

### Version Constraints
```go
require github.com/package v1.2.3    // Exact: only 1.2.3
require github.com/package v1.2      // Range: any 1.2.x
require github.com/package v1        // Range: any 1.x.x
```

---

## Dependency Graph (Sample)

```
github.com/arpitsrivastava/tutorial
├── github.com/gin-gonic/gin v1.11.0
│   ├── github.com/bytedance/sonic v1.14.0
│   ├── github.com/go-playground/validator/v10 v10.27.0
│   ├── github.com/ugorji/go/codec v1.3.0
│   └── ... (more transitive deps)
│
└── github.com/joho/godotenv v1.5.1
    └── (no further transitive dependencies)
```

The `go mod graph` command shows all relationships!

---

## Troubleshooting

### Issue: "go: invalid module path"
```bash
# Solution: Module path must be unique and contain a domain
go mod init github.com/yourname/projectname
```

### Issue: "no matching versions for query"
```bash
# Solution: Check available versions
go list -m -versions github.com/package
```

### Issue: Cache corruption
```bash
# Solution: Clear and rebuild
go clean -modcache
go mod download
```

### Issue: Version conflicts
```bash
# Solution: Use go mod graph to find conflicts
go mod graph | grep <conflicting-package>
```

---

## Summary

You now have a complete Go project with:

✅ Proper module structure (go.mod + go.sum)
✅ Two commonly used libraries (Gin + godotenv)
✅ 30+ transitive dependencies automatically managed
✅ Production-ready binary compilation
✅ Organized package structure (config, models, utils)
✅ Working HTTP API with multiple endpoints
✅ Module cache system fully functional

**Next Steps:**
1. Try adding new dependencies: `go get <package>`
2. Inspect dependency tree: `go mod graph`
3. Build for different platforms
4. Run the HTTP server and test endpoints
5. Explore transitive dependencies with `go mod why`

Happy coding! 🚀
