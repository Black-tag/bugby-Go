package bugs

import (
	"context"
	"database/sql"
	"errors"

	"github.com/blacktag/bugby-Go/internal/database"
	"github.com/google/uuid"
)

type BugRepository interface {
	CreateBug(ctx context.Context, args database.CreateBugParams) (database.Bug, error)
	GetBugByID(ctx context.Context, id uuid.UUID) (database.Bug, error)
	UpdateBug(ctx context.Context, args database.UpdateBugParams) (database.Bug, error)
	DeleteBugByID(ctx context.Context, id uuid.UUID) error
}

type bugRepository struct {
	db *database.Queries
}

func NewRepository(db *database.Queries) BugRepository {
	return &bugRepository{db: db}
}

func (repo *bugRepository) CreateBug(ctx context.Context, args database.CreateBugParams) (database.Bug, error) {
	return repo.db.CreateBug(ctx, args)
}

func (repo *bugRepository) GetBugByID(ctx context.Context, id uuid.UUID) (database.Bug, error) {
	bug, err := repo.db.GetBugByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return database.Bug{}, ErrBugNotFound
		}
		return database.Bug{}, err
	}
	return bug, nil
}

func (repo *bugRepository) UpdateBug(ctx context.Context, args database.UpdateBugParams) (database.Bug, error) {
	bug, err := repo.db.UpdateBug(ctx, args)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return database.Bug{}, ErrBugNotFound
		}
		return database.Bug{}, err
	}
	return bug, nil
}

func (repo *bugRepository) DeleteBugByID(ctx context.Context, id uuid.UUID) error {
	_, err := repo.db.DeleteBugByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrBugNotFound
		}
		return err
	}
	return nil
}