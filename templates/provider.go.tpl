package {{MODULE|lower}}

import (
	"github.com/google/wire"
	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/domain"
	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/handler"
	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/repository"
	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/usecase"
)

var ProviderSet = wire.NewSet(
	// Repository
	repository.New{{MODULE}}Repository,
	wire.Bind(new(domain.{{MODULE}}Repository), new(*repository.{{MODULE}}Repository)),

	// Usecase
	usecase.New{{MODULE}}Usecase,
	
    // Handler
	handler.New{{MODULE}}Handler,
)
