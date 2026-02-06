package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/nassabiq/golang-template/internal/modules/user/domain"
	"github.com/nassabiq/golang-template/internal/shared/transaction"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// getExecutor returns transaction if in context, otherwise db
func (r *UserRepository) getExecutor(ctx context.Context) transaction.Executor {
	return transaction.GetExecutor(ctx, r.db)
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	q := New(r.getExecutor(ctx))
	row, err := q.FindUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &domain.User{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		RoleID:    row.RoleID,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) Create(ctx context.Context, request *domain.UserCreate) (*domain.User, error) {
	q := New(r.getExecutor(ctx))
	row, err := q.CreateUser(ctx, CreateUserParams{
		ID:       request.ID,
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
		RoleID:   request.RoleID,
	})

	if err != nil {
		return nil, err
	}

	return &domain.User{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		RoleID:    row.RoleID,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) List(ctx context.Context, limit int, offset int) ([]domain.User, int64, error) {
	q := New(r.getExecutor(ctx))

	// Count total (excluding soft deleted)
	total, err := q.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.ListUsers(ctx, ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})

	if err != nil {
		return nil, 0, err
	}

	var users []domain.User
	for _, row := range rows {
		users = append(users, domain.User{
			ID:        row.ID,
			Name:      row.Name,
			Email:     row.Email,
			RoleID:    row.RoleID,
			IsActive:  row.IsActive,
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}

	return users, total, nil
}

func (r *UserRepository) Update(ctx context.Context, request *domain.UserUpdate) (*domain.User, error) {
	q := New(r.getExecutor(ctx))

	// Helper for handling *string to sql.NullString
	toNullString := func(s *string) sql.NullString {
		if s == nil {
			return sql.NullString{Valid: false}
		}
		return sql.NullString{String: *s, Valid: true}
	}

	row, err := q.UpdateUser(ctx, UpdateUserParams{
		ID:     request.ID,
		Name:   toNullString(request.Name),
		Email:  toNullString(request.Email),
		RoleID: toNullString(request.RoleID),
	})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &domain.User{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		RoleID:    row.RoleID,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) Delete(ctx context.Context, user *domain.User) error {
	q := New(r.getExecutor(ctx))
	return q.SoftDeleteUser(ctx, user.ID)
}

func (r *UserRepository) FindByIDWithPassword(ctx context.Context, id string) (*domain.UserWithPassword, error) {
	q := New(r.getExecutor(ctx))
	row, err := q.FindUserByIDWithPassword(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &domain.UserWithPassword{
		ID:           row.ID,
		PasswordHash: row.Password,
	}, nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id string, passwordHash string) error {
	q := New(r.getExecutor(ctx))
	return q.UpdatePassword(ctx, UpdatePasswordParams{
		Password: passwordHash,
		ID:       id,
	})
}
