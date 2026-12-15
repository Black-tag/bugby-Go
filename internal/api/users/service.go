package users

import (
	"context"
	"errors"
	"fmt"
	"net/url"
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

func (service *UserService) ListUsers(ctx context.Context, query url.Values) (UserListResponse, error) {
	search, limit, skip, err := utils.ParseListParams(query)
	if err != nil {
		return UserListResponse{}, err
	}
	search = strings.TrimSpace(search)

	listParams := ListUsersParams{
		Search: search,
		Limit:  int32(limit),
		Offset: int32(skip),
	}

	rows, err := service.repo.ListUsers(ctx, listParams)
	if err != nil {
		return UserListResponse{}, err
	}

	total, err := service.repo.CountUsers(ctx, search)
	if err != nil {
		return UserListResponse{}, err
	}

	items := make([]UserResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, userResponseFromRow(database.GetUserWithRoleByIDRow{
			ID:        row.ID,
			Username:  row.Username,
			Email:     row.Email,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
			RoleName:  row.RoleName,
		}))
	}

	return UserListResponse{
		Items: items,
		Total: total,
		Limit: limit,
		Skip:  skip,
	}, nil
}

func (service *UserService) GetUserByID(ctx context.Context, id string) (UserResponse, error) {
	userID, err := parseUserID(id)
	if err != nil {
		return UserResponse{}, err
	}

	row, err := service.repo.GetUserWithRoleByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	return userResponseFromRow(row), nil
}

func (service *UserService) PatchUser(ctx context.Context, id string, payload map[string]any) (UserResponse, error) {
	userID, err := parseUserID(id)
	if err != nil {
		return UserResponse{}, err
	}

	if err := utils.ValidateRequest(payload, PatchUserRequest{}); err != nil {
		return UserResponse{}, err
	}
	if !hasPatchField(payload) {
		return UserResponse{}, ErrNothingToUpdate
	}

	var patch PatchUserRequest
	if err := utils.BindRequest(payload, &patch); err != nil {
		return UserResponse{}, &utils.RequestValidationError{Message: "invalid request body"}
	}

	existing, err := service.repo.GetUserByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}

	username := existing.Username
	if _, ok := payload["username"]; ok {
		username = strings.TrimSpace(patch.UserName)
		if username == "" {
			return UserResponse{}, &utils.RequestValidationError{Message: "username is required"}
		}
	}

	email := existing.Email
	if _, ok := payload["email"]; ok {
		email = strings.TrimSpace(patch.Email)
		if email == "" {
			return UserResponse{}, &utils.RequestValidationError{Message: "email is required"}
		}
	}

	passwordHash := existing.PasswordHash
	if _, ok := payload["password"]; ok {
		if len(patch.Password) < 6 {
			return UserResponse{}, &utils.RequestValidationError{Message: "password is invalid"}
		}
		hashedPassword, hashErr := utils.HashPassword(patch.Password)
		if hashErr != nil {
			return UserResponse{}, fmt.Errorf("hash password: %w", hashErr)
		}
		passwordHash = hashedPassword
	}

	roleID := existing.RoleID
	if _, ok := payload["role"]; ok {
		roleName := strings.TrimSpace(patch.Role)
		if roleName == "" {
			return UserResponse{}, &utils.RequestValidationError{Message: "role is required"}
		}
		if roleName != "user" && roleName != "admin" {
			return UserResponse{}, &utils.RequestValidationError{Message: "role has an invalid type"}
		}
		role, roleErr := service.repo.GetRoleByName(ctx, roleName)
		if roleErr != nil {
			return UserResponse{}, roleErr
		}
		roleID = role.ID
	}

	_, err = service.repo.UpdateUser(ctx, database.UpdateUserParams{
		ID:           userID,
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		RoleID:       roleID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return UserResponse{}, ErrDuplicateUser
		}
		return UserResponse{}, err
	}

	row, err := service.repo.GetUserWithRoleByID(ctx, userID)
	if err != nil {
		return UserResponse{}, err
	}
	return userResponseFromRow(row), nil
}

func (service *UserService) DeleteUser(ctx context.Context, id string) error {
	userID, err := parseUserID(id)
	if err != nil {
		return err
	}

	return service.repo.DeleteUserByID(ctx, userID)
}

func parseUserID(id string) (uuid.UUID, error) {
	payload := map[string]any{"id": id}
	if err := utils.ValidateRequest(payload, GetUserByIDRequest{}); err != nil {
		return uuid.UUID{}, err
	}
	userID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return uuid.UUID{}, &utils.RequestValidationError{Message: "id has an invalid type"}
	}
	return userID, nil
}

func hasPatchField(payload map[string]any) bool {
	for _, key := range []string{"username", "email", "password", "role"} {
		if _, ok := payload[key]; ok {
			return true
		}
	}
	return false
}

func userResponseFromRow(row database.GetUserWithRoleByIDRow) UserResponse {
	return UserResponse{
		ID:        row.ID,
		Username:  row.Username,
		Email:     row.Email,
		Role:      row.RoleName,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}