---
title: Instalación
description: Pon Manysize en marcha con Docker Compose, con su propio almacenamiento.
---

Solo necesitas [Docker](https://docs.docker.com/get-started/get-docker/). El ejemplo del repositorio trae Manysize y un almacenamiento S3 pequeño, así que no tienes que contratar nada.

:::note
La imagen de Docker aún no está publicada. De momento se construye en tu equipo a partir del repositorio, y por eso el primer arranque tarda más.
:::

## 1. Descarga el ejemplo

```bash
git clone https://github.com/jrav-dev/manysize.git
cd manysize/example
cp .env.example .env
```

## 2. Pon tus claves

Abre `.env` y rellena las tres que están vacías:

| Variable | Para qué |
|---|---|
| `MANYSIZE_API_KEY` | La que usará tu aplicación para subir y borrar. 16 caracteres o más |
| `S3_ACCESS_KEY` | Usuario del almacenamiento |
| `S3_SECRET_KEY` | Contraseña del almacenamiento |

Te las inventas tú. Este comando da una clave difícil de adivinar; ejecútalo una vez por cada una:

```bash
openssl rand -hex 24
```

## 3. Arráncalo

```bash
docker compose up -d
```

Comprueba que responde:

```bash
curl http://localhost:8080/health
```

```json
{"status":"ok"}
```

Si no responde, mira qué dice. Manysize revisa la configuración al arrancar y explica qué falla:

```bash
docker compose logs manysize
```

## Añadirlo a tu proyecto

Copia los servicios `manysize` y `s3` de [example/compose.yml](https://github.com/jrav-dev/manysize/blob/main/example/compose.yml) a tu `compose.yml`, junto con el volumen `images`. Copia también `manysize.json` y las variables de `.env`.

Mientras la imagen no esté publicada, `build` tiene que señalar a la carpeta donde hayas clonado Manysize.

Desde los demás contenedores de tu proyecto, Manysize está en `http://manysize:8080`.

## Siguiente paso

[Sube tu primera imagen](/docs/empezar/primera-imagen/).
