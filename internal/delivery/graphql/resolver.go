package graphql

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

import (
	"errors"
	"time"

	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/lrce/products-api/internal/delivery/graphql/model"
	"github.com/lrce/products-api/internal/domain"
	"github.com/lrce/products-api/internal/usecase"
)

// Resolver es la raíz de los resolvers GraphQL: mantiene el use case inyectado
// (la inyección la hace cmd/main.go). gqlgen NO regenera este archivo.
type Resolver struct {
	uc *usecase.ProductUseCase
}

// NewResolver construye el Resolver con el use case inyectado.
func NewResolver(uc *usecase.ProductUseCase) *Resolver {
	return &Resolver{uc: uc}
}

// toModel mapea una entidad de dominio al modelo GraphQL.
// createdAt se serializa en RFC3339 (el contrato lo expone como String!).
func toModel(p domain.Product) *model.Product {
	return &model.Product{
		ID:        p.ID,
		Name:      p.Name,
		Price:     p.Price,
		Stock:     p.Stock,
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
	}
}

// translateError traduce los errores tipados del dominio a errores GraphQL con
// un código estable en extensions.code, sin filtrar errores internos crudos.
func translateError(err error) error {
	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		return gqlError(err.Error(), "PRODUCT_NOT_FOUND")
	case errors.Is(err, domain.ErrInvalidPrice):
		return gqlError(err.Error(), "INVALID_PRICE")
	case errors.Is(err, domain.ErrEmptyName):
		return gqlError(err.Error(), "EMPTY_NAME")
	default:
		return gqlError("internal server error", "INTERNAL_ERROR")
	}
}

func gqlError(message, code string) *gqlerror.Error {
	return &gqlerror.Error{
		Message:    message,
		Extensions: map[string]any{"code": code},
	}
}
