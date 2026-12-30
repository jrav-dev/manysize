package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jrav-dev/manysize/internal/testimg"
)

const bannerConfig = `{"types":{"a":{"sizes":{"s":{"width":60,"height":20,"crop":true}}}}}`

// uploadEdit manda los retoques después de la imagen, o antes con first.
func uploadEdit(h http.Handler, data []byte, edit string, first bool) *httptest.ResponseRecorder {
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	if first {
		_ = m.WriteField("edit", edit)
	}
	part, _ := m.CreateFormFile("file", "foto.jpg")
	_, _ = part.Write(data)
	if !first {
		_ = m.WriteField("edit", edit)
	}
	_ = m.Close()
	return do(h, "POST", "/images/a", &b, "Content-Type", m.FormDataContentType(), "X-API-Key", apiKey)
}

func regenerateEdit(h http.Handler, id, edit string) *httptest.ResponseRecorder {
	return do(h, "POST", "/images/a/"+id+"/regenerate", strings.NewReader(edit), "X-API-Key", apiKey)
}

func TestUploadWithEdit(t *testing.T) {
	store := newStore(t)
	api := newAPIWith(t, store, bannerConfig)
	photo := testimg.JPEG(testimg.Canvas(400, 300, false))
	plain := uploadOK(t, api, "a", photo)

	const edit = `{"rotate":90,"crop":{"x":0,"y":0.5,"width":1,"height":0.5}}`
	for _, first := range []bool{true, false} {
		w := uploadEdit(api, photo, edit, first)
		if w.Code != 201 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		resp := body(t, w)
		if resp.Width != 300 || resp.Height != 200 || resp.Sizes["s"].Width != 60 || resp.Sizes["s"].Height != 20 {
			t.Errorf("respuesta = %+v", resp)
		}
		if !bytes.Equal(storedOriginal(t, store, resp.ID), photo) {
			t.Error("los retoques han cambiado el original")
		}
		version := func(r imageResponse) string { _, v, _ := strings.Cut(r.Sizes["s"].URL, "?v="); return v }
		if version(resp) == version(plain) {
			t.Error("los retoques no se notan")
		}

		// Regenerar los mantiene; con otros, los cambia; con {}, los quita.
		if again := body(t, regenerate(api, "a", resp.ID)); version(again) != version(resp) || again.Width != 300 {
			t.Errorf("se han perdido: %+v", again)
		}
		moved := body(t, regenerateEdit(api, resp.ID, `{"focus":{"x":0.5,"y":0}}`))
		if version(moved) == version(resp) || version(moved) == version(plain) {
			t.Error("los retoques nuevos no se notan")
		}
		if again := body(t, regenerate(api, "a", resp.ID)); version(again) != version(moved) {
			t.Error("los retoques nuevos no se han guardado")
		}
		if clean := body(t, regenerateEdit(api, resp.ID, `{}`)); version(clean) != version(plain) || clean.Width != 400 {
			t.Errorf("no se han quitado: %+v", clean)
		}
		if again := body(t, regenerate(api, "a", resp.ID)); version(again) != version(plain) {
			t.Error("los retoques quitados han vuelto")
		}
	}
}

func TestInvalidEdit(t *testing.T) {
	store := newStore(t)
	api := newAPIWith(t, store, bannerConfig)
	photo := testimg.JPEG(testimg.Canvas(100, 60, false))
	id := uploadOK(t, api, "a", photo).ID
	stored := len(keys(t, store))
	for _, bad := range []string{`{"rotate":999}`, `hola`, `{"rotate":1}` + strings.Repeat(" ", maxEdit)} {
		wantError(t, uploadEdit(api, photo, bad, true), 400, "invalid_edit")
		wantError(t, uploadEdit(api, photo, bad, false), 400, "invalid_edit")
		wantError(t, regenerateEdit(api, id, bad), 400, "invalid_edit")
	}
	wantError(t, uploadEdit(api, photo, "", true), 400, "invalid_edit")
	if left := len(keys(t, store)); left != stored {
		t.Errorf("había %d ficheros y quedan %d", stored, left)
	}
}

// La copia reducida tiene que dar para lo que se recorta, y no recomprimirse.
func TestReducedOriginalCoversCrop(t *testing.T) {
	store := newStore(t)
	api := newAPIWith(t, store, `{"types":{"a":{"original":{"width":100},"sizes":{"s":{"width":100},"t":{"height":90}}}}}`)
	w := uploadEdit(api, testimg.JPEG(testimg.Canvas(800, 200, false)), `{"rotate":3,"crop":{"x":0.4,"y":0.3,"width":0.25,"height":0.5}}`, true)
	if w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	first := body(t, w)
	copied := storedOriginal(t, store, first.ID)
	if info := inspect(t, copied); info.Width <= 100 || info.Width >= 800 {
		t.Errorf("copia = %+v", info)
	}
	for range 2 {
		again := body(t, regenerate(api, "a", first.ID))
		for name, size := range first.Sizes {
			got := again.Sizes[name]
			if d := got.Width - size.Width; d < -1 || d > 1 {
				t.Errorf("%s: era de %d y queda de %d", name, size.Width, got.Width)
			}
		}
		if !bytes.Equal(storedOriginal(t, store, first.ID), copied) {
			t.Fatal("la copia se ha vuelto a comprimir")
		}
	}
}
