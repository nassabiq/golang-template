package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/nassabiq/golang-template/internal/modules/auth/domain"
	"github.com/nassabiq/golang-template/internal/shared/transaction"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

// getExecutor returns transaction if in context, otherwise db
func (repository *AuthRepository) getExecutor(ctx context.Context) transaction.Executor {
	return transaction.GetExecutor(ctx, repository.db)
}

func (repository *AuthRepository) CreateUser(ctx context.Context, user *domain.User) error {
	// Check if email already exists
	existing, _ := repository.FindUserByEmail(ctx, user.Email)
	if existing != nil {
		return domain.ErrEmailAlreadyUsed
	}

	// Use SQLC generated code
	q := New(repository.getExecutor(ctx))
	err := q.CreateUser(ctx, CreateUserParams{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.PasswordHash,
		RoleID:    user.RoleID,
		CreatedAt: sql.NullTime{Time: user.CreatedAt, Valid: !user.CreatedAt.IsZero()},
		UpdatedAt: sql.NullTime{Time: user.UpdatedAt, Valid: !user.UpdatedAt.IsZero()},
	})

	if err != nil {
		return err
	}

	return nil
}

func (repository *AuthRepository) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	q := New(repository.getExecutor(ctx))
	row, err := q.FindUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &domain.User{
		ID:           row.ID,
		Name:         row.Name,
		Email:        row.Email,
		PasswordHash: row.Password,
		RoleID:       row.RoleID,
		IsActive:     row.IsActive,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

func (repository *AuthRepository) FindUserByID(ctx context.Context, id string) (*domain.User, error) {
	q := New(repository.getExecutor(ctx))
	row, err := q.FindUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &domain.User{
		ID:           row.ID,
		Name:         row.Name,
		Email:        row.Email,
		PasswordHash: row.Password,
		RoleID:       row.RoleID,
		IsActive:     row.IsActive,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

func (repository *AuthRepository) StoreRefreshToken(ctx context.Context, token *domain.RefreshToken) error {
	q := New(repository.getExecutor(ctx))
	err := q.StoreRefreshToken(ctx, StoreRefreshTokenParams{
		ID:        token.ID,
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		Revoked:   token.Revoked,
		ExpiresAt: token.ExpiresAt,
		CreatedAt: sql.NullTime{Time: token.CreatedAt, Valid: !token.CreatedAt.IsZero()},
		UpdatedAt: sql.NullTime{Time: token.UpdatedAt, Valid: !token.UpdatedAt.IsZero()},
	})
	return err
}

func (repository *AuthRepository) FindValidRefreshToken(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	q := New(repository.getExecutor(ctx))
	row, err := q.FindValidRefreshToken(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &domain.RefreshToken{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		Revoked:   row.Revoked,
		ExpiresAt: row.ExpiresAt,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (repository *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	q := New(repository.getExecutor(ctx))
	return q.RevokeRefreshToken(ctx, tokenHash)
}

func (repository *AuthRepository) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	q := New(repository.getExecutor(ctx))
	return q.RevokeAllRefreshTokens(ctx, userID)
}

func (repository *AuthRepository) StorePasswordReset(ctx context.Context, passwordReset *domain.PasswordReset) error {
	q := New(repository.getExecutor(ctx))
	return q.StorePasswordReset(ctx, StorePasswordResetParams{
		ID:        passwordReset.ID,
		UserID:    passwordReset.UserID,
		TokenHash: passwordReset.TokenHash,
		ExpiresAt: passwordReset.ExpiresAt,
		CreatedAt: sql.NullTime{Time: passwordReset.CreatedAt, Valid: !passwordReset.CreatedAt.IsZero()},
		UpdatedAt: sql.NullTime{Time: passwordReset.UpdatedAt, Valid: !passwordReset.UpdatedAt.IsZero()},
	})
}

func (repository *AuthRepository) FindValidPasswordReset(ctx context.Context, tokenHash string) (*domain.PasswordReset, error) {
	q := New(repository.getExecutor(ctx))
	row, err := q.FindValidPasswordReset(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &domain.PasswordReset{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		Used:      row.Used,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (repository *AuthRepository) MarkPasswordResetUsed(ctx context.Context, id string) error {
	q := New(repository.getExecutor(ctx))
	return q.MarkPasswordResetUsed(ctx, id)
}

func (repository *AuthRepository) UpdateUserPassword(ctx context.Context, userID, newHash string) error {
	q := New(repository.getExecutor(ctx))
	return q.UpdateUserPassword(ctx, UpdateUserPasswordParams{
		ID:       userID,
		Password: newHash,
	})
}

func (repository *AuthRepository) ActivateUser(ctx context.Context, userID string) error {
	q := New(repository.getExecutor(ctx))
	return q.ActivateUser(ctx, userID)
}

func (repository *AuthRepository) StoreEmailVerification(ctx context.Context, ev *domain.EmailVerification) error {
	q := New(repository.getExecutor(ctx))
	return q.StoreEmailVerification(ctx, StoreEmailVerificationParams{
		ID:        ev.ID,
		UserID:    ev.UserID,
		TokenHash: ev.TokenHash,
		ExpiresAt: ev.ExpiresAt,
		CreatedAt: sql.NullTime{Time: ev.CreatedAt, Valid: !ev.CreatedAt.IsZero()},
		UpdatedAt: sql.NullTime{Time: ev.UpdatedAt, Valid: !ev.UpdatedAt.IsZero()},
	})
}

func (repository *AuthRepository) FindValidEmailVerification(ctx context.Context, tokenHash string) (*domain.EmailVerification, error) {
	q := New(repository.getExecutor(ctx))
	row, err := q.FindValidEmailVerification(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &domain.EmailVerification{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		Used:      row.Used,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (repository *AuthRepository) MarkEmailVerificationUsed(ctx context.Context, id string) error {
	q := New(repository.getExecutor(ctx))
	return q.MarkEmailVerificationUsed(ctx, id)
}
