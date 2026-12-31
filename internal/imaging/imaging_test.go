package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"

	_ "image/jpeg"
	_ "image/png"

	"github.com/davidbyttow/govips/v2/vips"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/testimg"
)

func TestMain(m *testing.M) {
	// Como en un contenedor de solo lectura: no hay dónde dejar ficheros.
	if err := os.Setenv("TMPDIR", "/no-existe"); err != nil {
		panic(err)
	}
	if err := Startup(); err != nil {
		panic(err)
	}
	code := m.Run()
	Shutdown()
	os.Exit(code)
}

func resize(t *testing.T, data []byte, size config.Size) Output {
	t.Helper()
	out, err := Resize(data, size, Edit{})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func decode(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func near(t *testing.T, got color.Color, want color.NRGBA, tolerance int) {
	t.Helper()
	g := color.NRGBAModel.Convert(got).(color.NRGBA)
	diff := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	if max(diff(g.R, want.R), diff(g.G, want.G), diff(g.B, want.B), diff(g.A, want.A)) > tolerance {
		t.Errorf("color = %v, se esperaba %v", g, want)
	}
}

func TestInputFormats(t *testing.T) {
	src := testimg.PNG(testimg.Canvas(60, 40, false))
	inputs := map[string][]byte{
		"image/png":  src,
		"image/jpeg": testimg.JPEG(testimg.Canvas(60, 40, false)),
		"image/gif":  testimg.GIF(testimg.Canvas(60, 40, false)),
		"image/webp": resize(t, src, config.Size{Width: 60, Format: config.WebP, Quality: 80}).Data,
		"image/avif": resize(t, src, config.Size{Width: 60, Format: config.AVIF, Quality: 60}).Data,
	}
	for contentType, data := range inputs {
		t.Run(contentType, func(t *testing.T) {
			info, err := Inspect(data, 50)
			if err != nil {
				t.Fatal(err)
			}
			if want := (Info{contentType, 60, 40, false}); info != want {
				t.Errorf("info = %+v, se esperaba %+v", info, want)
			}
			out := resize(t, data, config.Size{Width: 30, Format: config.PNG})
			if out.Width != 30 || out.Height != 20 {
				t.Errorf("medidas = %dx%d", out.Width, out.Height)
			}
		})
	}
}

func TestOutputFormats(t *testing.T) {
	src := testimg.PNG(testimg.Canvas(60, 40, false))
	want := map[string]vips.ImageType{
		config.WebP: vips.ImageTypeWEBP, config.AVIF: vips.ImageTypeAVIF,
		config.JPEG: vips.ImageTypeJPEG, config.PNG: vips.ImageTypePNG,
	}
	for format, imageType := range want {
		out := resize(t, src, config.Size{Width: 30, Format: format, Quality: 70})
		if got := vips.DetermineImageType(out.Data); got != imageType {
			t.Errorf("%s: sale %v", format, got)
		}
	}
}

func TestNeverEnlarges(t *testing.T) {
	out := resize(t, testimg.PNG(testimg.Canvas(60, 40, false)), config.Size{Width: 500, Format: config.PNG})
	if out.Width != 60 || out.Height != 40 {
		t.Errorf("medidas = %dx%d, se esperaba 60x40", out.Width, out.Height)
	}
}

func TestLongStripFitsInWebP(t *testing.T) {
	out := resize(t, testimg.PNG(testimg.Canvas(20, 20000, false)), config.Size{Width: 20, Format: config.WebP, Quality: 80})
	if out.Height > config.MaxDimension {
		t.Errorf("alto = %d", out.Height)
	}
}

func TestPhonePhoto(t *testing.T) {
	data := testimg.PhoneJPEG(testimg.Canvas(60, 40, false))
	if !bytes.Contains(data, []byte(testimg.GPSMarker)) {
		t.Fatal("la foto de prueba no lleva ubicación")
	}
	info, err := Inspect(data, 50)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 40 || info.Height != 60 {
		t.Errorf("medidas = %dx%d, se esperaba 40x60", info.Width, info.Height)
	}
	for _, format := range []string{config.WebP, config.AVIF, config.JPEG, config.PNG} {
		out := resize(t, data, config.Size{Width: 20, Format: format, Quality: 80})
		if out.Width != 20 || out.Height != 30 {
			t.Errorf("%s: medidas = %dx%d, se esperaba 20x30", format, out.Width, out.Height)
		}
		if bytes.Contains(out.Data, []byte(testimg.GPSMarker)) || bytes.Contains(out.Data, []byte("Exif")) {
			t.Errorf("%s: conserva los metadatos", format)
		}
	}
}

func TestTransparency(t *testing.T) {
	src := testimg.PNG(testimg.Canvas(60, 40, true))
	_, _, _, a := decode(t, resize(t, src, config.Size{Width: 60, Format: config.PNG}).Data).At(5, 20).RGBA()
	if a != 0 {
		t.Error("png: ha perdido la transparencia")
	}
	jpg := decode(t, resize(t, src, config.Size{Width: 60, Format: config.JPEG, Quality: 95}).Data)
	near(t, jpg.At(5, 20), color.NRGBA{255, 255, 255, 255}, 6)
}

func TestColorProfileIsConverted(t *testing.T) {
	want := color.NRGBA{200, 50, 50, 255}
	img, err := vips.NewImageFromBuffer(testimg.PNG(testimg.Solid(20, 20, want)))
	if err != nil {
		t.Fatal(err)
	}
	defer img.Close()
	if err := img.TransformICCProfileWithFallback("p3", "srgb"); err != nil {
		t.Fatal(err)
	}
	p3, _, err := img.ExportPng(&vips.PngExportParams{Keep: vips.ForeignKeepIcc})
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := decode(t, p3).At(5, 5).RGBA(); r>>8 > 195 {
		t.Fatalf("la imagen de prueba no está en P3 (rojo = %d)", r>>8)
	}
	near(t, decode(t, resize(t, p3, config.Size{Width: 20, Format: config.PNG}).Data).At(5, 5), want, 3)
}

func TestRejects(t *testing.T) {
	photo := testimg.JPEG(testimg.Canvas(400, 300, false))
	inspect := func(data []byte) error { _, err := Inspect(data, 1); return err }
	process := func(data []byte) error {
		_, err := Resize(data, config.Size{Width: 100, Format: config.WebP, Quality: 80}, Edit{})
		return err
	}
	tests := map[string]struct{ got, want error }{
		"texto":      {inspect([]byte(strings.Repeat("hola ", 20))), ErrUnsupported},
		"vacío":      {inspect(nil), ErrUnsupported},
		"svg":        {inspect([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="9"/>`)), ErrUnsupported},
		"pdf":        {inspect([]byte("%PDF-1.7 nada más que una cabecera")), ErrUnsupported},
		"cabecera":   {inspect(photo[:30]), ErrCorrupt},
		"cortada":    {process(photo[:len(photo)/2]), ErrCorrupt},
		"muy grande": {inspect(testimg.PNG(testimg.Canvas(1200, 1000, false))), ErrTooManyPixels},
	}
	for name, tt := range tests {
		if !errors.Is(tt.got, tt.want) {
			t.Errorf("%s: error = %v, se esperaba %v", name, tt.got, tt.want)
		}
	}
}

func TestServerFaultIsNotCorruptImage(t *testing.T) {
	_, err := os.MkdirTemp("", "x")
	if err == nil || errors.Is(corrupt(err), ErrCorrupt) {
		t.Errorf("error = %v", corrupt(err))
	}
}

func TestCheckFormats(t *testing.T) {
	cfg := func(format string) *config.Images {
		return &config.Images{Types: map[string]config.Type{"a": {Sizes: map[string]config.Size{"s": {Width: 9, Format: format, Quality: 50}}}}}
	}
	for _, format := range []string{config.WebP, config.AVIF, config.JPEG, config.PNG} {
		if err := CheckFormats(cfg(format)); err != nil {
			t.Errorf("%s: %v", format, err)
		}
	}
	err := CheckFormats(cfg("bmp"))
	if err == nil || strings.Contains(err.Error(), "\n") {
		t.Errorf("bmp: error = %v", err)
	}
}

// frames abre una imagen con todos sus fotogramas.
func frames(t *testing.T, data []byte) *vips.ImageRef {
	t.Helper()
	params := vips.NewImportParams()
	params.NumPages.Set(-1)
	img, err := vips.LoadImageFromBuffer(data, params)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(img.Close)
	return img
}

func TestAnimation(t *testing.T) {
	src := testimg.AnimatedGIF(60, 40, 5)
	info, err := Inspect(src, 50)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Info{"image/gif", 60, 40, true}); info != want {
		t.Errorf("info = %+v, se esperaba %+v", info, want)
	}

	webp := resize(t, src, config.Size{Width: 30, Format: config.WebP, Quality: 80})
	if webp.Width != 30 || webp.Height != 20 {
		t.Errorf("medidas = %dx%d, se esperaba 30x20", webp.Width, webp.Height)
	}
	// Un WebP animado también vale de entrada.
	again := resize(t, webp.Data, config.Size{Width: 15, Format: config.WebP, Quality: 80})
	for name, data := range map[string][]byte{"de gif": webp.Data, "de webp": again.Data} {
		img := frames(t, data)
		delay, err := img.PageDelay()
		if err != nil {
			t.Fatal(err)
		}
		if img.Pages() != 5 || len(delay) != 5 || delay[0] != 100 || delay[4] != 500 {
			t.Errorf("%s: %d fotogramas con pausas %v", name, img.Pages(), delay)
		}
	}

	for name, size := range map[string]config.Size{
		"still": {Width: 30, Format: config.WebP, Quality: 80, Still: true},
		"avif":  {Width: 30, Format: config.AVIF, Quality: 60},
		"jpeg":  {Width: 30, Format: config.JPEG, Quality: 80},
		"png":   {Width: 30, Format: config.PNG},
	} {
		out := resize(t, src, size)
		if n := frames(t, out.Data).Pages(); n != 1 || out.Width != 30 || out.Height != 20 {
			t.Errorf("%s: %d fotogramas de %dx%d", name, n, out.Width, out.Height)
		}
	}
}

func TestFramesCountAsPixels(t *testing.T) {
	src := testimg.AnimatedGIF(500, 500, 5) // 1,25 megapíxeles en total
	if _, err := Inspect(src, 1); !errors.Is(err, ErrTooManyPixels) {
		t.Errorf("error = %v", err)
	}
	if _, err := Inspect(src, 2); err != nil {
		t.Error(err)
	}
}

func colors(t *testing.T, img image.Image) Colors {
	t.Helper()
	c, err := ExtractColors(testimg.PNG(img), Edit{})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestColors(t *testing.T) {
	// Más gris que rojo, y una esquina transparente que no debe contar.
	img := testimg.Solid(100, 100, color.NRGBA{120, 130, 125, 255}).(*image.NRGBA)
	for y := range 100 {
		for x := range 40 {
			img.SetNRGBA(x, y, color.NRGBA{230, 20, 20, 255})
		}
		for x := 90; x < 100; x++ {
			img.SetNRGBA(x, y, color.NRGBA{0, 0, 255, 0})
		}
	}
	c := colors(t, img)
	if c.Dominant == nil || *c.Dominant != "#78827d" {
		t.Errorf("dominant = %v", deref(c.Dominant))
	}
	if c.Vibrant == nil || *c.Vibrant != "#e61414" {
		t.Errorf("vibrant = %v", deref(c.Vibrant))
	}
	if c.Muted == nil || *c.Muted != "#78827d" {
		t.Errorf("muted = %v", deref(c.Muted))
	}
	if c.LightVibrant != nil {
		t.Errorf("lightVibrant = %v, no hay ningún color claro", *c.LightVibrant)
	}
}

func deref(s *string) string {
	if s == nil {
		return "ninguno"
	}
	return *s
}

func TestColorsOfOddImages(t *testing.T) {
	if c := colors(t, testimg.Solid(20, 20, color.NRGBA{})); c != (Colors{}) {
		t.Errorf("transparente entera: %+v", c)
	}
	white := colors(t, testimg.Solid(20, 20, color.NRGBA{0xf6, 0xf9, 0xfa, 255}))
	if white.LightVibrant != nil || white.LightMuted == nil {
		t.Errorf("casi blanco: vivo = %s, apagado = %s", deref(white.LightVibrant), deref(white.LightMuted))
	}
	if red := colors(t, testimg.Solid(20, 20, testimg.Red)); red.Vibrant == nil || red.Muted != nil {
		t.Errorf("rojo: vivo = %s, apagado = %s", deref(red.Vibrant), deref(red.Muted))
	}
	gray := image.NewGray16(image.Rect(0, 0, 20, 20)) // 16 bits y un solo canal
	for i := range gray.Pix {
		gray.Pix[i] = 0x80
	}
	if c := colors(t, gray); c.Dominant == nil || *c.Dominant != "#808080" {
		t.Errorf("gris de 16 bits: %v", deref(c.Dominant))
	}
	if _, err := ExtractColors(testimg.AnimatedGIF(20, 20, 3), Edit{}); err != nil {
		t.Error(err)
	}
}
