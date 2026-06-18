// Package domain define el núcleo del negocio de la API de productos:
// la entidad Product, el puerto de persistencia y los errores de negocio.
// No conoce GraphQL, SQL ni HTTP, y solo depende de la stdlib.
package domain

import (
	"context"
	"errors"
	"time"
)

// Product es la entidad central del negocio.
// CreatedAt se guarda como time.Time; el mapeo a String! de GraphQL lo hace delivery.
type Product struct {
	ID        string
	Name      string
	Price     float64
	Stock     int
	CreatedAt time.Time
}

// ProductRepository es el puerto de persistencia que implementa la infraestructura.
// Lo define el dominio (consumidor) para mantener la regla de dependencias hacia adentro.
type ProductRepository interface {
	// Create persiste un producto ya armado por el use case (ID y CreatedAt incluidos).
	Create(ctx context.Context, p Product) error
	// GetByID busca un producto por ID; devuelve ErrProductNotFound si no existe.
	GetByID(ctx context.Context, id string) (Product, error)
	// List devuelve todos los productos.
	List(ctx context.Context) ([]Product, error)
	// Update reemplaza el producto con el mismo ID; devuelve ErrProductNotFound si no existe.
	Update(ctx context.Context, p Product) error
	// Delete elimina un producto por ID; devuelve ErrProductNotFound si no existe.
	Delete(ctx context.Context, id string) error
}

// Errores de negocio. Son la fuente de verdad: los use cases los devuelven y
// el delivery los traduce a errores GraphQL con errors.Is.
var (
	// ErrProductNotFound indica que no existe un producto con el ID solicitado.
	ErrProductNotFound = errors.New("product not found")
	// ErrInvalidPrice indica que el precio no cumple la regla de negocio (price > 0).
	ErrInvalidPrice = errors.New("invalid price")
	// ErrEmptyName indica que el nombre está vacío tras recortar espacios.
	ErrEmptyName = errors.New("empty name")
)
