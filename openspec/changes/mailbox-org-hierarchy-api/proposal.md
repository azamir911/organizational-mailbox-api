## Why

We need to build a production-grade REST API that exposes mailbox data within an organizational hierarchy. The API must support complex querying (search, filtering, sorting, pagination) at scale (500K employees) while precomputing hierarchy metrics to avoid expensive runtime computations. This is a senior-level backend assignment demonstrating system design, data modeling, and scalability thinking.

## What Changes

- Introduce a new `employees` table with adjacency-list hierarchy (manager_id) and precomputed fields (org_depth, sub_organization_size, path)
- Implement `GET /api/v1/mailboxes` with search, filtering, multi-field sorting, and OFFSET pagination
- Add pg_trgm-based GIN indexes for partial text search across name, title, and department
- Add B-tree indexes for all filterable/sortable columns
- Implement RBAC: CEO sees all employees, CTO sees only their subtree via path prefix matching
- Support field selection via query parameter with whitelist validation
- Provide seed data (30+ employees, 4+ hierarchy levels, multiple departments)
- Provide SQL migrations, Docker Compose setup, and comprehensive README

## Capabilities

### New Capabilities
- `data-model`: Employee table schema, adjacency-list hierarchy, precomputed fields, indexes, and migrations
- `mailbox-query-api`: GET /api/v1/mailboxes endpoint with search, filters, sorting, pagination, field selection, and RBAC
- `seed-data`: Hierarchy-aware seed generation with precomputed org_depth, sub_organization_size, and path

### Modified Capabilities
<!-- No existing capabilities to modify — this is a greenfield project -->

## Impact

- **New codebase**: Go service with Gin framework, layered architecture (cmd/server, internal/api, internal/service, internal/repository, internal/domain, db/migrations, db/seeds)
- **Database**: PostgreSQL with pg_trgm extension, multiple indexes
- **Infrastructure**: Docker Compose for local PostgreSQL + app
- **Dependencies**: Go modules (gin, pgx), PostgreSQL 15+
