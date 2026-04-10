package api

// MailboxResponse is the API-facing DTO for a single mailbox entry.
// Fields use omitempty to support field selection — when a field is not
// requested, its zero value is omitted from the JSON response.
type MailboxResponse struct {
	MailboxIdentifier   string `json:"mailbox_identifier,omitempty"`
	UserFullName        string `json:"user_full_name,omitempty"`
	JobTitle            string `json:"job_title,omitempty"`
	Department          string `json:"department,omitempty"`
	OrgDepth            *int   `json:"org_depth,omitempty"`
	SubOrganizationSize *int   `json:"sub_organization_size,omitempty"`
}

// PaginationResponse contains page metadata returned alongside query results.
type PaginationResponse struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// ListResponse is the top-level envelope for paginated list endpoints.
type ListResponse struct {
	Data       []MailboxResponse  `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

// ErrorResponse is returned for all 4xx/5xx responses.
type ErrorResponse struct {
	Error string `json:"error"`
}
