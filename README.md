# ctxlens

Context lifecycle analyzer for Go.

ctxlens detects common `context.Context` misuse patterns and visualizes context derivation trees in your Go codebase.

## Features

- **cancelleak** — Detects cancel functions that are never called or deferred
- **detached** — Detects `context.Background()` / `context.TODO()` in functions that already have access to a context
- **ctxtree** — Builds and displays a context derivation tree

## Installation

```sh
go install github.com/mickamy/ctxlens@latest
```

## Usage

```sh
# Run all diagnostics and display the context tree
ctxlens ./...

# Run diagnostics only (exit 1 if issues found)
ctxlens check ./cmd/api

# Display only the context tree
ctxlens tree ./...

# Print version
ctxlens version
```

## Analyzers

### cancelleak

Reports cancel functions returned by `context.With*` that are discarded or never called.

```go
// Bad: cancel function is discarded
ctx, _ := context.WithCancel(parent)

// Bad: cancel is assigned but never called
ctx, cancel := context.WithCancel(parent)

// Good: cancel is deferred
ctx, cancel := context.WithCancel(parent)
defer cancel()
```

Supported functions: `WithCancel`, `WithCancelCause`, `WithTimeout`, `WithTimeoutCause`, `WithDeadline`, `WithDeadlineCause`

### detached

Reports root context creation in functions that already have access to a context — either through a `context.Context` parameter or a parameter with a `Context() context.Context` method (e.g. `*http.Request`, `*gin.Context`, `echo.Context`).

```go
// Bad: function already receives a context
func handleUser(ctx context.Context) {
    bg := context.Background() // detached: creates a new root context
    _ = bg
}

// Bad: *http.Request provides a context via r.Context()
func handler(w http.ResponseWriter, r *http.Request) {
    bg := context.Background() // detached: parameter provides a context
    _ = bg
}

// Good: entry points are allowed
func main() {
    ctx := context.Background()
    _ = ctx
}
```

### ctxtree

Visualizes the context derivation tree across your codebase.

```
$ ctxlens tree ./...
[ctx#1] Background (main.go:12, func main)
└── [ctx#2] WithCancel (server.go:34, func startServer)
    ├── [ctx#3] WithTimeout 5s (handler.go:21, func handleRequest)
    └── [ctx#4] WithValue userIDKey (middleware.go:15, func authMiddleware)
```

## License

[MIT](./LICENSE)
