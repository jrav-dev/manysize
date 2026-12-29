# Manysize

**Una imagen, todos sus tamaños.**

Un servicio pequeño para cualquier proyecto: le mandas una imagen, crea los tamaños que hayas definido, los guarda en S3 y te devuelve sus direcciones.

> En desarrollo. El plan está en [docs/plan.md](docs/plan.md).

## Probarlo

Solo hace falta Docker:

```bash
docker compose up --watch
```

Queda en http://localhost:8080 y se reinicia solo al guardar cambios. Para subir una imagen:

```bash
curl -H "X-API-Key: clave-solo-para-desarrollo" -F file=@foto.jpg http://localhost:8080/images/avatar
```

Para pasar las pruebas:

```bash
docker compose run --rm --build test
```

## Rutas

| Ruta | Clave | Qué hace |
|---|---|---|
| `POST /images/:type` | Sí | Sube una imagen (campo `file`) y devuelve id, medidas y direcciones |
| `GET /images/:type/:id/:size` | — | Sirve un tamaño, con caché de un año |
| `DELETE /images/:type/:id` | Sí | Borra la imagen y todos sus tamaños |
| `GET /health` | — | Responde si el servicio está en marcha |

La clave va en la cabecera `X-API-Key`. Admite JPEG, PNG, WebP, GIF y AVIF; de un GIF animado usa el primer fotograma. El original se guarda, pero no se sirve.

## Tipos y tamaños

En un JSON; hay un ejemplo en [dev/config.json](dev/config.json).

| Campo | Por defecto | |
|---|---|---|
| `maxUploadMb` | 10 | Peso máximo |
| `maxMegapixels` | 50 | Píxeles máximos |
| `types.*.sizes.*.width` | obligatorio | Ancho máximo; nunca agranda |
| `types.*.sizes.*.format` | `webp` | `webp`, `avif`, `jpeg` o `png` |
| `types.*.sizes.*.quality` | webp 80, avif 60, jpeg 85 | De 1 a 100; `png` no tiene |

Si se cambia el formato de un tamaño, las imágenes ya subidas dejan de encontrarse en ese tamaño: por ahora hay que volver a subirlas.

## Variables de entorno

| Variable | Por defecto | |
|---|---|---|
| `API_KEY` | obligatoria | 16 caracteres o más |
| `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | obligatorias | El bucket tiene que existir |
| `S3_REGION` | `us-east-1` | |
| `S3_PATH_STYLE` | `true` | `false` si el bucket va en el dominio |
| `PUBLIC_URL` | vacía | Se antepone a las direcciones; vacía, son relativas |
| `CONFIG_PATH` | `/etc/manysize/config.json` | |
| `PORT` | 8080 | |
