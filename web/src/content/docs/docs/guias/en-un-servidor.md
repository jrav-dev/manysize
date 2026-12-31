---
title: Ponerlo en un servidor
description: HTTPS, qué dejar abierto a internet y qué copiar por seguridad.
---

En tu equipo basta con el ejemplo. En un servidor hacen falta tres cosas más.

## 1. La dirección pública

`PUBLIC_URL` se pone delante de las direcciones que devuelve Manysize. Tiene que ser la que usan tus visitantes. En el ejemplo se cambia en `.env`:

```ini title=".env"
MANYSIZE_PUBLIC_URL=https://img.tuweb.com
```

Ponla antes de subir nada: las direcciones que ya hayas guardado no cambian solas.

## 2. Un proxy con HTTPS

Manysize no lleva HTTPS. Pon delante el proxy que ya uses. Con [Caddy](https://caddyserver.com), que consigue el certificado solo:

```txt title="Caddyfile"
img.tuweb.com {
	@escritura not method GET HEAD
	respond @escritura 405
	reverse_proxy manysize:8080
}
```

Las dos primeras líneas hacen que desde internet **solo se puedan ver imágenes**. Tu aplicación sigue subiendo y borrando por dentro, en `http://manysize:8080`. Si tu aplicación está en otro servidor, quítalas: la clave sigue protegiendo esas rutas.

El proxy tiene que estar en la misma red de Docker que Manysize.

## 3. Copias de seguridad

Copia el almacenamiento y tu `manysize.json`. Manysize no guarda nada más.

Si usas el almacenamiento del ejemplo, las imágenes están en el volumen `images`. Para copiarlo, desde la carpeta de tu `compose.yml`:

```bash
docker run --rm --volumes-from "$(docker compose ps -aq s3)" -v "$PWD":/backup debian:stable-slim \
  tar --xattrs --xattrs-include='user.*' -czf /backup/images.tar.gz -C /data .
```

Guarda `images.tar.gz` fuera del servidor.

:::caution
No quites las opciones `--xattrs`. Los giros, recortes y centrados de cada imagen se guardan en atributos del archivo, y una copia normal los pierde sin avisar: las imágenes se ven igual, pero al regenerarlas vuelven a salir sin retocar. Con `rsync`, usa `-X`.
:::

Para recuperar la copia en un servidor nuevo, con tu `compose.yml`, tu `.env`, tu `manysize.json` y `images.tar.gz` en la misma carpeta:

```bash
docker compose up --no-start
docker run --rm --volumes-from "$(docker compose ps -aq s3)" -v "$PWD":/backup debian:stable-slim \
  tar --xattrs --xattrs-include='user.*' -xzf /backup/images.tar.gz -C /data
docker compose up -d
```

## Actualizar

Con la etiqueta `1` recibes las mejoras de la versión 1. Para traer la última:

```bash
docker compose pull manysize
docker compose up -d manysize
```

Si prefieres decidir tú cuándo cambia, pon la versión exacta: `ghcr.io/jrav-dev/manysize:1.1.1`.

## En solo lectura

Manysize no guarda nada en el contenedor, así que puedes cerrarlo del todo en tu `compose.yml`:

```yaml
manysize:
  read_only: true
  cap_drop: [ALL]
  security_opt: ["no-new-privileges:true"]
```

En las versiones 1.0 y 1.1.0 hace falta además `tmpfs: [/tmp]`. Sin él, rechazan como dañadas las imágenes con perfil de color.

## Caché

Las imágenes salen preparadas para que navegadores y CDN las guarden un año. Si tienes una CDN delante, no hay que configurar nada en Manysize.

## Saber si va bien

`GET /health` responde `{"status":"ok"}` si el servicio está en marcha. Docker ya lo comprueba solo. No mira el almacenamiento: si este falla, las imágenes responden con [`storage_error`](/docs/referencia/errores/).

## Si suben muchas fotos a la vez

Manysize procesa una imagen por cada núcleo del procesador y el resto espera su turno. Si te quedas corto de memoria, baja `maxMegapixels` en la [configuración](/docs/referencia/configuracion/): las imágenes enormes son las que más gastan.
