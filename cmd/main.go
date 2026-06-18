// Command products-api arranca el servidor GraphQL de la API de productos.
//
// Punto de composición (composition root): aquí se eligen las implementaciones
// concretas (repositorio in-memory o Postgres) y se inyectan en los use cases,
// y estos en los resolvers. Es el ÚNICO lugar que conoce todas las capas.
package main

func main() {
	// TODO(go-graphql-gqlgen / go-repository):
	//   1. Leer configuración (puerto, tipo de repo, DSN de Postgres).
	//   2. Construir el repositorio elegido (memory | postgres) — cumple
	//      domain.ProductRepository, intercambiable por inyección de dependencias.
	//   3. Construir el use case con ese repositorio.
	//   4. Construir el Resolver con el use case y montar el handler de gqlgen.
	//   5. Levantar el servidor HTTP.
}
