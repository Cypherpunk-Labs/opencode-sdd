# Technical Plan

## Architectural Approach

Simple CLI application using Go's standard library (flag/cobra-like pattern). Single binary, file-based JSON persistence. Stateless between commands - each invocation loads, modifies, and saves data.

## Data Model

```go
type Task struct {
    ID          int    `json:"id"`
    Description string `json:"description"`
    Completed   bool   `json:"completed"`
}
```

Stored in `todo.json` as array of Task objects.

## Component Architecture

```
main.go          - Entry point, command routing
commands/        - CLI command handlers
  add.go
  list.go
  done.go
  delete.go
  update.go
store/           - Persistence layer
  store.go       - Load/save JSON file
models/          - Data types
  task.go
```

## Dependencies

- Go 1.20+ standard library only
- No external dependencies for rapid POC

## Risks & Mitigations

- File locking: Low risk for single-user CLI; no concurrent access expected
- Data corruption: Simple overwrite after read; acceptable for POC
