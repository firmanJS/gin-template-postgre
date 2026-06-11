# AGENTS.md — Project Memory

## Tech Stack
- **Framework:** Gin v1.10
- **Database:** PostgreSQL 16 via Docker Compose (`lib/pq` + `sqlx`)
- **Validation:** `go-playground/validator` (gin binding tags)
- **Logging:** Logrus (JSON in production, text in dev)
- **Config:** `.env` loaded via godotenv
- **Hot Reload:** Air (`.air.toml`)
- **Migrations:** Run via `cmd/migrate/main.go` (standalone CLI, reads `.env`)

## Architecture
```
cmd/server/main.go         — entry point, graceful shutdown, wiring
cmd/migrate/main.go        — standalone migration CLI
docker-compose.yml         — PostgreSQL 16 container
internal/
  transport/router.go      — centralized router (create engine, wire all modules)
  config/                  — env loader, DSN builder
  database/                — sqlx connect + auto migration runner (SQL files)
  middleware/error.go      — AppError types, ErrorHandler, RecoveryHandler
  model/                   — domain structs (db + json tags)
  pkg/response/            — unified JSON response helpers
module/
  {domain}/
    {domain}.http.go       — route registration (func RegisterRoutes)
    {domain}.handler.go    — gin handlers (parse → call service → respond)
    {domain}.service.go    — interface + impl (business logic)
    {domain}.repository.go — interface + impl (sqlx DB queries)
    {domain}.validation.go — request structs (binding tags, custom Validate)
    {domain}.query.go      — SQL query constants (selectAllFields)
migrations/                — raw SQL migration files (applied via cmd/migrate)

Current modules: todo, gallery, preview

```

## Module Pattern (copy-paste this for new modules)

### 1. `module/{domain}/validation.go`
```go
package {domain}

type CreateRequest struct {
  Name string `json:"name" binding:"required,min=1,max=100"`
}

type UpdateRequest struct {
  Name *string `json:"name" binding:"omitempty,min=1,max=100"`
}
```

### 2. `module/{domain}/service.go`
```go
package {domain}

type Service interface {
  Create(req CreateRequest) (*model.Foo, error)
  GetByID(id int64) (*model.Foo, error)
  List(page, perPage int) ([]model.Foo, int, error)
  Update(id int64, req UpdateRequest) (*model.Foo, error)
  Delete(id int64) error
}

type service struct { db *sqlx.DB }

func NewService(db *sqlx.DB) Service { return &service{db: db} }
```

### 3. `module/{domain}/handler.go`
```go
package {domain}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }
```

### 4. `module/{domain}/http.go`
```go
package {domain}

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
  r.POST("/{resources}", h.Create)
  r.GET("/{resources}", h.List)
  r.GET("/{resources}/:id", h.GetByID)
  r.PUT("/{resources}/:id", h.Update)
  r.DELETE("/{resources}/:id", h.Delete)
}
```

### 5. Wire in `internal/transport/router.go`
```go
svc := {domain}.NewService(db)
hdl := {domain}.NewHandler(svc)
{domain}.RegisterRoutes(api, hdl)
```

### 6. Add model in `internal/model/`
```go
type Foo struct {
  ID   int64  `db:"id" json:"id"`
  Name string `db:"name" json:"name"`
}
```

### 7. Add migration in `migrations/`
```sql
CREATE TABLE IF NOT EXISTS foos ( ... );
```

> **Migrations run via standalone CLI** — `go run cmd/migrate/main.go` or `make migrate`. Reads `.env`, connects to DB, applies unapplied `.sql` files from `migrations/`, tracks in `schema_migrations` table.

## File Naming Convention
- Setiap file dalam module diawali prefix nama module: `{module}.handler.go`, `{module}.service.go`, dst.
- Contoh: `todo.handler.go`, `gallery.repository.go`, `preview.http.go`

## Preview Module (file serving)
- Route: `GET /api/v1/preview/*filepath` — serve file dari `uploads/` directory
- Security: `filepath.Clean()` + `filepath.EvalSymlinks()` + prefix check — cegah directory traversal
- Query param `?download=true` → force download via `Content-Disposition: attachment`
- Hanya allow ekstensi gambar: .jpg, .jpeg, .png, .webp, .gif
- Tidak butuh DB — akses file system langsung

## Gallery Module (file upload)
- Multipart form: `title` (string) + `file` (upload)
- File disimpan di `uploads/gallery/{uuid}.{ext}`
- Ekstensi allowed: .jpg, .jpeg, .png, .webp (max 5MB)
- Search via `?search=` → `title ILIKE '%search%'`
- Menggunakan `selectAllFields` (query.go) — tidak pakai `SELECT *`

## Conventions

### Error Handling
- Business errors: return `*middleware.AppError` from service
- Unknown errors: return `fmt.Errorf("context: %w", err)` — caught by `ErrorHandler` as 500
- Handler errors: `_ = c.Error(err)` — caught by `ErrorHandler` middleware
- Never use `c.JSON` for errors; use `c.Error()` or `response.Error()`

### Error response flow:
```
handler: c.Error(err)  →  ErrorHandler: switch on type  →  JSON error
```

### AppError constructors:
```go
middleware.NewBadRequest(msg)       // 400
middleware.NewNotFound(msg)         // 404
middleware.NewInternalError(msg)    // 500
middleware.NewValidationError(map)  // 422
```

### Response Helpers
```go
response.OK(c, "msg", data)                // 200 { status:true, message, data }
response.Created(c, "msg", data)           // 201
response.NoContent(c)                      // 204
response.JSONWithMeta(c, 200, "", data, &meta)  // 200 with pagination
response.Error(c, 400, "msg")              // error { status:false, message, data:null }
```

### Database
- `sqlx` named queries not used — always `$1, $2, ...`
- Soft delete via `deleted_at IS NULL` / `SET deleted_at = NOW()`
- Update uses `SELECT FOR UPDATE` within a transaction
- Always return `fmt.Errorf("context: %w", err)` wrapping real error
- Query constants in `{module}.query.go` with `selectAllFields` (explicit columns, no `SELECT *`)
- Repository layer memisahkan query SQL dari service
- Search via parameterized ILIKE: `($1 = '' OR column ILIKE '%' || $1 || '%')`

### Validation
- Gin binding tags on request structs (`binding:"required,min=1,max=200"`)
- Pointer fields for partial updates (`*string`, `*bool`, `*int64`)
- `c.ShouldBindJSON(&req)` in handler

### Response Format
```json
// success
{ "status": true, "message": "...", "data": {...}, "meta": {...} }
// with pagination
{ "status": true, "message": "...", "data": [...],
  "meta": { "total_per_page": 10, "page": 1, "limit": 10, "total_data": 100, "total_page": 10 } }
// error
{ "status": false, "message": "...", "data": null }
```

### Logging
- Use `logrus.WithField()` / `logrus.WithError()` — never raw `logrus.Info()`
- Always include error context: `logrus.WithError(err).Error("human message")`
- **Production:** JSON format + file rotation via `lumberjack` (configured in `.env`)
- **Development:** Colored text format to stdout only
- Rotation config: `LOG_MAX_SIZE` (MB), `LOG_MAX_AGE` (days), `LOG_MAX_BACKUP`, `LOG_COMPRESS`

## Commands
```sh
make run          # go run cmd/server/main.go
make air          # hot reload via Air
make build        # go build -o bin/server cmd/server/main.go
make db-up        # docker compose up -d (start PostgreSQL)
make db-down      # docker compose down
make db-reset     # docker compose down -v && up (reset data)
make migrate      # go run cmd/migrate/main.go
go mod tidy       # after adding dependencies
```

## Project Config (`.env`)
```
APP_PORT=8080
APP_ENV=development
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=gin_template
DB_SSLMODE=disable
LOG_FILE=logs/app.log
LOG_LEVEL=info
LOG_MAX_SIZE=100
LOG_MAX_AGE=30
LOG_MAX_BACKUP=7
LOG_COMPRESS=true
```

## Adding Dependencies
1. `go get github.com/foo/bar`
2. Update `go.mod` require block
3. Run `go mod tidy`
4. Verify with `go build ./...` and `go vet ./...`
