package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/avishayzamir/mailbox-org-hierarchy/db/seeds"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/api"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/repository"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var router *gin.Engine

func TestMain(m *testing.M) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5433/mailbox_org?sslmode=disable"
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic("cannot connect to test database: " + err.Error())
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		panic("cannot ping test database: " + err.Error())
	}

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		panic("cannot get connection for setup: " + err.Error())
	}

	migrationSQL, err := os.ReadFile("../../db/migrations/001_create_employees.up.sql")
	if err != nil {
		panic("cannot read migration: " + err.Error())
	}
	if _, err := conn.Exec(ctx, string(migrationSQL)); err != nil {
		// table may already exist — ignore
		_ = err
	}

	raw := seeds.DefaultSeedData()
	computed, err := seeds.BuildHierarchy(raw)
	if err != nil {
		panic("seed hierarchy: " + err.Error())
	}
	if err := seeds.InsertAll(ctx, conn, computed); err != nil {
		panic("seed insert: " + err.Error())
	}
	conn.Close(ctx)

	repo := repository.NewEmployeeRepository(pool)
	svc := service.NewMailboxService(repo)
	handler := api.NewHandler(svc)

	gin.SetMode(gin.TestMode)
	router = gin.New()
	router.GET("/api/v1/mailboxes", handler.ListMailboxes)

	os.Exit(m.Run())
}

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", path, nil)
	router.ServeHTTP(w, req)
	return w
}

func parseResponse(t *testing.T, w *httptest.ResponseRecorder) api.ListResponse {
	t.Helper()
	var resp api.ListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v\nbody: %s", err, w.Body.String())
	}
	return resp
}

func parseError(t *testing.T, w *httptest.ResponseRecorder) api.ErrorResponse {
	t.Helper()
	var resp api.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %v\nbody: %s", err, w.Body.String())
	}
	return resp
}

func TestDefaultList(t *testing.T) {
	w := get(t, "/api/v1/mailboxes")
	if w.Code != 200 {
		t.Fatalf("status: got %d, want 200", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Page != 1 {
		t.Errorf("page: got %d", resp.Pagination.Page)
	}
	if resp.Pagination.PageSize != 20 {
		t.Errorf("page_size: got %d", resp.Pagination.PageSize)
	}
	if resp.Pagination.Total != 34 {
		t.Errorf("total: got %d, want 34", resp.Pagination.Total)
	}
	if len(resp.Data) != 20 {
		t.Errorf("data length: got %d, want 20", len(resp.Data))
	}
}

func TestPagination(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?page=2&page_size=10")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Page != 2 {
		t.Errorf("page: got %d", resp.Pagination.Page)
	}
	if len(resp.Data) != 10 {
		t.Errorf("data length: got %d, want 10", len(resp.Data))
	}
	if resp.Pagination.TotalPages != 4 {
		t.Errorf("total_pages: got %d, want 4", resp.Pagination.TotalPages)
	}
}

func TestSearch(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?search=engineer&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total == 0 {
		t.Fatal("expected at least one result for 'engineer'")
	}
	for _, d := range resp.Data {
		found := contains(d.UserFullName, "engineer") ||
			contains(d.JobTitle, "engineer") ||
			contains(d.Department, "engineer")
		if !found {
			t.Errorf("result %q/%q/%q does not match 'engineer'",
				d.UserFullName, d.JobTitle, d.Department)
		}
	}
}

func TestDepartmentFilter(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?department=Finance&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total == 0 {
		t.Fatal("expected Finance employees")
	}
	for _, d := range resp.Data {
		if d.Department != "Finance" {
			t.Errorf("got department %q, want Finance", d.Department)
		}
	}
}

func TestOrgDepthFilter(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?org_depth=0&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total != 1 {
		t.Errorf("org_depth=0 should match exactly 1 (CEO), got %d", resp.Pagination.Total)
	}
}

func TestOrgDepthRangeFilter(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?org_depth_gt=0&org_depth_lt=3&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	for _, d := range resp.Data {
		if d.OrgDepth == nil || *d.OrgDepth <= 0 || *d.OrgDepth >= 3 {
			t.Errorf("org_depth %v outside range (0, 3)", d.OrgDepth)
		}
	}
}

func TestSubOrgSizeRangeFilter(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?sub_org_size_min=5&sub_org_size_max=15&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total == 0 {
		t.Fatal("expected at least one result")
	}
	for _, d := range resp.Data {
		if d.SubOrganizationSize == nil || *d.SubOrganizationSize < 5 || *d.SubOrganizationSize > 15 {
			t.Errorf("sub_org_size %v outside [5, 15]", d.SubOrganizationSize)
		}
	}
}

func TestSorting(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?sort=department:asc,org_depth:desc&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	for i := 1; i < len(resp.Data); i++ {
		prev := resp.Data[i-1]
		curr := resp.Data[i]
		if prev.Department > curr.Department {
			t.Errorf("department not sorted: %q > %q at index %d",
				prev.Department, curr.Department, i)
		}
	}
}

func TestFieldSelection(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?fields=mailbox_identifier,department&page_size=5")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	for i, d := range resp.Data {
		if d.MailboxIdentifier == "" {
			t.Errorf("row %d: mailbox_identifier should be set", i)
		}
		if d.Department == "" {
			t.Errorf("row %d: department should be set", i)
		}
		if d.UserFullName != "" {
			t.Errorf("row %d: user_full_name should be empty (not selected)", i)
		}
		if d.JobTitle != "" {
			t.Errorf("row %d: job_title should be empty (not selected)", i)
		}
	}
}

func TestRBAC_CEO(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?role=ceo&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total != 34 {
		t.Errorf("CEO should see all 34 employees, got %d", resp.Pagination.Total)
	}
}

func TestRBAC_CTO(t *testing.T) {
	// Employee 2 is CTO Bob Smith with path /1/2/
	// Subtree: 2, 5, 6, 11, 12, 13, 14, 21, 22, 23, 24, 25, 26, 27 = 14 employees
	w := get(t, "/api/v1/mailboxes?role=cto&employee_id=2&page_size=100")
	if w.Code != 200 {
		t.Fatalf("status: %d", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total != 14 {
		t.Errorf("CTO (id=2) subtree should have 14 employees, got %d", resp.Pagination.Total)
	}
}

func TestRBAC_CTO_MissingEmployeeID(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?role=cto")
	if w.Code != 400 {
		t.Fatalf("status: got %d, want 400", w.Code)
	}
}

func TestRBAC_CTO_NonexistentEmployee(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?role=cto&employee_id=9999")
	if w.Code != 400 {
		t.Fatalf("status: got %d, want 400", w.Code)
	}
	errResp := parseError(t, w)
	if errResp.Error == "" {
		t.Error("expected error message")
	}
}

func TestInvalidSortField(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?sort=salary:asc")
	if w.Code != 400 {
		t.Fatalf("status: got %d, want 400", w.Code)
	}
	errResp := parseError(t, w)
	if errResp.Error == "" {
		t.Error("expected error message")
	}
}

func TestInvalidPage(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?page=0")
	if w.Code != 400 {
		t.Fatalf("status: got %d, want 400", w.Code)
	}
}

func TestInvalidPageSize(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?page_size=500")
	if w.Code != 400 {
		t.Fatalf("status: got %d, want 400", w.Code)
	}
}

func TestEmptyResultSet(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?department=NonExistentDepartment")
	if w.Code != 200 {
		t.Fatalf("status: got %d, want 200", w.Code)
	}
	resp := parseResponse(t, w)
	if resp.Pagination.Total != 0 {
		t.Errorf("total: got %d, want 0", resp.Pagination.Total)
	}
	if len(resp.Data) != 0 {
		t.Errorf("data should be empty, got %d items", len(resp.Data))
	}
}

func TestConflictingFilters(t *testing.T) {
	w := get(t, "/api/v1/mailboxes?org_depth=2&org_depth_gt=1")
	if w.Code != 400 {
		t.Fatalf("status: got %d, want 400", w.Code)
	}
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 &&
		(s == substr || len(s) >= len(substr) &&
			(s[0:len(substr)] == substr ||
				containsLower(s, substr)))
}

func containsLower(s, substr string) bool {
	sl := make([]byte, len(s))
	for i := range s {
		if s[i] >= 'A' && s[i] <= 'Z' {
			sl[i] = s[i] + 32
		} else {
			sl[i] = s[i]
		}
	}
	subl := make([]byte, len(substr))
	for i := range substr {
		if substr[i] >= 'A' && substr[i] <= 'Z' {
			subl[i] = substr[i] + 32
		} else {
			subl[i] = substr[i]
		}
	}
	for i := 0; i <= len(sl)-len(subl); i++ {
		match := true
		for j := range subl {
			if sl[i+j] != subl[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
