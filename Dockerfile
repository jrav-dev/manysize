# Entorno de desarrollo y pruebas. La imagen de producción llega en la fase 4.
FROM golang:1.27-alpine

# govips llama a libvips desde C: hacen falta el compilador y las cabeceras.
# vips-heif lee AVIF y libheif-aom lo escribe.
RUN apk add --no-cache build-base pkgconf vips-dev vips-heif libheif-aom

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Deja compilado govips, que es lo que más tarda.
RUN go build -o /dev/null ./...

CMD ["go", "run", "./cmd/manysize"]
