# Mailbox Organizational Hierarchy API

REST API for querying mailbox data within an organizational hierarchy. Supports search, filtering, multi-field sorting, pagination, field selection, and RBAC-simulated subtree scoping.

**Stack**: Go, Gin, PostgreSQL 15, pgx, Docker Compose

## Prerequisites

- Go 1.25+
- PostgreSQL 15+
- Make

Or use Docker Compose to run everything.

## Quick Start

### Option A: Local PostgreSQL

```bash
# Create the database (if it doesn't exist)
psql postgres://postgres:postgres@localhost:5433 -c "CREATE DATABASE mailbox_org;"

# Run migrations
make migrate-up

# Seed the database (34 employees, 5 levels, 6 departments)
make seed

# Start the server on :8080
make run
```

### Option B: Docker Compose

```bash
docker compose up -d
make migrate-up
make seed
```

The API is available at `http://localhost:8080`.

### Makefile Targets

| Target | Description |
|---|---|
| `make build` | Compile the server binary to `bin/server` |
| `make run` | Build and start the server |
| `make migrate-up` | Apply database migrations |
| `make migrate-down` | Roll back database migrations |
| `make seed` | Seed the database with sample hierarchy data |
| `make test` | Run all tests |

Override the database URL: `make run DATABASE_URL=postgres://user:pass@host:5433/dbname?sslmode=disable`

## API

### `GET /api/v1/mailboxes`

Returns a paginated list of mailbox entries with filtering, sorting, and field selection.

### Query Parameters

| Parameter | Type | Default | Description |
|---|---|---|---|
| `search` | string | | Partial match across name, title, department (ILIKE) |
| `department` | string | | Exact department filter |
| `org_depth` | int | | Exact org depth match |
| `org_depth_gt` | int | | Org depth greater than |
| `org_depth_lt` | int | | Org depth less than |
| `sub_org_size_min` | int | | Minimum sub-organization size |
| `sub_org_size_max` | int | | Maximum sub-organization size |
| `sort` | string | `id:asc` | Comma-separated `field:direction` pairs |
| `page` | int | 1 | Page number (min: 1) |
| `page_size` | int | 20 | Items per page (min: 1, max: 100) |
| `fields` | string | all | Comma-separated field selection |
| `role` | string | | RBAC simulation: `ceo` or `cto` |
| `employee_id` | int | | Required when `role=cto` — scopes to subtree |

**Sortable / selectable fields**: `mailbox_identifier`, `user_full_name`, `job_title`, `department`, `org_depth`, `sub_organization_size`

### Example Requests

Default list:
```bash
curl "http://localhost:8080/api/v1/mailboxes"
```

Search with pagination:
```bash
curl "http://localhost:8080/api/v1/mailboxes?search=engineer&page=1&page_size=5"
```

Filter by department, sort by org depth:
```bash
curl "http://localhost:8080/api/v1/mailboxes?department=Engineering&sort=org_depth:asc"
```

Field selection:
```bash
curl "http://localhost:8080/api/v1/mailboxes?fields=mailbox_identifier,user_full_name,department"
```

Range filters:
```bash
curl "http://localhost:8080/api/v1/mailboxes?org_depth_gt=1&org_depth_lt=4&sub_org_size_min=2"
```

Multi-field sort:
```bash
curl "http://localhost:8080/api/v1/mailboxes?sort=department:asc,org_depth:desc&page_size=10"
```

RBAC — CEO sees all:
```bash
curl "http://localhost:8080/api/v1/mailboxes?role=ceo"
```

RBAC — CTO sees subtree only:
```bash
curl "http://localhost:8080/api/v1/mailboxes?role=cto&employee_id=2"
```

### Example Response

```json
{
  "data": [
    {
      "mailbox_identifier": "bob.smith@company.com",
      "user_full_name": "Bob Smith",
      "job_title": "CTO",
      "department": "Engineering",
      "org_depth": 1,
      "sub_organization_size": 13
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 34,
    "total_pages": 2
  }
}
```

### Error Response

```json
{
  "error": "invalid sort field: salary. Allowed fields: department, job_title, mailbox_identifier, org_depth, sub_organization_size, user_full_name"
}
```

## Project Structure

```
├── cmd/
│   ├── server/main.go        # HTTP server entry point
│   ├── migrate/main.go       # Migration runner
│   └── seed/main.go          # Seed data loader
├── internal/
│   ├── api/
│   │   ├── handler.go        # Thin HTTP handler
│   │   ├── dto.go            # Response DTOs
│   │   └── validation.go     # Query parameter parsing and validation
│   ├── service/
│   │   └── mailbox_service.go # Business logic and RBAC orchestration
│   ├── repository/
│   │   └── employee_repo.go  # Dynamic SQL builder, parameterized queries
│   └── domain/
│       ├── employee.go       # Domain model, field mappings
│       └── query.go          # Filter, sort, pagination structs
├── db/
│   ├── migrations/           # SQL migration files
│   └── seeds/seed.go         # Hierarchy-aware seed generation
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── go.mod
```

## Design Decisions

### Adjacency List + Materialized Path

The `employees` table uses a hybrid model: `manager_id` (adjacency list) for the canonical parent-child relationship, plus a precomputed `path` column (materialized path) for O(1) subtree queries. This avoids recursive CTEs at query time — `WHERE path LIKE '/1/2/%'` uses a B-tree index with `text_pattern_ops`.

### Precomputed Hierarchy Fields

`org_depth`, `sub_organization_size`, and `path` are computed during seeding, not at query time. At 500K rows, computing subtree sizes via recursive CTEs per request would be O(n). Precomputing makes every query O(1) for these fields. The tradeoff is stale data on hierarchy changes, which is acceptable since this system has no mutation API.

### Indexing Strategy

- **B-tree indexes** on `department`, `org_depth`, `sub_organization_size`, `manager_id` for equality and range filters
- **B-tree with `text_pattern_ops`** on `path` for `LIKE` prefix matching (RBAC subtree queries)
- **GIN trigram indexes** on `full_name`, `job_title`, `department` for `ILIKE '%term%'` substring search
- **CHECK constraint** on `path` enforcing the `^/([0-9]+/)+$` format

### Single Table Design

All data lives in one `employees` table — no JOINs on the hot read path. Departments are stored as strings rather than normalized into a separate table. Acceptable for this scope; in production, a departments table would prevent typos and enable department-level queries.

## Tradeoffs

### OFFSET Pagination

OFFSET pagination is simple and meets the requirement for exact `total` and `total_pages`. However, at high page numbers (e.g., page 25000 of 500K rows), PostgreSQL must skip 490K+ rows before returning results. **Production alternative**: cursor/keyset pagination using `(sort_field, id)` — provides O(1) page access regardless of depth and eliminates the need for `COUNT(*)` queries.

### GIN Index Write Overhead

Trigram GIN indexes are expensive to maintain on writes (each INSERT/UPDATE rebuilds the index entry). This is acceptable because the system is read-heavy — writes only happen during seeding. In a write-heavy system, partial indexes or deferred index builds would be needed.

### RBAC Simulation

The `role` and `employee_id` query parameters simulate RBAC for demonstration purposes. This is not secure — anyone can pass `role=ceo`. In production, the viewer's identity and role would come from JWT claims extracted by authentication middleware, never from client-controlled query parameters.

### COUNT(*) for Pagination

Every paginated request runs a separate `COUNT(*)` query. With indexed filters, PostgreSQL typically uses index-only or bitmap scans, keeping this fast. Without filters, it scans the full table. **Production alternatives**: estimated counts via `pg_class.reltuples` for unfiltered queries, count caching with short TTL, or switching to cursor pagination (which eliminates counts entirely).

### Trigram Search vs. Full-Text Search

`pg_trgm` with `ILIKE` provides true substring matching (`search=ohn` matches "John"). PostgreSQL full-text search (`tsvector`/`tsquery`) is better for natural language queries (stemming, ranking) but does not support arbitrary substring matching.

## Production Improvements

- **Cursor pagination** for O(1) page access at any depth
- **JWT authentication** with role claims in middleware
- **Hierarchy mutation API** with trigger-based recomputation of `org_depth`, `sub_organization_size`, `path`
- **Structured logging and tracing** (OpenTelemetry)
- **Rate limiting** on the search endpoint
- **Redis caching** for frequent queries with TTL-based invalidation
- **Database connection pool tuning** via pgxpool configuration
