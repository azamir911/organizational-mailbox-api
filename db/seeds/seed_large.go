package seeds

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5"
)

var firstNames = []string{
	"James", "Mary", "John", "Patricia", "Robert", "Jennifer", "Michael", "Linda",
	"William", "Elizabeth", "David", "Barbara", "Richard", "Susan", "Joseph", "Jessica",
	"Thomas", "Sarah", "Charles", "Karen", "Daniel", "Lisa", "Matthew", "Nancy",
	"Anthony", "Betty", "Mark", "Margaret", "Donald", "Sandra", "Steven", "Ashley",
	"Andrew", "Dorothy", "Paul", "Kimberly", "Joshua", "Emily", "Kenneth", "Donna",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
	"Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson",
	"Thomas", "Taylor", "Moore", "Jackson", "Martin", "Lee", "Perez", "Thompson",
	"White", "Harris", "Sanchez", "Clark", "Ramirez", "Lewis", "Robinson", "Walker",
	"Young", "Allen", "King", "Wright", "Scott", "Torres", "Nguyen", "Hill",
}

var departments = []string{
	"Engineering", "Engineering", "Engineering",
	"Product", "Product",
	"Finance", "Operations", "HR", "Marketing", "Sales",
}

var titlesByDepth = [][]string{
	{"CEO"},
	{"CTO", "CFO", "COO", "CMO", "SVP"},
	{"VP Engineering", "VP Product", "VP Finance", "VP Operations", "Director"},
	{"Senior Manager", "Engineering Manager", "Product Manager", "Finance Manager", "Operations Manager"},
	{"Team Lead", "Tech Lead", "Design Lead", "Analytics Lead", "Project Lead"},
	{"Senior Engineer", "Software Engineer", "Product Designer", "Data Analyst", "Financial Analyst",
		"Account Executive", "Marketing Specialist", "HR Specialist", "Operations Coordinator", "QA Engineer"},
}

// GenerateLargeSeedData builds a realistic org tree with n employees.
// Uses a fixed random seed for deterministic, reproducible output.
// Branching factor is 4-7 per manager, producing ~6-8 levels of depth.
func GenerateLargeSeedData(n int) []SeedEmployee {
	rng := rand.New(rand.NewSource(42))
	employees := make([]SeedEmployee, 0, n)

	employees = append(employees, SeedEmployee{
		ID: 1, FullName: "Alice Johnson", JobTitle: "CEO", Department: "Executive", ManagerID: nil,
	})

	prevLevelStart := 0
	prevLevelEnd := 1
	nextID := int64(2)
	depth := 1

	for len(employees) < n {
		levelStart := len(employees)
		for parentIdx := prevLevelStart; parentIdx < prevLevelEnd && len(employees) < n; parentIdx++ {
			managerID := employees[parentIdx].ID
			reports := 4 + rng.Intn(4)
			for j := 0; j < reports && len(employees) < n; j++ {
				id := nextID
				nextID++
				mid := managerID
				employees = append(employees, SeedEmployee{
					ID:         id,
					FullName:   largeName(rng, id),
					JobTitle:   largeTitle(rng, depth),
					Department: departments[rng.Intn(len(departments))],
					ManagerID:  &mid,
				})
			}
		}
		prevLevelStart = prevLevelEnd
		prevLevelEnd = len(employees)
		if prevLevelEnd == levelStart {
			break
		}
		depth++
	}

	return employees
}

// BulkInsertAll uses PostgreSQL COPY protocol for fast bulk loading.
// Orders of magnitude faster than row-by-row INSERT at large scale
// (~3s for 500K rows vs ~5min with individual INSERTs).
func BulkInsertAll(ctx context.Context, conn *pgx.Conn, employees []ComputedEmployee) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `TRUNCATE employees RESTART IDENTITY CASCADE`); err != nil {
		return fmt.Errorf("truncate employees: %w", err)
	}

	columns := []string{
		"id", "mailbox_identifier", "full_name", "job_title", "department",
		"manager_id", "org_depth", "sub_organization_size", "path",
	}

	_, err = tx.CopyFrom(ctx,
		pgx.Identifier{"employees"},
		columns,
		pgx.CopyFromSlice(len(employees), func(i int) ([]any, error) {
			e := &employees[i]
			return []any{
				e.ID, e.MailboxIdentifier, e.FullName, e.JobTitle, e.Department,
				e.ManagerID, e.OrgDepth, e.SubOrganizationSize, e.Path,
			}, nil
		}),
	)
	if err != nil {
		return fmt.Errorf("copy insert: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`SELECT setval('employees_id_seq', (SELECT MAX(id) FROM employees))`,
	); err != nil {
		return fmt.Errorf("reset sequence: %w", err)
	}

	return tx.Commit(ctx)
}

func largeName(rng *rand.Rand, id int64) string {
	first := firstNames[rng.Intn(len(firstNames))]
	last := lastNames[rng.Intn(len(lastNames))]
	return fmt.Sprintf("%s %s%d", first, last, id)
}

func largeTitle(rng *rand.Rand, depth int) string {
	idx := depth
	if idx >= len(titlesByDepth) {
		idx = len(titlesByDepth) - 1
	}
	titles := titlesByDepth[idx]
	return titles[rng.Intn(len(titles))]
}
