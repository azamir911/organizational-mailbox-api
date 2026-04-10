# Mailbox Organizational Hierarchy API — Requirements

You are implementing a production-grade backend service in Go for a mailbox organizational hierarchy API. The goal is to demonstrate strong system design, data modeling, and scalability thinking, not just a working solution.

## Tech Stack

* Language: Go
* Framework: Gin
* Database: PostgreSQL
* Use pgx or database/sql (no ORM unless justified)
* Use SQL migrations
* Provide Docker Compose for local setup

---

## High-Level Requirements

Implement a REST API endpoint:

GET /api/v1/mailboxes

Each mailbox must include:

* mailbox_identifier
* user_full_name
* job_title
* department
* org_depth
* sub_organization_size

The system must support organizations with up to 500,000 employees.

---

## Data Modeling (Critical)

Design a relational schema that supports efficient querying.

### Required table: employees

Include:

* id (PK)
* mailbox_identifier (unique)
* full_name
* job_title
* department
* manager_id (nullable FK)
* org_depth (precomputed)
* sub_organization_size (precomputed)
* path (string representing hierarchy, e.g. "/1/2/5/")
* timestamps

### Important constraints

* DO NOT compute org_depth or sub_organization_size at query time.
* These must be precomputed during seeding or updates.
* The design must support efficient filtering and sorting.

---

## Indexing

Create indexes for:

* department
* org_depth
* sub_organization_size
* manager_id
* path

Enable text search:

* Use pg_trgm extension
* Create GIN indexes for:

  * full_name
  * job_title
  * department

---

## Query Features

Support the following query parameters:

* search (partial match across name, title, department)
* department filter
* org_depth:

  * exact
  * greater than
  * less than
* sub_organization_size:

  * min
  * max
* sorting:

  * multi-field sorting
  * format: sort=field:asc,other_field:desc
  * must be validated against a whitelist
* pagination:

  * page
  * page_size

---

## Pagination

* Implement OFFSET pagination (page/page_size)
* Ensure deterministic ordering (add id as tie-breaker)
* In README, explain why cursor pagination would be preferred in production

---

## RBAC (Bonus)

Support roles:

* CEO → can see all employees
* CTO → can only see employees within their subtree

Use the `path` column:

* CTO query must filter using prefix match on path

---

## Field Selection (Bonus)

Allow selecting specific fields:

Example:
GET /mailboxes?fields=mailbox_identifier,user_full_name

* Validate fields against whitelist
* Default to all fields if not specified

---

## Seed Data

Generate realistic seed data:

* At least 30 employees
* At least 4 hierarchy levels
* Multiple departments
* Mix of leaf nodes and managers

During seed:

* Build hierarchy in memory
* Compute:

  * org_depth
  * sub_organization_size
  * path
* Persist fully computed records

---

## Architecture

Structure the project with clear separation:

* cmd/server
* internal/api (handlers, DTOs)
* internal/service (business logic)
* internal/repository (DB queries)
* internal/domain (models)
* db/migrations
* db/seeds

Handlers must be thin.
Business logic must live in services.
SQL must be in repository layer.

---

## Query Implementation

* Build SQL dynamically but safely
* Use parameterized queries
* Validate all input
* Use whitelist for sorting and fields
* Prevent SQL injection

---

## Performance Considerations

* Avoid full table scans
* Ensure all filters can leverage indexes
* Search must use GIN indexes
* No recursive queries in request path

---

## README (Important)

Include:

* Setup instructions
* How to run locally
* Example API calls
* Explanation of design decisions
* Tradeoffs:

  * why denormalization was chosen
  * why OFFSET pagination was used
  * when cursor pagination is better
  * limitations and future improvements

---

## Deliverables

* Fully working Go service
* SQL migrations
* Seed script
* Docker setup
* Clean, readable, idiomatic Go code
* Clear README

Focus on clarity, correctness, and scalability.
