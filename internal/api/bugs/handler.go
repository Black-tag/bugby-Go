package bugs

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/blacktag/bugby-Go/internal/utils"
)

type BugHandler struct {
	service *BugService
}

func NewBugHandler(service *BugService) *BugHandler {
	return &BugHandler{service: service}
}

func (handler *BugHandler) CreateBug(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "CreateBug")

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	bug, err := handler.service.CreateBug(r.Context(), payload)
	if err != nil {
		writeBugServiceError(w, logger, err, "create bug failed", "cannot create bug")
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, bug)
}

func (handler *BugHandler) ListBugs(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "ListBugs")

	result, err := handler.service.ListBugs(r.Context(), r.URL.Query())
	if err != nil {
		writeBugServiceError(w, logger, err, "list bugs failed", "cannot list bugs")
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, result)
}

func (handler *BugHandler) GetBugByID(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "GetBugByID")

	bug, err := handler.service.GetBugByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeBugServiceError(w, logger, err, "get bug failed", "cannot fetch bug")
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, bug)
}

func (handler *BugHandler) PatchBug(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "PatchBug")

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	bug, err := handler.service.PatchBug(r.Context(), r.PathValue("id"), payload)
	if err != nil {
		writeBugServiceError(w, logger, err, "patch bug failed", "cannot update bug")
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, bug)
}

func (handler *BugHandler) DeleteBug(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "DeleteBug")

	if err := handler.service.DeleteBug(r.Context(), r.PathValue("id")); err != nil {
		writeBugServiceError(w, logger, err, "delete bug failed", "cannot delete bug")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeBugServiceError(w http.ResponseWriter, logger *slog.Logger, err error, logMsg, fallback string) {
	if validationErr, ok := utils.IsRequestValidationError(err); ok {
		utils.RespondWithError(w, http.StatusBadRequest, validationErr.Message)
		return
	}

	switch {
	case errors.Is(err, ErrBugNotFound):
		utils.RespondWithError(w, http.StatusNotFound, "bug not found")
	case errors.Is(err, ErrNothingToUpdate):
		utils.RespondWithError(w, http.StatusBadRequest, "at least one field is required")
	case errors.Is(err, ErrInvalidReporter):
		utils.RespondWithError(w, http.StatusBadRequest, "posted_by or assigned_to user does not exist")
	case errors.Is(err, ErrInvalidStatus):
		utils.RespondWithError(w, http.StatusBadRequest, "invalid status")
	case errors.Is(err, ErrInvalidPriority):
		utils.RespondWithError(w, http.StatusBadRequest, "invalid priority")
	default:
		logger.Error(logMsg, "error", err)
		utils.RespondWithError(w, http.StatusInternalServerError, fallback)
	}
}