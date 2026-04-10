package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/avishayzamir/mailbox-org-hierarchy/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEmployeeNotFound = errors.New("employee not found")

var defaultColumns = []string{
	"mailbox_identifier",
	"full_name",
	"job_title",
	"department",
	"org_depth",
	"sub_organization_size",
}

// EmployeeRepository defines the data-access contract for employees.
type EmployeeRepository interface {
	ListEmployees(ctx context.Context, params domain.ListParams) ([]domain.MailboxRow, error)
	CountEmployees(ctx context.Context, filter domain.ListFilter) (int, error)
	GetEmployeePath(ctx context.Context, employeeID int64) (string, error)
}

type pgxEmployeeRepo struct {
	pool *pgxpool.Pool
}

func NewEmployeeRepository(pool *pgxpool.Pool) EmployeeRepository {
	return &pgxEmployeeRepo{pool: pool}
}

// ListEmployees builds a dynamic SELECT with filters, sorting, field
// selection, and pagination. All filter values are parameterized; sort
// columns and field names come from validated whitelists.
func (r *pgxEmployeeRepo) ListEmployees(ctx context.Context, params domain.ListParams) ([]domain.MailboxRow, error) {
	columns := params.Fields
	if len(columns) == 0 {
		columns = defaultColumns
	}

	where, args := buildWhereClause(params.Filter)
	orderBy := buildOrderBy(params.Sort)

	paramN := len(args)
	paramN++
	args = append(args, params.Pagination.PageSize)
	limitParam := fmt.Sprintf("$%d", paramN)

	paramN++
	args = append(args, params.Pagination.Offset())
	offsetParam := fmt.Sprintf("$%d", paramN)

	query := fmt.Sprintf("SELECT %s FROM employees %s %s LIMIT %s OFFSET %s",
		strings.Join(columns, ", "),
		where,
		orderBy,
		limitParam,
		offsetParam,
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()

	var result []domain.MailboxRow
	for rows.Next() {
		row, err := scanMailboxRow(rows, columns)
		if err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return result, nil
}

// CountEmployees returns the total number of matching rows for the
// same filter conditions used by ListEmployees, without LIMIT/OFFSET.
func (r *pgxEmployeeRepo) CountEmployees(ctx context.Context, filter domain.ListFilter) (int, error) {
	where, args := buildWhereClause(filter)
	query := fmt.Sprintf("SELECT COUNT(*) FROM employees %s", where)

	var count int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count employees: %w", err)
	}
	return count, nil
}

// GetEmployeePath fetches a single employee's materialized path by ID.
// Used by the service layer to resolve a CTO's subtree prefix for RBAC.
func (r *pgxEmployeeRepo) GetEmployeePath(ctx context.Context, employeeID int64) (string, error) {
	var path string
	err := r.pool.QueryRow(ctx,
		"SELECT path FROM employees WHERE id = $1", employeeID,
	).Scan(&path)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrEmployeeNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get employee path: %w", err)
	}
	return path, nil
}

// buildWhereClause produces a parameterized WHERE clause and args slice
// from a ListFilter. Returns an empty string when no conditions apply.
func buildWhereClause(f domain.ListFilter) (string, []any) {
	var conditions []string
	var args []any
	paramN := 0

	nextParam := func() string {
		paramN++
		return fmt.Sprintf("$%d", paramN)
	}

	if f.Search != "" {
		p := nextParam()
		conditions = append(conditions,
			fmt.Sprintf("(full_name ILIKE %s OR job_title ILIKE %s OR department ILIKE %s)", p, p, p))
		args = append(args, "%"+f.Search+"%")
	}

	if f.Department != "" {
		conditions = append(conditions, fmt.Sprintf("department = %s", nextParam()))
		args = append(args, f.Department)
	}

	if f.OrgDepth != nil {
		conditions = append(conditions, fmt.Sprintf("org_depth = %s", nextParam()))
		args = append(args, *f.OrgDepth)
	}
	if f.OrgDepthGT != nil {
		conditions = append(conditions, fmt.Sprintf("org_depth > %s", nextParam()))
		args = append(args, *f.OrgDepthGT)
	}
	if f.OrgDepthLT != nil {
		conditions = append(conditions, fmt.Sprintf("org_depth < %s", nextParam()))
		args = append(args, *f.OrgDepthLT)
	}

	if f.SubOrgSizeMin != nil {
		conditions = append(conditions, fmt.Sprintf("sub_organization_size >= %s", nextParam()))
		args = append(args, *f.SubOrgSizeMin)
	}
	if f.SubOrgSizeMax != nil {
		conditions = append(conditions, fmt.Sprintf("sub_organization_size <= %s", nextParam()))
		args = append(args, *f.SubOrgSizeMax)
	}

	if f.PathPrefix != "" {
		conditions = append(conditions, fmt.Sprintf("path LIKE %s", nextParam()))
		args = append(args, f.PathPrefix+"%")
	}

	if len(conditions) == 0 {
		return "", nil
	}
	return "WHERE " + strings.Join(conditions, " AND "), args
}

// buildOrderBy produces an ORDER BY clause from validated sort fields.
// Always appends "id ASC" as a deterministic tie-breaker for stable
// OFFSET pagination. When no sort fields are provided, defaults to
// ORDER BY id ASC.
func buildOrderBy(sortFields []domain.SortField) string {
	if len(sortFields) == 0 {
		return "ORDER BY id ASC"
	}

	parts := make([]string, 0, len(sortFields)+1)
	for _, s := range sortFields {
		parts = append(parts, s.Column+" "+s.Direction)
	}
	parts = append(parts, "id ASC")

	return "ORDER BY " + strings.Join(parts, ", ")
}

// scanMailboxRow allocates pointer fields only for the columns that were
// SELECTed. Non-selected fields remain nil, making it unambiguous whether
// a value was fetched or simply absent.
func scanMailboxRow(rows pgx.Rows, columns []string) (domain.MailboxRow, error) {
	var r domain.MailboxRow
	targets := make([]any, len(columns))

	for i, col := range columns {
		switch col {
		case "mailbox_identifier":
			r.MailboxIdentifier = new(string)
			targets[i] = r.MailboxIdentifier
		case "full_name":
			r.FullName = new(string)
			targets[i] = r.FullName
		case "job_title":
			r.JobTitle = new(string)
			targets[i] = r.JobTitle
		case "department":
			r.Department = new(string)
			targets[i] = r.Department
		case "org_depth":
			r.OrgDepth = new(int)
			targets[i] = r.OrgDepth
		case "sub_organization_size":
			r.SubOrganizationSize = new(int)
			targets[i] = r.SubOrganizationSize
		default:
			return r, fmt.Errorf("unknown column: %s", col)
		}
	}

	return r, rows.Scan(targets...)
}
