---
title: Errores
description: Qué significa cada código y qué hacer.
---

Todos tienen la misma forma. El `code` no cambia: úsalo en tu programa. El `message` es para personas y puede cambiar.

```json
{
  "error": {
    "code": "file_too_large",
    "message": "La imagen pesa más de 10 MB."
  }
}
```

| Código | Estado | Qué pasa |
|---|---|---|
| `invalid_form` | 400 | La petición no es un formulario `multipart/form-data`, o está cortada |
| `missing_file` | 400 | Falta la imagen, en el campo `file` |
| `invalid_edit` | 400 | Los [retoques](/docs/referencia/api/#retoques) no son correctos. El mensaje dice por qué |
| `unauthorized` | 401 | Falta la clave o no es correcta |
| `unknown_type` | 404 | Ese tipo no está en la configuración |
| `not_found` | 404 | Esa imagen, o ese tamaño, no existe |
| `no_original` | 409 | No se guardó el original: para cambiar los tamaños hay que [volver a subirla](/docs/guias/cambiar-tamanos/#si-no-guardaste-el-original) |
| `file_too_large` | 413 | Pesa más que `maxUploadMb` |
| `unsupported_format` | 415 | No es JPEG, PNG, WebP, GIF ni AVIF |
| `corrupt_image` | 422 | La imagen está dañada o incompleta |
| `too_many_pixels` | 422 | Tiene más píxeles que `maxMegapixels` |
| `internal_error` | 500 | Ha fallado Manysize, no la imagen. El motivo sale en los registros |
| `storage_error` | 502 | El almacenamiento no responde. Se puede volver a intentar; el motivo sale en los registros |

Si una subida falla, no queda nada a medias. Si falla una regeneración, la imagen se sigue viendo y se puede repetir.

El cliente de TypeScript añade un código propio, `unexpected_response`: ha contestado algo que no es Manysize, por ejemplo un proxy.

## Al arrancar

Si la configuración o las variables no son correctas, Manysize no arranca y explica por qué:

```bash
docker compose logs manysize
```

```text
Manysize no puede arrancar: configuración no válida (/etc/manysize/config.json):
- types.avatar.sizes.small.width: debe estar entre 1 y 16383, no 20000
```
