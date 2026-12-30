---
title: Configuración
description: Todos los campos de manysize.json.
---

El JSON se lee al arrancar. Si hay algo mal, Manysize no arranca y enseña todos los errores juntos. Un campo mal escrito también es un error.

```json title="manysize.json"
{
  "maxUploadMb": 10,
  "maxMegapixels": 50,
  "types": {
    "cover": {
      "original": { "width": 2000 },
      "sizes": {
        "small": { "width": 240, "still": true },
        "large": { "width": 1200, "format": "avif", "quality": 60 }
      }
    }
  }
}
```

## General

| Campo | Por defecto | |
|---|---|---|
| `maxUploadMb` | `10` | Peso máximo de una subida, en MB. De 1 a 1024 |
| `maxMegapixels` | `50` | Píxeles máximos, en millones. En las animaciones se suman todos los fotogramas. De 1 a 1000 |
| `types` | obligatorio | Tus tipos de imagen. Al menos uno |

## Cada tipo

| Campo | Por defecto | |
|---|---|---|
| `sizes` | obligatorio | Los tamaños. Al menos uno |
| `original` | `true` | [Qué se guarda del original](/docs/guias/el-original/): `true`, `false` o un objeto |
| `original.width` | obligatorio en el objeto | Ancho de la copia. Al menos el del tamaño más ancho |
| `original.quality` | `90` | Calidad de la copia, de 1 a 100 |

## Cada tamaño

| Campo | Por defecto | |
|---|---|---|
| `width` | sin límite | Ancho máximo en píxeles, de 1 a 16383 |
| `height` | sin límite | Alto máximo en píxeles, de 1 a 16383 |
| `crop` | `false` | `true` para [recortar](/docs/guias/elegir-tamanos/#recortar-a-una-proporción) a la proporción de `width` y `height`. Necesita los dos |
| `format` | `webp` | `webp`, `avif`, `jpeg` o `png` |
| `quality` | `webp` 80, `avif` 60, `jpeg` 85 | De 1 a 100. `png` no tiene |
| `still` | `false` | `true` para quedarse con el primer fotograma de las animaciones |

Hace falta `width`, `height` o los dos. Una imagen más pequeña nunca se agranda.

## Nombres

Los de tipos y tamaños llevan minúsculas sin acentos, números, `-` y `_`, y empiezan por letra o número. Un tamaño no puede llamarse `original`.

Los nombres salen en las direcciones: si cambias uno, cambian las direcciones de sus imágenes.
