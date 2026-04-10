## ADDED Requirements

### Requirement: Employees table schema
The system SHALL store employees in a single `employees` table with columns: id (BIGSERIAL PK), mailbox_identifier (VARCHAR UNIQUE NOT NULL), full_name (VARCHAR NOT NULL), job_title (VARCHAR NOT NULL), department (VARCHAR NOT NULL), manager_id (BIGINT nullable FK to employees.id), org_depth (INT NOT NULL), sub_organization_size (INT NOT NULL), path (TEXT NOT NULL), created_at (TIMESTAMPTZ NOT NULL), updated_at (TIMESTAMPTZ NOT NULL).

#### Scenario: Table exists after migration
- **WHEN** the migration 001_create_employees.up.sql is applied
- **THEN** the employees table EXISTS with all specified columns, types, and constraints

#### Scenario: Mailbox identifier uniqueness
- **WHEN** an employee is inserted with a mailbox_identifier that already exists
- **THEN** the database SHALL reject the insert with a unique constraint violation

#### Scenario: Manager self-reference
- **WHEN** an employee is inserted with a manager_id referencing another employee's id
- **THEN** the foreign key constraint SHALL be satisfied

#### Scenario: Root employee has null manager
- **WHEN** the root employee (CEO) is inserted with manager_id = NULL
- **THEN** the insert SHALL succeed

### Requirement: B-tree indexes for filter and sort columns
The system SHALL create B-tree indexes on: department, org_depth, sub_organization_size, manager_id. The system SHALL create a B-tree index on path using text_pattern_ops for prefix matching.

#### Scenario: Department filter uses index
- **WHEN** a query filters by `WHERE department = 'Engineering'`
- **THEN** the query planner SHALL use the idx_employees_department index

#### Scenario: Path prefix query uses index
- **WHEN** a query filters by `WHERE path LIKE '/1/2/%'`
- **THEN** the query planner SHALL use the idx_employees_path index with text_pattern_ops

### Requirement: GIN trigram indexes for text search
The system SHALL enable the pg_trgm extension and create GIN indexes with gin_trgm_ops on: full_name, job_title, department.

#### Scenario: Partial name search uses GIN index
- **WHEN** a query searches with `WHERE full_name ILIKE '%john%'`
- **THEN** the query planner SHALL use the GIN trigram index instead of a sequential scan

### Requirement: Down migration drops table
The system SHALL provide a down migration that drops the employees table and the pg_trgm extension.

#### Scenario: Rollback migration
- **WHEN** the migration 001_create_employees.down.sql is applied
- **THEN** the employees table SHALL be dropped
