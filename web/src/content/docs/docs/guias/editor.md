---
title: Editor de imágenes
description: Un componente para girar, recortar y centrar la imagen antes de subirla, con tu estilo.
---

El cliente de Manysize trae un editor para tu web: quien sube la imagen la gira, la recorta, señala lo importante y ve cómo queda en cada tamaño. Es un componente web, así que vale con Vue, React, Astro o HTML a secas, y no lleva dependencias.

**No sube nada ni toca la imagen.** Te da el archivo y los [retoques](/docs/guias/girar-y-recortar/) para que los mandes desde tu servidor. Así la clave de Manysize no llega al navegador.

```bash
npm install manysize
```

## En una ventana

```ts
import { editImage } from "manysize/editor";

const result = await editImage({
  file, // un File; si no lo pasas, se elige en la ventana
  previews: [
    { label: "Ordenador", width: 1920, height: 480 },
    { label: "Móvil", width: 780, height: 480 },
  ],
});

if (result) {
  const form = new FormData();
  form.append("file", result.file!);
  form.append("edit", JSON.stringify(result.edit));
  await fetch("/api/banner", { method: "POST", body: form });
}
```

Si se cancela, `result` es `null`. En tu servidor:

```ts
const form = await request.formData();
const image = await manysize.upload("banner", form.get("file") as File, {
  edit: JSON.parse(form.get("edit") as string),
});
```

## Dentro de la página

```html
<script type="module">
  import "manysize/editor";
</script>

<manysize-editor previews="Ordenador 1920x480, Móvil 780x480"></manysize-editor>
```

Sin imagen, enseña una zona para elegirla o arrastrarla. Cada cambio avisa con `change`:

```js
editor.addEventListener("change", (event) => {
  const { file, edit } = event.detail;
});
```

También puedes leer `editor.file` y `editor.edit` cuando los necesites.

En un formulario, ponle `name`. Con `name="foto"` se envían `foto`, con el archivo, y `foto-edit`, con los retoques en JSON.

## Elegir qué se puede hacer

`tools` lleva solo las funciones que quieras. Sin él, están todas:

| Función | Para qué |
|---|---|
| `rotate` | Girar poco a poco o por cuartos de vuelta |
| `crop` | Recortar moviendo los lados y las esquinas |
| `zoom` | Acercar |
| `focus` | Señalar lo importante, para los [tamaños con recorte](/docs/guias/elegir-tamanos/#recortar-a-una-proporción) |

Al girar, la foto se ve entera y el recorte se puede mover y estirar por toda ella, sin dejar esquinas vacías.

Con `aspect` el recorte tiene siempre la misma proporción. Para un avatar:

```html
<manysize-editor tools="crop zoom" aspect="1" previews="400x400"></manysize-editor>
```

## Opciones

En el componente son atributos y en `editImage`, campos con el mismo nombre.

| Opción | Qué hace |
|---|---|
| `src` | Dirección de una imagen que ya está en la web |
| `tools` | Las funciones que se ven |
| `previews` | Los tamaños que se enseñan. Pon los que llevan `crop` en tu configuración |
| `aspect` | Proporción fija del recorte: `1`, `16/9`… |
| `accept` | Los tipos de archivo que se pueden elegir |
| `lang` | Idioma, `es` o `en`. Por defecto, el de la página |

Desde JavaScript, además:

| Propiedad | Qué hace |
|---|---|
| `file` | La imagen |
| `edit` | Los retoques. Pásale unos guardados para seguir con ellos |
| `labels` | Cambia los textos que quieras: `{ confirm: "Guardar" }` |
| `reset()` | Quita todos los cambios. Solo en el componente |

El componente avisa también con `load`, cuando la imagen está lista, y con `error`, si el navegador no puede enseñarla.

Debajo de cada tamaño salen las medidas reales. Si son menores que las pedidas, es que el recorte se queda corto: Manysize no agranda.

## Tu estilo

Los colores se cambian con variables de CSS, puestas en el componente o en cualquier elemento que lo contenga. Si las pones en `:root`, valen también para la ventana:

```css
:root {
  --manysize-accent: #5b4bdb;
  --manysize-accent-text: #fff;
  --manysize-radius: 0;
}
```

| Variable | Qué cambia |
|---|---|
| `--manysize-accent`, `--manysize-accent-text` | El color principal y el texto que va encima |
| `--manysize-text`, `--manysize-muted` | El texto y el texto secundario |
| `--manysize-surface` | El fondo de la ventana |
| `--manysize-stage` | El fondo de detrás de la foto |
| `--manysize-line` | Los bordes |
| `--manysize-radius` | Las esquinas |
| `--manysize-font` | La letra. Por defecto, la de tu página |
| `--manysize-stage-height` | La altura máxima de la foto |

El modo oscuro sigue al `color-scheme` de tu página.

Para ir más allá, cada pieza se puede cambiar con `::part`. Por ejemplo, vistas previas redondas:

```css
manysize-editor::part(preview) { border-radius: 50%; }
manysize-dialog::part(confirm) { text-transform: uppercase; }
```

Las piezas son `button`, `empty`, `stage`, `frame`, `handle`, `point`, `controls`, `slider`, `number`, `previews`, `preview` y `caption`, y en la ventana, además, `dialog`, `title`, `footer`, `confirm` y `cancel`. Para dar estilo a una sola ventana, pásale `className` a `editImage`.

## En Vue

Dile a Vue que el elemento no es suyo, en las opciones del compilador:

```ts
isCustomElement: (tag) => tag.startsWith("manysize-")
```

Se puede importar en el servidor sin errores, pero solo se dibuja en el navegador.
