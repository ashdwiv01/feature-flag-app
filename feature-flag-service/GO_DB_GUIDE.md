# Go Syntax, Concepts, and Database Guide

This guide explains Go language features, patterns, and database concepts used in the feature flag backend repo. 

---

## Go Syntax & Concepts

### 1. Packages & Imports
- `package main` or `package handler` defines the file's package.
- `import` brings in standard or custom libraries (e.g., `fmt`, `net/http`, `database/sql`).

### 2. Structs
- Go's way to group related data.
- Example:
  ```go
  type FeatureFlag struct {
      ID          int
      Environment string
      Key         string
      Enabled     bool
      CreatedAt   time.Time
      UpdatedAt   time.Time
  }
  ```

### 3. Methods & Receivers
- Functions attached to types (structs).
- Example:
  ```go
  func (r *FlagRepository) Create(ctx context.Context, flag FeatureFlag) error { ... }
  ```
- `r *FlagRepository` is the receiver; it lets the method access struct fields.

### 4. Interfaces
- Define behavior without implementation.
- Example:
  ```go
  type FlagRepositoryInterface interface {
      Create(ctx context.Context, flag FeatureFlag) error
      UpdateEnabled(ctx context.Context, env, key string, enabled bool) error
      GetAll(ctx context.Context, env string) ([]FeatureFlag, error)
  }
  ```

### 5. Error Handling
- Go does not use exceptions. Functions return errors as values.
- Example:
  ```go
  result, err := db.Exec(query)
  if err != nil {
      return err
  }
  ```

### 6. Context
- Used to pass deadlines, cancellation signals, and request-scoped values.
- Example: `ctx context.Context` as the first argument in repo methods.

### 7. JSON Marshalling
- `encoding/json` is used to convert Go structs to/from JSON for HTTP APIs.
- Struct tags like ``json:"key"`` control field names in JSON.

### 8. HTTP Handlers
- Functions with signature `func(w http.ResponseWriter, r *http.Request)` handle HTTP requests.
- Use `http.HandleFunc` to register routes.

### 9. Middleware
- Functions that wrap handlers to add behavior (e.g., CORS support).
- Example: `withCORS` adds CORS headers to every response.

---

## Database Concepts (SQLite & MySQL)

### 1. Tables & Schemas
- Tables are like spreadsheets: rows = records, columns = fields.
- Schema defines the structure (column names, types, constraints).

### 2. Primary Key
- Uniquely identifies each row. Usually an auto-increment integer (`id`).

### 3. Indexes
- Data structures that speed up queries.
- **Unique Index:** Prevents duplicate values (e.g., unique flag per environment).
- **Non-Unique Index:** Speeds up lookups (e.g., by environment).

### 4. Constraints
- **NOT NULL:** Column must have a value.
- **CHECK:** Restricts allowed values (e.g., `environment IN ('prod', 'staging')`).
- **UNIQUE:** No duplicate values allowed.

### 5. SQL Statements
- **INSERT:** Add a new row.
- **UPDATE:** Change existing rows.
- **SELECT:** Retrieve rows.
- **DELETE:** Remove rows.

### 6. Placeholders
- Use `?` in SQL to safely insert values (prevents SQL injection).
- Example: `INSERT INTO table (col) VALUES (?)`

### 7. Transactions
- Group multiple operations into a single unit. All succeed or all fail.
- Not shown in this repo, but important for complex changes.

### 8. Migration
- Changing the schema (add/remove columns, indexes, etc.) while keeping data.
- In this repo: checks for missing columns and rebuilds the table if needed.

### 9. Differences: SQLite vs. MySQL
- **SQLite:** File-based, easy for local/dev, fewer features, no server needed.
- **MySQL:** Server-based, supports more users, more advanced features, used in production.
- Most SQL syntax is similar, but some features (like certain ALTER TABLE operations) differ.

---

## Interview Tips
- Be ready to explain how Go handles errors and why it doesn't use exceptions.
- Know the difference between structs and interfaces.
- Understand how context is used for request-scoped data and cancellation.
- Be able to describe what an index is and why it's important.
- Explain the purpose of migrations and how to safely change a schema.
- Know how to prevent SQL injection (use placeholders, never string-concatenate SQL).
- Understand the basics of RESTful API design and HTTP status codes.

---

## Further Reading
- [Go Tour](https://tour.golang.org/)
- [Go by Example](https://gobyexample.com/)
- [Go Database/SQL Docs](https://pkg.go.dev/database/sql)
- [MySQL Docs](https://dev.mysql.com/doc/)
- [SQLite Docs](https://www.sqlite.org/docs.html)

---
