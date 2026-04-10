# Mailbox Organizational Hierarchy API — Implementation Instructions

You are building a production-quality backend service in Go. The goal is not only to make the system work, but to demonstrate senior-level engineering decisions, scalability awareness, and clean architecture.

## General Expectations

* Prioritize clarity, correctness, and scalability over unnecessary abstraction
* Write clean, idiomatic Go code
* Keep the design simple but well-structured
* Avoid overengineering (no GraphQL, no unnecessary frameworks, no distributed systems)

---

## Design First (Mandatory)

Before writing any code, you MUST propose the full design.

Include:

* Database schema (tables, fields, relationships)
* Indexing strategy
* API contract (request and response examples)
* Query strategy (search, filters, sorting, pagination)
* Approach for computing org_depth and sub_organization_size
* Project structure

Do NOT write any code until the design is approved.

---

## Architecture Guidelines

* Follow a layered architecture:

  * API (handlers)
  * Service (business logic)
  * Repository (database access)
  * Domain (models)

* Handlers must be thin

* Business logic must live in the service layer

* SQL must be implemented in the repository layer

* Avoid leaking database logic into handlers

---

## Data & Performance Constraints

* The system must support up to 500,000 employees
* Avoid full table scans
* All filters must be index-friendly
* Do NOT compute hierarchy metrics during request handling
* org_depth and sub_organization_size must be precomputed

---

## Query Implementation Rules

* Build SQL dynamically but safely
* Always use parameterized queries
* Never concatenate raw user input into SQL
* Validate all inputs before using them

### Sorting

* Support multi-field sorting
* Use a strict whitelist of allowed fields
* Always include a deterministic tie-breaker (e.g. id ASC)

### Field Selection

* Support selecting specific fields
* Validate requested fields against a whitelist

---

## Search

* Implement partial matching across:

  * full_name
  * job_title
  * department

* Use PostgreSQL pg_trgm extension

* Use GIN indexes for search fields

* Do not rely on full table scans

---

## Pagination

* Implement OFFSET-based pagination (page + page_size)
* Ensure stable and deterministic ordering

In addition:

* Explain in the README why cursor pagination is preferred in production
* Do NOT implement cursor pagination in code unless explicitly requested

---

## RBAC

* Implement role-based filtering:

  * CEO → can access all employees
  * CTO → can access only their subtree

* Use the `path` column for subtree filtering

* Do not use recursive queries in request handling

---

## Seed Data

* Generate realistic and structured seed data
* At least 30 employees
* At least 4 hierarchy levels
* Multiple departments
* Include both managers and leaf nodes

During seeding:

* Build the hierarchy in memory

* Compute:

  * org_depth
  * sub_organization_size
  * path

* Persist only fully computed data

---

## Testing

You must include meaningful tests:

* Unit tests for:

  * query parameter parsing
  * sorting validation
  * field selection validation
  * hierarchy computation (seed logic)

* At least one integration test for the API endpoint

---

## Error Handling

* Validate all query parameters
* Return clear and consistent error responses
* Handle cases such as:

  * invalid page/page_size
  * invalid sort fields
  * invalid field selection
  * conflicting filters

---

## Output Structure

* Return a response envelope:

  * data
  * pagination (page, page_size, total, total_pages)

* Do not return raw arrays without metadata

---

## README (Required)

Include:

* Setup and run instructions
* How to run the database and service locally
* Example API requests and responses
* Explanation of key design decisions
* Tradeoffs and limitations
* What would be improved in a production system

---

## Important Constraints

* Do NOT compute hierarchy at request time
* Do NOT use recursive queries in the API path
* Do NOT use ORMs unless justified
* Do NOT introduce unnecessary complexity
* Keep the solution easy to explain in a code review

---

## Mindset

Build this as if you will need to defend every decision in a senior-level code review.

Focus on:

* Why each design decision was made
* How the system behaves at scale
* What tradeoffs were considered
