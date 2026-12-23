## ADDED Requirements

### Requirement: Seed data generation
The system SHALL provide a seed script that generates at least 30 employees across at least 4 hierarchy levels and multiple departments. The seed data SHALL include both managers (internal nodes) and individual contributors (leaf nodes).

#### Scenario: Minimum employee count
- **WHEN** the seed script is executed
- **THEN** at least 30 employee records SHALL be inserted into the employees table

#### Scenario: Minimum hierarchy depth
- **WHEN** the seed data is queried for max org_depth
- **THEN** the result SHALL be at least 4 (levels 0 through 4)

#### Scenario: Multiple departments exist
- **WHEN** the seed data is queried for distinct departments
- **THEN** at least 3 different departments SHALL exist

### Requirement: Hierarchy fields precomputed during seeding
The system SHALL compute org_depth, sub_organization_size, and path for every employee in memory before inserting into the database. These values SHALL NOT be computed via SQL queries after insertion.

#### Scenario: Org depth computed correctly
- **WHEN** the seed script builds the hierarchy
- **THEN** the root employee SHALL have org_depth=0, direct reports SHALL have org_depth=1, and so on

#### Scenario: Sub-organization size computed correctly
- **WHEN** a manager has 2 direct reports, each with 1 report
- **THEN** the manager's sub_organization_size SHALL be 4 (2 direct + 2 indirect)

#### Scenario: Leaf node sub-organization size is zero
- **WHEN** an employee has no direct reports
- **THEN** their sub_organization_size SHALL be 0

#### Scenario: Path computed correctly
- **WHEN** employee 5 reports to employee 2 who reports to employee 1 (root)
- **THEN** employee 5's path SHALL be `/1/2/5/`

#### Scenario: Root path
- **WHEN** the root employee has id 1
- **THEN** their path SHALL be `/1/`

### Requirement: Seed inserts in single transaction
The system SHALL insert all seed data within a single database transaction. If any insert fails, the entire seed SHALL be rolled back.

#### Scenario: Atomic seed insertion
- **WHEN** the seed script runs successfully
- **THEN** all employees SHALL be inserted in a single committed transaction

#### Scenario: Failed seed rolls back
- **WHEN** a seed insertion fails mid-way (e.g., duplicate mailbox_identifier)
- **THEN** no employee records SHALL be persisted
