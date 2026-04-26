# Feature Flag Service: System Design & Data Flow

## Overview
This backend service manages feature flags for different environments (like `prod` and `staging`). It is written in Go, uses SQLite for storage, and exposes a REST API for creating, updating, and retrieving feature flags. The design is simple and modular.

---

## High-Level Architecture

- **HTTP Server (main.go):** Starts the server, sets up routes, and applies CORS middleware.
- **Handler Layer (`internal/handler/flag_handler.go`):** Parses HTTP requests, validates input, and calls repository methods.
- **Repository Layer (`internal/repository/flag_repo.go`):** Handles all database operations (CRUD for feature flags).
- **Model Layer (`internal/model/flag.go`):** Defines the Go struct for a feature flag.
- **Database (SQLite):** Stores the `feature_flags` table and related indexes.

---

## Data Model: `feature_flags` Table

| id | environment | key           | enabled | created_at           | updated_at           |
|----|-------------|---------------|---------|----------------------|----------------------|
| 1  | prod        | new-dashboard | true    | 2026-02-10 09:12:34  | 2026-02-20 11:05:00  |
| 2  | staging     | beta-payment  | false   | 2026-02-11 14:01:10  | 2026-02-11 14:01:10  |

- **id:** Auto-increment primary key.
- **environment:** 'prod' or 'staging'.
- **key:** Unique flag name within an environment.
- **enabled:** Boolean (true/false).
- **created_at / updated_at:** Timestamps for auditing.

---

## Key Concepts Explained

### 1. Table Migration
- **What is migration?**
  - Changing the database schema (adding/removing columns, constraints, etc.) while keeping existing data.
- **Why might a column be missing?**
  - If the database was created with an older version of the code, new columns (like `environment`) won’t exist until a migration runs.
- **How is migration handled?**
  - The code checks if the `environment` column exists. If not, it renames the old table, creates a new one with the right schema, copies data over (filling in defaults), and drops the old table.

### 2. Indexes
- **Unique Index (`uq_feature_flags_environment_key`):**
  - Ensures no two rows have the same (`environment`, `key`) pair. Prevents duplicate flags in the same environment.
- **Non-Unique Index (`idx_feature_flags_environment`):**
  - Speeds up queries that filter by `environment`.
- **Where are indexes stored?**
  - In the database metadata, not as columns in the table.

### 3. CORS and Preflight
- **CORS:**
  - Lets browsers call the API from a different origin (e.g., frontend on port 3000, backend on 8080).
- **Preflight (OPTIONS):**
  - Browsers send an OPTIONS request before certain API calls. The server must respond with allowed methods/headers.

### 4. Repository Pattern
- **Purpose:**
  - Separates database logic from HTTP logic. Makes code testable and modular.
- **Example Methods:**
  - `Create`: Inserts a new flag.
  - `UpdateEnabled`: Updates the `enabled` state of a flag.
  - `GetAll`: Fetches all flags for an environment.

### 5. Handler Layer
- **Purpose:**
  - Handles HTTP requests, validates input, and calls repository methods.
- **Error Handling:**
  - Returns appropriate HTTP status codes (400, 404, 409, 500) based on the error.

---

## Data Flow Example: Creating a Feature Flag

1. **Client** sends a POST request to `/flags` with JSON body:
   ```json
   { "key": "new-dashboard", "environment": "prod", "enabled": true }
   ```
2. **Handler** (`CreateFlag`) parses the request, validates input, and builds a `FeatureFlag` struct.
3. **Repository** (`Create`) inserts the new flag into the database.
4. **Database** enforces the unique index; if the flag already exists, returns a conflict error.
5. **Handler** returns HTTP 201 Created or 409 Conflict.

---

## Data Flow Example: Toggling a Flag

1. **Client** sends a PUT request to `/flags?key=new-dashboard&environment=prod` with body `{ "enabled": false }`.
2. **Handler** (`ToggleFlag`) validates input and calls `UpdateEnabled` in the repository.
3. **Repository** updates the `enabled` column and sets `updated_at` to the current time.
4. **Handler** returns HTTP 200 OK or 404 if the flag doesn’t exist.

---

## Concepts
- **Migration**: Know why/when you need to migrate tables and how to do it safely.
- **Indexes**: Understand unique vs. non-unique indexes and their impact on performance and data integrity.
- **CORS**: Be able to explain why CORS and preflight are needed for APIs.
- **Repository Pattern**: Separates concerns, makes code testable.
- **Error Handling**: Always return clear, appropriate HTTP status codes.
- **Go idioms**: Use structs for models, interfaces for abstraction, and context for request-scoped values.

---

## Further Reading
- [Go Database/SQL Docs](https://pkg.go.dev/database/sql)
- [RESTful API Design](https://restfulapi.net/)
- [CORS Explained](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS)
- [SQLite Indexes](https://www.sqlite.org/lang_createindex.html)

---

