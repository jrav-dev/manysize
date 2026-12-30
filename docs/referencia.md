# Referencia

Todo lo que se puede configurar y llamar. Para empezar, mejor el [README](../README.md).

## Rutas

| Ruta | Clave | Qué hace |
|---|---|---|
| `POST /images/:type` | Sí | Sube una imagen (campo `file`) y devuelve id, medidas, colores y direcciones |
| `GET /images/:type/:id/:size` | — | Sirve un tamaño |
| `POST /images/:type/:id/regenerate` | Sí | Rehace los tamaños con la configuración actual |
| `DELETE /images/:type/:id` | Sí | Borra la imagen y todos sus tamaños |
| `GET /health` | — | Responde si el servicio está en marcha |
| `GET /openapi.json` | — | La API completa en OpenAPI, con tus tipos y tamaños |

La clave va en la cabecera `X-API-Key`. Admite JPEG, PNG, WebP, GIF y AVIF. El original nunca se sirve; [qué se guarda de él](#el-original) lo decides tú.

**Direcciones.** Las que devuelve llevan una versión (`?v=…`) y los navegadores las guardan un año. Sin ella también funcionan, pero se guardan solo una hora.

**Animaciones.** Los GIF y WebP animados siguen animados en los tamaños `webp`. En los demás formatos queda el primer fotograma.

**Colores.** `colors` trae el más abundante (`dominant`) y seis más, vivos y apagados. Los que no haya en la imagen vienen a `null`.

## Tipos y tamaños

En un JSON; hay un ejemplo en [dev/config.json](../dev/config.json).

| Campo | Por defecto | |
|---|---|---|
| `maxUploadMb` | 10 | Peso máximo |
| `maxMegapixels` | 50 | Píxeles máximos, sumando todos los fotogramas |
| `types.*.original` | `true` | Qué se guarda de lo que subes: [más abajo](#el-original) |
| `types.*.sizes.*.width` | obligatorio | Ancho máximo; nunca agranda |
| `types.*.sizes.*.format` | `webp` | `webp`, `avif`, `jpeg` o `png` |
| `types.*.sizes.*.quality` | webp 80, avif 60, jpeg 85 | De 1 a 100; `png` no tiene |
| `types.*.sizes.*.still` | `false` | `true` para quedarse con el primer fotograma |

Al cambiar los tamaños, las imágenes ya subidas siguen como estaban hasta que se regeneran, una a una. Las direcciones cambian con la imagen, así que conviene guardar las nuevas. Si un tamaño cambia de formato, da 404 hasta entonces.

### El original

Se guarda en el mismo almacenamiento que los tamaños, y sirve para rehacerlos si cambias las medidas. Se elige para cada tipo:

| `original` | Qué se guarda | Si luego cambias las medidas |
|---|---|---|
| `true` | El fichero tal cual | Se rehacen con la mejor calidad |
| `{ "width": 2000 }` | Una copia en WebP, de ese ancho como mucho | Se rehacen, hasta ese ancho |
| `false` | Nada | Hay que volver a subir la imagen |

```json
"cover": {
  "original": { "width": 2000 },
  "sizes": { "small": { "width": 240 }, "large": { "width": 1200 } }
}
```

- La copia tiene que ser al menos tan ancha como el tamaño más ancho. Su calidad es 90; se cambia con `quality`.
- Si lo que subes ya cabe y pesa menos que la copia, se guarda tal cual.
- Las imágenes que ya tenías cambian al regenerarlas. **No hay vuelta atrás**: el original entero se sustituye por la copia o se borra.
- Sin original, regenerar responde 409 con el código `no_original`.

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

## Desarrollo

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
