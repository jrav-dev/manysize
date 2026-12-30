<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/marca/manysize-oscuro.svg">
  <img src="docs/marca/manysize-claro.svg" alt="Manysize" width="340">
</picture>

### Una imagen, todos sus tamaños

Un servicio pequeño que recibe las imágenes de tu proyecto,<br>crea los tamaños que necesites y las sirve.

**[Probarlo en tu equipo →](#probarlo)**

[Qué hace](#qué-hace) · [Usarlo en tu proyecto](#usarlo-en-tu-proyecto) · [Docs](web/src/content/docs/docs/index.md) · [Cómo está hecho](#cómo-está-hecho)

</div>

<br>

![Una imagen de 2400 × 1600 y 80 KB se convierte en tres: 1600 px y 13 KB, 800 px y 6 KB, y 320 px y 2 KB, además de sus cinco colores principales](docs/capturas/ejemplo.png)

Si tu aplicación tiene fotos de perfil, portadas o galerías, cada una hace falta en varios tamaños. Manysize se ocupa: tú mandas la imagen una vez y guardas las direcciones que te devuelve.

## Qué hace

<table>
<tr>
<td width="50%" valign="top">

**Los tamaños los decides tú**<br>
Los escribes en un fichero: avatar a 80 y 400 px, portada a 600… Si luego cambian, se rehacen sin volver a subir nada.

**Gira, recorta y centra**<br>
Endereza una foto o señala lo importante, para que no se pierda ni en un banner alargado ni en el móvil. El original no cambia.

**Páginas más ligeras**<br>
Guarda en WebP o AVIF, que pesan menos. La de arriba pasa de 80 KB a 13 KB, y a 2 KB en pequeño.

**Fotos de móvil sin sorpresas**<br>
Las endereza, conserva sus colores y quita la ubicación de las que se ven. El original no se enseña a nadie, y tú decides si se guarda entero, reducido o nada.

</td>
<td width="50%" valign="top">

**Los colores de cada imagen**<br>
Te dice el más abundante y otros vivos y apagados, para el fondo de una ficha o mientras carga.

**Los GIF se siguen moviendo**<br>
Y si en algún sitio prefieres una imagen quieta, también.

**Tus imágenes, donde tú quieras**<br>
En tu propio servidor o en cualquier almacenamiento compatible con S3, como Cloudflare R2 o AWS.

</td>
</tr>
</table>

## Probarlo

Solo hace falta [Docker](https://docs.docker.com/get-started/get-docker/). Descarga este repositorio y, dentro de la carpeta `example`, copia `.env.example` como `.env` e inventa las tres claves que pide. Después:

```bash
docker compose up -d
```

La primera vez tarda, porque construye la imagen. Cuando termine, sube una foto con la clave que hayas puesto en `MANYSIZE_API_KEY`:

```bash
curl -H "X-API-Key: TU_CLAVE" -F file=@foto.jpg http://localhost:8080/images/avatar
```

Te responde con las direcciones de cada tamaño. Abre una en el navegador y ahí está.

## Usarlo en tu proyecto

**1. Di qué tamaños quieres**, en `manysize.json`:

```json
{
  "types": {
    "avatar": {
      "sizes": {
        "small": { "width": 80 },
        "large": { "width": 400 }
      }
    }
  }
}
```

**2. Añade Manysize a tu `compose.yml`**, copiándolo del [ejemplo](example/compose.yml).

**3. Manda las imágenes desde tu servidor.** Con el [cliente para TypeScript](client/README.md):

```ts
const image = await manysize.upload("avatar", file);
image.sizes.small?.url; // la dirección para enseñarla
```

O desde cualquier otro lenguaje, con una petición como la de arriba. Hay ejemplos en PHP y Python en los [docs](web/src/content/docs/docs/guias/en-tu-codigo.md).

> La imagen Docker y el cliente aún no están publicados: de momento se usan desde este repositorio.

## Cómo está hecho

En Go, con libvips para las imágenes y sin base de datos. Necesita Docker y un almacenamiento S3; el ejemplo ya trae uno. La imagen ocupa unos 135 MB y no se ejecuta como root.

- Docs: [configuración](web/src/content/docs/docs/referencia/configuracion.md), [variables](web/src/content/docs/docs/referencia/variables.md), [API](web/src/content/docs/docs/referencia/api.md) y [errores](web/src/content/docs/docs/referencia/errores.md).
- [Desarrollo](docs/desarrollo.md): arrancarlo para cambiarlo y pasar las pruebas.
- [Plan](docs/plan.md): decisiones y lo que falta.

<br>

<div align="center">
<sub>Licencia <a href="LICENSE">MIT</a>. El nombre y el logo de Manysize no entran en la licencia.</sub>
</div>
