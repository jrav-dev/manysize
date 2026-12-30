---
title: Usarlo en tu código
description: Subir y borrar imágenes desde TypeScript, PHP, Python o cualquier otro lenguaje.
---

:::caution[Siempre desde tu servidor]
Con la clave se puede subir y borrar. No la pongas en el código que llega al navegador: que tu servidor reciba la foto y se la pase a Manysize.
:::

## TypeScript y JavaScript

Hay un cliente sin dependencias, para Node 20.3 o posterior. Aún no está en npm; de momento se instala desde el repositorio:

```bash
cd manysize/client
npm install
npm pack
cd ../../tu-proyecto
npm install ../manysize/client/manysize-0.1.0.tgz
```

Después:

```ts
import { Manysize, ManysizeError } from "manysize";

const manysize = new Manysize({
  url: "http://manysize:8080",
  apiKey: process.env.MANYSIZE_API_KEY!,
});

const image = await manysize.upload("avatar", file); // Blob, File o bytes

image.id;                // guárdalo
image.sizes.small?.url;  // para enseñarla
image.colors.dominant;   // "#86b69c"

await manysize.delete("avatar", image.id);
```

Si Manysize rechaza algo, lanza un `ManysizeError` con un [código fijo](/docs/referencia/errores/):

```ts
try {
  await manysize.upload("avatar", file);
} catch (error) {
  if (error instanceof ManysizeError && error.code === "file_too_large") {
    // avisar a quien la sube
  } else {
    throw error;
  }
}
```

Cada petición espera un minuto como mucho. Se cambia con `timeoutMs` al crear el cliente.

## PHP

```php
$curl = curl_init('http://manysize:8080/images/avatar');
curl_setopt_array($curl, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => ['X-API-Key: ' . getenv('MANYSIZE_API_KEY')],
    CURLOPT_POSTFIELDS => ['file' => new CURLFile($path)],
]);
$body = curl_exec($curl);

if (curl_getinfo($curl, CURLINFO_RESPONSE_CODE) !== 201) {
    throw new RuntimeException("Manysize no ha aceptado la imagen: $body");
}
$image = json_decode($body, true);
$url = $image['sizes']['small']['url'];
```

## Python

```python
import os
import requests

with open(path, "rb") as file:
    response = requests.post(
        "http://manysize:8080/images/avatar",
        headers={"X-API-Key": os.environ["MANYSIZE_API_KEY"]},
        files={"file": file},
        timeout=60,
    )
response.raise_for_status()
url = response.json()["sizes"]["small"]["url"]
```

## Cualquier otro lenguaje

Es un formulario `multipart/form-data` con la imagen en el campo `file` y la clave en la cabecera `X-API-Key`. Tu Manysize publica su descripción en OpenAPI, con tus tipos y tamaños, en `/openapi.json`: muchas herramientas crean un cliente a partir de ella.
