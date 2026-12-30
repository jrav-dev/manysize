---
title: Elegir los tamaños
description: Cómo decidir medidas, formatos y calidad para cada tipo de imagen.
---

Los tamaños se escriben en `manysize.json`. Cada **tipo** es una clase de imagen de tu proyecto y tiene sus propios tamaños, con los nombres que quieras:

```json title="manysize.json"
{
  "types": {
    "avatar": {
      "sizes": {
        "small": { "width": 80 },
        "large": { "width": 400 }
      }
    },
    "cover": {
      "sizes": {
        "card": { "width": 480 },
        "page": { "width": 1200, "format": "avif" }
      }
    }
  }
}
```

Los cambios se aplican al reiniciar:

```bash
docker compose restart manysize
```

## Qué ancho poner

Mira a qué ancho se ve la imagen en tu web y **multiplícalo por dos**: las pantallas de los móviles y de muchos portátiles tienen el doble de píxeles. Un avatar que se ve a 40 px necesita un tamaño de 80.

El alto sale solo, porque la imagen mantiene sus proporciones. Manysize **nunca agranda**: si subes una de 300 px y el tamaño es de 400, se queda en 300. Agrandarla pesaría más y no se vería mejor.

## Limitar el alto

Con `height` mandas sobre el alto, y el ancho sale solo:

```json
"poster": { "height": 1000 }
```

Con los dos, la imagen entera cabe dentro de esas medidas.

## Recortar a una proporción

Con `"crop": true`, la imagen llena esas medidas y se recorta lo que sobra:

```json
"banner": { "width": 1920, "height": 640, "crop": true }
```

Si la imagen es más pequeña, sale más pequeña, pero con la misma proporción.

Se queda con el centro. Para elegir otra parte, mira [Girar, recortar y centrar](/docs/guias/girar-y-recortar/).

## Qué formato

| Formato | Cuándo |
|---|---|
| `webp` | El normal. Pesa poco y admite transparencia y animación |
| `avif` | Para imágenes grandes: suele pesar menos que WebP, pero tarda más en crearse |
| `jpeg` | Si el destino no entiende los otros, como algunos correos. La transparencia pasa a blanco |
| `png` | Para dibujos o capturas que no deban perder nada. Las fotos pesan mucho |

En la [demo de la portada](/) puedes comparar el peso de los tres primeros.

## Animaciones

Los GIF y WebP animados siguen moviéndose en los tamaños `webp`. En los demás formatos queda el primer fotograma. Para tenerlo quieto también en WebP:

```json
"small": { "width": 80, "still": true }
```

## Que el navegador elija

Con varios tamaños de la misma imagen, el navegador puede descargar solo el que necesita:

```html
<img
  src="URL_DE_CARD"
  srcset="URL_DE_CARD 480w, URL_DE_PAGE 1200w"
  sizes="(max-width: 600px) 100vw, 600px"
  width="1200"
  height="800"
  alt="Descripción de la imagen"
>
```

En `srcset` pon el `width` que devolvió la subida, no el de la configuración: si la imagen era pequeña, serán distintos.

Todos los campos están en [Configuración](/docs/referencia/configuracion/).
