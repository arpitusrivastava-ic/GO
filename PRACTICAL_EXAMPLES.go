package main

/*
PRACTICAL EXAMPLES: Go Modules & Common Patterns

This file demonstrates real-world scenarios when working with Go modules.
*/

// EXAMPLE 1: Adding a New Dependency
/*
Scenario: You want to add logging with the popular "logrus" package

Step 1: Add import to your code (e.g., in main.go)
    import "github.com/sirupsen/logrus"

Step 2: Run command
    $ go get github.com/sirupsen/logrus

Step 3: Tidy up
    $ go mod tidy

What happens:
- Go downloads logrus and all its dependencies
- Updates go.mod with new require statements
- Updates go.sum with new hashes
- Stores modules in ~/go/pkg/mod cache

Step 4: Start using it
    log := logrus.New()
    log.Info("Application started")
*/

// EXAMPLE 2: Using Specific Versions
/*
Scenario: You want to use an older version of Gin for compatibility

Command:
    $ go get github.com/gin-gonic/gin@v1.8.0

Result in go.mod:
    require github.com/gin-gonic/gin v1.8.0

Then run:
    $ go mod tidy
*/

// EXAMPLE 3: Viewing Dependency Tree
/*
Command:
    $ go mod graph

Output:
    github.com/arpitsrivastava/tutorial github.com/gin-gonic/gin@v1.11.0
    github.com/arpitsrivastava/tutorial github.com/joho/godotenv@v1.5.1
    github.com/gin-gonic/gin@v1.11.0 github.com/bytedance/sonic@v1.14.0
    ...

To see just direct dependencies:
    $ go list -m all

To understand why a package is required:
    $ go mod why github.com/bytedance/sonic
*/

// EXAMPLE 4: Updating Dependencies
/*
Update specific package:
    $ go get -u github.com/gin-gonic/gin

Update all dependencies:
    $ go get -u ./...

Update to pre-release version:
    $ go get github.com/package@v1.2.0-beta.1

Then tidy:
    $ go mod tidy
*/

// EXAMPLE 5: Removing Unused Dependencies
/*
When you delete code that uses a package:

1. Delete the import from your source files
2. Run:
    $ go mod tidy

Go automatically removes unused dependencies from go.mod!
*/

// EXAMPLE 6: Working with Go Module Cache
/*
View cache location:
    $ go env GOMODCACHE
    Output: /Users/arpitsrivastava/go/pkg/mod

View cache size:
    $ du -sh ~/go/pkg/mod
    Output: 488M

Force download all dependencies (pre-populate cache):
    $ go mod download

Verify cache integrity:
    $ go mod verify
    Output: "all modules verified" (if OK)

Clear cache (when corrupted):
    $ go clean -modcache

After clearing cache, rebuild:
    $ go mod download
    $ go build ./...
*/

// EXAMPLE 7: Indirect Dependencies Explained
/*
In go.mod, you'll see:

require (
    github.com/gin-gonic/gin v1.11.0        // Direct (you import this)
    github.com/joho/godotenv v1.5.1         // Direct (you import this)
)

require (
    github.com/bytedance/sonic v1.14.0 // indirect  // Indirect (Gin imports this)
    ...
)

Indirect dependencies:
- Are required by your direct dependencies
- Automatically managed by "go mod tidy"
- Still verified in go.sum
- Not directly imported by your code
- Safe to ignore (Go handles them)

You NEVER manually add indirect dependencies!
*/

// EXAMPLE 8: Module Versioning Examples
/*
Latest versions:
    $ go get github.com/package          // Gets latest

Specific major version:
    $ go get github.com/package@v2       // Gets latest v2.x.x

Specific minor version:
    $ go get github.com/package@v1.5     // Gets latest v1.5.x

Exact version:
    $ go get github.com/package@v1.5.3   // Gets exactly v1.5.3

Pre-release versions:
    $ go get github.com/package@v1.0.0-rc.1

Latest commit hash (development):
    $ go get github.com/package@abc1234   // Gets specific commit
*/

// EXAMPLE 9: Checking for Security Vulnerabilities
/*
Go 1.14+ includes vulnerability scanning:
    $ go mod audit

Output example:
    vulnerable package: github.com/package v1.0.0
    fixed in: v1.0.2
    vulnerability: CVE-2021-12345

Solution:
    $ go get -u github.com/package
    $ go mod tidy
*/

// EXAMPLE 10: Building for Production
/*
Development build (slower, debug info included):
    $ go run main.go

Production build (optimized binary):
    $ go build -o bin/tutorial main.go

Cross-platform builds:

    Linux:
    $ GOOS=linux GOARCH=amd64 go build -o bin/app-linux main.go

    macOS Intel:
    $ GOOS=darwin GOARCH=amd64 go build -o bin/app-mac-intel main.go

    macOS Apple Silicon:
    $ GOOS=darwin GOARCH=arm64 go build -o bin/app-mac-arm64 main.go

    Windows:
    $ GOOS=windows GOARCH=amd64 go build -o bin/app.exe main.go

All builds use the same go.mod and go.sum!
This ensures consistent dependencies across platforms.
*/

// EXAMPLE 11: Troubleshooting Common Issues
/*
Error: "cannot find module for path"
    Cause: Import path doesn't exist
    Fix: Check package name with:
        $ go list -m github.com/user/repo

Error: "go.mod has been edited by another tool"
    Cause: Manual edits conflict with go commands
    Fix: Run:
        $ go mod tidy

Error: "module requires go version 1.x"
    Cause: Project requires newer Go version
    Fix: Install newer Go or check compatibility:
        $ go version

Error: "hash mismatch in go.sum"
    Cause: Corrupted cache or network issue
    Fix: Clear and rebuild:
        $ go clean -modcache
        $ go mod download
        $ go mod verify
*/

// EXAMPLE 12: CI/CD Best Practices
/*
In your CI/CD pipeline (GitHub Actions, GitLab CI, etc.):

Step 1: Check go.mod and go.sum are committed
Step 2: Verify dependencies:
    $ go mod verify
Step 3: Run tests:
    $ go test ./...
Step 4: Build:
    $ go build ./...
Step 5: Check for vulnerabilities:
    $ go mod audit

Example GitHub Actions workflow:
    - run: go mod download
    - run: go mod verify
    - run: go build ./...
    - run: go test ./...
    - run: go mod audit (Go 1.14+)

This ensures:
✓ Reproducible builds
✓ Secure dependencies
✓ Consistent team environment
✓ Cache optimization
*/
