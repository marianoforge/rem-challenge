# Candidates App

A small full-stack application to manage a list of candidates. Built as a code challenge.

- **Backend**: Go 1.22 · `net/http` (stdlib) · PostgreSQL 16 · `pgx/v5`
- **Frontend**: React 19 · TypeScript (strict) · Vite · Tailwind CSS v4 · shadcn/ui · TanStack Query · React Hook Form + Zod
- **Infra**: Docker Compose · multi-stage Dockerfiles · Nginx

---

## Table of contents

- [Features](#features)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Architecture](#architecture)
- [Project structure](#project-structure)
- [API reference](#api-reference)
- [Testing](#testing)
- [Design decisions](#design-decisions)
- [Available commands](#available-commands)

---

## Features

| #   | Feature                                                 | Status |
| --- | ------------------------------------------------------- | ------ |
| 1   | Paginated candidate list (picture, name, email, skills) | ✅     |
| 2   | Candidate detail page with its own route                | ✅     |
| 3   | Create candidate (validated form, redirects to detail)  | ✅     |
| 4   | Edit candidate (prefilled form, redirects to detail)    | ✅     |
| 5   | Persistence on PostgreSQL with embedded migrations      | ✅     |
| 6   | Delete candidate with confirmation dialog (bonus)       | ✅     |
| 7   | Unit & integration tests on both ends (bonus)           | ✅     |

---

## Quick start

### Prerequisites

- **Docker** (for the database)
- **Go 1.22+**
- **Node.js 18+**

### Run everything locally with one command

```bash
git clone <repo>
cd code-challenge
cp .env.example .env
npm install
npm start
```

`npm start` boots PostgreSQL in Docker, the Go backend, and the Vite dev server in parallel.

| Service  | URL                   |
| -------- | --------------------- |
| Frontend | http://localhost:5173 |
| Backend  | http://localhost:8080 |
| Database | `localhost:5433`      |

### Or run everything in Docker

```bash
make up
```

Builds and runs the full stack (db + server + web behind Nginx). The frontend is served on http://localhost.

---

## Configuration

All configuration is done through environment variables. Copy `.env.example` to `.env` and adjust as needed.

| Variable            | Default                                                                  | Description                         |
| ------------------- | ------------------------------------------------------------------------ | ----------------------------------- |
| `POSTGRES_DB`       | `candidates`                                                             | Postgres database name              |
| `POSTGRES_USER`     | `postgres`                                                               | Postgres user                       |
| `POSTGRES_PASSWORD` | `postgres`                                                               | Postgres password                   |
| `DATABASE_URL`      | `postgres://postgres:postgres@localhost:5433/candidates?sslmode=disable` | Full connection string              |
| `UPLOADS_DIR`       | `./uploads`                                                              | Where the API stores picture files  |
| `PUBLIC_BASE_URL`   | `http://localhost:8080`                                                  | Base URL used to build picture URLs |
| `MAX_UPLOAD_BYTES`  | `10485760` (10 MB)                                                       | Maximum picture size                |

> **Note**: `.env` is gitignored. Only `.env.example` is committed. New developers run `cp .env.example .env` after cloning.

---

## Architecture

### Backend — clean layers

```
server/
├── cmd/server/        entrypoint, dependency wiring
└── internal/
    ├── candidate/     handler · repository (interface + pg impl) · model · validation
    ├── config/        env var loading
    ├── db/            postgres connection + embedded SQL migrations
    ├── httpx/         response helpers, structured field errors
    └── storage/       picture store (filesystem impl behind an interface)
```

- The `Handler` depends on a `Repository` interface and a `PictureStore` interface, both implemented in their own packages. Tests use hand-written mocks instead of a mocking library.
- Migrations live in `internal/db/migrations/*.sql` and are embedded into the binary via `go:embed`. A small custom runner tracks them in a `schema_migrations` table. No external migration tooling needed.
- Validation is done with explicit, dedicated functions (`CreateRequest.Validate()`) returning structured `[]FieldError`. Messages are user-friendly and meant to be rendered as-is.

### Frontend — feature-first

```
web/src/
├── app/                       layout, router
├── components/
│   ├── shared/                PageHeader, EmptyState, ConfirmDialog
│   └── ui/                    shadcn primitives
├── features/candidates/
│   ├── api.ts                 typed API client
│   ├── types.ts               domain types
│   ├── components/            CandidateCard, CandidateForm, CandidatePagination
│   ├── hooks/                 useCandidates, useCandidate, useCreate/Update/Delete
│   └── pages/                 CandidatesListPage, CandidateDetailPage, CandidateFormPage
├── lib/
│   └── http.ts                fetch wrapper + ApiError
└── test/                      MSW server, handlers, render helpers
```

- All cross-cutting state (server data, caching, mutations) lives in **TanStack Query** with scoped query keys (`['candidates', 'list', page]` vs `['candidates', 'detail', id]`).
- Forms use **React Hook Form + Zod**. Server-side validation errors are mapped onto fields automatically via the structured error format.
- Routes are lazy-loaded (`createBrowserRouter` + dynamic `import()`). Each page lives in its own bundle.

### Routing

| Route                  | Page           |
| ---------------------- | -------------- |
| `/`                    | Candidate list |
| `/candidates/new`      | Create form    |
| `/candidates/:id`      | Detail         |
| `/candidates/:id/edit` | Edit form      |

---

## Project structure

```
code-challenge/
├── server/             Go API
├── web/                React app
├── docker-compose.yml  db + server + web
├── Makefile            DX shortcuts
├── package.json        npm start orchestrator (concurrently)
└── .env.example        env template
```

---

## API reference

All endpoints are mounted at the root of the server (e.g. `http://localhost:8080`) and behind `/api/` when accessed through the web service / Vite proxy.

### `GET /candidates?page=N`

Paginated list. Returns up to **25** items per page.

```json
{
  "status": 200,
  "data": {
    "total": 80,
    "candidates": [
      {
        "id": 1,
        "first_name": "John",
        "last_name": "Doe",
        "email": "john@example.com",
        "phone": "+1-555-0100",
        "picture": "http://localhost:8080/uploads/<uuid>.jpg",
        "skills": ["Java", "Kotlin"]
      }
    ],
    "pagination": { "per_page": 25, "page": 1, "total_pages": 4 }
  }
}
```

### `GET /candidates/{id}`

Returns a single candidate or `404` if it doesn't exist.

### `POST /candidates`

Creates a candidate. Expects **`multipart/form-data`** with the following fields:

| Field        | Type        | Required | Notes                                   |
| ------------ | ----------- | -------- | --------------------------------------- |
| `first_name` | string      | yes      |                                         |
| `last_name`  | string      | yes      |                                         |
| `email`      | string      | yes      | must be a valid email, must be unique   |
| `phone`      | string      | yes      |                                         |
| `picture`    | file        | yes      | JPEG / PNG / WebP, ≤ `MAX_UPLOAD_BYTES` |
| `skills`     | string (×N) | no       | repeat the field for each skill         |

Returns `201` with the created candidate (including the public `picture` URL).

### `PATCH /candidates/{id}`

Same payload as `POST`, but the `picture` is optional. When a new picture is uploaded, the previous file is deleted from disk.

### `DELETE /candidates/{id}`

Deletes the candidate and its picture file. Returns `204`.

### Error format

All error responses share the same shape:

```json
{
  "status": 400,
  "errors": [
    { "field": "email", "message": "Enter a valid email address" },
    { "message": "internal server error" }
  ]
}
```

`field` is optional (omitted for non-form errors). The frontend uses `field` to highlight the offending input.

---

## Testing

### Backend

```bash
cd server
go test ./...
```

Coverage includes:

- **Handler tests** (`handler_test.go`) using `httptest` and hand-written mocks for the repository and the picture store.
- **Validator tests** (`validator_test.go`) — table-driven tests for every field rule.

### Frontend

```bash
cd web
npm test          # one-off run
npm run test:watch
```

Coverage includes:

- **Unit tests** for `CandidatePagination` and `CandidateForm` (validation, FormData payload, server error mapping).
- **Integration tests** for `CandidatesListPage` against a mocked API using **MSW** (success, empty, error states).

---

## Design decisions

### Pictures: filesystem + URL, not base64 in the DB

The original challenge sample stored pictures as `data:` URIs. Real apps don't: it bloats the database, kills HTTP caching, and can't be served by a CDN.

The API stores picture files on disk (`UPLOADS_DIR`), persists only the public URL in the DB, and serves files via a static `/uploads/` endpoint. The frontend uploads them as `multipart/form-data`.

### Error responses: `{ field, message }[]`

The original spec returned `errors: string[]`. That format is hard to map to form inputs. The current API returns structured `[{ field?, message }]` so the frontend can call `setError('email', { message })` directly.

### Pagination: server-side, fixed page size

25 candidates per page, computed in the handler. The backend returns `{ total, candidates, pagination: { page, per_page, total_pages } }`. The frontend never hardcodes the page size.

### Migrations: in-house runner with `go:embed`

Migrations are plain SQL files embedded in the binary. A 60-line runner applies them in order and tracks them in `schema_migrations`. No external tool (no `golang-migrate`, no `goose`) — fewer moving parts.

### Validation: explicit functions, not a library

Backend validation uses simple functions returning `[]FieldError`. Messages are written to be user-friendly out of the box. For this scope, a library like `go-playground/validator` would be overkill.

### Detail / Create / Edit as separate routes

The challenge explicitly asks for the candidate detail to live on its own route, and for create/edit to redirect to the detail page on success. The app uses dedicated routes for all three flows (`/candidates/new`, `/candidates/:id`, `/candidates/:id/edit`).

---

## Available commands

### Root

```bash
npm start          # full local stack (db in Docker + server + web)
```

### `make`

```bash
make db            # start the database in Docker
make server        # run the backend locally
make web           # run the frontend dev server
make up            # build & run everything in Docker
make build         # build Docker images only
make down          # stop containers
```

### Backend

```bash
cd server
go run ./cmd/server
go test ./...
go build ./cmd/server
```

### Frontend

```bash
cd web
npm start          # dev server (vite)
npm run build      # type-check + production build
npm test           # vitest
npm run lint       # eslint
```
