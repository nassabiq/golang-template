package auth

import (
	"time"

	"github.com/google/wire"
	"github.com/nassabiq/golang-template/internal/modules/auth/domain"
	"github.com/nassabiq/golang-template/internal/modules/auth/event"
	"github.com/nassabiq/golang-template/internal/modules/auth/handler"
	"github.com/nassabiq/golang-template/internal/modules/auth/repository/postgres"
	"github.com/nassabiq/golang-template/internal/modules/auth/usecase"
	"github.com/nassabiq/golang-template/internal/shared/helper"
)

var ProviderSet = wire.NewSet(
	// Repository
	postgres.NewAuthRepository,
	wire.Bind(new(domain.AuthRepository), new(*postgres.AuthRepository)),

	// Usecase
	ProvideAuthUsecase,
	wire.Bind(new(handler.AuthUsecaseInterface), new(*usecase.AuthUsecase)),

	// Handler
	handler.NewAuthHandler,
)

// ProvideAuthUsecase creates AuthUsecase and sets its dependencies
func ProvideAuthUsecase(
	repository domain.AuthRepository,
	pub *event.Publisher,
	hasher usecase.PasswordHasher,
	uuidGen helper.UUIDGeneratorInterface,
	tokenSvc usecase.TokenService,
	txManager usecase.TxManager,
) *usecase.AuthUsecase {
	uc := usecase.NewAuthUsecase(repository, pub)
	uc.SetPasswordHasher(hasher)
	uc.SetUUIDGenerator(uuidGen)
	uc.SetTokenService(tokenSvc)
	uc.SetNowFunc(time.Now)
	uc.SetTxManager(txManager)
	return uc
}
