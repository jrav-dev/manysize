// Package server es la API HTTP: subir, servir, regenerar y borrar imágenes.
package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/imaging"
	"github.com/jrav-dev/manysize/internal/storage"
)

// Storage es lo que la API necesita del almacenamiento.
type Storage interface {
	Put(ctx context.Context, key, contentType string, data []byte, meta map[string]string) error
	Get(ctx context.Context, key string) (*storage.Object, error)
	List(ctx context.Context, prefix string) ([]string, error)
	Delete(ctx context.Context, key string) error
}

// Margen para las cabeceras del formulario, aparte del peso del fichero.
const formOverhead = 64 << 10

// Los retoques son un JSON con pocos números.
const maxEdit = 4 << 10

// Los retoques se guardan junto al original, para no perderlos al regenerar.
const editMeta = "edit"

var (
	contentTypes = map[string]string{
		config.WebP: "image/webp", config.AVIF: "image/avif",
		config.JPEG: "image/jpeg", config.PNG: "image/png",
	}
	idEncoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)
	idRe       = regexp.MustCompile(`^[a-z2-7]{26}$`)
)

type server struct {
	cfg       *config.Images
	store     Storage
	keyHash   [32]byte
	publicURL string
	log       *slog.Logger
	// Plazas para procesar imágenes: una por núcleo.
	slots chan struct{}
}

// New monta las rutas.
func New(cfg *config.Images, store Storage, apiKey, publicURL string, log *slog.Logger) http.Handler {
	s := &server{
		cfg: cfg, store: store, keyHash: sha256.Sum256([]byte(apiKey)), publicURL: publicURL, log: log,
		slots: make(chan struct{}, runtime.GOMAXPROCS(0)),
	}
	mux := http.NewServeMux()
	for pattern, handler := range s.routes() {
		mux.HandleFunc(pattern, handler)
	}
	return mux
}

// routes son todas las rutas. Cada una tiene que estar también en openapi.go:
// lo comprueba una prueba.
func (s *server) routes() map[string]http.HandlerFunc {
	spec := openAPI(s.cfg, s.publicURL)
	return map[string]http.HandlerFunc{
		"POST /images/{type}":                 s.auth(s.upload),
		"GET /images/{type}/{size}/{file}":    s.serve,
		"POST /images/{type}/{id}/regenerate": s.auth(s.regenerate),
		"DELETE /images/{type}/{id}":          s.auth(s.remove),
		"GET /health": func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		},
		"GET /openapi.json": func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, spec)
		},
	}
}

type sizeResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
	Format string `json:"format"`
}

type imageResponse struct {
	ID       string                  `json:"id"`
	Type     string                  `json:"type"`
	Width    int                     `json:"width"`
	Height   int                     `json:"height"`
	Animated bool                    `json:"animated"`
	Colors   imaging.Colors          `json:"colors"`
	Sizes    map[string]sizeResponse `json:"sizes"`
}

func (s *server) upload(w http.ResponseWriter, r *http.Request) {
	typeName := r.PathValue("type")
	typ, ok := s.cfg.Types[typeName]
	if !ok {
		writeError(w, http.StatusNotFound, "unknown_type", "Ese tipo de imagen no está en la configuración.")
		return
	}

	data, edit, ok := s.readForm(w, r)
	if !ok {
		return
	}

	res, ok := s.process(w, r, data, typ, edit, false)
	if !ok {
		return
	}

	id := newID()
	var err error
	// Si algo falla a medias se borra todo, también lo que se estaba guardando.
	var saved []string
	if !typ.Original.Discard {
		saved = append(saved, objectKey(typeName, id, config.Original, ""))
		err = s.store.Put(r.Context(), saved[0], res.original.contentType, res.original.data, metaOf(edit))
	}
	if err == nil {
		var keys []string
		keys, err = s.saveSizes(r.Context(), typeName, id, typ, res.outputs)
		saved = append(saved, keys...)
	}
	if err != nil {
		s.cleanUp(r.Context(), saved)
		s.storageError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, s.response(typeName, id, typ, res))
}

// regenerate rehace los tamaños a partir del original guardado, con la
// configuración de ahora, y borra lo que ya no está en ella. Si ahora se pide
// una copia reducida del original, o ninguna, también lo aplica. Si llegan
// retoques nuevos, sustituyen a los que tenía.
func (s *server) regenerate(w http.ResponseWriter, r *http.Request) {
	typeName, id := r.PathValue("type"), r.PathValue("id")
	typ, ok := s.cfg.Types[typeName]
	if !ok || !idRe.MatchString(id) {
		notFound(w)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxEdit))
	if err != nil {
		invalidEdit(w, errors.New("no se ha podido leer, o es demasiado largo"))
		return
	}
	var edit imaging.Edit
	newEdit := len(body) > 0
	if newEdit {
		if edit, err = imaging.ParseEdit(body); err != nil {
			invalidEdit(w, err)
			return
		}
	}

	prefix := typeName + "/" + id + "/"
	original := objectKey(typeName, id, config.Original, "")
	obj, err := s.store.Get(r.Context(), original)
	if errors.Is(err, storage.ErrNotFound) {
		stored, err := s.store.List(r.Context(), prefix)
		switch {
		case err != nil:
			s.storageError(w, r, err)
		case len(stored) == 0:
			notFound(w)
		default:
			writeError(w, http.StatusConflict, "no_original", "De esta imagen no se guardó el original. Para cambiar sus tamaños hay que volver a subirla.")
		}
		return
	}
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	data, err := io.ReadAll(obj.Body)
	obj.Body.Close()
	if err != nil {
		s.storageError(w, r, err)
		return
	}

	if saved := obj.Meta[editMeta]; !newEdit && saved != "" {
		if edit, err = imaging.ParseEdit([]byte(saved)); err != nil {
			s.storageError(w, r, err)
			return
		}
	}

	res, ok := s.process(w, r, data, typ, edit, true)
	if !ok {
		return
	}
	// Si falla a medias no se borra nada: los tamaños de antes siguen valiendo y
	// se puede repetir.
	keep, err := s.saveSizes(r.Context(), typeName, id, typ, res.outputs)
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	stored, err := s.store.List(r.Context(), prefix)
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	// Alguien puede haberla borrado mientras tanto: entonces no queda nada.
	deleted := !slices.Contains(stored, original)
	for _, key := range stored {
		if key == original || !deleted && slices.Contains(keep, key) {
			continue
		}
		if err := s.store.Delete(r.Context(), key); err != nil {
			s.storageError(w, r, err)
			return
		}
	}
	if deleted {
		notFound(w)
		return
	}

	// El original, lo último: si algo falla antes, se puede repetir.
	switch {
	case typ.Original.Discard:
		err = s.store.Delete(r.Context(), original)
	case res.original.changed || edit.String() != obj.Meta[editMeta]:
		err = s.store.Put(r.Context(), original, res.original.contentType, res.original.data, metaOf(edit))
		if err == nil {
			stored, err = s.store.List(r.Context(), prefix)
		}
		// Si la han borrado justo ahora, la copia no puede quedarse suelta.
		if err == nil && !slices.ContainsFunc(stored, func(key string) bool { return key != original }) {
			s.cleanUp(r.Context(), []string{original})
			notFound(w)
			return
		}
	}
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.response(typeName, id, typ, res))
}

// saveSizes guarda los tamaños y devuelve sus claves, incluida la que falle:
// puede haber quedado a medias.
func (s *server) saveSizes(ctx context.Context, typeName, id string, typ config.Type, outputs map[string]imaging.Output) ([]string, error) {
	var keys []string
	for name, out := range outputs {
		format := typ.Sizes[name].Format
		key := objectKey(typeName, id, name, format)
		keys = append(keys, key)
		if err := s.store.Put(ctx, key, contentTypes[format], out.Data, nil); err != nil {
			return keys, err
		}
	}
	return keys, nil
}

func (s *server) response(typeName, id string, typ config.Type, res result) imageResponse {
	resp := imageResponse{
		ID: id, Type: typeName, Width: res.info.Width, Height: res.info.Height,
		Animated: res.info.Animated, Colors: res.colors, Sizes: map[string]sizeResponse{},
	}
	for name, out := range res.outputs {
		// La versión cambia con el contenido: así, al regenerar, los navegadores
		// no siguen enseñando la imagen que tenían guardada.
		sum := sha256.Sum256(out.Data)
		resp.Sizes[name] = sizeResponse{
			URL:   s.publicURL + "/images/" + typeName + "/" + name + "/" + fileName(id, typ.Sizes[name].Format) + "?v=" + hex.EncodeToString(sum[:4]),
			Width: out.Width, Height: out.Height, Bytes: len(out.Data), Format: typ.Sizes[name].Format,
		}
	}
	return resp
}

// objectKey es la clave en S3. El original va sin extensión.
func objectKey(typeName, id, name, format string) string {
	key := typeName + "/" + id + "/" + name
	if format != "" {
		key += "." + format
	}
	return key
}

// fileName es el final de la dirección, y por tanto el nombre que lleva la
// imagen al descargarla.
func fileName(id, format string) string {
	return id + "." + extension(format)
}

func parseFileName(name string) (id, format string, ok bool) {
	id, ext, _ := strings.Cut(name, ".")
	if idRe.MatchString(id) {
		for format := range contentTypes {
			if extension(format) == ext {
				return id, format, true
			}
		}
	}
	return "", "", false
}

func extension(format string) string {
	if format == config.JPEG {
		return "jpg"
	}
	return format
}

func metaOf(edit imaging.Edit) map[string]string {
	if edit.IsZero() {
		return nil
	}
	return map[string]string{editMeta: edit.String()}
}

// readForm devuelve los campos «file» y «edit» del formulario. Si no puede, ya
// ha respondido con el error.
func (s *server) readForm(w http.ResponseWriter, r *http.Request) (file []byte, edit imaging.Edit, ok bool) {
	limit := int64(s.cfg.MaxUploadMB) << 20
	r.Body = http.MaxBytesReader(w, r.Body, limit+formOverhead)

	form, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_form", "La imagen va en un formulario multipart, en el campo «file».")
		return nil, edit, false
	}
	for {
		part, err := form.NextPart()
		if err == io.EOF {
			break
		}
		if err == nil {
			switch part.FormName() {
			case "file":
				file, err = io.ReadAll(io.LimitReader(part, limit+1))
			case "edit":
				var data []byte
				data, err = io.ReadAll(io.LimitReader(part, maxEdit+1))
				if err == nil && len(data) > maxEdit {
					invalidEdit(w, errors.New("es demasiado largo"))
					return nil, edit, false
				}
				if err == nil {
					var bad error
					if edit, bad = imaging.ParseEdit(data); bad != nil {
						invalidEdit(w, bad)
						return nil, edit, false
					}
				}
			}
		}
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig) || int64(len(file)) > limit:
			writeError(w, http.StatusRequestEntityTooLarge, "file_too_large",
				"La imagen pesa más de "+strconv.Itoa(s.cfg.MaxUploadMB)+" MB.")
			return nil, edit, false
		case err != nil:
			writeError(w, http.StatusBadRequest, "invalid_form", "No se ha podido leer el formulario.")
			return nil, edit, false
		}
	}
	if file == nil {
		writeError(w, http.StatusBadRequest, "missing_file", "Falta la imagen, en el campo «file».")
		return nil, edit, false
	}
	return file, edit, true
}

func invalidEdit(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, "invalid_edit", "Los retoques («edit») no valen: "+err.Error()+".")
}

// result es todo lo que se saca de una imagen.
type result struct {
	info    imaging.Info
	colors  imaging.Colors
	outputs map[string]imaging.Output
	// original es lo que se guarda del fichero, si se guarda.
	original original
}

type original struct {
	data        []byte
	contentType string
	// changed: no es el fichero que llegó, sino una copia reducida.
	changed bool
}

const copyMargin = 2

// keepOriginal prepara lo que se guarda del fichero. Con stored, el fichero es
// el que ya estaba guardado.
func keepOriginal(data []byte, info imaging.Info, typ config.Type, edit imaging.Edit, stored bool) (original, error) {
	same := original{data: data, contentType: info.ContentType}
	policy := typ.Original
	if !policy.Reduced {
		return same, nil
	}
	// Si se recorta mucho, o hay tamaños que mandan por el alto, el ancho pedido
	// puede quedarse corto: la copia tiene que dar para todos los tamaños.
	needs := 0.0
	for _, size := range typ.Sizes {
		needs = max(needs, edit.Needs(info, size))
	}
	width := max(policy.Width, min(info.Width, int(math.Ceil(needs*float64(info.Width)))))
	// Con el redondeo, a una copia ya hecha le puede sobrar algún píxel.
	fits := info.Width <= width || stored && info.Width <= width+copyMargin
	// Una copia ya hecha no se toca: perdería calidad cada vez que se regenera.
	if stored && fits && info.ContentType == contentTypes[config.WebP] {
		return same, nil
	}
	out, err := imaging.Resize(data, config.Size{Width: width, Format: config.WebP, Quality: policy.Quality}, imaging.Edit{})
	if err != nil {
		return original{}, err
	}
	// Si ya era pequeño y la copia no pesa menos, mejor el de verdad.
	if fits && len(data) <= len(out.Data) {
		return same, nil
	}
	return original{data: out.Data, contentType: contentTypes[config.WebP], changed: true}, nil
}

// process espera una plaza libre y trabaja la imagen. Si no puede, ya ha
// respondido con el error. Con stored, data es el original que ya estaba guardado.
func (s *server) process(w http.ResponseWriter, r *http.Request, data []byte, typ config.Type, edit imaging.Edit, stored bool) (result, bool) {
	select {
	case s.slots <- struct{}{}:
	case <-r.Context().Done():
		return result{}, false
	}
	defer func() { <-s.slots }()

	res := result{outputs: make(map[string]imaging.Output, len(typ.Sizes))}
	var err error
	if res.info, err = imaging.Inspect(data, s.cfg.MaxMegapixels); err == nil {
		res.colors, err = imaging.ExtractColors(data, edit)
	}
	for name, size := range typ.Sizes {
		if err != nil {
			break
		}
		res.outputs[name], err = imaging.Resize(data, size, edit)
	}
	if err == nil && !typ.Original.Discard {
		res.original, err = keepOriginal(data, res.info, typ, edit, stored)
	}
	if err != nil {
		s.imageError(w, r, err)
		return result{}, false
	}
	res.info = edit.Apply(res.info)
	return res, true
}

func (s *server) serve(w http.ResponseWriter, r *http.Request) {
	typeName, sizeName := r.PathValue("type"), r.PathValue("size")
	id, format, valid := parseFileName(r.PathValue("file"))
	// Solo se sirven tamaños de la configuración: el original queda fuera.
	size, ok := s.cfg.Types[typeName].Sizes[sizeName]
	if !ok || !valid {
		notFound(w)
		return
	}

	obj, err := s.store.Get(r.Context(), objectKey(typeName, id, sizeName, format))
	if errors.Is(err, storage.ErrNotFound) {
		if format == size.Format {
			notFound(w)
			return
		}
		// Se ha regenerado en otro formato: las direcciones ya guardadas llevan
		// a la imagen de ahora. Es relativa, por si hay un proxy con otra ruta.
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Location", fileName(id, size.Format))
		w.WriteHeader(http.StatusFound)
		return
	}
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	defer obj.Body.Close()

	h := w.Header()
	if r.URL.Query().Has("v") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		// Sin versión, un cambio al regenerar tarda como mucho una hora en verse.
		h.Set("Cache-Control", "public, max-age=3600")
	}
	h.Set("X-Content-Type-Options", "nosniff")
	if obj.ETag != "" {
		h.Set("ETag", obj.ETag)
		if etagMatches(r.Header.Get("If-None-Match"), obj.ETag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	h.Set("Content-Type", contentTypes[format])
	h.Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	if r.Method == http.MethodHead {
		return
	}
	if _, err := io.Copy(w, obj.Body); err != nil && r.Context().Err() == nil {
		s.log.Error("respuesta cortada", "path", r.URL.Path, "error", err)
	}
}

func (s *server) remove(w http.ResponseWriter, r *http.Request) {
	typeName, id := r.PathValue("type"), r.PathValue("id")
	if _, ok := s.cfg.Types[typeName]; !ok || !idRe.MatchString(id) {
		notFound(w)
		return
	}
	// Se borra lo que haya guardado, no lo que diga la configuración: puede
	// haber cambiado desde la subida.
	keys, err := s.store.List(r.Context(), typeName+"/"+id+"/")
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	if len(keys) == 0 {
		notFound(w)
		return
	}
	for _, key := range keys {
		if err := s.store.Delete(r.Context(), key); err != nil {
			s.storageError(w, r, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(r.Header.Get("X-API-Key")))
		if subtle.ConstantTimeCompare(got[:], s.keyHash[:]) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Falta la cabecera X-API-Key o no es correcta.")
			return
		}
		next(w, r)
	}
}

// cleanUp borra una subida a medias, aunque el cliente ya se haya ido.
func (s *server) cleanUp(ctx context.Context, keys []string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	for _, key := range keys {
		if err := s.store.Delete(ctx, key); err != nil {
			s.log.Error("ha quedado un fichero suelto", "key", key, "error", err)
		}
	}
}

func (s *server) imageError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, imaging.ErrUnsupported):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_format", "Solo se admiten imágenes JPEG, PNG, WebP, GIF y AVIF.")
	case errors.Is(err, imaging.ErrTooManyPixels):
		writeError(w, http.StatusUnprocessableEntity, "too_many_pixels",
			"La imagen tiene más de "+strconv.Itoa(s.cfg.MaxMegapixels)+" megapíxeles.")
	case errors.Is(err, imaging.ErrCorrupt):
		s.log.Warn("imagen rechazada", "path", r.URL.Path, "error", err)
		writeError(w, http.StatusUnprocessableEntity, "corrupt_image", "La imagen está dañada o incompleta.")
	default:
		s.log.Error("no se ha podido procesar la imagen", "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Manysize no ha podido procesar la imagen. No es por la imagen: el motivo está en los registros.")
	}
}

func (s *server) storageError(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() == nil {
		s.log.Error("fallo del almacenamiento", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	writeError(w, http.StatusBadGateway, "storage_error", "El almacenamiento no responde bien. Vuelve a intentarlo.")
}

func notFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", "Esa imagen no existe.")
}

// writeError responde con un código fijo, para programas, y un mensaje, para
// personas.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// newID devuelve 128 bits al azar en 26 caracteres.
func newID() string {
	var b [16]byte
	rand.Read(b[:]) // no falla nunca: si no hay azar, Go para el programa
	return idEncoding.EncodeToString(b[:])
}

func etagMatches(header, etag string) bool {
	for _, v := range strings.Split(header, ",") {
		v = strings.TrimPrefix(strings.TrimSpace(v), "W/")
		if v == "*" || v == strings.TrimPrefix(etag, "W/") {
			return true
		}
	}
	return false
}
