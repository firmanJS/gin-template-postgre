# Gin PostgreSQL Template

Boilerplate project Go dengan **Gin Framework**, **PostgreSQL**, arsitektur modular berbasis layered architecture, siap untuk production.

---

## Daftar Isi

- [Teknologi](#teknologi)
- [Arsitektur](#arsitektur)
- [Struktur Proyek](#struktur-proyek)
- [Flow Module](#flow-module)
- [Error Handling Flow](#error-handling-flow)
- [Cara Menjalankan](#cara-menjalankan)
- [API Endpoints](#api-endpoints)
- [Contoh Request](#contoh-request)
- [Membuat Module Baru](#membuat-module-baru)

---

## Teknologi

| Teknologi | Fungsi |
|---|---|
| **Go 1.21+** | Bahasa pemrograman |
| **Gin v1.10** | HTTP framework |
| **PostgreSQL** | Database relasional |
| **lib/pq** | Driver PostgreSQL |
| **jmoiron/sqlx** | Ekstensi database sql |
| **go-playground/validator** | Validasi request |
| **godotenv** | Load konfigurasi `.env` |
| **Lumberjack** | Log rotation (file size, age, backup) |
| **Air** | Hot reload development |
| **Docker Compose** | PostgreSQL container |

---

## Arsitektur

```
┌─────────────────────────────────────────────────────┐
│                    cmd/server/                       │
│                   main.go                           │
│         Entry point + Graceful Shutdown              │
│                                                     │
│                    cmd/migrate/                      │
│                   main.go                           │
│         Standalone migration CLI                     │
│         (baca .env → connect DB → apply SQL)         │
├─────────────────────────────────────────────────────┤
│                   internal/                          │
│  ┌──────────────┐ ┌──────────┐ ┌────────────────┐   │
│  │  transport/  │ │  config  │ │   database     │   │
│  │  router.go   │ │ .env     │ │   sqlx         │   │
│  │  wiring      │ │ loader   │ │   connect      │   │
│  │  semua modul │ └──────────┘ │   migration    │   │
│  └──────────────┘             │   runner        │   │
│  ┌──────────────┐ ┌──────────┐ └────────────────┘   │
│  │  middleware/  │ │  model   │                       │
│  │  error.go     │ │ domain   │                       │
│  │  AppError     │ │ structs  │                       │
│  │  ErrorHandler │ └──────────┘                       │
│  │  Recovery     │ ┌──────────────┐                   │
│  └──────────────┘ │  pkg/response │                   │
│                   │  JSON helpers │                   │
│                   └──────────────┘                   │
├─────────────────────────────────────────────────────┤
│                    module/{domain}/                   │
│  ┌──────────────┐ ┌──────────────┐                   │
│  │ {domain}.    │ │ {domain}.    │                   │
│  │ http.go      │ │ handler.go   │                   │
│  │ routes       │ │ handlers     │                   │
│  │ wiring       │ │ (parse → call│                   │
│  │              │ │  → respond)  │                   │
│  └──────────────┘ └──────────────┘                   │
│  ┌──────────────┐ ┌──────────────┐                   │
│  │ {domain}.    │ │ {domain}.    │                   │
│  │ service.go   │ │repository.go │                   │
│  │ interface    │ │ DB queries   │                   │
│  │ + impl       │ │ sqlx         │                   │
│  │ business     │ │ transactions │                   │
│  │ logic        │ └──────────────┘                   │
│  └──────────────┘ ┌──────────────┐                   │
│                   │ {domain}.    │                   │
│                   │ validation.go│                   │
│                   │ request      │                   │
│                   │ structs      │                   │
│                   │ + binding    │                   │
│                   │ tags         │                   │
│                   └──────────────┘                   │
├─────────────────────────────────────────────────────┤
│                    migrations/                        │
│               Raw SQL migration files                │
└─────────────────────────────────────────────────────┘
```

---

## Struktur Proyek

```
.
├── cmd/
│   ├── server/
│   │   └── main.go              # Entry point server
│   └── migrate/
│       └── main.go              # Standalone migration CLI
├── internal/
│   ├── transport/
│   │   └── router.go            # Centralized router (wiring semua module)
│   ├── config/
│   │   └── config.go            # Load .env + DSN builder
│   ├── database/
│   │   └── postgre.go           # Koneksi DB + migration runner
│   ├── middleware/
│   │   └── error.go             # AppError, ErrorHandler, Recovery
│   ├── model/
│   │   ├── todo.go              # Struct domain Todo
│   │   └── gallery.go           # Struct domain Gallery
│   ├── pkg/
│   │   ├── response/
│   │   │   └── response.go      # Helper response JSON
│   │   └── logger/
│   │       └── logger.go        # Logrus + lumberjack (file rotation)
├── module/
│   ├── todo/                    # Module Todo (CRUD)
│   │   ├── todo.http.go         #   Registrasi routes
│   │   ├── todo.handler.go      #   HTTP handlers
│   │   ├── todo.service.go      #   Business logic
│   │   ├── todo.repository.go   #   Database queries
│   │   ├── todo.validation.go   #   Struct request + validasi
│   │   └── todo.query.go        #   Query constants
│   ├── gallery/                 # Module Gallery (upload file)
│   │   ├── gallery.http.go
│   │   ├── gallery.handler.go
│   │   ├── gallery.service.go
│   │   ├── gallery.repository.go
│   │   ├── gallery.validation.go
│   │   └── gallery.query.go
│   └── preview/                 # Module Preview (serve file)
│       ├── preview.http.go
│       ├── preview.handler.go
│       └── preview.service.go
├── migrations/
│   └── 001_create_todos_table.sql
├── docker-compose.yml           # PostgreSQL container
├── .env                         # Environment variables
├── .air.toml                    # Konfigurasi Air (hot reload)
├── Makefile                     # Command helper
└── go.mod
```

---

## Flow Module

Setiap module mengikuti layered architecture yang sama:

```
 Request
   │
   ▼
┌─────────────┐
│  http.go    │  RegisterRoutes(r, handler)
│  routes     │  r.POST / r.GET / r.PUT / r.DELETE
└─────┬───────┘
      │
      ▼
┌─────────────┐
│ handler.go  │  → Parse request (c.ShouldBindJSON)
│  Handler    │  → Call service method
│             │  → Response (response.OK / Created / Error)
└─────┬───────┘
      │
      ▼
┌─────────────┐
│ service.go  │  → Business logic
│  Interface  │  → Database queries via sqlx
│  + Impl     │  → Transactions for update
│             │  → Return *AppError or error
└─────┬───────┘
      │ returns model.Todo
      ▼
   Response JSON
```

### Aliran Request Detail

```
Client
  │
  │  POST /api/v1/todos
  ▼
┌──────────────────────────────┐
│  Gin Router                  │
│  → middleware.ErrorHandler() │
│  → middleware.RecoveryHandler│
└──────────┬───────────────────┘
           │
           ▼
┌──────────────────────────────┐
│  todo.Handler.Create(c)      │
│                              │
│  1. c.ShouldBindJSON(&req)   │ ← binding tags divalidasi otomatis
│  2. req.Validate()           │ ← custom validation
│  3. h.svc.Create(req)        │ ← panggil service
│  4. response.Created(c, ...) │ ← kirim response
└──────────┬───────────────────┘
           │
           ▼
┌──────────────────────────────┐
│  todo.service.Create(req)    │
│                              │
│  1. INSERT INTO todos ...    │
│  2. RETURNING id, title, ... │
│  3. Scan ke model.Todo       │
│  4. return &todo, nil        │
└──────────────────────────────┘
```

---

## Error Handling Flow

```
Handler: c.Error(err)
    │
    ▼
ErrorHandler middleware
    │
    ├── *AppError           → JSON { status:false, message, data:null }
    ├── validator.ValidationErrors → JSON 422 { status:false, message:{...}, data:null }
    └── unknown error       → JSON 500 + logrus.WithError(err).Error(...)
```

### AppError Constructors

| Constructor | HTTP Status | Penggunaan |
|---|---|---|
| `NewBadRequest(msg)` | 400 | Request invalid |
| `NewNotFound(msg)` | 404 | Data tidak ditemukan |
| `NewInternalError(msg)` | 500 | Error internal |
| `NewValidationError(map)` | 422 | Validasi gagal |

### Response Format

```json
// Success (200)
{ "status": true, "message": "get data successfully", "data": { ... } }

// Success With Pagination (200)
{ "status": true, "message": "get data successfully", "data": [...],
  "meta": { "total_per_page": 10, "page": 1, "limit": 10, "total_data": 50, "total_page": 5 } }

// Created (201)
{ "status": true, "message": "create data successfully", "data": { ... } }

// No Content (204)
// (empty body)

// Error (400/404/422/500)
{ "status": false, "message": "Todo with id 1 not found", "data": null }

// Validation Error (422)
{ "status": false, "message": { "Title": "required" }, "data": null }

// Validation Error (422)
{ "status": "error", "message": "Validation failed",
  "details": { "Title": "required", "Description": "max" } }
```

---

## Cara Menjalankan

### Prasyarat

- Go 1.21+
- Docker & Docker Compose (untuk PostgreSQL)
- Air (untuk hot reload, opsional)

```bash
# Install Air (jika belum ada)
go install github.com/air-verse/air@latest
```

### 1. Clone & Setup

```bash
git clone <repo-url> gin-postgre-template
cd gin-postgre-template
```

### 2. Jalankan PostgreSQL via Docker

```bash
make db-up
```

Atau manual:

```bash
docker compose up -d
```

Perintah ini akan menjalankan PostgreSQL 16 di port `5432` dengan:

| Parameter | Value |
|---|---|
| User | `postgres` |
| Password | `postgres` |
| Database | `gin_template` |

### 3. Konfigurasi Environment

Edit `.env` sesuai kebutuhan (default sudah sesuai dengan Docker di atas):

```env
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

### 4. Jalankan Migration

```bash
make migrate
```

Atau manual:

```bash
go run cmd/migrate/main.go
```

Migration akan membaca file `.sql` dari folder `migrations/` dan menjalankan yang belum diaplikasikan. Progress dicatat di tabel `schema_migrations`.

### 5. Jalankan Server

```bash
# Mode development dengan hot reload
make air

# Atau langsung
make run

# Build binary
make build && ./bin/server
```

Server akan berjalan di `http://localhost:8080`.

### 6. Perintah Lainnya

```bash
make db-up       # Start PostgreSQL (Docker)
make db-down     # Stop PostgreSQL
make db-reset    # Reset database (hapus volume + start ulang)
make migrate     # Run migration (standalone CLI)
make air         # Hot reload development
make build       # Build binary
```

---

## API Endpoints

| Method | Endpoint | Deskripsi |
|---|---|---|
| `GET` | `/health` | Health check |
| `POST` | `/api/v1/todos` | Buat todo baru |
| `GET` | `/api/v1/todos` | List todos (`?search=&title=&page=&per_page=`) |
| `GET` | `/api/v1/todos/:id` | Detail todo |
| `PUT` | `/api/v1/todos/:id` | Update todo |
| `DELETE` | `/api/v1/todos/:id` | Soft delete todo |
| `POST` | `/api/v1/galleries` | Upload gallery (multipart: title + file) |
| `GET` | `/api/v1/galleries` | List galleries (`?search=&page=&per_page=`) |
| `GET` | `/api/v1/galleries/:id` | Detail gallery |
| `PUT` | `/api/v1/galleries/:id` | Update gallery (multipart) |
| `DELETE` | `/api/v1/galleries/:id` | Soft delete gallery |
| `GET` | `/api/v1/preview/*filepath` | Preview file gambar |
| `GET` | `/api/v1/preview/*filepath?download=true` | Download file gambar |

---

## Contoh Request

### Create Todo

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Belajar Golang", "description": "Baca dokumentasi Gin"}'
```

**Response:**

```json
{
  "status": true,
  "message": "create data successfully",
  "data": {
    "id": 1,
    "title": "Belajar Golang",
    "description": "Baca dokumentasi Gin",
    "is_completed": false,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### List Todos (Pagination)

```bash
curl "http://localhost:8080/api/v1/todos?page=1&per_page=10"
```

**Response:**

```json
{
  "status": true,
  "message": "get data successfully",
  "data": [...],
  "meta": {
    "total_per_page": 10,
    "page": 1,
    "limit": 10,
    "total_data": 25,
    "total_page": 3
  }
}
```

### Update Todo

```bash
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Belajar Gin Framework", "is_completed": true}'
```

### Delete Todo

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/1
```

**Response:** `204 No Content`

---

## Membuat Module Baru

Module baru dibuat dengan 6 file + 1 model + 1 migration:

### Step-by-step

**1. `module/{domain}/{domain}.validation.go`**

```go
package {domain}

type CreateRequest struct {
    Name string `json:"name" binding:"required,min=1,max=100"`
}

type UpdateRequest struct {
    Name *string `json:"name" binding:"omitempty,min=1,max=100"`
}

type ListQuery struct {
    Page    int    `form:"page" binding:"omitempty,min=1"`
    PerPage int    `form:"per_page" binding:"omitempty,min=1,max=100"`
    Search  string `form:"search"`
}
```

**2. `module/{domain}/{domain}.query.go`**

```go
package {domain}

const (
    selectAllFields = `id, name, created_at, updated_at`
)
```

**3. `module/{domain}/{domain}.repository.go`**

```go
package {domain}

type Repository interface {
    Create(req CreateRequest) (*model.Foo, error)
    FindByID(id int64) (*model.Foo, error)
    FindAll(limit, offset int, search string) ([]model.Foo, error)
    Count(search string) (int, error)
    Update(id int64, req UpdateRequest) (*model.Foo, error)
    SoftDelete(id int64) (int64, error)
}

type repository struct { db *sqlx.DB }

func NewRepository(db *sqlx.DB) Repository { return &repository{db: db} }

func (r *repository) FindAll(limit, offset int, search string) ([]model.Foo, error) {
    var items []model.Foo
    err := r.db.Select(&items,
        `SELECT `+selectAllFields+` FROM foos
         WHERE deleted_at IS NULL
           AND ($1 = '' OR name ILIKE '%' || $1 || '%')
         ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
        search, limit, offset,
    )
    ...
}
```

**4. `module/{domain}/{domain}.service.go`**

```go
package {domain}

type Service interface {
    Create(req CreateRequest) (*model.Foo, error)
    GetByID(id int64) (*model.Foo, error)
    List(query ListQuery) ([]model.Foo, int, error)
    Update(id int64, req UpdateRequest) (*model.Foo, error)
    Delete(id int64) error
}

type service struct { repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }
```

**5. `module/{domain}/{domain}.handler.go`**

```go
package {domain}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }
```

**6. `module/{domain}/{domain}.http.go`**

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

**7. Wire di `internal/transport/router.go`**

```go
repo := {domain}.NewRepository(db)
svc := {domain}.NewService(repo)
hdl := {domain}.NewHandler(svc)
{domain}.RegisterRoutes(api, hdl)
```

**8. Model di `internal/model/`**

```go
type Foo struct {
    ID   int64  `db:"id" json:"id"`
    Name string `db:"name" json:"name"`
}
```

**9. Migrasi SQL di `migrations/`**

```sql
CREATE TABLE IF NOT EXISTS foos ( ... );
```

---

## License

MIT
