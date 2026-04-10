package domain

import "time"

type Employee struct {
	ID                  int64     `json:"id"`
	MailboxIdentifier   string    `json:"mailbox_identifier"`
	FullName            string    `json:"full_name"`
	JobTitle            string    `json:"job_title"`
	Department          string    `json:"department"`
	ManagerID           *int64    `json:"manager_id"`
	OrgDepth            int       `json:"org_depth"`
	SubOrganizationSize int       `json:"sub_organization_size"`
	Path                string    `json:"path"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// APIFieldToColumn maps API-facing field names to database column names.
// Shared across layers: the API layer uses the keys for validation,
// the repository layer uses the values for SQL construction.
var APIFieldToColumn = map[string]string{
	"mailbox_identifier":    "mailbox_identifier",
	"user_full_name":        "full_name",
	"job_title":             "job_title",
	"department":            "department",
	"org_depth":             "org_depth",
	"sub_organization_size": "sub_organization_size",
}
