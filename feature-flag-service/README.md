# Feature Flag Service

Go service for feature flag management with SQLite storage, app scoping, and environment separation.

## Scope Model

Each flag is uniquely identified by:

- `app_name`
- `environment`
- `key`

This means the same flag key can exist for multiple apps and for multiple environments without collision.

Examples:

- `famleys-ecom / prod / checkout_redesign`
- `famleys-ecom / staging / checkout_redesign`
- `admin-portal / prod / checkout_redesign`

If `app_name` is omitted on legacy routes, it is normalized to `default`.

## API Contract

Preferred routes:

- `GET /apps/{appName}/environments/{environment}/flags`
- `POST /apps/{appName}/environments/{environment}/flags`
- `PUT /apps/{appName}/environments/{environment}/flags/{key}`
- `DELETE /apps/{appName}/environments/{environment}/flags/{key}`

Supported environments:

- `prod`
- `staging`

Legacy compatibility routes:

- `GET /flags?app_name={appName}&environment={environment}`
- `POST /flags?app_name={appName}&environment={environment}`
- `PUT /flags?app_name={appName}&environment={environment}&key={key}`
- `DELETE /flags?app_name={appName}&environment={environment}&key={key}`

There is also environment-first compatibility routing under `/environments/{environment}/flags`, where `app_name` can be passed as a query parameter.

## Cache Freshness And Resilience

The service uses two cache windows:

### TTL

- serves fresh cached reads without hitting SQLite during the TTL window
- refreshes from SQLite after TTL expires

### Stale Window

- serves stale cached data if SQLite is temporarily unavailable
- returns `X-Data-Source: stale-cache`
- returns `Warning: 110 - "Response is stale"`

The cache key is per `app_name:environment`, so each app/environment pair is cached independently.

## Schema

```sql
CREATE TABLE IF NOT EXISTS feature_flags (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  app_name TEXT NOT NULL DEFAULT 'default',
  environment TEXT NOT NULL CHECK(environment IN ('prod', 'staging')),
  key TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active', 'deprecated')),
  enabled BOOLEAN NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_feature_flags_app_environment_key
  ON feature_flags(app_name, environment, key);

CREATE INDEX IF NOT EXISTS idx_feature_flags_app_environment
  ON feature_flags(app_name, environment);
```

On startup, the service migrates older schemas forward:

- adds `environment` if missing and backfills old rows to `prod`
- adds `app_name` if missing and backfills old rows to `default`
- adds `status` if missing and backfills old rows to `active`

## Run

```bash
go run ./cmd/server/main.go
```

Server starts at `http://localhost:8080`.

## Example Requests

Create a flag:

```bash
curl -X POST http://localhost:8080/apps/famleys-ecom/environments/staging/flags \
  -H "Content-Type: application/json" \
  -d '{"key":"checkout_redesign","enabled":false}'
```

List flags:

```bash
curl http://localhost:8080/apps/famleys-ecom/environments/staging/flags
```

Toggle a flag:

```bash
curl -X PUT http://localhost:8080/apps/famleys-ecom/environments/staging/flags/checkout_redesign \
  -H "Content-Type: application/json" \
  -d '{"enabled":true}'
```

Delete a flag:

```bash
curl -X DELETE http://localhost:8080/apps/famleys-ecom/environments/staging/flags/checkout_redesign
```
