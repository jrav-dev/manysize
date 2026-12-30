---
title: Variables de entorno
description: Claves, direcciones y almacenamiento.
---

Son las del contenedor de Manysize. En el [ejemplo](/docs/empezar/instalacion/) algunas se rellenan desde `.env` con otro nombre: `MANYSIZE_API_KEY` acaba en `API_KEY` y `MANYSIZE_PUBLIC_URL` en `PUBLIC_URL`.

## Obligatorias

| Variable | |
|---|---|
| `API_KEY` | La clave para subir, regenerar y borrar. 16 caracteres o más |
| `S3_ENDPOINT` | Dirección del almacenamiento, con `http://` o `https://` |
| `S3_BUCKET` | El bucket. Tiene que existir |
| `S3_ACCESS_KEY` | Usuario del almacenamiento |
| `S3_SECRET_KEY` | Contraseña del almacenamiento |

## Opcionales

| Variable | Por defecto | |
|---|---|---|
| `PUBLIC_URL` | vacía | Va delante de las direcciones que devuelve. Vacía, empiezan por `/images/` |
| `S3_REGION` | `us-east-1` | La región del almacenamiento. En R2, `auto` |
| `S3_PATH_STYLE` | `true` | `false` si el bucket va en el dominio, como en AWS |
| `CONFIG_PATH` | `/etc/manysize/config.json` | Dónde está el JSON |
| `PORT` | `8080` | Puerto |
