package server

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jrav-dev/manysize/internal/imaging"
	"github.com/jrav-dev/manysize/internal/testimg"
)

// withOriginal es una API con un solo tipo, a, y esa opción de original.
func withOriginal(t *testing.T, store Storage, original string, width string) http.Handler {
	t.Helper()
	return newAPIWith(t, store, `{"types":{"a":{"original":`+original+`,"sizes":{"s":{"width":`+width+`}}}}}`)
}

func storedOriginal(t *testing.T, store Storage, id string) []byte {
	t.Helper()
	obj, err := store.Get(t.Context(), "a/"+id+"/original")
	if err != nil {
		t.Fatal(err)
	}
	defer obj.Body.Close()
	data, err := io.ReadAll(obj.Body)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func inspect(t *testing.T, data []byte) imaging.Info {
	t.Helper()
	info, err := imaging.Inspect(data, 50)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestReducedOriginal(t *testing.T) {
	store := newStore(t)
	api := withOriginal(t, store, `{"width":200}`, "50")
	photo := testimg.PhoneJPEG(testimg.Canvas(300, 400, false)) // se ve de 400 × 300
	resp := uploadOK(t, api, "a", photo)
	if resp.Width != 400 || resp.Height != 300 {
		t.Errorf("la respuesta debe dar las medidas de lo subido: %+v", resp)
	}

	first := storedOriginal(t, store, resp.ID)
	if info := inspect(t, first); info.ContentType != "image/webp" || info.Width != 200 || info.Height != 150 {
		t.Errorf("copia = %+v", info)
	}
	if len(first) >= len(photo) || bytes.Contains(first, []byte(testimg.GPSMarker)) {
		t.Errorf("la copia pesa %d de %d, o lleva la ubicación", len(first), len(photo))
	}

	// Regenerar parte de la copia y no la recomprime.
	for range 2 {
		again := body(t, regenerate(withOriginal(t, store, `{"width":200}`, "120"), "a", resp.ID))
		if again.Sizes["s"].Width != 120 || again.Sizes["s"].Height != 90 {
			t.Errorf("regenerada = %+v", again)
		}
	}
	if !bytes.Equal(storedOriginal(t, store, resp.ID), first) {
		t.Error("la copia ha cambiado al regenerar")
	}
	wantError(t, do(api, "GET", "/images/a/original/"+resp.ID+".webp", nil), 404, "not_found")
}

func TestReducedOriginalKeepsSmallFiles(t *testing.T) {
	store := newStore(t)
	flat := testimg.PNG(testimg.Solid(2, 2, testimg.Red))
	resp := uploadOK(t, withOriginal(t, store, `{"width":200}`, "50"), "a", flat)
	if got := storedOriginal(t, store, resp.ID); len(got) > len(flat) {
		t.Errorf("la copia pesa más que lo subido: %d de %d", len(got), len(flat))
	}
}

func TestReducedOriginalKeepsAnimation(t *testing.T) {
	store := newStore(t)
	resp := uploadOK(t, withOriginal(t, store, `{"width":60}`, "30"), "a", testimg.AnimatedGIF(120, 80, 4))
	if info := inspect(t, storedOriginal(t, store, resp.ID)); !info.Animated || info.Width != 60 {
		t.Errorf("copia = %+v", info)
	}
}

func TestDiscardedOriginal(t *testing.T) {
	store := newStore(t)
	api := withOriginal(t, store, "false", "50")
	resp := uploadOK(t, api, "a", testimg.JPEG(testimg.Canvas(100, 60, false)))
	path := "/images/a/" + resp.ID
	want := []string{"a/" + resp.ID + "/s.webp"}
	if got := keys(t, store); !slices.Equal(got, want) {
		t.Errorf("guardado = %v, se esperaba %v", got, want)
	}

	// No se puede rehacer, pero lo que hay sigue ahí.
	wantError(t, regenerate(api, "a", resp.ID), 409, "no_original")
	wantError(t, regenerate(api, "a", strings.Repeat("a", 26)), 404, "not_found")
	if w := do(api, "GET", "/images/a/s/"+resp.ID+".webp", nil); w.Code != 200 {
		t.Errorf("servir: %d", w.Code)
	}
	if w := do(api, "DELETE", path, nil, "X-API-Key", apiKey); w.Code != 204 || len(keys(t, store)) != 0 {
		t.Errorf("borrar: %d, queda %v", w.Code, keys(t, store))
	}
}

// Al cambiar la opción, regenerar la aplica también a lo que ya estaba.
func TestRegenerateAppliesOriginal(t *testing.T) {
	store := newStore(t)
	photo := testimg.JPEG(testimg.Canvas(400, 300, false))
	id := uploadOK(t, withOriginal(t, store, "true", "50"), "a", photo).ID
	if !bytes.Equal(storedOriginal(t, store, id), photo) {
		t.Fatal("con true se guarda tal cual")
	}

	// Si falla al guardar la copia, el original sigue entero.
	wantError(t, regenerate(withOriginal(t, &flaky{Storage: store, failAt: 2}, `{"width":200}`, "50"), "a", id), 502, "storage_error")
	if !bytes.Equal(storedOriginal(t, store, id), photo) {
		t.Fatal("se ha perdido el original")
	}

	if w := regenerate(withOriginal(t, store, `{"width":200}`, "50"), "a", id); w.Code != 200 {
		t.Fatalf("reducir: %d %s", w.Code, w.Body)
	}
	if info := inspect(t, storedOriginal(t, store, id)); info.Width != 200 {
		t.Errorf("copia = %+v", info)
	}

	if w := regenerate(withOriginal(t, store, "false", "50"), "a", id); w.Code != 200 {
		t.Fatalf("quitar: %d %s", w.Code, w.Body)
	}
	if got := keys(t, store); !slices.Equal(got, []string{"a/" + id + "/s.webp"}) {
		t.Errorf("guardado = %v", got)
	}
}

// lateDelete borra la imagen justo antes de guardar la copia del original.
type lateDelete struct{ Storage }

func (l lateDelete) Put(ctx context.Context, key, contentType string, data []byte, meta map[string]string) error {
	if strings.HasSuffix(key, "/original") {
		stored, _ := l.List(ctx, "")
		for _, k := range stored {
			_ = l.Delete(ctx, k)
		}
	}
	return l.Storage.Put(ctx, key, contentType, data, meta)
}

func TestDeletedWhileReducing(t *testing.T) {
	store := newStore(t)
	id := uploadOK(t, withOriginal(t, store, "true", "50"), "a", testimg.JPEG(testimg.Canvas(400, 300, false))).ID
	wantError(t, regenerate(withOriginal(t, lateDelete{store}, `{"width":200}`, "50"), "a", id), 404, "not_found")
	if left := keys(t, store); len(left) != 0 {
		t.Errorf("la imagen borrada ha vuelto: %v", left)
	}
}
