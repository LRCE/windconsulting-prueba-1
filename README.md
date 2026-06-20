# Products API — GraphQL + Go (Clean Architecture)

> API de gestión de productos para una tienda. Construida con Go, gqlgen y Clean Architecture.
> Almacenamiento in-memory (default) o PostgreSQL, intercambiable por variable de entorno.

## Inicio rápido (Docker)

**Requisito:** Docker con el plugin **Compose v2** (verificalo con `docker compose version`).
Desde la raíz del proyecto, un solo comando levanta la API **con PostgreSQL**:

```bash
docker compose up --build
```

La primera vez descarga las imágenes y compila el binario (puede tardar 1–2 min). Cuando el
log muestre el servidor escuchando, abrí el **Playground GraphQL** en <http://localhost:8080/>
(endpoint: <http://localhost:8080/query>). Para detener y borrar los datos: `docker compose down -v`.

> ¿El puerto `8080` ocupado? Usá otro sin editar archivos: `API_PORT=18080 docker compose up --build`.

El detalle de servicios, variables y ejecución en local está más abajo.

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

## Requisitos

- **Go 1.26** (para correr en local). Para Docker, solo **Docker** con el plugin **Compose v2**.

## Cómo correr el proyecto (local)

Requiere Go 1.26. Por defecto usa el repositorio in-memory, así que **no necesita base de datos**.

```bash
# Levantar el servidor (repo in-memory por defecto, puerto 8080)
go run ./cmd

# Regenerar el código GraphQL tras cambiar graph/schema.graphqls
go run github.com/99designs/gqlgen generate

# Correr los tests (use cases)
go test ./...
```

Con el servidor arriba:

- Playground GraphQL: <http://localhost:8080/>
- Endpoint GraphQL: <http://localhost:8080/query>

Para usar PostgreSQL en local, exportá las variables y apuntá a tu base
(la tabla `products` se crea sola al arrancar):

```bash
REPO=postgres DATABASE_URL='postgres://USER:PASS@localhost:5432/DB?sslmode=disable' go run ./cmd
```

## Cómo correr el proyecto (Docker)

Levanta la API **con PostgreSQL** de cero, en un solo comando:

```bash
docker compose up --build
```

La API espera a que la base esté `healthy` (`pg_isready`) antes de arrancar, y crea
la tabla `products` automáticamente. Una vez arriba:

- Playground GraphQL: <http://localhost:8080/>
- Endpoint GraphQL: <http://localhost:8080/query>

Para apagar todo (y borrar el volumen de datos):

```bash
docker compose down -v
```

> Si el puerto `8080` del host ya está ocupado, sobreescribilo sin tocar el compose:
>
> ```bash
> API_PORT=18080 docker compose up --build
> ```

## Variables de entorno

Las lee `cmd/main.go`:

| Variable | Valores | Default | Descripción |
|---|---|---|---|
| `PORT` | número de puerto | `8080` | Puerto HTTP del servidor. |
| `REPO` | `memory` \| `postgres` | `memory` | Implementación de repositorio (elegida por DI). |
| `DATABASE_URL` | DSN de Postgres | _(vacío)_ | Cadena de conexión. **Obligatoria** si `REPO=postgres`. Ej.: `postgres://products:products@db:5432/products?sslmode=disable`. |

En `docker-compose.yml` el servicio `api` usa `REPO=postgres` y un `DATABASE_URL`
coherente con las credenciales del servicio `db` (usuario/clave/db `products`).

## API GraphQL

| Operación | Tipo | Descripción |
|---|---|---|
| `products` | Query | Lista todos los productos |
| `product(id)` | Query | Obtiene un producto por ID (null si no existe) |
| `createProduct(input)` | Mutation | Crea un producto |
| `updateProduct(id, input)` | Mutation | Actualiza nombre y/o precio |
| `deleteProduct(id)` | Mutation | Elimina un producto (true si se eliminó) |

### Ejemplos

Pegá estas operaciones en el playground (<http://localhost:8080/>), o usá `curl`
contra el endpoint `/query`.

**Crear un producto**

```graphql
mutation {
  createProduct(input: { name: "Teclado", price: 49.9, stock: 10 }) {
    id
    name
    price
    stock
    createdAt
  }
}
```

**Listar todos los productos**

```graphql
query {
  products {
    id
    name
    price
    stock
  }
}
```

**Obtener un producto por ID**

```graphql
query {
  product(id: "PEGAR-ID-AQUI") {
    id
    name
    price
    stock
  }
}
```

**Actualizar nombre y/o precio**

```graphql
mutation {
  updateProduct(id: "PEGAR-ID-AQUI", input: { price: 59.9 }) {
    id
    name
    price
  }
}
```

**Eliminar un producto**

```graphql
mutation {
  deleteProduct(id: "PEGAR-ID-AQUI")
}
```

Ejemplo equivalente con `curl`:

```bash
curl -s http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { createProduct(input:{name:\"Teclado\",price:49.9,stock:10}) { id name price stock createdAt } }"}'
```
