## Context

This is a greenfield Go backend service for a mailbox organizational hierarchy API. The system models an employee hierarchy (up to 500K employees) with precomputed metrics, exposes it via a single REST endpoint with rich querying, and must demonstrate production-grade design decisions.

Stack: Go + Gin + PostgreSQL (pgx driver) + SQL migrations + Docker Compose.

## Goals / Non-Goals

**Goals:**
- Design a schema that supports efficient querying at 500K rows without full table scans
- Precompute all hierarchy metrics (org_depth, sub_organization_size, path) at seed/write time
- Support search, filtering, sorting, pagination, field selection, and RBAC in a single endpoint
- Follow clean layered architecture with thin handlers
- Provide realistic seed data and comprehensive tests

**Non-Goals:**
- Real-time hierarchy updates (hierarchy is seeded, not mutated via API)
- Cursor-based pagination (OFFSET is required; cursor discussed in README only)
- Authentication/authorization middleware (RBAC is demonstrated via query parameter, not JWT)
- GraphQL, gRPC, or any protocol beyond REST
- Distributed systems, caching layers, or message queues

---

## Decisions

### 1. Database Schema

**Decision**: Single `employees` table with adjacency list + materialized path hybrid.

```sql
CREATE TABLE employees (
    id              BIGSERIAL PRIMARY KEY,
    mailbox_identifier VARCHAR(255) NOT NULL UNIQUE,
    full_name       VARCHAR(255) NOT NULL,
    job_title       VARCHAR(255) NOT NULL,
    department      VARCHAR(255) NOT NULL,
    manager_id      BIGINT REFERENCES employees(id),
    org_depth       INT NOT NULL DEFAULT 0,
    sub_organization_size INT NOT NULL DEFAULT 0,
    path            TEXT NOT NULL DEFAULT '/',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

**Rationale**: A single table avoids JOINs on the hot read path. The adjacency list (manager_id) preserves the canonical parent-child relationship for writes/mutations, while the materialized path enables O(1) subtree queries for RBAC without recursive CTEs. Precomputed org_depth and sub_organization_size avoid expensive tree traversals at query time.

**Alternatives considered**:
- Closure table: More flexible for arbitrary ancestor queries, but requires a separate table and JOINs — overkill when we only need subtree filtering and depth.
- Nested sets: Faster range queries but extremely expensive on updates (re-numbering). Not worth it for an adjacency-list assignment.

---

### 2. Indexing Strategy

**Decision**: B-tree indexes for equality/range filters, GIN trigram indexes for text search.

```sql
-- Enable trigram extension
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- B-tree indexes for filtering and sorting
CREATE INDEX idx_employees_department ON employees (department);
CREATE INDEX idx_employees_org_depth ON employees (org_depth);
CREATE INDEX idx_employees_sub_org_size ON employees (sub_organization_size);
CREATE INDEX idx_employees_manager_id ON employees (manager_id);
CREATE INDEX idx_employees_path ON employees USING btree (path text_pattern_ops);

-- GIN trigram indexes for partial text search
CREATE INDEX idx_employees_full_name_trgm ON employees USING gin (full_name gin_trgm_ops);
CREATE INDEX idx_employees_job_title_trgm ON employees USING gin (job_title gin_trgm_ops);
CREATE INDEX idx_employees_department_trgm ON employees USING gin (department gin_trgm_ops);
```

**Rationale**:
- `text_pattern_ops` on path enables efficient `LIKE '/1/2/%'` prefix matching for RBAC subtree queries without a full-text index.
- GIN trigram indexes allow `ILIKE '%term%'` partial matching to use indexes instead of sequential scans.
- B-tree indexes on filter/sort columns ensure the planner can use index scans for `WHERE department = $1`, `WHERE org_depth > $1`, range filters, and `ORDER BY`.

---

### 3. API Contract

**Endpoint**: `GET /api/v1/mailboxes`

**Query Parameters**:

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| `search` | string | Partial match across full_name, job_title, department | `search=john` |
| `department` | string | Exact department filter | `department=Engineering` |
| `org_depth` | int | Exact org_depth match | `org_depth=2` |
| `org_depth_gt` | int | org_depth greater than | `org_depth_gt=1` |
| `org_depth_lt` | int | org_depth less than | `org_depth_lt=5` |
| `sub_org_size_min` | int | Minimum sub_organization_size | `sub_org_size_min=10` |
| `sub_org_size_max` | int | Maximum sub_organization_size | `sub_org_size_max=100` |
| `sort` | string | Multi-field sort, comma-separated | `sort=department:asc,org_depth:desc` |
| `page` | int | Page number (default: 1) | `page=2` |
| `page_size` | int | Items per page (default: 20, max: 100) | `page_size=50` |
| `fields` | string | Comma-separated field selection | `fields=mailbox_identifier,user_full_name` |
| `role` | string | RBAC role simulation (ceo or cto) | `role=cto` |
| `employee_id` | int | Employee ID for CTO subtree scope | `employee_id=5` |

**Sortable fields whitelist**: `mailbox_identifier`, `user_full_name`, `job_title`, `department`, `org_depth`, `sub_organization_size`

**Selectable fields whitelist**: `mailbox_identifier`, `user_full_name`, `job_title`, `department`, `org_depth`, `sub_organization_size`

**Example Response**:
```json
{
  "data": [
    {
      "mailbox_identifier": "john.doe@company.com",
      "user_full_name": "John Doe",
      "job_title": "Senior Engineer",
      "department": "Engineering",
      "org_depth": 3,
      "sub_organization_size": 5
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 142,
    "total_pages": 8
  }
}
```

**Error Response**:
```json
{
  "error": "invalid sort field: salary. Allowed fields: mailbox_identifier, user_full_name, job_title, department, org_depth, sub_organization_size"
}
```

---

### 4. Query Strategy

**Dynamic SQL construction** in the repository layer only:

1. **Base query**: `SELECT <fields> FROM employees WHERE 1=1`
2. **Search**: Append `AND (full_name ILIKE $N OR job_title ILIKE $N OR department ILIKE $N)` with `%term%` parameter. The GIN trigram index makes this efficient. **Why substring search**: The requirement specifies "partial match" — users expect `search=ohn` to match "John". Trigram-based `ILIKE` provides true substring matching. PostgreSQL full-text search (`tsvector`/`tsquery`) is better suited for natural language queries (stemming, ranking, phrase matching) but does not support arbitrary substring matching, so it would not satisfy the requirement here.
3. **Filters**: Append parameterized conditions:
   - `AND department = $N`
   - `AND org_depth = $N` / `AND org_depth > $N` / `AND org_depth < $N`
   - `AND sub_organization_size >= $N` / `AND sub_organization_size <= $N`
4. **RBAC**: If the service layer passes a path prefix (resolved from the viewer's employee record), append `AND path LIKE $N` with the prefix value (e.g., `/1/2/5/%`). The repository receives the resolved prefix — it does not look up employees or interpret roles. See "Layer responsibilities" in Section 6 for the service/repository boundary.
5. **Sorting**: Validate each field:direction pair against the whitelist. Append validated column names directly (not parameterized — these are whitelisted identifiers, not user values). Always append `id ASC` as a deterministic tie-breaker. **Default sort**: When no `sort` parameter is provided, the query defaults to `ORDER BY id ASC`. This is chosen because `id` is the primary key (unique, indexed, monotonically increasing), which guarantees stable, repeatable ordering across pages — a requirement for correct OFFSET pagination.
6. **Pagination**: Append `LIMIT $N OFFSET $N` where offset = (page - 1) * page_size
7. **Count query**: Run a `SELECT COUNT(*) FROM employees WHERE <same conditions>` (without LIMIT/OFFSET) to populate the pagination metadata. **Tradeoff**: `COUNT(*)` requires a full scan of matching rows, which can be expensive on large filtered result sets. This is acceptable here because (a) the assignment requires exact `total` and `total_pages` in the response, (b) at 500K rows with indexed filters, PostgreSQL typically uses index-only scans or bitmap scans which keep count queries fast, and (c) without exact counts, `total_pages` cannot be computed. In production, alternatives include: estimated counts via `pg_class.reltuples` for unfiltered queries, caching the count with short TTL, or switching to cursor pagination which eliminates the need for total counts entirely.
8. **Field selection**: Validate requested fields against whitelist, replace `SELECT *` with specific columns. Map API field names to DB columns (e.g., `user_full_name` → `full_name`).

**Parameter tracking**: Use an incrementing parameter counter (`$1`, `$2`, ...) and a corresponding `[]interface{}` args slice to ensure safe parameterized queries.

---

### 5. Hierarchy Computation Approach

All hierarchy fields are computed **during seeding**, never at query time.

**Algorithm** (runs in the seed script):

1. **Build adjacency map in memory**: Parse seed definitions into a map of `id → []children`
2. **Compute org_depth via BFS/DFS from root**:
   - Root (CEO) has org_depth = 0
   - Each child has org_depth = parent.org_depth + 1
3. **Compute path via DFS**:
   - Root path = `/<root_id>/`
   - Child path = `<parent_path><child_id>/`
   - Example: CEO(1) → VP(2) → Manager(5) → path = `/1/2/5/`
   - **Path format invariant**: Every path MUST start and end with `/`. This ensures safe prefix matching — querying `WHERE path LIKE '/1/2/%'` will never accidentally match a path like `/1/20/...` because the trailing `/` on the prefix segment (`/1/2/`) disambiguates. Without this invariant, prefix matching could produce false positives on IDs that share a numeric prefix.
4. **Compute sub_organization_size via post-order DFS**:
   - Leaf nodes: sub_organization_size = 0
   - Internal nodes: sub_organization_size = sum of (1 + child.sub_organization_size) for each direct child
   - This counts all descendants, not just direct reports
5. **Bulk insert**: Insert all fully-computed employee records in a single transaction using batch inserts

**Why precompute**: At 500K employees, computing subtree sizes or depths via recursive CTEs at query time would be O(n) per request. Precomputing makes every query O(1) for these fields.

---

### 6. Project Structure

```
├── cmd/
│   └── server/
│       └── main.go              # Entry point: config, DB connect, router setup, server start
├── internal/
│   ├── api/
│   │   ├── handler.go           # HTTP handler (thin: parse request → call service → write response)
│   │   ├── dto.go               # Request/response DTOs, field mappings
│   │   └── validation.go        # Query parameter parsing and validation
│   ├── service/
│   │   └── mailbox_service.go   # Business logic: orchestrate repository calls, apply RBAC logic
│   ├── repository/
│   │   └── employee_repo.go     # Dynamic SQL builder, parameterized queries, DB access
│   └── domain/
│       └── employee.go          # Domain model, filter/sort/pagination structs
├── db/
│   ├── migrations/
│   │   ├── 001_create_employees.up.sql
│   │   └── 001_create_employees.down.sql
│   └── seeds/
│       └── seed.go              # Seed data generation with hierarchy computation
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

**Layer responsibilities**:
- **Handler**: Parse query params, call validation, call service, serialize response. No business logic.
- **Service**: Resolve viewer scope — when role=cto, look up the viewer's employee record to obtain their path, then pass the path prefix to the repository as a filter parameter. The service does not build SQL or know about query construction. It orchestrates: validate RBAC inputs → resolve path prefix → delegate to repository.
- **Repository**: Build dynamic SQL from validated structs, execute queries, scan results. The repository receives a path prefix string (or empty for CEO/no RBAC) and applies it as a `LIKE` condition. It has no knowledge of roles or viewer identity.
- **Domain**: Pure data structures shared across layers.

---

### 7. Seed Data Strategy

Generate 30+ employees across 4+ hierarchy levels and multiple departments:

**Structure**:
- Level 0: 1 CEO
- Level 1: 3 C-suite (CTO, CFO, COO)
- Level 2: 6 VPs / Directors (2 per C-suite)
- Level 3: 12 Managers (2 per VP)
- Level 4: 12+ Individual Contributors (1-2 per Manager)

**Departments**: Engineering, Finance, Operations, Product, HR (distributed across hierarchy)

**Seed process**:
1. Define employees as structs with name, title, department, and parent reference
2. Build tree in memory
3. Run DFS to compute org_depth, path, sub_organization_size
4. Generate mailbox_identifier as `firstname.lastname@company.com`
5. Insert all rows in a single transaction with batch insert
6. The seed script is a standalone Go command (`go run db/seeds/seed.go`) or integrated into the server with a `--seed` flag

---

### 8. Testing Strategy

**Unit tests** (no database required):
- `internal/api/validation_test.go`: Query parameter parsing — valid/invalid page, page_size, sort strings, field selections, filter combinations
- `internal/api/validation_test.go`: Sort field whitelist validation — reject unknown fields, accept valid fields, validate directions (asc/desc only)
- `internal/api/validation_test.go`: Field selection whitelist — reject unknown fields, accept valid subsets, default to all
- `db/seeds/seed_test.go`: Hierarchy computation — verify org_depth, sub_organization_size, and path for a small test tree

**Integration tests** (require database):
- `internal/api/handler_integration_test.go`: Full endpoint test using a test PostgreSQL database
  - Test basic list (default pagination)
  - Test search returns matching results
  - Test department filter
  - Test org_depth filters (exact, gt, lt)
  - Test sub_organization_size range filters
  - Test multi-field sorting
  - Test field selection returns only requested fields
  - Test RBAC: CTO only sees subtree
  - Test invalid parameters return appropriate errors
  - Test pagination metadata is correct

**Test infrastructure**: Use Docker-based PostgreSQL for integration tests, or a test helper that creates/drops a test database.

---

### 9. Tradeoffs and Production Improvements

**Tradeoffs made**:
- **OFFSET pagination**: Simple and meets requirements, but degrades at high page numbers (OFFSET 490000 still scans 490K rows). README will explain why cursor/keyset pagination is better for production.
- **Denormalized hierarchy fields**: org_depth, sub_organization_size, and path are duplicated/precomputed. This trades write complexity for read performance — acceptable when the hierarchy changes infrequently.
- **RBAC via query parameter**: This is a simulation for the assignment only. The `role` and `employee_id` query parameters let us demonstrate subtree filtering without building a full auth system. This is not secure — anyone can pass `role=ceo`. In a production system, the viewer's identity and role would be derived from authentication claims (e.g., JWT), extracted by middleware before reaching the handler, and never controllable by the client via query parameters.
- **Single table**: No normalization of departments into a separate table. Acceptable for this scope; in production, a departments table would prevent typos and enable department-level queries.
- **Trigram search vs. full-text search**: pg_trgm handles partial matching (substring) which is what the requirements ask for. PostgreSQL full-text search (tsvector) is better for natural language queries but doesn't support substring matching.

**Production improvements**:
- **Cursor pagination**: Use `(sort_field, id)` keyset for O(1) page access regardless of offset depth
- **Connection pooling**: Use pgxpool (already provided by pgx) with tuned pool sizes
- **Caching**: Redis/memcached for frequently-accessed queries, with cache invalidation on hierarchy changes
- **Real auth**: JWT-based authentication with role claims extracted by middleware
- **Hierarchy mutation API**: POST/PUT/DELETE endpoints with triggers to recompute affected org_depth, sub_organization_size, and path values
- **Background recomputation**: On hierarchy changes, use a background job to recompute metrics rather than blocking the write request
- **Observability**: Structured logging, request tracing, query timing metrics
- **Rate limiting**: Protect against abuse on the search endpoint
- **Database partitioning**: At very large scale (millions), partition by department or org_depth

## Risks / Trade-offs

- **[OFFSET pagination performance]** → At page 25000 of 500K rows, PostgreSQL must skip 490K+ rows. Mitigation: document this limitation; recommend cursor pagination in README.
- **[Stale precomputed fields]** → If hierarchy changes without re-seeding, org_depth/sub_organization_size/path become stale. Mitigation: acceptable for this assignment (no mutation API); in production, use triggers or async recomputation.
- **[GIN index write overhead]** → Trigram GIN indexes are expensive to maintain on writes. Mitigation: acceptable since this system is read-heavy; writes only happen during seeding.
- **[Dynamic SQL complexity]** → Building SQL dynamically increases risk of bugs. Mitigation: strict whitelist validation, parameterized queries, comprehensive tests.
- **[COUNT(*) overhead for pagination]** → Every paginated request executes a separate COUNT(*) query over the filtered result set. At 500K rows with selective filters and proper indexes, this is fast. Without filters, it scans the full table (~500K rows). Mitigation: acceptable for this assignment scope; in production, use estimated counts for unfiltered queries or switch to cursor pagination to eliminate counts entirely.
