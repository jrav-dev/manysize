---
title: Girar, recortar y centrar
description: Endereza una foto, quédate con una parte y elige qué no se debe perder.
---

Al subir una imagen puedes mandar también sus **retoques**, en el campo `edit`. Manysize los aplica a todos los tamaños y deja el original como estaba, así que siempre puedes cambiarlos.

```bash
curl -H "X-API-Key: TU_CLAVE" -F file=@foto.jpg \
  -F 'edit={"rotate":2.5,"focus":{"x":0.5,"y":0.2}}' \
  http://localhost:8080/images/avatar
```

Si las imágenes las sube una persona, el [editor](/docs/guias/editor/) calcula los retoques por ti.

Todos son opcionales:

| Retoque | Para qué |
|---|---|
| `rotate` | Girar, en grados y hacia la derecha. Con un número negativo, hacia la izquierda |
| `crop` | Quedarse con una parte de la imagen |
| `focus` | Señalar lo importante, para los tamaños que recortan |

Primero se gira, después se recorta y al final se centra.

## Las medidas van de 0 a 1

No son píxeles, sino partes de la imagen: `0` es el borde izquierdo o el de arriba, `0.5` es la mitad y `1` es el otro borde. Para pasar de píxeles, divide entre el ancho o el alto de la imagen.

## Enderezar

```json
{ "rotate": -1.5 }
```

Al girar quedarían las esquinas vacías. Manysize recorta lo justo para que no se vean.

Si mandas tu propio `crop` y coge alguna esquina vacía, esa parte queda transparente, o blanca en JPEG.

## Recortar

```json
{ "crop": { "x": 0.25, "y": 0, "width": 0.5, "height": 1 } }
```

Se queda con la mitad central. Se mide sobre la imagen ya girada.

## Que no se pierda lo importante

Un banner se ve muy alargado en el ordenador y casi cuadrado en el móvil: un solo recorte no sirve para los dos. Crea un [tamaño con recorte](/docs/guias/elegir-tamanos/#recortar-a-una-proporción) para cada uno:

```json title="manysize.json"
{
  "types": {
    "banner": {
      "sizes": {
        "wide": { "width": 1920, "height": 480, "crop": true },
        "mobile": { "width": 780, "height": 480, "crop": true }
      }
    }
  }
}
```

Y al subir la imagen señala el punto que tiene que verse en los dos, por ejemplo una cara:

```json
{ "focus": { "x": 0.7, "y": 0.3 } }
```

Cada tamaño queda lo más centrado posible en ese punto. Si no lo mandas, se centra en la mitad. En los tamaños sin recorte no cambia nada.

En la web, `<picture>` enseña el que toca:

```html
<picture>
  <source media="(max-width: 600px)" srcset="URL_DE_MOBILE">
  <img src="URL_DE_WIDE" alt="Descripción de la imagen">
</picture>
```

## Cambiarlos después

Regenera la imagen con los retoques nuevos. No hace falta volver a subirla:

```bash
curl -X POST -H "X-API-Key: TU_CLAVE" -d '{"focus":{"x":0.5,"y":0.8}}' \
  http://localhost:8080/images/avatar/EL_ID/regenerate
```

- Los nuevos **sustituyen** a todos los que tenía.
- Con `{}` se quitan.
- Si regeneras sin mandar nada, se mantienen.

Si [no guardas el original](/docs/guias/el-original/), se aplican al subir pero no se pueden cambiar después.

## Con el cliente de TypeScript

```ts
const image = await manysize.upload("banner", file, {
  edit: { rotate: 2.5, focus: { x: 0.7, y: 0.3 } },
});

await manysize.regenerate("banner", image.id, {
  edit: { focus: { x: 0.5, y: 0.8 } },
});
```
