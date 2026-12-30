# Desarrollo

Para cambiar Manysize. Si solo quieres usarlo, mira los [docs](../web/src/content/docs/docs/index.md).

Todo va en Docker. Arrancar y recargar al guardar, con la clave `clave-solo-para-desarrollo`:

```bash
docker compose up --watch
```

Pruebas del servicio:

```bash
docker compose run --rm --build test
```

Pruebas del cliente, contra la imagen final:

```bash
docker compose run --rm --build test-client
```

La web, en `localhost:4321`:

```bash
docker compose up web
```

Las páginas de los docs están en `web/src/content/docs/docs`. Al cambiar la configuración, la API o los errores, hay que cambiar también su página en `referencia`.

La demo de girar y centrar de la portada repite en `web/src/edit.ts` las cuentas de `internal/imaging/edit.go`. Lo mismo hace el editor del cliente en `client/src/geometry.ts`. Si cambian unas, hay que cambiar las otras.

## Sacar una versión

Cambia la versión en `internal/server/openapi.go`, súbelo a `main` y crea la etiqueta:

```bash
git tag -a v1.2.3 -m "Manysize 1.2.3" && git push origin v1.2.3
```

GitHub pasa las pruebas y publica la imagen para Intel/AMD y ARM en `ghcr.io/jrav-dev/manysize`, como `1.2.3`, `1.2`, `1` y `latest`.
