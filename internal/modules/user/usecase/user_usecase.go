package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	authdomain "github.com/nassabiq/golang-template/internal/modules/auth/domain"
	"github.com/nassabiq/golang-template/internal/modules/user/domain"
	"github.com/nassabiq/golang-template/internal/modules/user/dto"
)

var (
	ErrOldPasswordIncorrect = errors.New("old password is incorrect")
	ErrPasswordNotMatch     = errors.New("password confirmation does not match")
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	VerifyPassword(password, hash string) bool
}

type UserUsecase struct {
	repository domain.UserRepository
	hasher     PasswordHasher
}

func NewUserUsecase(repository domain.UserRepository, hasher PasswordHasher) *UserUsecase {
	return &UserUsecase{
		repository: repository,
		hasher:     hasher,
	}
}

func (usecase *UserUsecase) List(ctx context.Context, limit int, offset int) ([]domain.User, int64, error) {
	if limit <= 0 {
		limit = 10
	}

	return usecase.repository.List(ctx, limit, offset)
}

func (usecase *UserUsecase) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return usecase.repository.FindByID(ctx, id)
}

func (usecase *UserUsecase) Create(ctx context.Context, request *dto.CreateUserDto) (*domain.User, error) {

	hash, err := usecase.hasher.HashPassword(request.Password)

	if err != nil {
		return nil, err
	}

	// Resolve Role ID from name (e.g. "user" -> UUID)
	roleID := request.RoleID
	if id, ok := authdomain.RoleNameToID[authdomain.RoleName(request.RoleID)]; ok {
		roleID = string(id)
	}

	params := &domain.UserCreate{
		ID:       uuid.New().String(),
		Name:     request.Name,
		Email:    request.Email,
		Password: hash,
		RoleID:   roleID,
	}

	return usecase.repository.Create(ctx, params)
}

func (usecase *UserUsecase) Update(ctx context.Context, request *dto.UpdateUserDto) (*domain.User, error) {

	params := &domain.UserUpdate{
		ID:     request.ID,
		Name:   request.Name,
		Email:  request.Email,
		RoleID: request.RoleID,
	}

	return usecase.repository.Update(ctx, params)
}

func (usecase *UserUsecase) Delete(ctx context.Context, user *domain.User) error {
	return usecase.repository.Delete(ctx, user)
}

func (usecase *UserUsecase) ChangePassword(ctx context.Context, userID string, req *dto.ChangePasswordDto) error {
	// Validate password confirmation
	if req.NewPassword != req.ConfirmPassword {
		return ErrPasswordNotMatch
	}

	// Get user with password hash
	user, err := usecase.repository.FindByIDWithPassword(ctx, userID)
	if err != nil {
		return err
	}

	// Verify old password
	if !usecase.hasher.VerifyPassword(req.OldPassword, user.PasswordHash) {
		return ErrOldPasswordIncorrect
	}

	// Hash new password
	newHash, err := usecase.hasher.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	return usecase.repository.UpdatePassword(ctx, userID, newHash)
}
