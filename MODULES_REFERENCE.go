// Package reference demonstrates commonly used Go packages and their purposes

package main

/*
COMMONLY USED GO LIBRARIES REFERENCE

1. WEB FRAMEWORKS
   - github.com/gin-gonic/gin: Fast HTTP web framework (used in this project)
   - github.com/gorilla/mux: HTTP router and URL matcher
   - github.com/labstack/echo: High-performance web framework

2. DATABASE
   - gorm.io/gorm: Object-Relational Mapping (ORM)
   - github.com/lib/pq: PostgreSQL driver
   - github.com/go-sql-driver/mysql: MySQL driver

3. ENVIRONMENT & CONFIG
   - github.com/joho/godotenv: Load .env files (used in this project)
   - github.com/spf13/viper: Configuration management

4. LOGGING
   - go.uber.org/zap: Structured logging
   - github.com/sirupsen/logrus: Structured logging
   - github.com/rs/zerolog: JSON logger

5. TESTING
   - github.com/stretchr/testify: Testing assertions and mocking
   - github.com/golang/mock: Code generation for mocking

6. CLI TOOLS
   - github.com/spf13/cobra: CLI framework
   - github.com/urfave/cli: Simple CLI library

7. DATA PROCESSING
   - encoding/json: JSON parsing (built-in)
   - github.com/goccy/go-json: Fast JSON encoder
   - github.com/segmentio/encoding/json: Optimized JSON encoding

8. HTTP CLIENTS
   - net/http: HTTP client and server (built-in)
   - github.com/go-resty/resty: REST client

9. VALIDATION
   - github.com/go-playground/validator/v10: Struct validation

10. CRYPTO & SECURITY
    - crypto/sha256: SHA-256 hashing (built-in)
    - golang.org/x/crypto: Extended crypto algorithms
    - github.com/golang-jwt/jwt: JWT token handling

GO MODULES MANAGEMENT COMMANDS
==============================

go mod init <module-path>           Initialize a new module
go mod tidy                         Download requirements and clean up
go mod download                     Download all dependencies
go mod verify                       Verify integrity of dependencies
go mod graph                        Print dependency graph
go mod why <package>               Explain why package is required
go get <package>                   Add/update a dependency
go get -u                          Update all direct and transitive dependencies
go clean -modcache                 Clear module cache

MODULE CACHE INFORMATION
========================

Location: $GOPATH/pkg/mod (default: ~/go/pkg/mod)
Size: Stored across all downloaded modules and versions
Benefit: Speeds up builds by avoiding re-downloads
Safety: Cache is read-only, immutable once downloaded
Cleanup: go clean -modcache removes entire cache (safe operation)

MODULE VERSION MANAGEMENT
=========================

Semantic Versioning: vMAJOR.MINOR.PATCH
- v1.2.3: Major=1, Minor=2, Patch=3
- v0.x.x: Unstable/development versions
- v1.x.x+: Production-ready versions

Version Constraints in go.mod:
- github.com/package v1.2.3    - Exact version
- github.com/package v1.2      - Latest patch (1.2.x)
- github.com/package v1        - Latest minor (1.x.x)

INDIRECT DEPENDENCIES
====================

Indirect dependencies (marked with // indirect) are:
- Required by your direct dependencies
- Automatically managed by go mod tidy
- Still included in go.sum for verification
- Not directly imported in your code

BEST PRACTICES
==============

1. Always commit go.mod and go.sum to version control
2. Use go mod tidy after adding/removing dependencies
3. Run go mod verify to ensure cache integrity
4. Pin versions for production releases
5. Use semantic versioning for your own modules
6. Review transitive dependencies with go mod graph
7. Keep dependencies updated with go get -u
8. Use go mod why to understand dependency relationships
*/
