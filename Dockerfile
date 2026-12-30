# Dos imágenes en un fichero:
#   dev      la de desarrollo y pruebas, con Go y el compilador (compose.yml)
#   la final, la que se usa en los proyectos: solo el programa y libvips

# La versión de Alpine tiene que ser la misma en las dos: el programa se enlaza
# con la libvips de una y se ejecuta con la de la otra.
FROM golang:1.27-alpine3.25 AS dev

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


FROM dev AS build
RUN go build -trimpath -ldflags="-s -w" -o /manysize ./cmd/manysize


FROM alpine:3.25

LABEL org.opencontainers.image.title="Manysize" \
      org.opencontainers.image.description="Una imagen, todos sus tamaños." \
      org.opencontainers.image.source="https://github.com/jrav-dev/manysize"

RUN apk add --no-cache ca-certificates vips vips-heif libheif-aom \
 && adduser -D -H -u 10001 manysize

COPY --from=build /manysize /usr/local/bin/manysize

USER manysize
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --start-interval=1s \
  CMD wget -q -O /dev/null "http://127.0.0.1:${PORT:-8080}/health" || exit 1

ENTRYPOINT ["manysize"]
