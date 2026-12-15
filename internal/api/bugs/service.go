package bugs

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/blacktag/bugby-Go/internal/database"
	"github.com/blacktag/bugby-Go/internal/utils"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

const (
	defaultBugStatus   = "open"
	defaultBugPriority = "medium"
)

var (
	validStatuses   = map[string]struct{}{"open": {}, "in_progress": {}, "resolved": {}, "closed": {}}
	validPriorities = map[string]struct{}{"low": {}, "medium": {}, "high": {}}
)

type BugService struct {
	repo BugRepository
}

func NewBugService(repo BugRepository) *BugService {
	return &BugService{repo: repo}
}

func (service *BugService) CreateBug(ctx context.Context, payload map[string]any) (BugResponse, error) {
	if err := utils.ValidateRequest(payload, CreateBugRequest{}); err != nil {
		return BugResponse{}, err
	}

	var req CreateBugRequest
	if err := utils.BindRequest(payload, &req); err != nil {
		return BugResponse{}, &utils.RequestValidationError{Message: "invalid request body"}
	}

	postedBy, err := parseRequiredUUID("posted_by", req.PostedBy)
	if err != nil {
		return BugResponse{}, err
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = defaultBugStatus
	}
	if err := validateStatus(status); err != nil {
		return BugResponse{}, err
	}

	priority := strings.TrimSpace(req.Priority)
	if priority == "" {
		priority = defaultBugPriority
	}
	if err := validatePriority(priority); err != nil {
		return BugResponse{}, err
	}

	assignedTo, err := parseOptionalUUIDField("assigned_to", req.AssignedTo)
	if err != nil {
		return BugResponse{}, err
	}

	bug, err := service.repo.CreateBug(ctx, database.CreateBugParams{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		PostedBy:    postedBy,
		Status:      status,
		Priority:    priority,
		AssignedT0:  assignedTo,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			return BugResponse{}, ErrInvalidReporter
		}
		return BugResponse{}, err
	}

	return bugResponseFrom(bug), nil
}

func (service *BugService) ListBugs(ctx context.Context, query url.Values) (BugListResponse, error) {
	search, limit, skip, err := utils.ParseListParams(query)
	if err != nil {
		return BugListResponse{}, err
	}
	search = strings.TrimSpace(search)

	bugs, err := service.repo.ListBugs(ctx, ListBugsParams{
		Search: search,
		Limit:  int32(limit),
		Offset: int32(skip),
	})
	if err != nil {
		return BugListResponse{}, err
	}

	total, err := service.repo.CountBugs(ctx, search)
	if err != nil {
		return BugListResponse{}, err
	}

	items := make([]BugResponse, 0, len(bugs))
	for _, bug := range bugs {
		items = append(items, bugResponseFrom(bug))
	}

	return BugListResponse{
		Items: items,
		Total: total,
		Limit: limit,
		Skip:  skip,
	}, nil
}

func (service *BugService) GetBugByID(ctx context.Context, id string) (BugResponse, error) {
	bugID, err := parseBugID(id)
	if err != nil {
		return BugResponse{}, err
	}

	bug, err := service.repo.GetBugByID(ctx, bugID)
	if err != nil {
		return BugResponse{}, err
	}

	return bugResponseFrom(bug), nil
}

func (service *BugService) PatchBug(ctx context.Context, id string, payload map[string]any) (BugResponse, error) {
	bugID, err := parseBugID(id)
	if err != nil {
		return BugResponse{}, err
	}

	if err := utils.ValidateRequest(payload, PatchBugRequest{}); err != nil {
		return BugResponse{}, err
	}
	if !hasPatchField(payload) {
		return BugResponse{}, ErrNothingToUpdate
	}

	var patch PatchBugRequest
	if err := utils.BindRequest(payload, &patch); err != nil {
		return BugResponse{}, &utils.RequestValidationError{Message: "invalid request body"}
	}

	existing, err := service.repo.GetBugByID(ctx, bugID)
	if err != nil {
		return BugResponse{}, err
	}

	title := existing.Title
	if _, ok := payload["title"]; ok {
		title = strings.TrimSpace(patch.Title)
		if title == "" {
			return BugResponse{}, &utils.RequestValidationError{Message: "title is required"}
		}
	}

	description := existing.Description
	if _, ok := payload["description"]; ok {
		description = strings.TrimSpace(patch.Description)
		if description == "" {
			return BugResponse{}, &utils.RequestValidationError{Message: "description is required"}
		}
	}

	status := existing.Status
	if _, ok := payload["status"]; ok {
		status = strings.TrimSpace(patch.Status)
		if status == "" {
			return BugResponse{}, &utils.RequestValidationError{Message: "status is required"}
		}
		if err := validateStatus(status); err != nil {
			return BugResponse{}, err
		}
	}

	priority := existing.Priority
	if _, ok := payload["priority"]; ok {
		priority = strings.TrimSpace(patch.Priority)
		if priority == "" {
			return BugResponse{}, &utils.RequestValidationError{Message: "priority is required"}
		}
		if err := validatePriority(priority); err != nil {
			return BugResponse{}, err
		}
	}

	assignedTo := existing.AssignedT0
	if _, ok := payload["assigned_to"]; ok {
		assignedTo, err = parseOptionalUUIDField("assigned_to", patch.AssignedTo)
		if err != nil {
			return BugResponse{}, err
		}
	}

	updated, err := service.repo.UpdateBug(ctx, database.UpdateBugParams{
		ID:          bugID,
		Title:       title,
		Description: description,
		Status:      status,
		Priority:    priority,
		AssignedT0:  assignedTo,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			return BugResponse{}, ErrInvalidReporter
		}
		return BugResponse{}, err
	}

	return bugResponseFrom(updated), nil
}

func (service *BugService) DeleteBug(ctx context.Context, id string) error {
	bugID, err := parseBugID(id)
	if err != nil {
		return err
	}
	return service.repo.DeleteBugByID(ctx, bugID)
}

func parseBugID(id string) (uuid.UUID, error) {
	if err := utils.ValidateRequest(map[string]any{"id": id}, GetBugByIDRequest{}); err != nil {
		return uuid.UUID{}, err
	}
	bugID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return uuid.UUID{}, &utils.RequestValidationError{Message: "id has an invalid type"}
	}
	return bugID, nil
}

func parseRequiredUUID(field, value string) (uuid.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return uuid.UUID{}, &utils.RequestValidationError{Message: field + " is required"}
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.UUID{}, &utils.RequestValidationError{Message: field + " has an invalid type"}
	}
	return id, nil
}

func parseOptionalUUIDField(field, value string) (uuid.NullUUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return uuid.NullUUID{Valid: false}, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.NullUUID{}, &utils.RequestValidationError{Message: field + " has an invalid type"}
	}
	return uuid.NullUUID{UUID: id, Valid: true}, nil
}

func validateStatus(status string) error {
	if _, ok := validStatuses[status]; !ok {
		return ErrInvalidStatus
	}
	return nil
}

func validatePriority(priority string) error {
	if _, ok := validPriorities[priority]; !ok {
		return ErrInvalidPriority
	}
	return nil
}

func hasPatchField(payload map[string]any) bool {
	for _, key := range []string{"title", "description", "status", "priority", "assigned_to"} {
		if _, ok := payload[key]; ok {
			return true
		}
	}
	return false
}

func bugResponseFrom(b database.Bug) BugResponse {
	resp := BugResponse{
		ID:          b.ID,
		Title:       b.Title,
		Description: b.Description,
		PostedBy:    b.PostedBy,
		Status:      b.Status,
		Priority:    b.Priority,
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}
	if b.AssignedT0.Valid {
		id := b.AssignedT0.UUID
		resp.AssignedTo = &id
	}
	if b.AssignedBy.Valid {
		id := b.AssignedBy.UUID
		resp.AssignedBy = &id
	}
	return resp
}