package api

import (
	"net/url"
	"testing"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		wantPage int
		wantSize int
		wantErr  bool
	}{
		{"defaults", "", 1, 20, false},
		{"custom page", "page=3", 3, 20, false},
		{"custom size", "page_size=50", 1, 50, false},
		{"both", "page=2&page_size=10", 2, 10, false},
		{"page zero", "page=0", 0, 0, true},
		{"page negative", "page=-1", 0, 0, true},
		{"page non-integer", "page=abc", 0, 0, true},
		{"size zero", "page_size=0", 0, 0, true},
		{"size exceeds max", "page_size=101", 0, 0, true},
		{"size at max", "page_size=100", 1, 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vals, _ := url.ParseQuery(tt.query)
			p, err := ParsePagination(vals)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if p.Page != tt.wantPage {
				t.Errorf("page: got %d, want %d", p.Page, tt.wantPage)
			}
			if p.PageSize != tt.wantSize {
				t.Errorf("page_size: got %d, want %d", p.PageSize, tt.wantSize)
			}
		})
	}
}

func TestParseSort(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantLen   int
		wantCol0  string
		wantDir0  string
		wantErr   bool
	}{
		{"absent", "", 0, "", "", false},
		{"single field", "sort=department:asc", 1, "department", "ASC", false},
		{"multiple fields", "sort=department:asc,org_depth:desc", 2, "department", "ASC", false},
		{"case insensitive direction", "sort=department:ASC", 1, "department", "ASC", false},
		{"maps api name to column", "sort=user_full_name:desc", 1, "full_name", "DESC", false},
		{"empty value", "sort=", 0, "", "", true},
		{"invalid field", "sort=salary:asc", 0, "", "", true},
		{"invalid direction", "sort=department:up", 0, "", "", true},
		{"missing direction", "sort=department", 0, "", "", true},
		{"trailing comma", "sort=department:asc,", 0, "", "", true},
		{"empty segment", "sort=department:asc,,org_depth:desc", 0, "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vals, _ := url.ParseQuery(tt.query)
			fields, err := ParseSort(vals)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(fields) != tt.wantLen {
				t.Fatalf("got %d fields, want %d", len(fields), tt.wantLen)
			}
			if tt.wantLen > 0 {
				if fields[0].Column != tt.wantCol0 {
					t.Errorf("column: got %q, want %q", fields[0].Column, tt.wantCol0)
				}
				if fields[0].Direction != tt.wantDir0 {
					t.Errorf("direction: got %q, want %q", fields[0].Direction, tt.wantDir0)
				}
			}
		})
	}
}

func TestParseFields(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		wantLen int
		wantErr bool
	}{
		{"absent returns nil", "", 0, false},
		{"single field", "fields=department", 1, false},
		{"multiple fields", "fields=mailbox_identifier,user_full_name,department", 3, false},
		{"empty value", "fields=", 0, true},
		{"invalid field", "fields=salary", 0, true},
		{"mixed valid and invalid", "fields=department,salary", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vals, _ := url.ParseQuery(tt.query)
			cols, err := ParseFields(vals)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cols) != tt.wantLen {
				t.Errorf("got %d columns, want %d", len(cols), tt.wantLen)
			}
		})
	}
}

func TestParseFilters(t *testing.T) {
	t.Run("search and department", func(t *testing.T) {
		vals, _ := url.ParseQuery("search=john&department=Engineering")
		f, err := ParseFilters(vals)
		if err != nil {
			t.Fatal(err)
		}
		if f.Search != "john" {
			t.Errorf("search: got %q", f.Search)
		}
		if f.Department != "Engineering" {
			t.Errorf("department: got %q", f.Department)
		}
	})

	t.Run("org_depth exact", func(t *testing.T) {
		vals, _ := url.ParseQuery("org_depth=2")
		f, err := ParseFilters(vals)
		if err != nil {
			t.Fatal(err)
		}
		if f.OrgDepth == nil || *f.OrgDepth != 2 {
			t.Errorf("org_depth: got %v", f.OrgDepth)
		}
	})

	t.Run("org_depth range", func(t *testing.T) {
		vals, _ := url.ParseQuery("org_depth_gt=1&org_depth_lt=4")
		f, err := ParseFilters(vals)
		if err != nil {
			t.Fatal(err)
		}
		if f.OrgDepthGT == nil || *f.OrgDepthGT != 1 {
			t.Errorf("org_depth_gt: got %v", f.OrgDepthGT)
		}
		if f.OrgDepthLT == nil || *f.OrgDepthLT != 4 {
			t.Errorf("org_depth_lt: got %v", f.OrgDepthLT)
		}
	})

	t.Run("conflict: exact + range", func(t *testing.T) {
		vals, _ := url.ParseQuery("org_depth=2&org_depth_gt=1")
		_, err := ParseFilters(vals)
		if err == nil {
			t.Fatal("expected error for conflicting org_depth filters")
		}
	})

	t.Run("conflict: empty range", func(t *testing.T) {
		vals, _ := url.ParseQuery("org_depth_gt=5&org_depth_lt=3")
		_, err := ParseFilters(vals)
		if err == nil {
			t.Fatal("expected error when org_depth_gt >= org_depth_lt")
		}
	})

	t.Run("sub_org_size range", func(t *testing.T) {
		vals, _ := url.ParseQuery("sub_org_size_min=5&sub_org_size_max=50")
		f, err := ParseFilters(vals)
		if err != nil {
			t.Fatal(err)
		}
		if *f.SubOrgSizeMin != 5 || *f.SubOrgSizeMax != 50 {
			t.Errorf("sub_org range: got %d-%d", *f.SubOrgSizeMin, *f.SubOrgSizeMax)
		}
	})

	t.Run("conflict: min > max", func(t *testing.T) {
		vals, _ := url.ParseQuery("sub_org_size_min=50&sub_org_size_max=5")
		_, err := ParseFilters(vals)
		if err == nil {
			t.Fatal("expected error when min > max")
		}
	})

	t.Run("non-integer org_depth", func(t *testing.T) {
		vals, _ := url.ParseQuery("org_depth=abc")
		_, err := ParseFilters(vals)
		if err == nil {
			t.Fatal("expected error for non-integer")
		}
	})
}

func TestParseViewerScope(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		wantNil bool
		role    string
		empID   int64
		wantErr bool
	}{
		{"absent", "", true, "", 0, false},
		{"ceo", "role=ceo", false, "ceo", 0, false},
		{"cto valid", "role=cto&employee_id=5", false, "cto", 5, false},
		{"cto missing id", "role=cto", false, "", 0, true},
		{"cto invalid id", "role=cto&employee_id=abc", false, "", 0, true},
		{"cto zero id", "role=cto&employee_id=0", false, "", 0, true},
		{"invalid role", "role=admin", false, "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vals, _ := url.ParseQuery(tt.query)
			scope, err := ParseViewerScope(vals)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantNil {
				if scope != nil {
					t.Fatal("expected nil scope")
				}
				return
			}
			if scope.Role != tt.role {
				t.Errorf("role: got %q, want %q", scope.Role, tt.role)
			}
			if scope.EmployeeID != tt.empID {
				t.Errorf("employee_id: got %d, want %d", scope.EmployeeID, tt.empID)
			}
		})
	}
}
