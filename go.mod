module github.com/lrce/products-api

go 1.26

// Dependencias explícitas del proyecto.
// Las versiones se finalizan cuando go-graphql-gqlgen ejecuta `go mod tidy`
// tras `gqlgen generate`, y go-repository agrega el driver de Postgres.
require (
	github.com/99designs/gqlgen v0.17.66
	github.com/jackc/pgx/v5 v5.7.2
	github.com/vektah/gqlparser/v2 v2.5.22
)
