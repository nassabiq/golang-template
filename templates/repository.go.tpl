package repository

import (
	"context"

	"github.com/nassabiq/golang-template/internal/modules/{{MODULE|lower}}/domain"
	"github.com/nassabiq/golang-template/internal/shared/transaction"
)

type {{MODULE}}Repository struct {
	*Queries
	db transaction.DBTX
}

func New{{MODULE}}Repository(db transaction.DBTX) *{{MODULE}}Repository {
	return &{{MODULE}}Repository{
		Queries: New(db),
		db:      db,
	}
}

// getExecutor returns the transaction executor if a transaction is present in the context,
// otherwise it returns the default database connection.
func (r *{{MODULE}}Repository) getExecutor(ctx context.Context) transaction.DBTX {
	if tx, ok := transaction.GetTx(ctx); ok {
		return tx
	}
	return r.db
}

func (r *{{MODULE}}Repository) FindAll(ctx context.Context, offset, limit int32) ([]*domain.{{MODULE}}, error) {
	// Example implementation using SQLC generated code
	// entities, err := r.Queries.WithTx(r.getExecutor(ctx)).FindAll(ctx, FindAllParams{Limit: limit, Offset: offset})
    // if err != nil { return nil, err }
    // return mapToDomain(entities), nil
    return nil, nil // Placeholder
}

func (r *{{MODULE}}Repository) FindById(ctx context.Context, id string) (*domain.{{MODULE}}, error) {
    // entity, err := r.Queries.WithTx(r.getExecutor(ctx)).FindById(ctx, id)
	return nil, nil // Placeholder
}

func (r *{{MODULE}}Repository) Create(ctx context.Context, entity *domain.{{MODULE}}) (*domain.{{MODULE}}, error) {
	return nil, nil // Placeholder
}

func (r *{{MODULE}}Repository) Update(ctx context.Context, entity *domain.{{MODULE}}) (*domain.{{MODULE}}, error) {
	return nil, nil // Placeholder
}

func (r *{{MODULE}}Repository) Delete(ctx context.Context, id string) error {
	return nil // Placeholder
}
