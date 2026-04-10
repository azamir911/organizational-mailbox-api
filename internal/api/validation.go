package api

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/avishayzamir/mailbox-org-hierarchy/internal/domain"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

// ParsePagination extracts and validates page and page_size from query params.
func ParsePagination(vals url.Values) (domain.PaginationParams, error) {
	p := domain.PaginationParams{
		Page:     defaultPage,
		PageSize: defaultPageSize,
	}

	if v := vals.Get("page"); v != "" {
		page, err := strconv.Atoi(v)
		if err != nil || page < 1 {
			return p, fmt.Errorf("invalid page: must be a positive integer")
		}
		p.Page = page
	}

	if v := vals.Get("page_size"); v != "" {
		ps, err := strconv.Atoi(v)
		if err != nil || ps < 1 {
			return p, fmt.Errorf("invalid page_size: must be a positive integer")
		}
		if ps > maxPageSize {
			return p, fmt.Errorf("invalid page_size: maximum is %d", maxPageSize)
		}
		p.PageSize = ps
	}

	return p, nil
}

// ParseSort parses the sort parameter into validated SortField slices.
// Returns nil (no sort) when the parameter is absent; the repository
// applies a default ORDER BY id ASC in that case.
func ParseSort(vals url.Values) ([]domain.SortField, error) {
	if !vals.Has("sort") {
		return nil, nil
	}

	raw := vals.Get("sort")
	if raw == "" {
		return nil, fmt.Errorf("invalid sort: value cannot be empty")
	}

	pairs := strings.Split(raw, ",")
	fields := make([]domain.SortField, 0, len(pairs))

	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			return nil, fmt.Errorf("invalid sort: contains empty segment")
		}

		parts := strings.SplitN(pair, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return nil, fmt.Errorf("invalid sort format: %q (expected field:direction)", pair)
		}

		fieldName := parts[0]
		direction := strings.ToLower(parts[1])

		col, ok := domain.APIFieldToColumn[fieldName]
		if !ok {
			return nil, fmt.Errorf("invalid sort field: %s. Allowed fields: %s",
				fieldName, allowedFieldList())
		}

		if direction != "asc" && direction != "desc" {
			return nil, fmt.Errorf("invalid sort direction: %s (must be asc or desc)", parts[1])
		}

		fields = append(fields, domain.SortField{
			Column:    col,
			Direction: strings.ToUpper(direction),
		})
	}

	return fields, nil
}

// ParseFields parses the fields parameter into validated DB column names.
// Returns nil when the parameter is absent, meaning all fields are selected.
func ParseFields(vals url.Values) ([]string, error) {
	if !vals.Has("fields") {
		return nil, nil
	}

	raw := vals.Get("fields")
	if raw == "" {
		return nil, fmt.Errorf("invalid fields: value cannot be empty")
	}

	names := strings.Split(raw, ",")
	columns := make([]string, 0, len(names))

	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("invalid fields: contains empty field name")
		}

		col, ok := domain.APIFieldToColumn[name]
		if !ok {
			return nil, fmt.Errorf("invalid field: %s. Allowed fields: %s",
				name, allowedFieldList())
		}
		columns = append(columns, col)
	}

	return columns, nil
}

// ParseFilters extracts search, department, org_depth, and sub_org_size
// filters from query params and validates for conflicting combinations.
func ParseFilters(vals url.Values) (domain.ListFilter, error) {
	var f domain.ListFilter

	f.Search = vals.Get("search")
	f.Department = vals.Get("department")

	var err error
	if f.OrgDepth, err = optionalInt(vals, "org_depth"); err != nil {
		return f, err
	}
	if f.OrgDepthGT, err = optionalInt(vals, "org_depth_gt"); err != nil {
		return f, err
	}
	if f.OrgDepthLT, err = optionalInt(vals, "org_depth_lt"); err != nil {
		return f, err
	}

	if f.OrgDepth != nil && (f.OrgDepthGT != nil || f.OrgDepthLT != nil) {
		return f, fmt.Errorf("org_depth cannot be combined with org_depth_gt or org_depth_lt")
	}
	if f.OrgDepthGT != nil && f.OrgDepthLT != nil && *f.OrgDepthGT >= *f.OrgDepthLT {
		return f, fmt.Errorf("org_depth_gt must be less than org_depth_lt")
	}

	if f.SubOrgSizeMin, err = optionalInt(vals, "sub_org_size_min"); err != nil {
		return f, err
	}
	if f.SubOrgSizeMax, err = optionalInt(vals, "sub_org_size_max"); err != nil {
		return f, err
	}

	if f.SubOrgSizeMin != nil && f.SubOrgSizeMax != nil && *f.SubOrgSizeMin > *f.SubOrgSizeMax {
		return f, fmt.Errorf("sub_org_size_min cannot be greater than sub_org_size_max")
	}

	return f, nil
}

// ParseViewerScope parses RBAC simulation parameters.
// Returns nil when no role parameter is present (no scoping).
func ParseViewerScope(vals url.Values) (*domain.ViewerScope, error) {
	role := vals.Get("role")
	if role == "" {
		return nil, nil
	}

	switch role {
	case "ceo":
		return &domain.ViewerScope{Role: "ceo"}, nil
	case "cto":
		idStr := vals.Get("employee_id")
		if idStr == "" {
			return nil, fmt.Errorf("employee_id is required when role is cto")
		}
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id < 1 {
			return nil, fmt.Errorf("invalid employee_id: must be a positive integer")
		}
		return &domain.ViewerScope{Role: "cto", EmployeeID: id}, nil
	default:
		return nil, fmt.Errorf("invalid role: %s (must be ceo or cto)", role)
	}
}

func optionalInt(vals url.Values, key string) (*int, error) {
	v := vals.Get(key)
	if v == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: must be an integer", key)
	}
	return &n, nil
}

func allowedFieldList() string {
	fields := make([]string, 0, len(domain.APIFieldToColumn))
	for name := range domain.APIFieldToColumn {
		fields = append(fields, name)
	}
	sort.Strings(fields)
	return strings.Join(fields, ", ")
}
