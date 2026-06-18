// Package repository contiene las implementaciones de persistencia de
// domain.ProductRepository (in-memory y Postgres), intercambiables por
// inyección de dependencias desde cmd/main.go.
//
// El repositorio solo persiste y recupera: no valida ni aplica reglas de
// negocio (eso vive en el use case). El ID y CreatedAt llegan ya seteados
// en el Product que recibe Create.
package repository

import (
	"context"
	"sync"

	"github.com/lrce/products-api/internal/domain"
)

// memoryProductRepository guarda los productos en un map en memoria.
// Se usa un sync.RWMutex para hacerlo seguro ante uso concurrente: lecturas
// (GetByID/List) toman RLock y escrituras (Create/Update/Delete) toman Lock.
type memoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

// NewMemoryProductRepository crea un repositorio in-memory vacío.
// Devuelve la interfaz del dominio para que el caller dependa del puerto, no
// de la implementación concreta.
func NewMemoryProductRepository() domain.ProductRepository {
	return &memoryProductRepository{
		products: make(map[string]domain.Product),
	}
}

// Create persiste un producto ya armado por el use case.
func (r *memoryProductRepository) Create(_ context.Context, p domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[p.ID] = p
	return nil
}

// GetByID devuelve el producto con el ID dado o ErrProductNotFound.
func (r *memoryProductRepository) GetByID(_ context.Context, id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.products[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

// List devuelve todos los productos guardados (orden no garantizado).
func (r *memoryProductRepository) List(_ context.Context) ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]domain.Product, 0, len(r.products))
	for _, p := range r.products {
		products = append(products, p)
	}
	return products, nil
}

// Update reemplaza el producto con el mismo ID o devuelve ErrProductNotFound.
func (r *memoryProductRepository) Update(_ context.Context, p domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[p.ID]; !ok {
		return domain.ErrProductNotFound
	}
	r.products[p.ID] = p
	return nil
}

// Delete elimina el producto por ID o devuelve ErrProductNotFound.
func (r *memoryProductRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return domain.ErrProductNotFound
	}
	delete(r.products, id)
	return nil
}
