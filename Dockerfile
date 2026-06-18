# syntax=docker/dockerfile:1

# --- Stage build: compila el binario con la imagen oficial de Go ---
# Se usa golang:1.26 para que coincida con la directiva `go 1.26` de go.mod.
FROM golang:1.26 AS build
WORKDIR /src

# Cachear dependencias antes de copiar el resto del código.
COPY go.mod go.sum ./
RUN go mod download

# Copiar el código y compilar un binario estático (sin libc dinámica),
# para que corra en una imagen runtime mínima (distroless static).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd

# --- Stage runtime: imagen mínima, solo el binario ---
# distroless/static no trae shell ni gestor de paquetes: superficie de ataque chica.
FROM gcr.io/distroless/static:nonroot AS runtime
WORKDIR /

# Copiar únicamente el binario compilado.
COPY --from=build /out/server /server

# Puerto por defecto del servidor (configurable por la env var PORT).
EXPOSE 8080

# Corre como usuario sin privilegios (provisto por la imagen :nonroot).
USER nonroot:nonroot

ENTRYPOINT ["/server"]
