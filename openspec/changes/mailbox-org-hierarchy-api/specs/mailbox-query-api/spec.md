## ADDED Requirements

### Requirement: List mailboxes endpoint
The system SHALL expose `GET /api/v1/mailboxes` that returns a JSON response envelope with `data` (array of mailbox objects) and `pagination` (object with page, page_size, total, total_pages).

#### Scenario: Default request returns paginated results
- **WHEN** a GET request is made to `/api/v1/mailboxes` with no query parameters
- **THEN** the response status SHALL be 200 and the body SHALL contain `data` (array, default page_size=20) and `pagination` with page=1

#### Scenario: Empty result set
- **WHEN** filters match no employees
- **THEN** the response SHALL return `data` as an empty array and `pagination.total` as 0

### Requirement: Partial text search
The system SHALL support a `search` query parameter that performs case-insensitive partial matching across full_name, job_title, and department using ILIKE with pg_trgm GIN indexes.

#### Scenario: Search matches name substring
- **WHEN** `search=john` is provided
- **THEN** the response SHALL include employees whose full_name, job_title, or department contains "john" (case-insensitive)

#### Scenario: Search matches across multiple fields
- **WHEN** `search=eng` is provided
- **THEN** the response SHALL include employees matching in any of the three searchable fields

### Requirement: Department filter
The system SHALL support a `department` query parameter for exact department matching.

#### Scenario: Filter by department
- **WHEN** `department=Engineering` is provided
- **THEN** the response SHALL include only employees in the Engineering department

### Requirement: Org depth filters
The system SHALL support `org_depth` (exact), `org_depth_gt` (greater than), and `org_depth_lt` (less than) query parameters. These parameters MAY be combined.

#### Scenario: Exact org_depth filter
- **WHEN** `org_depth=2` is provided
- **THEN** the response SHALL include only employees with org_depth exactly 2

#### Scenario: Org depth range filter
- **WHEN** `org_depth_gt=1&org_depth_lt=4` is provided
- **THEN** the response SHALL include only employees with org_depth 2 or 3

### Requirement: Sub-organization size range filters
The system SHALL support `sub_org_size_min` and `sub_org_size_max` query parameters for range filtering on sub_organization_size.

#### Scenario: Minimum sub-org size filter
- **WHEN** `sub_org_size_min=10` is provided
- **THEN** the response SHALL include only employees with sub_organization_size >= 10

#### Scenario: Sub-org size range filter
- **WHEN** `sub_org_size_min=5&sub_org_size_max=50` is provided
- **THEN** the response SHALL include only employees with sub_organization_size between 5 and 50 inclusive

### Requirement: Multi-field sorting with whitelist validation
The system SHALL support a `sort` query parameter in the format `field:direction,field:direction`. Allowed fields: mailbox_identifier, user_full_name, job_title, department, org_depth, sub_organization_size. Allowed directions: asc, desc. The system SHALL always append `id ASC` as a deterministic tie-breaker. If no sort is provided, the system SHALL use `id ASC` as the default.

#### Scenario: Sort by single field
- **WHEN** `sort=department:asc` is provided
- **THEN** the response SHALL be ordered by department ascending, then by id ascending

#### Scenario: Sort by multiple fields
- **WHEN** `sort=department:asc,org_depth:desc` is provided
- **THEN** the response SHALL be ordered by department ascending, then org_depth descending, then by id ascending

#### Scenario: Invalid sort field rejected
- **WHEN** `sort=salary:asc` is provided
- **THEN** the response status SHALL be 400 with an error message listing allowed fields

#### Scenario: Invalid sort direction rejected
- **WHEN** `sort=department:up` is provided
- **THEN** the response status SHALL be 400 with an error message

### Requirement: OFFSET pagination
The system SHALL support `page` (default: 1, minimum: 1) and `page_size` (default: 20, minimum: 1, maximum: 100) query parameters. The response pagination object SHALL include page, page_size, total, and total_pages.

#### Scenario: Custom page and page_size
- **WHEN** `page=3&page_size=10` is provided and there are 50 total results
- **THEN** the response SHALL return items 21-30 with pagination showing page=3, page_size=10, total=50, total_pages=5

#### Scenario: Invalid page number
- **WHEN** `page=0` or `page=-1` is provided
- **THEN** the response status SHALL be 400 with an error message

#### Scenario: Page size exceeds maximum
- **WHEN** `page_size=500` is provided
- **THEN** the response status SHALL be 400 with an error message indicating maximum is 100

### Requirement: Field selection with whitelist validation
The system SHALL support a `fields` query parameter accepting a comma-separated list of field names. Allowed fields: mailbox_identifier, user_full_name, job_title, department, org_depth, sub_organization_size. If not provided, all fields SHALL be returned.

#### Scenario: Select specific fields
- **WHEN** `fields=mailbox_identifier,user_full_name` is provided
- **THEN** each object in `data` SHALL contain only mailbox_identifier and user_full_name

#### Scenario: Invalid field rejected
- **WHEN** `fields=mailbox_identifier,salary` is provided
- **THEN** the response status SHALL be 400 with an error message listing allowed fields

#### Scenario: No fields parameter returns all
- **WHEN** no `fields` parameter is provided
- **THEN** each object in `data` SHALL contain all six fields

### Requirement: RBAC subtree filtering
The system SHALL support `role` (ceo or cto) and `employee_id` query parameters. When role=ceo, all employees are visible. When role=cto, only employees whose path starts with the CTO employee's path SHALL be returned. The system SHALL use path prefix matching (LIKE) and SHALL NOT use recursive queries.

#### Scenario: CEO sees all employees
- **WHEN** `role=ceo` is provided
- **THEN** the response SHALL include all employees matching other filters

#### Scenario: CTO sees only subtree
- **WHEN** `role=cto&employee_id=5` is provided and employee 5 has path `/1/2/5/`
- **THEN** the response SHALL include only employees whose path starts with `/1/2/5/`

#### Scenario: CTO role without employee_id
- **WHEN** `role=cto` is provided without `employee_id`
- **THEN** the response status SHALL be 400 with an error message

### Requirement: Error responses
The system SHALL return consistent error responses as JSON objects with an `error` field containing a descriptive message. All validation errors SHALL return HTTP 400.

#### Scenario: Multiple validation errors
- **WHEN** a request has an invalid sort field
- **THEN** the response SHALL be 400 with a JSON body containing `{"error": "<descriptive message>"}`
