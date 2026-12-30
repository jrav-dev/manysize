---
title: Cambiar los tamaños más adelante
description: Cómo rehacer las imágenes que ya tienes cuando cambias la configuración.
---

Al cambiar `manysize.json`, los tamaños nuevos se usan en las siguientes subidas. Las imágenes que ya tenías siguen como estaban hasta que las **regeneras**, una a una, a partir de su original.

## Paso a paso

1. Cambia `manysize.json` y reinicia:

   ```bash
   docker compose restart manysize
   ```

2. Regenera cada imagen con su tipo y su `id`:

   ```bash
   curl -X POST -H "X-API-Key: TU_CLAVE" http://localhost:8080/images/avatar/EL_ID/regenerate
   ```

3. Guarda las direcciones que devuelve. Cambian cuando cambia la imagen, para que los navegadores no sigan enseñando la antigua.

La respuesta es igual que la de la subida. Los tamaños que ya no están en la configuración se borran, y los [retoques](/docs/guias/girar-y-recortar/) de cada imagen se mantienen.

## Todas a la vez

Todavía no hay un comando para hacerlas todas. Recorre las de tu base de datos con el cliente de TypeScript:

```ts
for (const { id } of await imagesInDatabase()) {
  const image = await manysize.regenerate("avatar", id);
  await saveUrls(id, image.sizes);
}
```

`imagesInDatabase` y `saveUrls` son tuyas: leen y guardan en tu base de datos.

## Mientras tanto

Entre el reinicio y el momento en que regeneras una imagen:

| Qué has cambiado | Qué pasa con las que ya tenías |
|---|---|
| Las medidas o la calidad | Se sigue viendo la versión anterior |
| El formato | Se sigue viendo la versión anterior con la dirección que guardaste. Al regenerarla, esa dirección lleva a la nueva |
| Has añadido un tamaño | Ese tamaño da 404 |
| Has quitado un tamaño | Deja de servirse |

Para que no falte ninguna, añade un tamaño con otro nombre, regenera, cambia tu web para usarlo y quita después el antiguo.

## Si no guardaste el original

Regenerar responde con el error `no_original` y no toca nada. Hay que volver a subir la imagen. Se decide en [Qué hacer con el original](/docs/guias/el-original/).
