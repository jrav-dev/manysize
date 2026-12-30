# Cliente de Manysize

Para subir, regenerar y borrar imágenes desde un servidor en TypeScript o JavaScript. Sin dependencias; Node 20.3 o posterior.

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

Aún no está publicado en npm.
