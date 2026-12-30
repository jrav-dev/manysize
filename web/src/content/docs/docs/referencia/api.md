---
title: API
description: Rutas para subir, ver, regenerar y borrar imágenes.
---

| Ruta | Clave | Qué hace |
|---|---|---|
| [`POST /images/:type`](#subir) | Sí | Sube una imagen y crea sus tamaños |
| [`GET /images/:type/:size/:id.:ext`](#ver) | No | Sirve un tamaño |
| [`POST /images/:type/:id/regenerate`](#regenerar) | Sí | Rehace los tamaños con la configuración actual |
| [`DELETE /images/:type/:id`](#borrar) | Sí | Borra la imagen con todos sus tamaños |
| `GET /health` | No | Dice si el servicio está en marcha |
| `GET /openapi.json` | No | Esta API en OpenAPI 3.0, con tus tipos y tamaños |

La clave va en la cabecera `X-API-Key`. Los errores están en [su página](/docs/referencia/errores/).

## Subir

`POST /images/:type`

Un formulario `multipart/form-data` con la imagen en el campo `file`. Admite JPEG, PNG, WebP, GIF y AVIF. El formato se mira en el contenido, no en el nombre.

Para girarla, recortarla o centrarla, añade el campo `edit` con sus [retoques](#retoques).

Responde `201` con la imagen:

| Campo | |
|---|---|
| `id` | 26 caracteres. Hace falta para regenerar y borrar |
| `type` | El tipo |
| `width`, `height` | Medidas de la imagen subida, ya derecha y con los retoques |
| `animated` | Si tiene movimiento |
| `colors` | Sus [colores](#colores) |
| `sizes` | Los tamaños, por su nombre |

Y de cada tamaño:

| Campo | |
|---|---|
| `url` | La dirección para enseñarlo |
| `width`, `height` | Sus medidas |
| `bytes` | Lo que pesa |
| `format` | `webp`, `avif`, `jpeg` o `png` |

Hay un [ejemplo completo](/docs/empezar/primera-imagen/#mira-la-respuesta) en la guía.

### Retoques

Un JSON con estos campos, todos opcionales. Hay ejemplos en [su guía](/docs/guias/girar-y-recortar/).

| Campo | |
|---|---|
| `rotate` | Grados hacia la derecha, de -360 a 360 |
| `crop` | `x`, `y`, `width` y `height`, de 0 a 1, sobre la imagen ya girada |
| `focus` | `x` e `y`, de 0 a 1, sobre lo que queda tras girar y recortar |

### Colores

Van en formato `#rrggbb`. `dominant` es el más abundante. Los demás son vivos (`vibrant`, `darkVibrant`, `lightVibrant`) o apagados (`muted`, `darkMuted`, `lightMuted`). El que no haya en la imagen viene a `null`.

## Ver

`GET /images/:type/:size/:id.:ext`

Al descargarla, el fichero se llama como su id: `exe5mgiv2zbezkrwgq4n4c7wz4.webp`. La extensión es la del `format` del tamaño: `webp`, `avif`, `jpg` o `png`.

Las direcciones que devuelve Manysize llevan una versión, `?v=`, y los navegadores las guardan un año. Sin ella también funcionan, pero se guardan una hora.

Si después regeneras la imagen en otro formato, la dirección anterior redirige a la nueva.

Admite `HEAD` y `If-None-Match`.

Las imágenes servidas no llevan metadatos, tampoco la ubicación.

## Regenerar

`POST /images/:type/:id/regenerate`

Rehace los tamaños a partir del original guardado y borra los que ya no están en la configuración. También aplica lo que hayas elegido en [`original`](/docs/guias/el-original/).

En el cuerpo puede llevar [retoques](#retoques) nuevos, en JSON, que sustituyen a los que tenía. Con `{}` se quitan; sin cuerpo, se mantienen.

Responde `200`, igual que al subir. `width` y `height` son las del original guardado, que puede ser una copia reducida.

## Borrar

`DELETE /images/:type/:id`

Borra todos los tamaños y el original. Responde `204`, sin contenido.

Quien ya tenga la imagen en su navegador, o en una CDN, la puede seguir viendo hasta que caduque.
