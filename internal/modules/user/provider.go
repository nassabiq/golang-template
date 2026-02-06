package user

import (
	"github.com/google/wire"
	"github.com/nassabiq/golang-template/internal/modules/user/domain"
	"github.com/nassabiq/golang-template/internal/modules/user/handler"
	"github.com/nassabiq/golang-template/internal/modules/user/repository"
	"github.com/nassabiq/golang-template/internal/modules/user/usecase"
)

var ProviderSet = wire.NewSet(
	// Repository
	repository.NewUserRepository,
	wire.Bind(new(domain.UserRepository), new(*repository.UserRepository)),

	// Usecase
	usecase.NewUserUsecase,

	// Handler
	handler.NewUserHandler,
)
