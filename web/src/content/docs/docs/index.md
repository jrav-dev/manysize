---
title: Qué es Manysize
description: Un servicio pequeño que recibe una imagen, crea los tamaños que necesites y los sirve.
---

Manysize es un servicio para las imágenes de tu proyecto. Tu aplicación le manda una foto; él crea los tamaños que hayas definido, los guarda y te devuelve la dirección de cada uno.

Se instala con Docker, junto a tu aplicación o en otro servidor. No tiene base de datos ni panel: se configura con un JSON y unas variables.

## Cómo funciona

1. Escribes en un JSON qué **tipos** de imagen tienes (avatar, portada…) y qué **tamaños** quieres de cada uno.
2. Tu servidor sube una imagen a Manysize, con una clave.
3. Manysize responde con las direcciones. Guárdalas en tu base de datos, junto con el `id`.
4. Tus visitantes descargan las imágenes directamente de esas direcciones.

## Cuándo te sirve

- Tienes fotos de perfil, portadas o galerías y cada una hace falta en varios tamaños.
- Quieres tener las imágenes en tu servidor o en tu propio almacenamiento S3.

## Cuándo no

- **Necesitas medidas distintas en cada petición.** Aquí los tamaños se deciden antes; no se piden en la dirección.
- **Necesitas filtros, textos o marcas de agua.** Manysize reduce, [gira y recorta](/docs/guias/girar-y-recortar/), nada más.
- **Quieres guardar vídeos o documentos.** Solo admite JPEG, PNG, WebP, GIF y AVIF.

## Por dónde seguir

[Instálalo](/docs/empezar/instalacion/) y [sube tu primera imagen](/docs/empezar/primera-imagen/).
