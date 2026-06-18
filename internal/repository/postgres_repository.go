package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lrce/products-api/internal/domain"
)

// CreateProductsTableSQL es la migración mínima de la tabla products.
// Se ejecuta una sola vez al preparar la base (p. ej. en docker-compose o un
// script de init); el repositorio asume que la tabla ya existe.
const CreateProductsTableSQL = `
CREATE TABLE IF NOT EXISTS products (
    id         text             PRIMARY KEY,
    name       text             NOT NULL,
    price      double precision NOT NULL,
    stock      integer          NOT NULL,
    created_at timestamptz      NOT NULL
);`

// postgresProductRepository persiste productos en PostgreSQL usando pgx v5.
type postgresProductRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresProductRepository crea el repositorio sobre un pool de conexiones
// ya inicializado. Devuelve la interfaz del dominio para que el caller dependa
// del puerto, no de la implementación concreta.
func NewPostgresProductRepository(pool *pgxpool.Pool) domain.ProductRepository {
	return &postgresProductRepository{pool: pool}
}

// Create inserta un producto ya armado por el use case.
func (r *postgresProductRepository) Create(ctx context.Context, p domain.Product) error {
	const query = `INSERT INTO products (id, name, price, stock, created_at) VALUES ($1, $2, $3, $4, $5)`

	_, err := r.pool.Exec(ctx, query, p.ID, p.Name, p.Price, p.Stock, p.CreatedAt)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

// GetByID busca un producto por ID; traduce "no rows" a ErrProductNotFound.
func (r *postgresProductRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	const query = `SELECT id, name, price, stock, created_at FROM products WHERE id = $1`

	var p domain.Product
	err := r.pool.QueryRow(ctx, query, id).Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Product{}, domain.ErrProductNotFound
		}
		return domain.Product{}, fmt.Errorf("get product by id: %w", err)
	}
	return p, nil
}

// List devuelve todos los productos ordenados por fecha de creación.
func (r *postgresProductRepository) List(ctx context.Context) ([]domain.Product, error) {
	const query = `SELECT id, name, price, stock, created_at FROM products ORDER BY created_at`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return products, nil
}

// Update reemplaza el producto con el mismo ID; si no existe ninguna fila
// afectada, devuelve ErrProductNotFound.
func (r *postgresProductRepository) Update(ctx context.Context, p domain.Product) error {
	const query = `UPDATE products SET name = $2, price = $3, stock = $4, created_at = $5 WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, p.ID, p.Name, p.Price, p.Stock, p.CreatedAt)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

// Delete elimina un producto por ID; si no afecta filas, devuelve
// ErrProductNotFound.
func (r *postgresProductRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM products WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}
