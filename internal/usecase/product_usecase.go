// Package usecase contiene la lógica de aplicación de la API de productos:
// orquesta el repositorio del dominio y aplica las validaciones de negocio.
// Depende solo de domain y de la stdlib (regla de dependencias hacia adentro).
package usecase

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/lrce/products-api/internal/domain"
)

// ProductUseCase implementa los casos de uso de productos sobre un ProductRepository.
// No conoce la implementación concreta del repo: solo el puerto del dominio.
type ProductUseCase struct {
	repo domain.ProductRepository
}

// NewProductUseCase inyecta el repositorio por constructor (DI explícita).
func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{repo: repo}
}

// Create arma la entidad completa (ID + CreatedAt) tras validar nombre y precio,
// y la persiste. Devuelve el producto creado.
func (uc *ProductUseCase) Create(ctx context.Context, name string, price float64, stock int) (domain.Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Product{}, domain.ErrEmptyName
	}
	if price <= 0 {
		return domain.Product{}, domain.ErrInvalidPrice
	}

	id, err := newID()
	if err != nil {
		return domain.Product{}, fmt.Errorf("generando id: %w", err)
	}

	p := domain.Product{
		ID:        id,
		Name:      name,
		Price:     price,
		Stock:     stock,
		CreatedAt: time.Now(),
	}
	if err := uc.repo.Create(ctx, p); err != nil {
		return domain.Product{}, fmt.Errorf("creando producto: %w", err)
	}
	return p, nil
}

// Get devuelve un producto por ID; propaga ErrProductNotFound del repo.
func (uc *ProductUseCase) Get(ctx context.Context, id string) (domain.Product, error) {
	return uc.repo.GetByID(ctx, id)
}

// List devuelve todos los productos.
func (uc *ProductUseCase) List(ctx context.Context) ([]domain.Product, error) {
	return uc.repo.List(ctx)
}

// Update aplica un cambio parcial: name y/o price según qué punteros vengan no-nil.
// Trae el producto actual, valida solo los campos presentes y persiste el resultado.
func (uc *ProductUseCase) Update(ctx context.Context, id string, name *string, price *float64) (domain.Product, error) {
	p, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Product{}, err
	}

	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return domain.Product{}, domain.ErrEmptyName
		}
		p.Name = trimmed
	}
	if price != nil {
		if *price <= 0 {
			return domain.Product{}, domain.ErrInvalidPrice
		}
		p.Price = *price
	}

	if err := uc.repo.Update(ctx, p); err != nil {
		return domain.Product{}, fmt.Errorf("actualizando producto: %w", err)
	}
	return p, nil
}

// Delete elimina un producto por ID; propaga ErrProductNotFound del repo.
func (uc *ProductUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}

// newID genera un UUID versión 4 usando solo crypto/rand (sin dependencias externas).
func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	// Seteo de los bits de versión (4) y variante (RFC 4122).
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
