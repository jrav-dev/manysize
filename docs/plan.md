# Manysize · Plan

> Una imagen, todos sus tamaños.

Servicio pequeño para cualquier proyecto: recibe una imagen, crea los tamaños definidos, los guarda en S3 y devuelve sus direcciones. Una instancia por proyecto, con su bucket y su clave.

Es un proyecto nuevo, desde cero. Más adelante sustituirá a la `media-api` de KanpaiWiki; hasta entonces, esa se queda como está.

## Stack

| Pieza | Elección |
|---|---|
| Lenguaje | Go |
| Servidor | `net/http`, sin framework |
| Imágenes | libvips con `govips` |
| Almacenamiento | `aws-sdk-go-v2`, con cualquier S3 |
| Configuración | JSON validado al arrancar; secretos en variables de entorno |
| Pruebas | `testing` y un S3 real en Docker |
| Publicación | Imagen Docker con libvips incluido, en GHCR |

Sin base de datos: todo sale del tipo y del id.

## API

| Ruta | Clave | Qué hace |
|---|---|---|
| `POST /images/:type` | Sí | Sube y devuelve id, medidas, colores y direcciones |
| `GET /images/:type/:id/:size` | — | Sirve la imagen, con caché larga |
| `DELETE /images/:type/:id` | Sí | Borra todos sus tamaños |
| `POST /images/:type/:id/regenerate` | Sí | Rehace los tamaños si cambia la configuración |
| `GET /health` | — | Estado del servicio |
| `GET /openapi.json` | — | Descripción de la API |

## Decisiones

- El original se guarda en privado, para poder rehacer cualquier tamaño. Para ahorrar espacio, cada tipo puede guardar una copia reducida o nada.
- Claves uniformes: `{tipo}/{id}/{tamaño}.webp`.
- Los tipos están en la configuración; uno desconocido da error.
- Las direcciones llevan la versión del contenido (`?v=`), para que al regenerar no se vea la imagen antigua.
- Los retoques (girar, recortar y centrar) se aplican al generar los tamaños y se guardan junto al original, que no cambia.
- Las imágenes nunca se agrandan.
- WebP por defecto y AVIF opcional.
- Límites de peso y de píxeles. Las imágenes servidas no llevan datos de ubicación.
- En local y en las pruebas, el S3 es VersityGW (código abierto y mantenido).
- Fuera: explorador de ficheros, vídeos y panel.

## Fases

- [x] 1. Nombre y símbolo
- [x] 2. Primera versión: configuración, subir, servir y borrar, con pruebas
- [x] 3. Regenerar, colores, animaciones y OpenAPI
- [x] 4. Imagen Docker, ejemplo con Docker Compose y cliente en TypeScript
- [x] 5. Kit de marca, licencia, README y repo en `jrav-dev`
- [ ] 6. Web con Astro y perfil de GitHub (portada y docs hechos; falta publicar y el perfil)
- [ ] 7. Usarlo en un proyecto real

La versión 1 está lista cuando un proyecto nuevo pueda usarlo con un JSON, unas variables y `docker compose up`.

## Web

Landing y documentación en Astro, estática, en la carpeta `web/` del mismo repo. Es la dirección que se enlaza desde GitHub y el perfil.

- Portada: la frase, qué hace y cómo se arranca.
- Demo: una imagen de ejemplo en todos sus tamaños, con el peso de cada uno, y el JSON que los genera. Con resultados ya generados por Manysize; sin subidas públicas.
- Docs en `/docs`, con Starlight: empezar, guías y referencia.

## Pendiente de decidir

- Dónde publicar la web y con qué dominio.
- Cuándo publicar la imagen en GHCR (al crear una etiqueta `v1.0.0`) y el cliente en npm.
- Un comando para regenerar todas las imágenes de una vez.
