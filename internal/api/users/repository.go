package users

import (
	"context"
	"database/sql"
	"errors"

	"github.com/blacktag/bugby-Go/internal/database"
	"github.com/google/uuid"
)

type UserRepository interface {
	CreateUser(ctx context.Context, args database.CreateUserParams) (database.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (database.User, error)
	GetUserWithRoleByID(ctx context.Context, id uuid.UUID) (database.GetUserWithRoleByIDRow, error)
	GetRoleByName(ctx context.Context, name string) (database.Role, error)
	UpdateUser(ctx context.Context, args database.UpdateUserParams) (database.User, error)
	DeleteUserByID(ctx context.Context, id uuid.UUID) error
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