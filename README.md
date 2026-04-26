# Feature Flag App

This workspace contains a small feature flag platform made of two parts:

- `feature-flag-service`: Go + SQLite backend that stores and serves flags
- `feature-flap-mng-app`: React dashboard used to create, list, toggle, and delete flags

## How App Configuration Works

Flags are scoped by this tuple:

- `app_name`
- `environment`
- `key`

That means a flag named `checkout_redesign` can exist separately for:

- `famleys-ecom / prod`
- `famleys-ecom / staging`
- `admin-portal / prod`

The backend enforces this with a unique index on:

```sql
(app_name, environment, key)
```

So the app is configured with `feature-flag-app` by sending the consuming app's name on every request, either:

- in the path: `/apps/{appName}/environments/{environment}/flags`
- or, for legacy routes, in the query string: `?app_name={appName}`

If no app name is provided, the backend normalizes it to `default`.

## Can It Handle Multiple Apps?

Yes. The service supports multiple consuming apps in the same database.

What it does today:

- stores flags separately per app and environment
- caches flags separately per app and environment
- lets the dashboard switch between apps by changing the App input

What it does not do in a single request:

- return flags for all apps at once
- provide app discovery/listing endpoints
- isolate apps with auth or tenant permissions

So this is multi-app aware, but not yet a full multi-tenant platform.

## API Shape

Preferred routes:

```text
GET    /apps/{appName}/environments/{environment}/flags
POST   /apps/{appName}/environments/{environment}/flags
PUT    /apps/{appName}/environments/{environment}/flags/{key}
DELETE /apps/{appName}/environments/{environment}/flags/{key}
```

Supported environments:

- `prod`
- `staging`

Legacy routes still work:

```text
GET    /flags?app_name={appName}&environment={environment}
POST   /flags?app_name={appName}&environment={environment}
PUT    /flags?app_name={appName}&environment={environment}&key={key}
DELETE /flags?app_name={appName}&environment={environment}&key={key}
```

## How The Dashboard Is Configured

The React dashboard builds requests like this:

```text
/apps/{appName}/environments/{environment}/flags
```

Relevant behavior:

- default app name in the UI comes from `VITE_DEFAULT_APP_NAME`
- if not set, the frontend falls back to `famleys-ecom`
- `VITE_API_BASE_URL` can point the UI at a hosted backend
- in local Vite dev, `/apps`, `/environments`, and `/flags` are proxied to `http://localhost:8080`

Example `.env` for the dashboard:

```env
VITE_API_BASE_URL=http://localhost:8080
VITE_DEFAULT_APP_NAME=famleys-ecom
```

## How To Configure A Consuming App

A consuming app just needs to know:

- its `app_name`
- which environment it is running in: `prod` or `staging`
- the feature flag service base URL

### Example: fetch flags in a frontend app

```ts
const FEATURE_FLAG_BASE_URL =
  import.meta.env.VITE_FEATURE_FLAG_BASE_URL ?? "http://localhost:8080";

const APP_NAME = import.meta.env.VITE_APP_NAME ?? "famleys-ecom";
const ENVIRONMENT = import.meta.env.MODE === "production" ? "prod" : "staging";

export async function fetchFlags() {
  const response = await fetch(
    `${FEATURE_FLAG_BASE_URL}/apps/${encodeURIComponent(APP_NAME)}/environments/${ENVIRONMENT}/flags`,
  );

  if (!response.ok) {
    throw new Error(`Failed to load flags: ${response.status}`);
  }

  return response.json();
}
```

### Example: map flags by key

```ts
type FeatureFlag = {
  key: string;
  enabled: boolean;
};

export async function getFlagMap() {
  const flags = (await fetchFlags()) as FeatureFlag[];

  return Object.fromEntries(flags.map((flag) => [flag.key, flag.enabled]));
}
```

### Suggested env vars for a consuming app

```env
VITE_FEATURE_FLAG_BASE_URL=http://localhost:8080
VITE_APP_NAME=famleys-ecom
```

For a backend consumer, the same idea applies:

- set `FEATURE_FLAG_BASE_URL`
- set `FEATURE_FLAG_APP_NAME`
- derive environment from deployment config

## Run Locally

### 1. Start the backend

```bash
cd feature-flag-service
go run ./cmd/server/main.go
```

The service starts on `http://localhost:8080`.

### 2. Start the dashboard

```bash
cd feature-flap-mng-app
npm install
npm run dev
```

Open the Vite URL shown in the terminal. The dashboard will talk to the backend through the Vite proxy unless `VITE_API_BASE_URL` is set.

## Example Requests

Create a flag:

```bash
curl -X POST http://localhost:8080/apps/famleys-ecom/environments/prod/flags \
  -H "Content-Type: application/json" \
  -d '{"key":"checkout_redesign","enabled":false}'
```

List flags:

```bash
curl http://localhost:8080/apps/famleys-ecom/environments/prod/flags
```

Toggle a flag:

```bash
curl -X PUT http://localhost:8080/apps/famleys-ecom/environments/prod/flags/checkout_redesign \
  -H "Content-Type: application/json" \
  -d '{"enabled":true}'
```

Delete a flag:

```bash
curl -X DELETE http://localhost:8080/apps/famleys-ecom/environments/prod/flags/checkout_redesign
```

## Current Limitations

- environments are hard-coded to `prod` and `staging`
- there is no SDK yet for consumers
- there is no authentication or per-app authorization
- there is no endpoint to list all registered app names
- the dashboard manages one selected app at a time, even though the backend supports many apps
