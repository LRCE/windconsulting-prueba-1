# Products API — GraphQL + Go (Clean Architecture)

> API de gestión de productos para una tienda. Construida con Go, gqlgen y Clean Architecture.
> **Estado:** esqueleto (pendiente de implementación por los agentes — ver `docs/`).

## Stack

- Go 1.26
- [gqlgen](https://gqlgen.com/) para GraphQL
- Almacenamiento: in-memory (default) y PostgreSQL (intercambiable por inyección de dependencias)

## Estructura

```
cmd/main.go                       Composition root (wiring + DI)
internal/domain/                  Entidad Product + interfaces de repositorio + errores tipados
internal/usecase/                 Casos de uso (lógica de negocio) + tests
internal/repository/              Implementaciones: memory y postgres
internal/delivery/graphql/        Resolvers (sin lógica) + código generado por gqlgen
graph/schema.graphqls             Contrato GraphQL (fuente de verdad)
```

La **regla de dependencias** apunta hacia adentro: `delivery → usecase → domain`.
El dominio no importa nada de las capas externas.

## Cómo correr el proyecto

> _Pendiente de completar por `go-docker-devops` durante la implementación._

```bash
# Local
go run ./cmd

# Regenerar código GraphQL tras cambiar el schema
go run github.com/99designs/gqlgen generate

# Tests
go test ./...
```

### Docker

> _Pendiente: instrucciones de `docker compose up` con Postgres._

## API GraphQL

| Operación | Tipo | Descripción |
|---|---|---|
| `products` | Query | Lista todos los productos |
| `product(id)` | Query | Obtiene un producto por ID |
| `createProduct(input)` | Mutation | Crea un producto |
| `updateProduct(id, input)` | Mutation | Actualiza nombre y/o precio |
| `deleteProduct(id)` | Mutation | Elimina un producto |
