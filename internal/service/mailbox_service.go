package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/avishayzamir/mailbox-org-hierarchy/internal/domain"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/repository"
)

// ErrViewerNotFound is returned when the employee_id provided for CTO
// scope resolution does not exist. The handler maps this to HTTP 400.
var ErrViewerNotFound = errors.New("viewer employee not found")

// ListResult holds the query results and total count for pagination.
type ListResult struct {
	Rows  []domain.MailboxRow
	Total int
}

type MailboxService struct {
	repo repository.EmployeeRepository
}

func NewMailboxService(repo repository.EmployeeRepository) *MailboxService {
	return &MailboxService{repo: repo}
}

// ListMailboxes orchestrates a mailbox list request: resolves RBAC scope,
// queries employees, and returns the result with total count.
func (s *MailboxService) ListMailboxes(ctx context.Context, params domain.ListParams, scope *domain.ViewerScope) (ListResult, error) {
	if err := s.resolveViewerScope(ctx, &params, scope); err != nil {
		return ListResult{}, err
	}

	rows, err := s.repo.ListEmployees(ctx, params)
	if err != nil {
		return ListResult{}, fmt.Errorf("list employees: %w", err)
	}

	total, err := s.repo.CountEmployees(ctx, params.Filter)
	if err != nil {
		return ListResult{}, fmt.Errorf("count employees: %w", err)
	}

	return ListResult{Rows: rows, Total: total}, nil
}

// resolveViewerScope sets the PathPrefix on the filter when role=cto.
// CEO and nil scope require no filtering.
func (s *MailboxService) resolveViewerScope(ctx context.Context, params *domain.ListParams, scope *domain.ViewerScope) error {
	if scope == nil || scope.Role != "cto" {
		return nil
	}

	path, err := s.repo.GetEmployeePath(ctx, scope.EmployeeID)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return fmt.Errorf("employee_id %d not found: %w", scope.EmployeeID, ErrViewerNotFound)
		}
		return fmt.Errorf("resolve viewer scope: %w", err)
	}

	params.Filter.PathPrefix = path
	return nil
}
