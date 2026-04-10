## 1. Project Setup

- [x] 1.1 Initialize Go module (`go mod init`), add dependencies (gin, pgx), create project directory structure (cmd/server, internal/api, internal/service, internal/repository, internal/domain, db/migrations, db/seeds)
- [x] 1.2 Create Docker Compose file with PostgreSQL 15 service and app service
- [x] 1.3 Create Dockerfile for the Go service (multi-stage build)
- [x] 1.4 Create Makefile with targets: build, run, migrate-up, migrate-down, seed, test

## 2. Database Schema & Migrations

- [x] 2.1 Create 001_create_employees.up.sql: enable pg_trgm, create employees table with all columns and constraints
- [x] 2.2 Create 001_create_employees.up.sql (continued): add B-tree indexes (department, org_depth, sub_organization_size, manager_id, path with text_pattern_ops)
- [x] 2.3 Create 001_create_employees.up.sql (continued): add GIN trigram indexes (full_name, job_title, department)
- [x] 2.4 Create 001_create_employees.down.sql: drop table and extension
- [x] 2.5 Implement migration runner in cmd/server or standalone tool using golang-migrate or manual SQL execution

## 3. Domain Models

- [x] 3.1 Create internal/domain/employee.go: Employee struct, MailboxResponse DTO, field name mappings (API field → DB column)
- [x] 3.2 Create internal/domain/query.go: ListFilter, SortField, PaginationParams, FieldSelection structs; define whitelists for sortable and selectable fields

## 4. API Layer — Validation & DTOs

- [x] 4.1 Create internal/api/validation.go: parse and validate page, page_size (defaults, min, max)
- [x] 4.2 Add sort parameter parsing: split comma-separated field:direction pairs, validate against whitelist
- [x] 4.3 Add fields parameter parsing: split comma-separated fields, validate against whitelist
- [x] 4.4 Add filter parsing: search, department, org_depth/org_depth_gt/org_depth_lt, sub_org_size_min/sub_org_size_max
- [x] 4.5 Add RBAC parameter parsing: role (ceo/cto), employee_id (required when role=cto)
- [x] 4.6 Create internal/api/dto.go: response envelope struct (data + pagination), error response struct

## 5. Repository Layer

- [x] 5.1 Create internal/repository/employee_repo.go: define EmployeeRepository interface and pgx-based implementation
- [x] 5.2 Implement ListEmployees method: dynamic SQL builder with parameterized queries for all filters, search (ILIKE with trigram), RBAC path prefix, sorting, and OFFSET pagination
- [x] 5.3 Implement CountEmployees method: count query with same filter/search/RBAC conditions (no LIMIT/OFFSET)
- [x] 5.4 Implement field selection: dynamically select only requested columns (validated whitelist maps API names to DB columns)
- [x] 5.5 Implement GetEmployeePath method: fetch an employee's path by ID (for CTO RBAC lookup)

## 6. Service Layer

- [x] 6.1 Create internal/service/mailbox_service.go: define MailboxService struct with repository dependency
- [x] 6.2 Implement ListMailboxes method: accept validated filter/sort/pagination params, handle RBAC logic (look up CTO path, pass prefix to repository), call repository, return results with pagination metadata

## 7. API Handler

- [x] 7.1 Create internal/api/handler.go: define Handler struct with service dependency
- [x] 7.2 Implement ListMailboxes handler: parse query params → validate → call service → serialize response envelope or error response
- [x] 7.3 Wire up router in cmd/server/main.go: DB connection (pgx pool), dependency injection (repo → service → handler), register GET /api/v1/mailboxes, start server

## 8. Seed Data

- [x] 8.1 Create db/seeds/seed.go: define seed employee data (30+ employees, 4+ levels, multiple departments) as in-memory structs
- [x] 8.2 Implement hierarchy computation: BFS/DFS to compute org_depth, path, and post-order DFS for sub_organization_size
- [x] 8.3 Implement bulk insert in single transaction with computed fields
- [x] 8.4 Wire seed command (standalone main or flag on server)

## 9. Testing

- [ ] 9.1 Create internal/api/validation_test.go: unit tests for page/page_size parsing, sort validation, field selection validation, filter parsing
- [ ] 9.2 Create db/seeds/seed_test.go: unit tests for hierarchy computation (org_depth, sub_organization_size, path) using a small test tree
- [ ] 9.3 Create internal/api/handler_integration_test.go: integration test with real PostgreSQL — test default list, search, filters, sorting, pagination, field selection, RBAC, and error cases

## 10. README & Documentation

- [ ] 10.1 Write README.md: setup instructions, how to run locally (Docker Compose), how to run migrations and seed
- [ ] 10.2 Add example API requests and responses (curl examples)
- [ ] 10.3 Document design decisions: denormalization, precomputed hierarchy, adjacency list + materialized path
- [ ] 10.4 Document tradeoffs: OFFSET vs cursor pagination, GIN index write overhead, RBAC simulation vs real auth, production improvements
