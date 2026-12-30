package server

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/testimg"
)

func loadSpec(t *testing.T, api http.Handler) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(do(api, "GET", "/openapi.json", nil).Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestSpecHasEveryRoute(t *testing.T) {
	doc := loadSpec(t, newAPI(t, nil))
	documented := map[string]bool{}
	for path, item := range doc.Paths.Map() {
		for method := range item.Operations() {
			documented[method+" "+path] = true
		}
	}
	cfg, err := config.ParseImages([]byte(`{"types":{"a":{"sizes":{"s":{"width":1}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	routes := (&server{cfg: cfg}).routes()
	for route := range routes {
		// Go no deja partir un segmento; el documento sí.
		route = strings.Replace(route, "{file}", "{id}.{ext}", 1)
		if !documented[route] {
			t.Errorf("%s no está en openapi.go", route)
		}
	}
	if len(documented) != len(routes) {
		t.Errorf("documentadas %d rutas, hay %d", len(documented), len(routes))
	}
}

// Cada respuesta de verdad, buena o mala, tiene que cumplir el documento.
func TestResponsesMatchSpec(t *testing.T) {
	store := newStore(t)
	api := newAPI(t, store)
	doc := loadSpec(t, api)
	doc.Servers = nil
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}

	check := func(h http.Handler, status int, method, path string, body []byte, headers ...string) *httptest.ResponseRecorder {
		t.Helper()
		w := do(h, method, path, bytes.NewReader(body), headers...)
		if w.Code != status {
			t.Errorf("%s %s: %d %s, se esperaba %d", method, path, w.Code, w.Body, status)
		}
		req := httptest.NewRequest(method, path, nil)
		route, params, err := router.FindRoute(req)
		if err != nil {
			t.Errorf("%s %s: %v", method, path, err)
			return w
		}
		err = openapi3filter.ValidateResponse(t.Context(), &openapi3filter.ResponseValidationInput{
			RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route},
			Status:                 w.Code, Header: w.Header(),
			Body:    io.NopCloser(bytes.NewReader(w.Body.Bytes())),
			Options: &openapi3filter.Options{IncludeResponseStatus: true, ExcludeResponseBody: strings.HasPrefix(w.Header().Get("Content-Type"), "image/")},
		})
		if err != nil {
			t.Errorf("%s %s (%d): %v", method, path, w.Code, err)
		}
		return w
	}
	send := func(h http.Handler, status int, typeName string, data []byte) *httptest.ResponseRecorder {
		t.Helper()
		b, contentType := form("file", data)
		raw, _ := io.ReadAll(b)
		return check(h, status, "POST", "/images/"+typeName, raw, "Content-Type", contentType, "X-API-Key", apiKey)
	}

	photo := testimg.JPEG(testimg.Canvas(80, 60, false))
	id := body(t, send(api, 201, "avatar", photo)).ID
	path, smallPath := "/images/avatar/"+id, "/images/avatar/small/"+id
	send(api, 201, "cover", testimg.AnimatedGIF(20, 20, 3))
	send(api, 201, "cover", testimg.PNG(testimg.Solid(9, 9, testimg.Clear))) // sin ningún color
	send(api, 415, "avatar", []byte("no es una imagen"))
	send(api, 422, "avatar", photo[:len(photo)/2])
	send(api, 413, "avatar", make([]byte, 2<<20))
	send(newAPI(t, &flaky{Storage: store, failAt: 1}), 502, "avatar", photo)
	check(api, 400, "POST", "/images/avatar", photo, "X-API-Key", apiKey)
	check(api, 401, "POST", "/images/avatar", nil)

	served := check(api, 200, "GET", smallPath+".webp", nil)
	check(api, 304, "GET", smallPath+".webp", nil, "If-None-Match", served.Header().Get("ETag"))
	check(api, 302, "GET", smallPath+".png", nil)
	check(api, 200, "POST", path+"/regenerate", nil, "X-API-Key", apiKey)
	check(api, 200, "POST", path+"/regenerate", []byte(`{"rotate":5}`), "X-API-Key", apiKey)
	check(api, 400, "POST", path+"/regenerate", []byte(`{"rotate":999}`), "X-API-Key", apiKey)
	check(api, 401, "POST", path+"/regenerate", nil)
	check(api, 401, "DELETE", path, nil)
	check(api, 204, "DELETE", path, nil, "X-API-Key", apiKey)
	check(api, 404, "DELETE", path, nil, "X-API-Key", apiKey)
	check(api, 404, "GET", smallPath+".webp", nil)
	check(api, 404, "POST", path+"/regenerate", nil, "X-API-Key", apiKey)
	noOriginal := newAPIWith(t, store, `{"types":{"cover":{"original":false,"sizes":{"small":{"width":30}}}}}`)
	path = "/images/cover/" + body(t, send(noOriginal, 201, "cover", photo)).ID
	check(noOriginal, 409, "POST", path+"/regenerate", nil, "X-API-Key", apiKey)
	check(api, 200, "GET", "/health", nil)
	check(api, 200, "GET", "/openapi.json", nil)
}
