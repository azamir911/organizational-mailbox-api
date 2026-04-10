package seeds

import (
	"testing"
)

func ptr(id int64) *int64 { return &id }

// Small test tree:
//
//	1 (CEO)
//	├── 2
//	│   ├── 4
//	│   └── 5
//	└── 3
//	    └── 6
func testTree() []SeedEmployee {
	return []SeedEmployee{
		{ID: 1, FullName: "Root User", JobTitle: "CEO", Department: "Exec", ManagerID: nil},
		{ID: 2, FullName: "Left Child", JobTitle: "VP", Department: "Eng", ManagerID: ptr(1)},
		{ID: 3, FullName: "Right Child", JobTitle: "VP", Department: "Fin", ManagerID: ptr(1)},
		{ID: 4, FullName: "Left Leaf A", JobTitle: "Eng", Department: "Eng", ManagerID: ptr(2)},
		{ID: 5, FullName: "Left Leaf B", JobTitle: "Eng", Department: "Eng", ManagerID: ptr(2)},
		{ID: 6, FullName: "Right Leaf", JobTitle: "Analyst", Department: "Fin", ManagerID: ptr(3)},
	}
}

func TestBuildHierarchy_OrgDepth(t *testing.T) {
	computed, err := BuildHierarchy(testTree())
	if err != nil {
		t.Fatal(err)
	}

	want := map[int64]int{1: 0, 2: 1, 3: 1, 4: 2, 5: 2, 6: 2}
	byID := indexByID(computed)

	for id, depth := range want {
		if byID[id].OrgDepth != depth {
			t.Errorf("ID %d: org_depth got %d, want %d", id, byID[id].OrgDepth, depth)
		}
	}
}

func TestBuildHierarchy_Path(t *testing.T) {
	computed, err := BuildHierarchy(testTree())
	if err != nil {
		t.Fatal(err)
	}

	want := map[int64]string{
		1: "/1/",
		2: "/1/2/",
		3: "/1/3/",
		4: "/1/2/4/",
		5: "/1/2/5/",
		6: "/1/3/6/",
	}
	byID := indexByID(computed)

	for id, path := range want {
		if byID[id].Path != path {
			t.Errorf("ID %d: path got %q, want %q", id, byID[id].Path, path)
		}
	}
}

func TestBuildHierarchy_SubOrganizationSize(t *testing.T) {
	computed, err := BuildHierarchy(testTree())
	if err != nil {
		t.Fatal(err)
	}

	want := map[int64]int{
		1: 5, // all 5 descendants
		2: 2, // children 4, 5
		3: 1, // child 6
		4: 0, // leaf
		5: 0, // leaf
		6: 0, // leaf
	}
	byID := indexByID(computed)

	for id, size := range want {
		if byID[id].SubOrganizationSize != size {
			t.Errorf("ID %d: sub_org_size got %d, want %d", id, byID[id].SubOrganizationSize, size)
		}
	}
}

func TestBuildHierarchy_InsertionOrder(t *testing.T) {
	computed, err := BuildHierarchy(testTree())
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[int64]bool)
	for _, c := range computed {
		if c.ManagerID != nil && !seen[*c.ManagerID] {
			t.Errorf("ID %d appears before its manager %d", c.ID, *c.ManagerID)
		}
		seen[c.ID] = true
	}
}

func TestBuildHierarchy_MailboxIdentifier(t *testing.T) {
	computed, err := BuildHierarchy(testTree())
	if err != nil {
		t.Fatal(err)
	}

	byID := indexByID(computed)
	if byID[1].MailboxIdentifier != "root.user@company.com" {
		t.Errorf("mailbox got %q, want %q", byID[1].MailboxIdentifier, "root.user@company.com")
	}
}

func TestBuildHierarchy_Validation_NoRoot(t *testing.T) {
	employees := []SeedEmployee{
		{ID: 1, FullName: "A", JobTitle: "X", Department: "Y", ManagerID: ptr(2)},
		{ID: 2, FullName: "B", JobTitle: "X", Department: "Y", ManagerID: ptr(1)},
	}
	_, err := BuildHierarchy(employees)
	if err == nil {
		t.Fatal("expected error for no root")
	}
}

func TestBuildHierarchy_Validation_MultipleRoots(t *testing.T) {
	employees := []SeedEmployee{
		{ID: 1, FullName: "A", JobTitle: "X", Department: "Y", ManagerID: nil},
		{ID: 2, FullName: "B", JobTitle: "X", Department: "Y", ManagerID: nil},
	}
	_, err := BuildHierarchy(employees)
	if err == nil {
		t.Fatal("expected error for multiple roots")
	}
}

func TestBuildHierarchy_Validation_DanglingManager(t *testing.T) {
	employees := []SeedEmployee{
		{ID: 1, FullName: "A", JobTitle: "X", Department: "Y", ManagerID: nil},
		{ID: 2, FullName: "B", JobTitle: "X", Department: "Y", ManagerID: ptr(99)},
	}
	_, err := BuildHierarchy(employees)
	if err == nil {
		t.Fatal("expected error for dangling manager_id")
	}
}

func TestDefaultSeedData(t *testing.T) {
	raw := DefaultSeedData()
	computed, err := BuildHierarchy(raw)
	if err != nil {
		t.Fatalf("default seed data failed validation: %v", err)
	}

	if len(computed) < 30 {
		t.Errorf("expected at least 30 employees, got %d", len(computed))
	}

	maxDepth := 0
	depts := make(map[string]bool)
	for _, c := range computed {
		if c.OrgDepth > maxDepth {
			maxDepth = c.OrgDepth
		}
		depts[c.Department] = true
	}

	if maxDepth < 4 {
		t.Errorf("expected max depth >= 4, got %d", maxDepth)
	}
	if len(depts) < 3 {
		t.Errorf("expected at least 3 departments, got %d", len(depts))
	}
}

func indexByID(employees []ComputedEmployee) map[int64]ComputedEmployee {
	m := make(map[int64]ComputedEmployee, len(employees))
	for _, e := range employees {
		m[e.ID] = e
	}
	return m
}
