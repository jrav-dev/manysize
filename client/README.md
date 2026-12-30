# manysize

Cliente de [Manysize](https://manysize.vercel.app), el servicio que recibe una imagen y crea todos sus tamaños. Trae dos piezas, sin dependencias:

- `manysize`, para subir, regenerar y borrar imágenes desde tu servidor. Node 20.3 o posterior; con TypeScript, 5.7 o posterior.
- `manysize/editor`, para girar, recortar y centrar la imagen en el navegador antes de subirla.

```bash
npm install manysize
```

Necesitas tener [Manysize en marcha](https://manysize.vercel.app/docs/empezar/instalacion/).

## En el servidor

```ts
import { Manysize, ManysizeError } from "manysize";

const manysize = new Manysize({
  url: "http://manysize:8080",
  apiKey: process.env.MANYSIZE_API_KEY!,
});

const image = await manysize.upload("avatar", file); // Blob, File o bytes
image.id;               // guárdalo: hace falta para regenerar y borrar
image.sizes.small?.url; // para enseñarla
image.colors.dominant;  // "#0a7d6c"

await manysize.regenerate("avatar", image.id);
await manysize.delete("avatar", image.id);
```

**Solo para el servidor.** Con la clave se puede subir y borrar, así que no debe llegar al navegador.

Si Manysize rechaza algo, lanza un `ManysizeError` con el estado y un código fijo:

```ts
try {
  await manysize.upload("avatar", file);
} catch (error) {
  if (error instanceof ManysizeError && error.code === "file_too_large") {
    // avisar a quien la sube
  }
}
```

Cada petición espera un minuto como mucho; se cambia con `timeoutMs`. Para cancelar una, pasa `{ signal }` como último argumento.

## En el navegador: el editor

Gira, recorta y centra antes de subir. No sube nada ni usa la clave: te da la imagen y los retoques para que los mande tu servidor.

```ts
import { editImage } from "manysize/editor";

const result = await editImage({ file, tools: ["crop", "zoom"], aspect: 1 });
if (result) {
  const form = new FormData();
  form.append("file", result.file!);
  form.append("edit", JSON.stringify(result.edit));
  await fetch("/api/avatar", { method: "POST", body: form }); // a tu servidor
}
```

También como `<manysize-editor>`, dentro de la página. Pruébalo en la [portada](https://manysize.vercel.app/#centrar); las opciones y los estilos, en los [docs](https://manysize.vercel.app/docs/guias/editor/).
