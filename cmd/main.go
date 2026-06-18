// Command products-api arranca el servidor GraphQL de la API de productos.
//
// Punto de composición (composition root): aquí se eligen las implementaciones
// concretas (repositorio in-memory o Postgres) y se inyectan en los use cases,
// y estos en los resolvers. Es el ÚNICO lugar que conoce todas las capas
// (incluida repository, que el delivery nunca importa).
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lrce/products-api/internal/delivery/graphql"
	"github.com/lrce/products-api/internal/delivery/graphql/generated"
	"github.com/lrce/products-api/internal/domain"
	"github.com/lrce/products-api/internal/repository"
	"github.com/lrce/products-api/internal/usecase"
)

func main() {
	port := getenv("PORT", "8080")
	repoKind := getenv("REPO", "memory")

	// 1. Elegir el repositorio por DI según el entorno. memory y postgres
	//    cumplen la misma interfaz domain.ProductRepository: el use case no
	//    sabe cuál es.
	repo, err := buildRepository(repoKind)
	if err != nil {
		log.Fatalf("inicializando repositorio: %v", err)
	}

	// 2. Use case sobre el repo, y resolver sobre el use case.
	uc := usecase.NewProductUseCase(repo)
	resolver := graphql.NewResolver(uc)

	// 3. Handler de gqlgen + playground en /.
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))
	http.Handle("/", playground.Handler("Products API", "/query"))
	http.Handle("/query", srv)

	addr := ":" + port
	log.Printf("GraphQL playground en http://localhost:%s/ (endpoint http://localhost:%s/query) [repo=%s]", port, port, repoKind)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("servidor HTTP: %v", err)
	}
}

// buildRepository construye la implementación elegida del puerto de persistencia.
// memory por defecto; postgres si REPO=postgres (requiere DATABASE_URL).
func buildRepository(kind string) (domain.ProductRepository, error) {
	switch kind {
	case "postgres":
		dsn := os.Getenv("DATABASE_URL")
		pool, err := pgxpool.New(context.Background(), dsn)
		if err != nil {
			return nil, err
		}
		// Asegura la tabla en arranques limpios (idempotente).
		if _, err := pool.Exec(context.Background(), repository.CreateProductsTableSQL); err != nil {
			return nil, err
		}
		return repository.NewPostgresProductRepository(pool), nil
	default:
		return repository.NewMemoryProductRepository(), nil
	}
}

// getenv devuelve la variable de entorno o un valor por defecto si está vacía.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
