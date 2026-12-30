---
title: Qué hacer con el original
description: Guardarlo entero, guardar una copia reducida o no guardarlo.
---

El original es el archivo que subes, antes de crear los tamaños. Nunca se enseña a nadie: solo sirve para rehacer los tamaños [si cambias las medidas](/docs/guias/cambiar-tamanos/) o [los retoques](/docs/guias/girar-y-recortar/).

Se guarda en el mismo almacenamiento que los tamaños y suele pesar bastante más que todos ellos juntos. Por eso puedes elegir, para cada tipo:

| `original` | Qué se guarda | Si luego cambias las medidas |
|---|---|---|
| `true` (lo normal) | El archivo tal cual | Se rehacen con la mejor calidad |
| `{ "width": 2000 }` | Una copia en WebP, de ese ancho | Se rehacen, hasta ese ancho |
| `false` | Nada | Hay que volver a subir la imagen |

```json title="manysize.json"
{
  "types": {
    "cover": {
      "original": { "width": 2000 },
      "sizes": {
        "small": { "width": 240 },
        "large": { "width": 1200 }
      }
    }
  }
}
```

## Cuál elegir

- **Entero**, si te sobra espacio o las imágenes son difíciles de conseguir otra vez.
- **Copia reducida**, si quieres ahorrar sin renunciar a cambiar las medidas. La foto de la portada pasa de 1,5 MB a 219 KB con una copia de 2000 px.
- **Nada**, si guardas los originales en otro sitio o no vas a cambiar las medidas.

## Detalles de la copia

- Tiene que ser al menos tan ancha como el tamaño más ancho. Si no, Manysize avisa y no arranca.
- Su calidad es 90, más que la de los tamaños, porque de ella salen los demás. Se cambia con `quality`.
- Puede quedar algo más ancha de lo que pides, si hace falta para los tamaños que tienes: por ejemplo, cuando te quedas con una parte pequeña de la foto.
- Conserva la transparencia y las animaciones, y no lleva la ubicación de la foto.
- Si lo que subes ya cabe en ese ancho y pesa menos que la copia, se guarda tal cual.

## Aplicarlo a las imágenes que ya tienes

El cambio vale para las subidas nuevas. En las que ya estaban se aplica al [regenerarlas](/docs/guias/cambiar-tamanos/).

:::danger[No hay vuelta atrás]
Al regenerar, el original entero se sustituye por la copia o se borra. Haz antes una copia de seguridad si puedes necesitarlo.
:::
