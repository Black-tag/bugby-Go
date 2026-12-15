package bugs

import (
	"time"

	"github.com/google/uuid"
)

type CreateBugRequest struct {
	Title       string `json:"title" required:"true"`
	Description string `json:"description" required:"true"`
	PostedBy    string `json:"posted_by" required:"true"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	AssignedTo  string `json:"assigned_to"`
}

type GetBugByIDRequest struct {
	ID string `json:"id" required:"true"`
}

type PatchBugRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	AssignedTo  string `json:"assigned_to"`
}

type BugResponse struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	PostedBy    uuid.UUID  `json:"posted_by"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
	AssignedBy  *uuid.UUID `json:"assigned_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type BugListResponse struct {
	Items []BugResponse `json:"items"`
	Total int64         `json:"total"`
	Limit int           `json:"limit"`
	Skip  int           `json:"skip"`
}