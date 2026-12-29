// Package server es la API HTTP: subir, servir y borrar imágenes.
package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/imaging"
	"github.com/jrav-dev/manysize/internal/storage"
)

// Storage es lo que la API necesita del almacenamiento.
type Storage interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Get(ctx context.Context, key string) (*storage.Object, error)
	List(ctx context.Context, prefix string) ([]string, error)
	Delete(ctx context.Context, key string) error
}

// Margen para las cabeceras del formulario, aparte del peso del fichero.
const formOverhead = 64 << 10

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
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /images/{type}", s.auth(s.upload))
	mux.HandleFunc("GET /images/{type}/{id}/{size}", s.serve)
	mux.HandleFunc("DELETE /images/{type}/{id}", s.auth(s.remove))
	return mux
}

type sizeResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
	Format string `json:"format"`
}

type uploadResponse struct {
	ID     string                  `json:"id"`
	Type   string                  `json:"type"`
	Width  int                     `json:"width"`
	Height int                     `json:"height"`
	Sizes  map[string]sizeResponse `json:"sizes"`
}

func (s *server) upload(w http.ResponseWriter, r *http.Request) {
	typeName := r.PathValue("type")
	typ, ok := s.cfg.Types[typeName]
	if !ok {
		writeError(w, http.StatusNotFound, "unknown_type", "Ese tipo de imagen no está en la configuración.")
		return
	}

	data, ok := s.readFile(w, r)
	if !ok {
		return
	}

	select {
	case s.slots <- struct{}{}:
	case <-r.Context().Done():
		return
	}
	info, outputs, err := s.process(data, typ)
	<-s.slots
	if err != nil {
		s.imageError(w, r, err)
		return
	}

	id := newID()
	prefix := typeName + "/" + id + "/"
	resp := uploadResponse{ID: id, Type: typeName, Width: info.Width, Height: info.Height, Sizes: map[string]sizeResponse{}}

	// Se apunta la clave antes de guardar: si falla a medias, puede haber quedado.
	var saved []string
	put := func(key, contentType string, data []byte) error {
		saved = append(saved, key)
		return s.store.Put(r.Context(), key, contentType, data)
	}
	err = put(prefix+config.Original, info.ContentType, data)
	for name, out := range outputs {
		if err != nil {
			break
		}
		format := typ.Sizes[name].Format
		err = put(prefix+name+"."+format, contentTypes[format], out.Data)
		resp.Sizes[name] = sizeResponse{
			URL:   s.publicURL + "/images/" + prefix + name,
			Width: out.Width, Height: out.Height, Bytes: len(out.Data), Format: format,
		}
	}
	if err != nil {
		s.cleanUp(r.Context(), saved)
		s.storageError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

// readFile devuelve el campo «file» del formulario. Si no puede, ya ha
// respondido con el error.
func (s *server) readFile(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	limit := int64(s.cfg.MaxUploadMB) << 20
	r.Body = http.MaxBytesReader(w, r.Body, limit+formOverhead)

	form, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_form", "La imagen va en un formulario multipart, en el campo «file».")
		return nil, false
	}
	for {
		part, err := form.NextPart()
		if err == io.EOF {
			writeError(w, http.StatusBadRequest, "missing_file", "Falta la imagen, en el campo «file».")
			return nil, false
		}
		var data []byte
		if err == nil {
			if part.FormName() != "file" {
				continue
			}
			data, err = io.ReadAll(io.LimitReader(part, limit+1))
		}
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig) || int64(len(data)) > limit:
			writeError(w, http.StatusRequestEntityTooLarge, "file_too_large",
				"La imagen pesa más de "+strconv.Itoa(s.cfg.MaxUploadMB)+" MB.")
			return nil, false
		case err != nil:
			writeError(w, http.StatusBadRequest, "invalid_form", "No se ha podido leer el formulario.")
			return nil, false
		}
		return data, true
	}
}

func (s *server) process(data []byte, typ config.Type) (imaging.Info, map[string]imaging.Output, error) {
	info, err := imaging.Inspect(data, s.cfg.MaxMegapixels)
	if err != nil {
		return info, nil, err
	}
	outputs := make(map[string]imaging.Output, len(typ.Sizes))
	for name, size := range typ.Sizes {
		if outputs[name], err = imaging.Resize(data, size); err != nil {
			return info, nil, err
		}
	}
	return info, outputs, nil
}

func (s *server) serve(w http.ResponseWriter, r *http.Request) {
	typeName, id, sizeName := r.PathValue("type"), r.PathValue("id"), r.PathValue("size")
	// Solo se sirven tamaños de la configuración: el original queda fuera.
	size, ok := s.cfg.Types[typeName].Sizes[sizeName]
	if !ok || !idRe.MatchString(id) {
		notFound(w)
		return
	}

	obj, err := s.store.Get(r.Context(), typeName+"/"+id+"/"+sizeName+"."+size.Format)
	if errors.Is(err, storage.ErrNotFound) {
		notFound(w)
		return
	}
	if err != nil {
		s.storageError(w, r, err)
		return
	}
	defer obj.Body.Close()

	h := w.Header()
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("X-Content-Type-Options", "nosniff")
	if obj.ETag != "" {
		h.Set("ETag", obj.ETag)
		if etagMatches(r.Header.Get("If-None-Match"), obj.ETag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	h.Set("Content-Type", contentTypes[size.Format])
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
	default:
		s.log.Warn("imagen rechazada", "path", r.URL.Path, "error", err)
		writeError(w, http.StatusUnprocessableEntity, "corrupt_image", "La imagen está dañada o incompleta.")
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
