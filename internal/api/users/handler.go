package users

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/blacktag/bugby-Go/internal/utils"
)

type UserHandler struct {
	service *UserService
}

func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (handler *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "CreateUser")

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := handler.service.CreateUser(r.Context(), payload)
	if err != nil {
		writeUserServiceError(w, logger, err, "create user failed", "cannot create user")
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, user)
}

func (handler *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	logger := slog.Default().With("handler", "GetUserByID")

	user, err := handler.service.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeUserServiceError(w, logger, err, "get user failed", "cannot fetch user")
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, user)
}

func writeUserServiceError(w http.ResponseWriter, logger *slog.Logger, err error, logMsg, fallback string) {
	if validationErr, ok := utils.IsRequestValidationError(err); ok {
		utils.RespondWithError(w, http.StatusBadRequest, validationErr.Message)
		return
	}

	switch {
	case errors.Is(err, ErrInvalidRole):
		utils.RespondWithError(w, http.StatusBadRequest, "invalid role")
	case errors.Is(err, ErrDuplicateUser):
		utils.RespondWithError(w, http.StatusConflict, "user already exists")
	case errors.Is(err, ErrUserNotFound):
		utils.RespondWithError(w, http.StatusNotFound, "user not found")
	default:
		logger.Error(logMsg, "error", err)
		utils.RespondWithError(w, http.StatusInternalServerError, fallback)
	}
}