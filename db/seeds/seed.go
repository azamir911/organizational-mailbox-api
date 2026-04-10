package seeds

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// SeedEmployee defines a raw employee before hierarchy computation.
type SeedEmployee struct {
	ID         int64
	FullName   string
	JobTitle   string
	Department string
	ManagerID  *int64 // nil for root
}

// ComputedEmployee is a fully resolved employee ready for insertion.
type ComputedEmployee struct {
	SeedEmployee
	OrgDepth            int
	SubOrganizationSize int
	Path                string
	MailboxIdentifier   string
}

// BuildHierarchy computes org_depth, path, sub_organization_size, and
// mailbox_identifier for every seed employee. It returns the employees in
// insertion order (parent before child) so foreign keys are satisfied.
func BuildHierarchy(employees []SeedEmployee) ([]ComputedEmployee, error) {
	if err := validateSeedData(employees); err != nil {
		return nil, err
	}

	byID := make(map[int64]*ComputedEmployee, len(employees))
	children := make(map[int64][]int64)

	for i := range employees {
		e := &employees[i]
		byID[e.ID] = &ComputedEmployee{SeedEmployee: *e}
		if e.ManagerID != nil {
			children[*e.ManagerID] = append(children[*e.ManagerID], e.ID)
		}
	}

	var rootID int64
	for _, e := range employees {
		if e.ManagerID == nil {
			rootID = e.ID
			break
		}
	}

	// DFS to compute org_depth and path.
	var dfs func(id int64, depth int, parentPath string)
	dfs = func(id int64, depth int, parentPath string) {
		c := byID[id]
		c.OrgDepth = depth
		c.Path = fmt.Sprintf("%s%d/", parentPath, id)
		for _, childID := range children[id] {
			dfs(childID, depth+1, c.Path)
		}
	}
	dfs(rootID, 0, "/")

	// Post-order DFS to compute sub_organization_size.
	var computeSize func(id int64) int
	computeSize = func(id int64) int {
		total := 0
		for _, childID := range children[id] {
			total += 1 + computeSize(childID)
		}
		byID[id].SubOrganizationSize = total
		return total
	}
	computeSize(rootID)

	// Generate mailbox identifiers and collect in insertion order.
	result := make([]ComputedEmployee, 0, len(employees))
	var collect func(id int64)
	collect = func(id int64) {
		c := byID[id]
		c.MailboxIdentifier = generateMailbox(c.FullName)
		result = append(result, *c)
		for _, childID := range children[id] {
			collect(childID)
		}
	}
	collect(rootID)

	return result, nil
}

func validateSeedData(employees []SeedEmployee) error {
	ids := make(map[int64]bool, len(employees))
	for _, e := range employees {
		ids[e.ID] = true
	}

	roots := 0
	for _, e := range employees {
		if e.ManagerID == nil {
			roots++
		} else if !ids[*e.ManagerID] {
			return fmt.Errorf("employee %d (%s) references non-existent manager_id %d",
				e.ID, e.FullName, *e.ManagerID)
		}
	}

	if roots != 1 {
		return fmt.Errorf("expected exactly 1 root employee, found %d", roots)
	}

	return nil
}

// InsertAll inserts all computed employees in a single transaction.
func InsertAll(ctx context.Context, conn *pgx.Conn, employees []ComputedEmployee) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `TRUNCATE employees RESTART IDENTITY CASCADE`); err != nil {
		return fmt.Errorf("truncate employees: %w", err)
	}

	for _, e := range employees {
		_, err := tx.Exec(ctx,
			`INSERT INTO employees (id, mailbox_identifier, full_name, job_title, department, manager_id, org_depth, sub_organization_size, path)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			e.ID, e.MailboxIdentifier, e.FullName, e.JobTitle, e.Department,
			e.ManagerID, e.OrgDepth, e.SubOrganizationSize, e.Path,
		)
		if err != nil {
			return fmt.Errorf("insert employee %d (%s): %w", e.ID, e.FullName, err)
		}
	}

	if _, err := tx.Exec(ctx,
		`SELECT setval('employees_id_seq', (SELECT MAX(id) FROM employees))`,
	); err != nil {
		return fmt.Errorf("reset sequence: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func generateMailbox(fullName string) string {
	parts := strings.Fields(strings.ToLower(fullName))
	if len(parts) < 2 {
		return parts[0] + "@company.com"
	}
	return parts[0] + "." + parts[len(parts)-1] + "@company.com"
}

// DefaultSeedData returns a realistic set of 34 employees across 5 departments
// and 5 hierarchy levels (0–4).
func DefaultSeedData() []SeedEmployee {
	ptr := func(id int64) *int64 { return &id }

	return []SeedEmployee{
		// Level 0: CEO
		{ID: 1, FullName: "Alice Johnson", JobTitle: "CEO", Department: "Executive", ManagerID: nil},

		// Level 1: C-suite
		{ID: 2, FullName: "Bob Smith", JobTitle: "CTO", Department: "Engineering", ManagerID: ptr(1)},
		{ID: 3, FullName: "Carol Williams", JobTitle: "CFO", Department: "Finance", ManagerID: ptr(1)},
		{ID: 4, FullName: "David Brown", JobTitle: "COO", Department: "Operations", ManagerID: ptr(1)},

		// Level 2: VPs / Directors
		{ID: 5, FullName: "Eve Davis", JobTitle: "VP Engineering", Department: "Engineering", ManagerID: ptr(2)},
		{ID: 6, FullName: "Frank Miller", JobTitle: "VP Product", Department: "Product", ManagerID: ptr(2)},
		{ID: 7, FullName: "Grace Wilson", JobTitle: "VP Finance", Department: "Finance", ManagerID: ptr(3)},
		{ID: 8, FullName: "Henry Moore", JobTitle: "Director of Accounting", Department: "Finance", ManagerID: ptr(3)},
		{ID: 9, FullName: "Irene Taylor", JobTitle: "VP Operations", Department: "Operations", ManagerID: ptr(4)},
		{ID: 10, FullName: "Jack Anderson", JobTitle: "Director of HR", Department: "HR", ManagerID: ptr(4)},

		// Level 3: Managers
		{ID: 11, FullName: "Karen Thomas", JobTitle: "Engineering Manager", Department: "Engineering", ManagerID: ptr(5)},
		{ID: 12, FullName: "Leo Jackson", JobTitle: "Engineering Manager", Department: "Engineering", ManagerID: ptr(5)},
		{ID: 13, FullName: "Mia White", JobTitle: "Product Manager", Department: "Product", ManagerID: ptr(6)},
		{ID: 14, FullName: "Noah Harris", JobTitle: "Product Manager", Department: "Product", ManagerID: ptr(6)},
		{ID: 15, FullName: "Olivia Martin", JobTitle: "Finance Manager", Department: "Finance", ManagerID: ptr(7)},
		{ID: 16, FullName: "Peter Garcia", JobTitle: "Finance Manager", Department: "Finance", ManagerID: ptr(7)},
		{ID: 17, FullName: "Quinn Martinez", JobTitle: "Accounting Manager", Department: "Finance", ManagerID: ptr(8)},
		{ID: 18, FullName: "Rachel Robinson", JobTitle: "Operations Manager", Department: "Operations", ManagerID: ptr(9)},
		{ID: 19, FullName: "Sam Clark", JobTitle: "Operations Manager", Department: "Operations", ManagerID: ptr(9)},
		{ID: 20, FullName: "Tina Lewis", JobTitle: "HR Manager", Department: "HR", ManagerID: ptr(10)},

		// Level 4: Individual Contributors
		{ID: 21, FullName: "Uma Lee", JobTitle: "Senior Engineer", Department: "Engineering", ManagerID: ptr(11)},
		{ID: 22, FullName: "Victor Walker", JobTitle: "Software Engineer", Department: "Engineering", ManagerID: ptr(11)},
		{ID: 23, FullName: "Wendy Hall", JobTitle: "Senior Engineer", Department: "Engineering", ManagerID: ptr(12)},
		{ID: 24, FullName: "Xavier Allen", JobTitle: "Software Engineer", Department: "Engineering", ManagerID: ptr(12)},
		{ID: 25, FullName: "Yara Young", JobTitle: "Product Designer", Department: "Product", ManagerID: ptr(13)},
		{ID: 26, FullName: "Zach King", JobTitle: "UX Researcher", Department: "Product", ManagerID: ptr(13)},
		{ID: 27, FullName: "Amy Wright", JobTitle: "Product Analyst", Department: "Product", ManagerID: ptr(14)},
		{ID: 28, FullName: "Brian Lopez", JobTitle: "Financial Analyst", Department: "Finance", ManagerID: ptr(15)},
		{ID: 29, FullName: "Cindy Hill", JobTitle: "Financial Analyst", Department: "Finance", ManagerID: ptr(16)},
		{ID: 30, FullName: "Derek Scott", JobTitle: "Accountant", Department: "Finance", ManagerID: ptr(17)},
		{ID: 31, FullName: "Elena Green", JobTitle: "Accountant", Department: "Finance", ManagerID: ptr(17)},
		{ID: 32, FullName: "Felix Adams", JobTitle: "Logistics Coordinator", Department: "Operations", ManagerID: ptr(18)},
		{ID: 33, FullName: "Gina Baker", JobTitle: "Supply Chain Analyst", Department: "Operations", ManagerID: ptr(19)},
		{ID: 34, FullName: "Hugo Nelson", JobTitle: "HR Specialist", Department: "HR", ManagerID: ptr(20)},
	}
}
