package users

import (
	"context"
	"database/sql"
	"errors"

	"github.com/blacktag/bugby-Go/internal/database"
	"github.com/google/uuid"
)

type ListUsersParams struct {
	Search string
	Limit  int32
	Offset int32
}

type UserRepository interface {
	CreateUser(ctx context.Context, args database.CreateUserParams) (database.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (database.User, error)
	GetUserWithRoleByID(ctx context.Context, id uuid.UUID) (database.GetUserWithRoleByIDRow, error)
	GetRoleByName(ctx context.Context, name string) (database.Role, error)
	UpdateUser(ctx context.Context, args database.UpdateUserParams) (database.User, error)
	DeleteUserByID(ctx context.Context, id uuid.UUID) error
	ListUsers(ctx context.Context, params ListUsersParams) ([]database.ListUsersRow, error)
	CountUsers(ctx context.Context, search string) (int64, error)
}

type userRepository struct {
	db *database.Queries
}

func NewRepository(db *database.Queries) UserRepository {
	return &userRepository{db: db}
}

func (repo *userRepository) CreateUser(ctx context.Context, args database.CreateUserParams) (database.User, error) {
	return repo.db.CreateUser(ctx, args)
}

func (repo *userRepository) GetUserByID(ctx context.Context, id uuid.UUID) (database.User, error) {
	user, err := repo.db.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return database.User{}, ErrUserNotFound
		}
		return database.User{}, err
	}
	return user, nil
}

func (repo *userRepository) GetUserWithRoleByID(ctx context.Context, id uuid.UUID) (database.GetUserWithRoleByIDRow, error) {
	row, err := repo.db.GetUserWithRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return database.GetUserWithRoleByIDRow{}, ErrUserNotFound
		}
		return database.GetUserWithRoleByIDRow{}, err
	}
	return row, nil
}

func (repo *userRepository) GetRoleByName(ctx context.Context, name string) (database.Role, error) {
	role, err := repo.db.GetRoleByName(ctx, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return database.Role{}, ErrInvalidRole
		}
		return database.Role{}, err
	}
	return role, nil
}

func (repo *userRepository) UpdateUser(ctx context.Context, args database.UpdateUserParams) (database.User, error) {
	user, err := repo.db.UpdateUser(ctx, args)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return database.User{}, ErrUserNotFound
		}
		return database.User{}, err
	}
	return user, nil
}

func (repo *userRepository) DeleteUserByID(ctx context.Context, id uuid.UUID) error {
	_, err := repo.db.DeleteUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}
	return nil
}

func (repo *userRepository) ListUsers(ctx context.Context, params ListUsersParams) ([]database.ListUsersRow, error) {
	return repo.db.ListUsers(ctx, database.ListUsersParams{
		Limit:   params.Limit,
		Offset:  params.Offset,
		Column3: params.Search,
	})
}

func (repo *userRepository) CountUsers(ctx context.Context, search string) (int64, error) {
	return repo.db.CountUsers(ctx, search)
}