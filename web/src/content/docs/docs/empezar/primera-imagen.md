---
title: Tu primera imagen
description: Sube una imagen, mira lo que devuelve Manysize y ábrela en el navegador.
---

Con Manysize [en marcha](/docs/empezar/instalacion/), sube cualquier foto que tengas a mano. El ejemplo trae dos tipos de imagen, `avatar` y `photo`.

## Súbela

Cambia `TU_CLAVE` por el valor de `MANYSIZE_API_KEY` y `foto.jpg` por tu archivo:

```bash
curl -H "X-API-Key: TU_CLAVE" -F file=@foto.jpg http://localhost:8080/images/avatar
```

## Mira la respuesta

```json
{
  "id": "exe5mgiv2zbezkrwgq4n4c7wz4",
  "type": "avatar",
  "width": 2000,
  "height": 2000,
  "animated": false,
  "colors": {
    "dominant": "#86b69c",
    "vibrant": "#e2ac36",
    "darkVibrant": "#3a826e",
    "lightVibrant": "#fbe5a9",
    "muted": "#86b69c",
    "darkMuted": "#478b76",
    "lightMuted": "#b4c39c"
  },
  "sizes": {
    "large": {
      "url": "http://localhost:8080/images/avatar/large/exe5mgiv2zbezkrwgq4n4c7wz4.webp?v=c30bae9f",
      "width": 400,
      "height": 400,
      "bytes": 10352,
      "format": "webp"
    },
    "small": {
      "url": "http://localhost:8080/images/avatar/small/exe5mgiv2zbezkrwgq4n4c7wz4.webp?v=7bf142bf",
      "width": 80,
      "height": 80,
      "bytes": 1294,
      "format": "webp"
    }
  }
}
```

Abre en el navegador una de las `url` que te haya dado: ahí está tu imagen.

## Qué guardar en tu base de datos

- **El `id`**, siempre. Hace falta para borrar la imagen o rehacer sus tamaños.
- **Las `url`**, para enseñarla. Guárdalas enteras, con el `?v=` del final: gracias a él los navegadores no la descargan dos veces.
- Si te sirven, las medidas (`width` y `height`), para reservar el hueco antes de que cargue, y los colores.

## Bórrala

```bash
curl -X DELETE -H "X-API-Key: TU_CLAVE" http://localhost:8080/images/avatar/EL_ID
```

Se borran todos sus tamaños y también el original.

## Siguiente paso

[Elige tus tamaños](/docs/guias/elegir-tamanos/) y [úsalo desde tu código](/docs/guias/en-tu-codigo/).
