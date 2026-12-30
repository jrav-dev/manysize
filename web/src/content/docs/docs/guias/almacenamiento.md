---
title: Dónde se guardan las imágenes
description: En tu propio servidor, en Cloudflare R2, en AWS o en cualquier S3.
---

Manysize guarda las imágenes en un almacenamiento compatible con **S3**, el sistema que usan casi todos los servicios de archivos. Puede estar en tu servidor o ser contratado; solo cambian las variables.

## En tu servidor

Es lo que trae el [ejemplo](/docs/empezar/instalacion/): [VersityGW](https://github.com/versity/versitygw), un S3 pequeño y de código abierto que guarda en un volumen de Docker. No hay que configurar nada más.

Las imágenes están en el volumen `images`. **Inclúyelo en tus copias de seguridad**, [con estos comandos](/docs/guias/en-un-servidor/#3-copias-de-seguridad): una copia normal pierde los retoques.

:::note
Los pasos de Cloudflare R2 y AWS siguen su documentación, pero aún no se han probado con cuentas reales. Si algo falla, [cuéntalo en GitHub](https://github.com/jrav-dev/manysize/issues).
:::

## Cloudflare R2

1. Crea un bucket en el panel de Cloudflare. No hace falta que sea público: las imágenes las sirve Manysize.
2. Crea un token de R2 con permiso de lectura y escritura en ese bucket. Te dará las dos claves.
3. Pon estas variables en el servicio `manysize`:

```yaml title="compose.yml"
environment:
  S3_ENDPOINT: https://TU_CUENTA.r2.cloudflarestorage.com
  S3_REGION: auto
  S3_BUCKET: mis-imagenes
  S3_ACCESS_KEY: ${S3_ACCESS_KEY:?falta en .env}
  S3_SECRET_KEY: ${S3_SECRET_KEY:?falta en .env}
```

## AWS S3

```yaml title="compose.yml"
environment:
  S3_ENDPOINT: https://s3.eu-west-1.amazonaws.com
  S3_REGION: eu-west-1
  S3_BUCKET: mis-imagenes
  S3_PATH_STYLE: "false"
  S3_ACCESS_KEY: ${S3_ACCESS_KEY:?falta en .env}
  S3_SECRET_KEY: ${S3_SECRET_KEY:?falta en .env}
```

La región tiene que ser la misma en `S3_ENDPOINT` y en `S3_REGION`. El usuario necesita estos permisos: `s3:ListBucket` en el bucket, y `s3:GetObject`, `s3:PutObject` y `s3:DeleteObject` en su contenido.

## Quita lo que sobra

Con un almacenamiento contratado ya no necesitas el del ejemplo. Borra de tu `compose.yml` el servicio `s3`, el volumen `images` y la línea `depends_on: [s3]`.

:::caution
Si ya tenías imágenes en el volumen, cópialas antes al sitio nuevo. Manysize no las mueve.
:::

## Cómo se organizan

```text
avatar/exe5mgiv2zbezkrwgq4n4c7wz4/original
avatar/exe5mgiv2zbezkrwgq4n4c7wz4/large.webp
avatar/exe5mgiv2zbezkrwgq4n4c7wz4/small.webp
```

El bucket tiene que existir antes de arrancar. No hace falta que sea solo para Manysize, pero es lo más cómodo.
