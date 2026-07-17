# Organizational Mailbox API

A production-oriented Go API for querying mailbox data across an organizational hierarchy.

The service supports full-text-style substring search, structured filters, multi-field sorting, pagination, sparse field selection, and role-scoped subtree access. It uses PostgreSQL materialized paths and precomputed hierarchy metadata to keep read paths simple and predictable.

## Highlights

- Search across employee name, title, and department
- Exact and range filters for hierarchy depth and subtree size
- Multi-field sorting with deterministic tie-breaking
- Page-based pagination with result totals
- Sparse field selection
- Simulated organization-wide and subtree-scoped access
- Parameterized SQL and strict field whitelists
- PostgreSQL indexes for hierarchy, filtering, and substring search
- Small and large hierarchy seed generators

## Stack

Go · Gin · PostgreSQL · pgx · Docker Compose

## API

### `GET /api/v1/mailboxes`

Returns a paginated collection of organizational mailbox entries.

| Parameter | Type | Default | Description |
|---|---|---|---|
| `search` | string | | Partial match across name, title, and department |
| `department` | string | | Exact department filter |
| `org_depth` | int | | Exact hierarchy depth |
| `org_depth_gt` | int | | Hierarchy depth greater than |
| `org_depth_lt` | int | | Hierarchy depth less than |
| `sub_org_size_min` | int | | Minimum subtree size |
| `sub_org_size_max` | int | | Maximum subtree size |
| `sort` | string | `id ASC` | Comma-separated `field:direction` pairs |
| `page` | int | `1` | Page number |
| `page_size` | int | `20` | Items per page, up to 100 |
| `fields` | string | all | Comma-separated response fields |
| `role` | string | | Access simulation: `ceo` or `cto` |
| `employee_id` | int | | Required for `role=cto` to scope the result subtree |

Sortable and selectable fields:

`mailbox_identifier`, `user_full_name`, `job_title`, `department`, `org_depth`, `sub_organization_size`

### Examples

```bash
curl "http://localhost:8080/api/v1/mailboxes?search=engineer&page=1&page_size=5"
```

```bash
curl "http://localhost:8080/api/v1/mailboxes?department=Engineering&sort=org_depth:asc"
```

```bash
curl "http://localhost:8080/api/v1/mailboxes?fields=mailbox_identifier,user_full_name,department"
```

```bash
curl "http://localhost:8080/api/v1/mailboxes?role=cto&employee_id=2"
```

## Running locally

### Docker Compose

```bash
docker compose up -d db
make migrate-up
make seed
make run
```

The API will be available at `http://localhost:8080`.

### Development commands

```bash
make build
make run
make migrate-up
make migrate-down
make seed
make seed-large
make test
make race
make check
```

Override the local database URL when needed:

```bash
make run DATABASE_URL=postgres://user:pass@host:5432/database?sslmode=disable
```

## Architecture

```text
HTTP request
    |
    v
Gin handler
    |
    v
Validation and query normalization
    |
    v
Mailbox service and access-scope resolution
    |
    v
PostgreSQL repository
    |
    v
employees table and hierarchy indexes
```

The transport, orchestration, query-building, and domain concerns are separated into small packages:

```text
cmd/server            HTTP server entry point
cmd/migrate           database migration runner
cmd/seed              hierarchy seed generator
internal/api          HTTP handlers and request validation
internal/service      mailbox orchestration and access scoping
internal/repository   parameterized SQL and result scanning
internal/domain       query and response models
db/migrations         PostgreSQL schema and indexes
db/seeds              hierarchy-aware data generation
```

## Hierarchy model

The `employees` table combines two representations:

- `manager_id` stores the canonical parent-child relationship.
- `path` stores a materialized hierarchy path for efficient subtree filtering.

A subtree query can use a prefix condition such as:

```sql
WHERE path LIKE '/1/2/%'
```

The path column is indexed with `text_pattern_ops`, which allows PostgreSQL to optimize prefix matching without evaluating a recursive CTE for every request.

`org_depth`, `sub_organization_size`, and `path` are precomputed during data generation. This keeps the read path efficient at the cost of requiring safe recomputation when the hierarchy changes.

## Query safety

Filter values are always passed as SQL parameters. Dynamic identifiers such as selected columns and sort fields are resolved through strict API-to-database whitelists before query construction.

Stable pagination is maintained by adding `id ASC` as a deterministic tie-breaker after user-selected sort fields.

## Indexing strategy

- B-tree indexes for department, hierarchy depth, subtree size, and manager relationships
- `text_pattern_ops` index for materialized path prefixes
- Trigram GIN indexes for substring search across names, titles, and departments
- Path-format validation through a database check constraint

## Tradeoffs

### Offset pagination

Page-based pagination provides exact totals and simple client semantics, but deep pages require PostgreSQL to skip earlier rows. Cursor pagination would be a better fit for high-volume sequential browsing.

### Precomputed hierarchy metadata

Precomputation improves read performance but hierarchy mutations require coordinated updates to paths, depths, and subtree sizes. A write-heavy version would need a dedicated mutation strategy, background reconciliation, or database-supported hierarchy maintenance.

### Access simulation

The query parameters demonstrate subtree scoping but are not an authentication mechanism. A production system would derive identity and permissions from authenticated claims or middleware.

### Exact counts

Every paginated request performs a count query. Large deployments may prefer cached, estimated, or optional totals.

## Production evolution

- JWT or workload-identity authentication
- Middleware-based authorization
- Cursor pagination
- Structured logs, metrics, and distributed tracing
- Rate limiting and request budgets
- Safe hierarchy mutation workflows
- Cache invalidation for repeated queries
- Load testing against the large seed dataset

## License

MIT
