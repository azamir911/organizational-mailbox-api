package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/avishayzamir/mailbox-org-hierarchy/internal/domain"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *service.MailboxService
}

func NewHandler(svc *service.MailboxService) *Handler {
	return &Handler{svc: svc}
}

// ListMailboxes handles GET /api/v1/mailboxes.
// Thin handler: parse → validate → delegate to service → serialize.
func (h *Handler) ListMailboxes(c *gin.Context) {
	vals := c.Request.URL.Query()

	pagination, err := ParsePagination(vals)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	sortFields, err := ParseSort(vals)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	fields, err := ParseFields(vals)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	filter, err := ParseFilters(vals)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	scope, err := ParseViewerScope(vals)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	params := domain.ListParams{
		Filter:     filter,
		Sort:       sortFields,
		Pagination: pagination,
		Fields:     fields,
	}

	result, err := h.svc.ListMailboxes(c.Request.Context(), params, scope)
	if err != nil {
		if errors.Is(err, service.ErrViewerNotFound) {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		log.Printf("ERROR ListMailboxes: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
		return
	}

	data := make([]MailboxResponse, len(result.Rows))
	for i, row := range result.Rows {
		data[i] = toMailboxResponse(row)
	}

	totalPages := 0
	if result.Total > 0 {
		totalPages = (result.Total + pagination.PageSize - 1) / pagination.PageSize
	}

	c.JSON(http.StatusOK, ListResponse{
		Data: data,
		Pagination: PaginationResponse{
			Page:       pagination.Page,
			PageSize:   pagination.PageSize,
			Total:      result.Total,
			TotalPages: totalPages,
		},
	})
}

func toMailboxResponse(row domain.MailboxRow) MailboxResponse {
	var r MailboxResponse
	if row.MailboxIdentifier != nil {
		r.MailboxIdentifier = *row.MailboxIdentifier
	}
	if row.FullName != nil {
		r.UserFullName = *row.FullName
	}
	if row.JobTitle != nil {
		r.JobTitle = *row.JobTitle
	}
	if row.Department != nil {
		r.Department = *row.Department
	}
	r.OrgDepth = row.OrgDepth
	r.SubOrganizationSize = row.SubOrganizationSize
	return r
}
