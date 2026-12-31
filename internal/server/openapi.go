package server

import (
	"maps"
	"slices"
	"strconv"

	"github.com/jrav-dev/manysize/internal/config"
)

type object = map[string]any

// openAPI describe la API con los tipos y tamaños de esta configuración. Las
// pruebas validan con ella las respuestas de verdad, así que no puede quedarse
// atrás.
func openAPI(cfg *config.Images, publicURL string) object {
	typeNames := slices.Sorted(maps.Keys(cfg.Types))
	sizeNames := map[string]bool{}
	for _, t := range cfg.Types {
		for name := range t.Sizes {
			sizeNames[name] = true
		}
	}
	if publicURL == "" {
		publicURL = "/"
	}

	typeParam := pathParam("type", "Tipo de imagen.", object{"type": "string", "enum": typeNames})
	idParam := pathParam("id", "Id que se recibió al subirla.", object{"type": "string", "pattern": idRe.String()})
	sizeParam := pathParam("size", "Tamaño; cada tipo tiene los suyos.",
		object{"type": "string", "enum": slices.Sorted(maps.Keys(sizeNames))})
	versionParam := object{
		"name": "v", "in": "query", "schema": object{"type": "string"},
		"description": "Versión, tal y como viene en `url`. Con ella la imagen se guarda en caché un año; sin ella, una hora.",
	}
	var extensions []string
	for _, format := range slices.Sorted(maps.Keys(contentTypes)) {
		extensions = append(extensions, extension(format))
	}
	extParam := pathParam("ext", "Extensión, según el formato del tamaño.", object{"type": "string", "enum": extensions})
	withKey := []object{{"apiKey": []string{}}}

	image := jsonBody("La imagen y sus tamaños.", ref("Image"))
	notFound := errorBody("No existe. `not_found`")
	unauthorized := errorBody("Falta la clave o no es correcta. `unauthorized`")
	internalError := errorBody("Fallo de Manysize, no de la imagen. `internal_error`")
	storageFailed := errorBody("Fallo del almacenamiento. `storage_error`")

	served := object{}
	for _, contentType := range contentTypes {
		served[contentType] = object{"schema": object{"type": "string", "format": "binary"}}
	}

	return object{
		"openapi": "3.0.3",
		"info": object{
			"title":       "Manysize",
			"version":     "1.1.1",
			"description": "Una imagen, todos sus tamaños.",
		},
		"servers": []object{{"url": publicURL}},
		"paths": object{
			"/images/{type}": object{"post": object{
				"operationId": "uploadImage",
				"summary":     "Sube una imagen y crea sus tamaños",
				"security":    withKey,
				"parameters":  []object{typeParam},
				"requestBody": object{"required": true, "content": object{"multipart/form-data": object{"schema": object{
					"type": "object", "required": []string{"file"},
					"properties": object{"edit": ref("Edit"), "file": object{
						"type": "string", "format": "binary",
						"description": "JPEG, PNG, WebP, GIF o AVIF, de hasta " + strconv.Itoa(cfg.MaxUploadMB) +
							" MB y " + strconv.Itoa(cfg.MaxMegapixels) + " megapíxeles, sumando todos los fotogramas.",
					}},
				}, "encoding": object{"edit": object{"contentType": "application/json"}}}}},
				"responses": object{
					"201": image,
					"400": errorBody("Formulario incorrecto. `invalid_form`, `missing_file`, `invalid_edit`"),
					"401": unauthorized,
					"404": errorBody("Ese tipo no está en la configuración. `unknown_type`"),
					"413": errorBody("Pesa demasiado. `file_too_large`"),
					"415": errorBody("No es una imagen admitida. `unsupported_format`"),
					"422": errorBody("No se puede procesar. `corrupt_image`, `too_many_pixels`"),
					"500": internalError,
					"502": storageFailed,
				},
			}},
			"/images/{type}/{id}": object{"delete": object{
				"operationId": "deleteImage",
				"summary":     "Borra una imagen con todos sus tamaños",
				"security":    withKey,
				"parameters":  []object{typeParam, idParam},
				"responses": object{
					"204": object{"description": "Borrada."},
					"401": unauthorized, "404": notFound, "502": storageFailed,
				},
			}},
			"/images/{type}/{id}/regenerate": object{"post": object{
				"operationId": "regenerateImage",
				"summary":     "Rehace los tamaños con la configuración actual",
				"description": "Parte del original guardado y borra los tamaños que ya no estén en la configuración. Si ahora se pide una copia reducida del original, o ninguna, también lo aplica. Conviene guardar las direcciones nuevas: su versión cambia si cambia la imagen.",
				"security":    withKey,
				"parameters":  []object{typeParam, idParam},
				"requestBody": object{
					"description": "Retoques nuevos, que sustituyen a los que tenía; `{}` los quita. Sin cuerpo, se mantienen.",
					"content":     object{"application/json": object{"schema": ref("Edit")}},
				},
				"responses": object{
					"200": image, "401": unauthorized, "404": notFound,
					"400": errorBody("Retoques incorrectos. `invalid_edit`"),
					"409": errorBody("No se guardó su original: hay que volver a subirla. `no_original`"),
					"415": errorBody("El original ya no es de un formato admitido. `unsupported_format`"),
					"422": errorBody("No se puede procesar. `corrupt_image`, `too_many_pixels`"),
					"500": internalError,
					"502": storageFailed,
				},
			}},
			"/images/{type}/{size}/{id}.{ext}": object{"get": object{
				"operationId": "getImage",
				"summary":     "Sirve un tamaño",
				"parameters":  []object{typeParam, sizeParam, idParam, extParam, versionParam},
				"responses": object{
					"200": object{"description": "La imagen.", "content": served},
					"302": object{"description": "Ese tamaño está ahora en otro formato: lleva a su dirección."},
					"304": object{"description": "No ha cambiado (`If-None-Match`)."},
					"404": notFound, "502": storageFailed,
				},
			}},
			"/health": object{"get": object{
				"operationId": "health",
				"summary":     "Dice si el servicio está en marcha",
				"responses": object{"200": jsonBody("En marcha.", object{
					"type": "object", "required": []string{"status"},
					"properties": object{"status": object{"type": "string", "enum": []string{"ok"}}},
				})},
			}},
			"/openapi.json": object{"get": object{
				"operationId": "openapi",
				"summary":     "Este documento",
				"responses":   object{"200": jsonBody("OpenAPI 3.0.", object{"type": "object"})},
			}},
		},
		"components": object{
			"securitySchemes": object{"apiKey": object{"type": "apiKey", "in": "header", "name": "X-API-Key"}},
			"schemas": object{
				"Image": strict(object{
					"id":       object{"type": "string", "pattern": idRe.String()},
					"type":     object{"type": "string", "enum": typeNames},
					"width":    positive("Ancho de la imagen subida, tal y como se ve y con los retoques puestos. Al regenerar, el del original guardado, que puede ser una copia reducida."),
					"height":   positive("Alto, igual que `width`."),
					"animated": object{"type": "boolean"},
					"colors":   ref("Colors"),
					"sizes":    object{"type": "object", "additionalProperties": ref("Size")},
				}),
				"Edit": object{
					"type": "object", "additionalProperties": false,
					"description": "Retoques: primero se gira y después se recorta. Las medidas van de 0 a 1. El original no cambia.",
					"properties": object{
						"rotate": object{"type": "number", "minimum": -360, "maximum": 360,
							"description": "Grados, en el sentido de las agujas del reloj. Sin `crop`, se recorta lo justo para que no queden esquinas vacías."},
						"crop": withDescription("La parte que se queda, medida sobre la imagen ya girada.", strict(object{
							"x": fraction("Borde izquierdo."), "y": fraction("Borde de arriba."),
							"width": fraction("Ancho, mayor que 0."), "height": fraction("Alto, mayor que 0."),
						})),
						"focus": withDescription("El punto que no se debe perder en los tamaños que recortan, medido sobre lo que queda tras girar y recortar. Por defecto, el centro.",
							strict(object{"x": fraction("De izquierda a derecha."), "y": fraction("De arriba abajo.")})),
					},
				},
				"Size": strict(object{
					"url":    object{"type": "string"},
					"width":  positive("Ancho en píxeles."),
					"height": positive("Alto en píxeles."),
					"bytes":  positive("Peso."),
					"format": object{"type": "string", "enum": slices.Sorted(maps.Keys(contentTypes))},
				}),
				"Colors": strict(object{
					"dominant": colorSchema("El más abundante."),
					"vibrant":  colorSchema("Vivo."), "darkVibrant": colorSchema("Vivo y oscuro."), "lightVibrant": colorSchema("Vivo y claro."),
					"muted": colorSchema("Apagado."), "darkMuted": colorSchema("Apagado y oscuro."), "lightMuted": colorSchema("Apagado y claro."),
				}),
				"Error": strict(object{"error": strict(object{
					"code":    object{"type": "string", "description": "Fijo, para programas."},
					"message": object{"type": "string", "description": "Para personas; puede cambiar."},
				})}),
			},
		},
	}
}

func ref(name string) object { return object{"$ref": "#/components/schemas/" + name} }

func pathParam(name, description string, schema object) object {
	return object{"name": name, "in": "path", "required": true, "description": description, "schema": schema}
}

func jsonBody(description string, schema object) object {
	return object{"description": description, "content": object{"application/json": object{"schema": schema}}}
}

func errorBody(description string) object { return jsonBody(description, ref("Error")) }

// strict es un objeto en el que están todos los campos y ninguno más.
func strict(properties object) object {
	return object{
		"type": "object", "properties": properties, "additionalProperties": false,
		"required": slices.Sorted(maps.Keys(properties)),
	}
}

func withDescription(description string, schema object) object {
	schema["description"] = description
	return schema
}

func fraction(description string) object {
	return object{"type": "number", "minimum": 0, "maximum": 1, "description": description}
}

func positive(description string) object {
	return object{"type": "integer", "minimum": 1, "description": description}
}

func colorSchema(description string) object {
	return object{
		"type": "string", "nullable": true, "pattern": "^#[0-9a-f]{6}$",
		"description": description + " `null` si la imagen no tiene ninguno así.",
	}
}
