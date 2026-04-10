package domain

// SortField represents a single sort instruction with a resolved DB column.
type SortField struct {
	Column    string // DB column name (resolved from API field name via APIFieldToColumn)
	Direction string // "ASC" or "DESC"
}

// PaginationParams defines page-based OFFSET pagination.
type PaginationParams struct {
	Page     int
	PageSize int
}

func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// ListFilter holds all WHERE-clause conditions for the list query.
type ListFilter struct {
	Search        string
	Department    string
	OrgDepth      *int
	OrgDepthGT    *int
	OrgDepthLT    *int
	SubOrgSizeMin *int
	SubOrgSizeMax *int
	PathPrefix    string // resolved by service layer for RBAC subtree filtering
}

// ListParams bundles all query parameters for the list endpoint.
type ListParams struct {
	Filter     ListFilter
	Sort       []SortField
	Pagination PaginationParams
	Fields     []string // DB column names (resolved from API field names); nil means all
}

// ViewerScope represents RBAC simulation parameters parsed from the request.
// The service layer resolves this into a PathPrefix on ListFilter.
type ViewerScope struct {
	Role       string // "ceo" or "cto"
	EmployeeID int64  // required when Role is "cto"
}

// MailboxRow represents a single row from a field-selected query.
// nil = column was not selected; non-nil = column was selected and
// contains the scanned value. This avoids the zero-value ambiguity
// that would arise from scanning a partial SELECT into a full
// domain.Employee struct (e.g., org_depth=0 vs not selected).
type MailboxRow struct {
	MailboxIdentifier   *string
	FullName            *string
	JobTitle            *string
	Department          *string
	OrgDepth            *int
	SubOrganizationSize *int
}
