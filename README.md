# Full-Stack Scaffold (Vue 3 + Go Gin + MySQL)

An empty starting point: project structure, config, database connection and a
working frontend-to-backend link. No CRUD, auth or business features.

## Requirements
- Go 1.22+
- Node.js 18+ (20+ recommended)
- MySQL 8 running locally

## Run it

1. **Create the database** (once):

   ```sql
   CREATE DATABASE starter CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

2. **Backend**

   ```bash
   cd backend
   cp .env.example .env      # then edit the DB_* values
   go mod tidy               # downloads dependencies and creates go.sum
   go run ./cmd/server
   ```

3. **Frontend** (in a second terminal)

   ```bash
   cd frontend
   cp .env.example .env
   npm install
   npm run dev
   ```

4. Open http://localhost:5173. The Dashboard should show the API as `ok` and
   the database as `up`.

If MySQL is not reachable at startup, the backend retries 5 times (2 seconds
apart) and then exits with a clear error.

## Checks

```bash
cd backend  && go vet ./... && go build ./...
cd frontend && npx vue-tsc --noEmit && npm run build
```

## Structure

```text
backend/
  cmd/server/main.go          entry point, graceful shutdown
  internal/config             reads .env
  internal/database           GORM + MySQL connection, pool, retry
  internal/models             table structs (empty)
  internal/repository         database queries (empty)
  internal/service            business logic (empty)
  internal/handler            HTTP handlers (health only)
  internal/middleware         logger, recovery, CORS
  internal/router             route registration
  internal/response           JSON response helper
frontend/src
  api/                        axios instance + typed API calls
  components/ layouts/        toolbar, side menu, status bar, main layout
  router/ stores/ types/      Vue Router, Pinia, shared TS interfaces
  views/                      Dashboard, About, 404
```

## JSON format

```json
{ "data": { "status": "ok", "database": "up", "time": "2026-01-01T10:00:00+07:00" } }
{ "error": { "code": "NOT_FOUND", "message": "Route not found" } }
```

## Adding a feature (example: "notes")

1. `models/note.go` - the GORM struct, then uncomment and extend `AutoMigrate` in `cmd/server/main.go`.
2. `repository/note.go` - queries.
3. `service/note.go` - rules.
4. `handler/note_handler.go` - HTTP layer, using `response.Success` / `response.Error`.
5. Register routes in `router/router.go`.
6. Frontend: add types in `types/`, an API module in `api/`, a view in `views/`, a route in `router/index.ts` and a link in `components/SideMenu.vue`.

## Notes
- Never commit `.env`; only the `.env.example` files are tracked.
- `FRONTEND_ORIGIN` must match the address you open in the browser (CORS).
  During development the Vite proxy forwards `/api` to `http://localhost:8080`,
  so the browser never makes a cross-origin call.
