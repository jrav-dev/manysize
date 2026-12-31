package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/imaging"
	"github.com/jrav-dev/manysize/internal/storage"
	"github.com/jrav-dev/manysize/internal/testimg"
)

const apiKey = "clave-de-las-pruebas"

func TestMain(m *testing.M) {
	if err := imaging.Startup(); err != nil {
		panic(err)
	}
	code := m.Run()
	imaging.Shutdown()
	os.Exit(code)
}

// newStore crea un bucket nuevo en el S3 de verdad que levanta compose.yml.
func newStore(t *testing.T) *storage.S3 {
	t.Helper()
	endpoint := os.Getenv("S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("sin S3_ENDPOINT; usa: docker compose run --rm --build test")
	}
	store := storage.New(config.S3{
		Endpoint: endpoint, Region: "us-east-1", PathStyle: true,
		Bucket:    "test-" + newID(),
		AccessKey: os.Getenv("S3_ACCESS_KEY"), SecretKey: os.Getenv("S3_SECRET_KEY"),
	})
	var err error
	for range 20 { // el S3 puede estar arrancando
		if err = store.CreateBucket(t.Context()); err == nil {
			return store
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatal(err)
	return nil
}

func newAPI(t *testing.T, store Storage) http.Handler {
	return newAPIWith(t, store, `{"maxUploadMb":1,"maxMegapixels":1,"types":{
		"avatar":{"sizes":{"small":{"width":20},"large":{"width":50,"format":"jpeg"}}},
		"cover":{"sizes":{"small":{"width":30}}}}}`)
}

func newAPIWith(t *testing.T, store Storage, json string) http.Handler {
	t.Helper()
	cfg, err := config.ParseImages([]byte(json))
	if err != nil {
		t.Fatal(err)
	}
	return New(cfg, store, apiKey, "https://img.example.com", slog.New(slog.DiscardHandler))
}

func do(h http.Handler, method, path string, body io.Reader, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, body)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func form(field string, data []byte) (io.Reader, string) {
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	_ = m.WriteField("otro", "campo que se ignora")
	part, _ := m.CreateFormFile(field, "foto.jpg")
	_, _ = part.Write(data)
	_ = m.Close()
	return &b, m.FormDataContentType()
}

func upload(h http.Handler, typeName string, data []byte) *httptest.ResponseRecorder {
	body, contentType := form("file", data)
	return do(h, "POST", "/images/"+typeName, body, "Content-Type", contentType, "X-API-Key", apiKey)
}

func uploadOK(t *testing.T, h http.Handler, typeName string, data []byte) imageResponse {
	t.Helper()
	w := upload(h, typeName, data)
	if w.Code != http.StatusCreated {
		t.Fatalf("subida: %d %s", w.Code, w.Body)
	}
	var resp imageResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func wantError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var resp struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%d %q: %v", w.Code, w.Body, err)
	}
	if w.Code != status || resp.Error.Code != code || resp.Error.Message == "" {
		t.Errorf("respuesta = %d %s, se esperaba %d %s", w.Code, w.Body, status, code)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("un error no debe guardarse en caché: %q", got)
	}
}

func keys(t *testing.T, store Storage) []string {
	t.Helper()
	k, err := store.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestUploadServeDelete(t *testing.T) {
	store := newStore(t)
	api := newAPI(t, store)
	photo := testimg.JPEG(testimg.Canvas(100, 60, false))
	resp := uploadOK(t, api, "avatar", photo)
	other := uploadOK(t, api, "avatar", photo)

	if !idRe.MatchString(resp.ID) || resp.ID == other.ID {
		t.Errorf("ids = %q, %q", resp.ID, other.ID)
	}
	if resp.Type != "avatar" || resp.Width != 100 || resp.Height != 60 || len(resp.Sizes) != 2 {
		t.Errorf("respuesta = %+v", resp)
	}
	base := "/images/avatar/" + resp.ID

	for name, want := range map[string]struct {
		width, height       int
		format, contentType string
		ext                 string
	}{
		"small": {20, 12, "webp", "image/webp", "webp"},
		"large": {50, 30, "jpeg", "image/jpeg", "jpg"},
	} {
		size := resp.Sizes[name]
		if size.Width != want.width || size.Height != want.height || size.Format != want.format {
			t.Errorf("%s = %+v", name, size)
		}
		path, ok := strings.CutPrefix(size.URL, "https://img.example.com")
		plain := "/images/avatar/" + name + "/" + resp.ID + "." + want.ext
		if !ok || !strings.HasPrefix(path, plain+"?v=") {
			t.Errorf("%s: url = %q", name, size.URL)
		}

		w := do(api, "GET", path, nil)
		h := w.Header()
		if w.Code != 200 || h.Get("Content-Type") != want.contentType || w.Body.Len() != size.Bytes {
			t.Fatalf("%s: %d %v, %d bytes", name, w.Code, h, w.Body.Len())
		}
		if !strings.Contains(h.Get("Cache-Control"), "immutable") || h.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: cabeceras = %v", name, h)
		}
		info, err := imaging.Inspect(w.Body.Bytes(), 50)
		if err != nil || info.Width != want.width || info.ContentType != want.contentType {
			t.Errorf("%s: contenido = %+v, %v", name, info, err)
		}

		if w := do(api, "GET", plain, nil, "If-None-Match", h.Get("ETag")); h.Get("ETag") == "" || w.Code != 304 || w.Body.Len() != 0 {
			t.Errorf("%s: con ETag responde %d", name, w.Code)
		}
		if got := do(api, "GET", plain, nil).Header().Get("Cache-Control"); got != "public, max-age=3600" {
			t.Errorf("%s: sin versión, Cache-Control = %q", name, got)
		}
		if w := do(api, "HEAD", plain, nil); w.Code != 200 || w.Body.Len() != 0 {
			t.Errorf("%s: HEAD responde %d con %d bytes", name, w.Code, w.Body.Len())
		}
	}

	// El original se guarda tal cual, pero no se sirve.
	obj, err := store.Get(t.Context(), "avatar/"+resp.ID+"/original")
	if err != nil {
		t.Fatal(err)
	}
	original, _ := io.ReadAll(obj.Body)
	obj.Body.Close()
	if !bytes.Equal(original, photo) {
		t.Error("el original guardado no es el que se subió")
	}
	wantError(t, do(api, "GET", "/images/avatar/original/"+resp.ID+".jpg", nil), 404, "not_found")

	if w := do(api, "DELETE", base, nil, "X-API-Key", apiKey); w.Code != http.StatusNoContent {
		t.Fatalf("borrar: %d %s", w.Code, w.Body)
	}
	wantError(t, do(api, "GET", "/images/avatar/small/"+resp.ID+".webp", nil), 404, "not_found")
	wantError(t, do(api, "DELETE", base, nil, "X-API-Key", apiKey), 404, "not_found")
	if left := keys(t, store); len(left) != 3 {
		t.Errorf("solo debía quedar la otra imagen: %v", left)
	}
}

func TestAuth(t *testing.T) {
	store := newStore(t)
	api := newAPI(t, store)
	resp := uploadOK(t, api, "cover", testimg.PNG(testimg.Canvas(40, 40, false)))

	for _, key := range []string{"", "otra-clave-cualquiera", apiKey + "x"} {
		body, contentType := form("file", testimg.PNG(testimg.Canvas(9, 9, false)))
		wantError(t, do(api, "POST", "/images/cover", body, "Content-Type", contentType, "X-API-Key", key), 401, "unauthorized")
		wantError(t, do(api, "DELETE", "/images/cover/"+resp.ID, nil, "X-API-Key", key), 401, "unauthorized")
	}
	if len(keys(t, store)) != 2 {
		t.Error("una petición sin clave ha cambiado lo guardado")
	}
}

func TestUploadRejects(t *testing.T) {
	store := newStore(t)
	api := newAPI(t, store)
	photo := testimg.JPEG(testimg.Canvas(200, 200, false))
	noise := append(testimg.JPEG(testimg.Canvas(9, 9, false)), make([]byte, 1<<20)...)

	wantError(t, upload(api, "nada", photo), 404, "unknown_type")
	wantError(t, upload(api, "avatar", []byte("esto no es una imagen")), 415, "unsupported_format")
	wantError(t, upload(api, "avatar", photo[:len(photo)/2]), 422, "corrupt_image")
	wantError(t, upload(api, "avatar", testimg.PNG(testimg.Solid(1100, 1000, testimg.Red))), 422, "too_many_pixels")
	wantError(t, upload(api, "avatar", noise), 413, "file_too_large")
	wantError(t, upload(api, "avatar", append(noise, noise...)), 413, "file_too_large")

	body, contentType := form("foto", photo)
	wantError(t, do(api, "POST", "/images/avatar", body, "Content-Type", contentType, "X-API-Key", apiKey), 400, "missing_file")
	wantError(t, do(api, "POST", "/images/avatar", bytes.NewReader(photo), "X-API-Key", apiKey), 400, "invalid_form")

	if left := keys(t, store); len(left) != 0 {
		t.Errorf("una subida rechazada ha dejado ficheros: %v", left)
	}
}

func TestServeUnknown(t *testing.T) {
	api := newAPI(t, newStore(t))
	id := strings.Repeat("a", 26)
	for _, path := range []string{
		"/images/avatar/small/" + id + ".webp",
		"/images/avatar/small/" + id,
		"/images/avatar/small/" + id + ".gif",
		"/images/avatar/small/" + id + ".jpeg",
		"/images/avatar/enorme/" + id + ".webp",
		"/images/avatar/original/" + id + ".",
		"/images/nada/small/" + id + ".webp",
		"/images/avatar/small/corto.webp",
		"/images/avatar/small/..%2F" + id + ".webp",
		"/images/avatar/" + id + "/" + id + ".webp",
		"/images/avatar/" + id + "/small",
		"/images/avatar/..%2F..%2Fcover/" + id + ".webp",
	} {
		wantError(t, do(api, "GET", path, nil), 404, "not_found")
	}
}

func TestParallelUploads(t *testing.T) {
	store := newStore(t)
	api := newAPI(t, store)
	photo := testimg.JPEG(testimg.Canvas(300, 200, false))
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			if w := upload(api, "avatar", photo); w.Code != http.StatusCreated {
				t.Errorf("subida: %d %s", w.Code, w.Body)
			}
		})
	}
	wg.Wait()
	if n := len(keys(t, store)); n != 24*3 {
		t.Errorf("%d ficheros, se esperaban %d", n, 24*3)
	}
}

// flaky falla al guardar a partir de la llamada número failAt.
type flaky struct {
	Storage
	calls, failAt int
}

func (f *flaky) Put(ctx context.Context, key, contentType string, data []byte, meta map[string]string) error {
	if f.calls++; f.calls >= f.failAt {
		return errors.New("disco lleno en 10.0.0.7")
	}
	return f.Storage.Put(ctx, key, contentType, data, meta)
}

func TestFailedUploadLeavesNothing(t *testing.T) {
	store := newStore(t)
	w := upload(newAPI(t, &flaky{Storage: store, failAt: 3}), "avatar", testimg.JPEG(testimg.Canvas(60, 60, false)))
	wantError(t, w, 502, "storage_error")
	if strings.Contains(w.Body.String(), "10.0.0.7") {
		t.Error("la respuesta enseña detalles internos")
	}
	if left := keys(t, store); len(left) != 0 {
		t.Errorf("han quedado ficheros a medias: %v", left)
	}
}

func TestStorageCheck(t *testing.T) {
	store := newStore(t)
	if err := store.Check(t.Context()); err != nil {
		t.Error(err)
	}
	missing := storage.New(config.S3{
		Endpoint: os.Getenv("S3_ENDPOINT"), Region: "us-east-1", PathStyle: true, Bucket: "no-existe",
		AccessKey: os.Getenv("S3_ACCESS_KEY"), SecretKey: os.Getenv("S3_SECRET_KEY"),
	})
	if err := missing.Check(t.Context()); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("bucket que no existe: %v", err)
	}
}

func body(t *testing.T, w *httptest.ResponseRecorder) imageResponse {
	t.Helper()
	var resp imageResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func regenerate(h http.Handler, typeName, id string) *httptest.ResponseRecorder {
	return do(h, "POST", "/images/"+typeName+"/"+id+"/regenerate", nil, "X-API-Key", apiKey)
}

func TestRegenerate(t *testing.T) {
	store := newStore(t)
	before := newAPI(t, store)
	photo := testimg.JPEG(testimg.Canvas(100, 60, false))
	first := uploadOK(t, before, "avatar", photo)
	other := uploadOK(t, before, "avatar", photo)

	// Misma configuración: todo igual, también las direcciones.
	if again := body(t, regenerate(before, "avatar", first.ID)); !reflect.DeepEqual(again, first) {
		t.Errorf("sin cambios: %+v, se esperaba %+v", again, first)
	}

	// small cambia de ancho y de formato, large desaparece y mini es nuevo.
	after := newAPIWith(t, store, `{"types":{"avatar":{"sizes":{"small":{"width":40,"format":"png"},"mini":{"width":10}}}}}`)
	small := "/images/avatar/small/" + first.ID
	wantError(t, do(after, "GET", small+".png", nil), 404, "not_found")
	// Mientras no se regenera, la dirección guardada sigue enseñando la de antes.
	if w := do(after, "GET", small+".webp", nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/webp" {
		t.Errorf("small sin regenerar: %d %v", w.Code, w.Header())
	}

	w := regenerate(after, "avatar", first.ID)
	if w.Code != http.StatusOK {
		t.Fatalf("regenerar: %d %s", w.Code, w.Body)
	}
	resp := body(t, w)
	if resp.ID != first.ID || len(resp.Sizes) != 2 || resp.Sizes["small"].Width != 40 || resp.Sizes["mini"].Width != 10 {
		t.Errorf("respuesta = %+v", resp)
	}
	if resp.Sizes["small"].URL == first.Sizes["small"].URL {
		t.Error("la imagen ha cambiado y su dirección no")
	}
	// Y después lleva a la nueva.
	if w := do(after, "GET", small+".webp?v=1", nil); w.Code != 302 || w.Header().Get("Location") != first.ID+".png" {
		t.Errorf("small.webp ya regenerado: %d %v", w.Code, w.Header())
	}
	if w := do(after, "GET", small+".png", nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("small: %d %v", w.Code, w.Header())
	}

	stored := keys(t, store)
	slices.Sort(stored)
	var want []string
	for _, k := range []string{"mini.webp", "original", "small.png"} {
		want = append(want, "avatar/"+first.ID+"/"+k)
	}
	for _, k := range []string{"large.jpeg", "original", "small.webp"} {
		want = append(want, "avatar/"+other.ID+"/"+k)
	}
	slices.Sort(want)
	if !slices.Equal(stored, want) {
		t.Errorf("guardado:\n%v\nse esperaba:\n%v", stored, want)
	}
}

func TestRegenerateErrors(t *testing.T) {
	store := newStore(t)
	api := newAPI(t, store)
	resp := uploadOK(t, api, "avatar", testimg.JPEG(testimg.Canvas(60, 60, false)))
	stored := keys(t, store)

	wantError(t, do(api, "POST", "/images/avatar/"+resp.ID+"/regenerate", nil), 401, "unauthorized")
	wantError(t, regenerate(api, "avatar", strings.Repeat("a", 26)), 404, "not_found")
	wantError(t, regenerate(api, "avatar", "corto"), 404, "not_found")
	wantError(t, regenerate(api, "nada", resp.ID), 404, "not_found")

	// Si el almacenamiento falla a medias, no se pierde nada de lo que había.
	wantError(t, regenerate(newAPI(t, &flaky{Storage: store, failAt: 2}), "avatar", resp.ID), 502, "storage_error")
	if left := keys(t, store); !slices.Equal(left, stored) {
		t.Errorf("guardado = %v, se esperaba %v", left, stored)
	}
}

// vanishing borra la imagen justo cuando se está regenerando.
type vanishing struct {
	Storage
	once sync.Once
}

func (v *vanishing) Put(ctx context.Context, key, contentType string, data []byte, meta map[string]string) error {
	v.once.Do(func() {
		stored, _ := v.List(ctx, "")
		for _, k := range stored {
			_ = v.Delete(ctx, k)
		}
	})
	return v.Storage.Put(ctx, key, contentType, data, meta)
}

func TestDeletedWhileRegenerating(t *testing.T) {
	store := newStore(t)
	resp := uploadOK(t, newAPI(t, store), "avatar", testimg.JPEG(testimg.Canvas(60, 60, false)))
	wantError(t, regenerate(newAPI(t, &vanishing{Storage: store}), "avatar", resp.ID), 404, "not_found")
	if left := keys(t, store); len(left) != 0 {
		t.Errorf("la imagen borrada ha vuelto: %v", left)
	}
}

func TestAnimatedUpload(t *testing.T) {
	api := newAPI(t, newStore(t))
	resp := uploadOK(t, api, "cover", testimg.AnimatedGIF(60, 40, 4))
	if !resp.Animated || resp.Height != 40 || resp.Sizes["small"].Height != 20 || resp.Colors.Dominant == nil {
		t.Errorf("respuesta = %+v", resp)
	}
	w := do(api, "GET", "/images/cover/small/"+resp.ID+".webp", nil)
	if info, err := imaging.Inspect(w.Body.Bytes(), 50); err != nil || !info.Animated {
		t.Errorf("se sirve %+v, %v", info, err)
	}
}

func TestServerFaultIsNotTheImage(t *testing.T) {
	w := httptest.NewRecorder()
	s := &server{log: slog.New(slog.DiscardHandler)}
	s.imageError(w, httptest.NewRequest("POST", "/images/a", nil), errors.New("disco lleno"))
	wantError(t, w, 500, "internal_error")
}
