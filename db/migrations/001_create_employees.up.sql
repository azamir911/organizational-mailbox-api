-- Enable trigram extension for partial text search
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Employees table with adjacency list + materialized path
CREATE TABLE employees (
    id                    BIGSERIAL PRIMARY KEY,
    mailbox_identifier    VARCHAR(255) NOT NULL UNIQUE,
    full_name             VARCHAR(255) NOT NULL,
    job_title             VARCHAR(255) NOT NULL,
    department            VARCHAR(255) NOT NULL,
    manager_id            BIGINT REFERENCES employees(id),
    org_depth             INT NOT NULL DEFAULT 0,
    sub_organization_size INT NOT NULL DEFAULT 0,
    path                  TEXT NOT NULL DEFAULT '/',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_path_format CHECK (path ~ '^/([0-9]+/)+$')
);

-- B-tree indexes for filtering and sorting
CREATE INDEX idx_employees_department    ON employees (department);
CREATE INDEX idx_employees_org_depth     ON employees (org_depth);
CREATE INDEX idx_employees_sub_org_size  ON employees (sub_organization_size);
CREATE INDEX idx_employees_manager_id    ON employees (manager_id);
CREATE INDEX idx_employees_path          ON employees USING btree (path text_pattern_ops);

-- GIN trigram indexes for partial text search
CREATE INDEX idx_employees_full_name_trgm   ON employees USING gin (full_name gin_trgm_ops);
CREATE INDEX idx_employees_job_title_trgm   ON employees USING gin (job_title gin_trgm_ops);
CREATE INDEX idx_employees_department_trgm  ON employees USING gin (department gin_trgm_ops);
