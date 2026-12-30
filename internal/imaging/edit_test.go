package imaging

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/davidbyttow/govips/v2/vips"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/testimg"
)

var (
	blue  = color.NRGBA{40, 60, 200, 255}
	green = color.NRGBA{40, 170, 70, 255}
	gold  = color.NRGBA{230, 180, 40, 255}
)

// quadrants tiene un color en cada cuarto: rojo, azul, verde y dorado, de
// izquierda a derecha y de arriba abajo.
func quadrants(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := [4]color.NRGBA{testimg.Red, blue, green, gold}[x*2/w+y*2/h*2]
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func edited(t *testing.T, data []byte, size config.Size, e Edit) (image.Image, Output) {
	t.Helper()
	size.Format = config.PNG
	out, err := Resize(data, size, e)
	if err != nil {
		t.Fatal(err)
	}
	img := decode(t, out.Data)
	if b := img.Bounds(); b.Dx() != out.Width || b.Dy() != out.Height {
		t.Fatalf("dice %dx%d y mide %v", out.Width, out.Height, b)
	}
	return img, out
}

func TestSizeLimits(t *testing.T) {
	src := testimg.PNG(testimg.Canvas(400, 200, false))
	for name, tt := range map[string]struct {
		size config.Size
		w, h int
	}{
		"solo alto":              {config.Size{Height: 50}, 100, 50},
		"manda el alto":          {config.Size{Width: 300, Height: 50}, 100, 50},
		"manda el ancho":         {config.Size{Width: 50, Height: 300}, 50, 25},
		"no agranda":             {config.Size{Height: 900}, 400, 200},
		"recorte":                {config.Size{Width: 90, Height: 30, Crop: true}, 90, 30},
		"recorte vertical":       {config.Size{Width: 30, Height: 90, Crop: true}, 30, 90},
		"recorte sin agrandar":   {config.Size{Width: 1920, Height: 640, Crop: true}, 400, 133},
		"recorte de tira mínima": {config.Size{Width: 1, Height: 1000, Crop: true}, 1, 200},
	} {
		t.Run(name, func(t *testing.T) {
			if _, out := edited(t, src, tt.size, Edit{}); out.Width != tt.w || out.Height != tt.h {
				t.Errorf("medidas = %dx%d, se esperaba %dx%d", out.Width, out.Height, tt.w, tt.h)
			}
		})
	}
}

func TestFocus(t *testing.T) {
	src := testimg.PNG(quadrants(400, 400))
	size := config.Size{Width: 80, Height: 20, Crop: true}
	for name, tt := range map[string]struct {
		focus *Point
		left  color.NRGBA
	}{
		"arriba":     {&Point{0.5, 0.2}, testimg.Red},
		"abajo":      {&Point{0.5, 0.9}, green},
		"en el tope": {&Point{0, 1}, green},
	} {
		t.Run(name, func(t *testing.T) {
			img, _ := edited(t, src, size, Edit{Focus: tt.focus})
			near(t, img.At(5, 10), tt.left, 3)
			near(t, img.At(5, 1), tt.left, 3)
			near(t, img.At(5, 18), tt.left, 3)
		})
	}
	// Sin punto, el centro: la mitad de arriba roja y la de abajo verde.
	img, _ := edited(t, src, size, Edit{})
	near(t, img.At(5, 2), testimg.Red, 3)
	near(t, img.At(5, 17), green, 3)
}

func TestCrop(t *testing.T) {
	src := testimg.PNG(quadrants(400, 200))
	img, out := edited(t, src, config.Size{Width: 50}, Edit{Crop: &Area{0.5, 0.5, 0.5, 0.5}})
	if out.Width != 50 || out.Height != 25 {
		t.Errorf("medidas = %dx%d", out.Width, out.Height)
	}
	for _, p := range [][2]int{{1, 1}, {48, 23}, {25, 12}} {
		near(t, img.At(p[0], p[1]), gold, 8) // al reducir, el borde cambia un poco
	}
}

func TestRotateQuarters(t *testing.T) {
	src := testimg.PNG(quadrants(400, 200))
	// Al girar a la derecha, arriba a la izquierda queda lo de abajo.
	for degrees, want := range map[float64]struct {
		w, h    int
		topLeft color.NRGBA
	}{
		90: {100, 200, green}, 180: {200, 100, gold}, 270: {100, 200, blue}, -90: {100, 200, blue}, 360: {200, 100, testimg.Red},
	} {
		img, out := edited(t, src, config.Size{Width: 200, Height: 200}, Edit{Rotate: degrees})
		if out.Width != want.w || out.Height != want.h {
			t.Errorf("%v°: medidas = %dx%d", degrees, out.Width, out.Height)
		}
		near(t, img.At(10, 10), want.topLeft, 3)
	}
}

// Al enderezar no puede asomar el fondo por ninguna esquina.
func TestRotateHasNoEmptyCorners(t *testing.T) {
	src := testimg.PNG(testimg.Solid(600, 400, blue))
	for _, degrees := range []float64{0.5, -3, 12.7, 45, 80, 100, 200} {
		for _, size := range []config.Size{{Width: 50}, {Width: 333}, {Width: 2000}, {Width: 90, Height: 30, Crop: true}} {
			img, out := edited(t, src, size, Edit{Rotate: degrees})
			b := img.Bounds()
			for y := range b.Dy() {
				for x := range b.Dx() {
					if x > 0 && y > 0 && x < b.Dx()-1 && y < b.Dy()-1 {
						continue
					}
					if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c != blue {
						t.Fatalf("%v°, %+v (%dx%d): en %d,%d hay %v", degrees, size, out.Width, out.Height, x, y, c)
					}
				}
			}
		}
	}
}

// El giro va en el sentido de las agujas del reloj, como en CSS.
func TestRotateDirection(t *testing.T) {
	src := testimg.PNG(quadrants(400, 400))
	img, _ := edited(t, src, config.Size{Width: 100}, Edit{Rotate: 30})
	// Rojo estaba arriba a la izquierda: a 30° ocupa el centro de arriba.
	near(t, img.At(50, 3), testimg.Red, 6)
	near(t, img.At(96, 50), blue, 6)
}

func TestRotateAndCropFillsCorners(t *testing.T) {
	src := testimg.JPEG(testimg.Solid(400, 400, blue))
	e := Edit{Rotate: 45, Crop: &Area{0, 0, 1, 1}}
	img, _ := edited(t, src, config.Size{Width: 100}, e)
	near(t, img.At(1, 1), color.NRGBA{255, 255, 255, 0}, 255) // el color da igual
	if _, _, _, a := img.At(1, 1).RGBA(); a != 0 {
		t.Error("la esquina no es transparente")
	}
	near(t, img.At(50, 50), blue, 4)

	jpeg, err := Resize(src, config.Size{Width: 100, Format: config.JPEG, Quality: 90}, e)
	if err != nil {
		t.Fatal(err)
	}
	near(t, decode(t, jpeg.Data).At(1, 1), color.NRGBA{255, 255, 255, 255}, 4)
}

func TestEditAnimation(t *testing.T) {
	src := testimg.AnimatedGIF(120, 80, 4)
	for name, e := range map[string]Edit{
		"girar": {Rotate: 10}, "cuarto de vuelta": {Rotate: 90},
		"recortar": {Crop: &Area{0.1, 0.1, 0.5, 0.5}}, "todo": {Rotate: -20, Crop: &Area{0.3, 0.3, 0.4, 0.4}},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := Resize(src, config.Size{Width: 30, Height: 30, Crop: true, Format: config.WebP, Quality: 90}, e)
			if err != nil {
				t.Fatal(err)
			}
			if out.Width != 30 || out.Height != 30 {
				t.Errorf("medidas = %dx%d", out.Width, out.Height)
			}
			params := vips.NewImportParams()
			params.NumPages.Set(-1)
			img, err := vips.LoadImageFromBuffer(out.Data, params)
			if err != nil {
				t.Fatal(err)
			}
			defer img.Close()
			delay, _ := img.PageDelay()
			if img.Pages() != 4 || img.PageHeight() != 30 || img.Height() != 120 || len(delay) != 4 || delay[0] != 100 || delay[3] != 400 {
				t.Errorf("fotogramas = %d de %d, pausas %v", img.Pages(), img.PageHeight(), delay)
			}
			// Cada fotograma sigue teniendo su color.
			first, _ := img.GetPoint(15, 15)
			last, _ := img.GetPoint(15, 105)
			if math.Abs(first[0]-0) > 12 || math.Abs(last[0]-120) > 12 {
				t.Errorf("colores = %v, %v", first, last)
			}
		})
	}
}

func TestEditPhonePhoto(t *testing.T) {
	photo := testimg.PhoneJPEG(testimg.Canvas(300, 400, false)) // se ve de 400 × 300
	for name, tt := range map[string]struct {
		edit Edit
		w, h int
	}{
		"mitad":  {Edit{Crop: &Area{0, 0, 0.5, 1}}, 200, 300},
		"girada": {Edit{Rotate: 90}, 300, 400},
	} {
		info, err := Inspect(photo, 50)
		if err != nil {
			t.Fatal(err)
		}
		if info = tt.edit.Apply(info); info.Width != tt.w || info.Height != tt.h {
			t.Errorf("%s: %+v", name, info)
		}
		if _, out := edited(t, photo, config.Size{Width: 1000}, tt.edit); out.Width != tt.w || out.Height != tt.h {
			t.Errorf("%s: salen %dx%d", name, out.Width, out.Height)
		}
	}
}

func TestEditedColors(t *testing.T) {
	c, err := ExtractColors(testimg.PNG(quadrants(200, 200)), Edit{Crop: &Area{0.5, 0, 0.5, 0.5}})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dominant == nil || *c.Dominant != "#283cc8" {
		t.Errorf("dominante = %v", c.Dominant)
	}
}

func TestEditBrokenImage(t *testing.T) {
	photo := testimg.JPEG(testimg.Canvas(300, 200, false))
	for _, e := range []Edit{{Rotate: 3}, {Rotate: 90}, {Crop: &Area{0, 0, 1, 1}}} {
		if _, err := Resize(photo[:len(photo)/2], config.Size{Width: 100, Format: config.WebP, Quality: 80}, e); err == nil {
			t.Errorf("%s: se acepta una imagen cortada", e)
		}
	}
}

func TestParseEdit(t *testing.T) {
	good := `{"rotate":-2.5,"crop":{"x":0.3,"y":0,"width":0.7,"height":0.5},"focus":{"x":0.5,"y":0.2}}`
	e, err := ParseEdit([]byte(good))
	if err != nil || e.String() != good {
		t.Errorf("%s, %v", e, err)
	}
	if e, err := ParseEdit([]byte(` {} `)); err != nil || !e.IsZero() || e.String() != "" {
		t.Errorf("vacío: %s, %v", e, err)
	}
	for _, bad := range []string{
		``, `null`, `[]`, `{`, `{}{}`, `{"rotar":1}`, `{"rotate":361}`, `{"rotate":"5"}`,
		`{"crop":{}}`, `{"crop":{"x":0.5,"y":0,"width":0.6,"height":1}}`, `{"crop":{"x":-0.1,"y":0,"width":0.5,"height":1}}`,
		`{"focus":{"x":2,"y":0}}`,
	} {
		if _, err := ParseEdit([]byte(bad)); err == nil {
			t.Errorf("se acepta %s", bad)
		}
	}
}

// Los JPEG grandes se leen de arriba abajo, sin poder volver atrás: girarlos
// necesita la imagen entera en memoria.
func TestRotateLargePhoto(t *testing.T) {
	for name, src := range map[string][]byte{
		"jpeg": testimg.JPEG(quadrants(2000, 1400)), "png": testimg.PNG(quadrants(2000, 1400)), "móvil": testimg.PhoneJPEG(quadrants(2000, 1400)),
	} {
		for _, degrees := range []float64{90, 270, 12} {
			for _, size := range []config.Size{{Width: 600}, {Width: 600, Height: 150, Crop: true}} {
				size.Format, size.Quality = config.WebP, 80
				if _, err := Resize(src, size, Edit{Rotate: degrees, Focus: &Point{0.2, 0.8}}); err != nil {
					t.Errorf("%s, %v°, %dx%d: %v", name, degrees, size.Width, size.Height, err)
				}
			}
		}
	}
}
