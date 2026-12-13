package users

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/blacktag/bugby-Go/internal/database"
	"github.com/blacktag/bugby-Go/internal/utils"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

const defaultRoleName = "user"

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (service *UserService) CreateUser(ctx context.Context, payload map[string]any) (UserResponse, error) {
	if err := utils.ValidateRequest(payload, CreateUserRequest{}); err != nil {
		return UserResponse{}, err
	}

	var req CreateUserRequest
	if err := utils.BindRequest(payload, &req); err != nil {
		return UserResponse{}, &utils.RequestValidationError{Message: "invalid request body"}
	}

	if len(req.Password) < 6 {
		return UserResponse{}, &utils.RequestValidationError{Message: "password is invalid"}
	}

	roleName := strings.TrimSpace(req.Role)
	if roleName == "" {
		roleName = defaultRoleName
	}
	if roleName != "user" && roleName != "admin" {
		return UserResponse{}, &utils.RequestValidationError{Message: "role has an invalid type"}
	}

	role, err := service.repo.GetRoleByName(ctx, roleName)
	if err != nil {
		return UserResponse{}, err
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return UserResponse{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := service.repo.CreateUser(ctx, database.CreateUserParams{
		Email:        strings.TrimSpace(req.Email),
		Username:     strings.TrimSpace(req.UserName),
		PasswordHash: hashedPassword,
		RoleID:       role.ID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return UserResponse{}, ErrDuplicateUser
		}
		return UserResponse{}, err
	}

	return UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      role.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (service *UserService) GetUserByID(ctx context.Context, id string) (UserResponse, error) {
	payload := map[string]any{"id": id}
	if err := utils.ValidateRequest(payload, GetUserByIDRequest{}); err != nil {
		return UserResponse{}, err
	}

	userID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return UserResponse{}, &utils.RequestValidationError{Message: "id has an invalid type"}
	}

	row, err := service.repo.GetUserWithRoleByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	return UserResponse{
		ID:        row.ID,
		Username:  row.Username,
		Email:     row.Email,
		Role:      row.RoleName,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}