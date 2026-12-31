// Package imaging comprueba las imágenes que llegan y genera sus tamaños con
// libvips.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"strings"

	"github.com/davidbyttow/govips/v2/vips"

	"github.com/jrav-dev/manysize/internal/config"
)

var (
	// ErrUnsupported: no es una imagen, o es de un formato que no se admite.
	ErrUnsupported = errors.New("formato de imagen no admitido")
	// ErrCorrupt: parece una imagen, pero no se puede leer entera.
	ErrCorrupt = errors.New("la imagen está dañada")
	// ErrTooManyPixels: supera maxMegapixels.
	ErrTooManyPixels = errors.New("la imagen tiene demasiados píxeles")
)

// Formatos de entrada. Lista cerrada a propósito: libvips abre también SVG,
// PDF y otros que pueden leer ficheros o gastar recursos sin medida.
var accepted = map[vips.ImageType]string{
	vips.ImageTypeJPEG: "image/jpeg",
	vips.ImageTypePNG:  "image/png",
	vips.ImageTypeWEBP: "image/webp",
	vips.ImageTypeGIF:  "image/gif",
	vips.ImageTypeAVIF: "image/avif",
}

// Info describe una imagen subida, con las medidas tal y como se ve.
type Info struct {
	ContentType string
	Width       int
	Height      int
	Animated    bool
}

// Output es un tamaño ya generado.
type Output struct {
	Data   []byte
	Width  int
	Height int
}

// Startup prepara libvips. Se llama una sola vez por proceso.
func Startup() error {
	vips.LoggingSettings(nil, vips.LogLevelError)
	// Un hilo por imagen: el reparto entre núcleos lo hace el servidor, que
	// limita cuántas se procesan a la vez. Sin caché: cada imagen se ve una vez.
	return vips.Startup(&vips.Config{ConcurrencyLevel: 1})
}

// CheckFormats comprueba, con una imagen mínima, que se pueden generar todos los
// tamaños. A libvips le puede faltar un codificador (AVIF va aparte), y es mejor
// saberlo al arrancar que en la primera subida.
func CheckFormats(cfg *config.Images) error {
	var sample bytes.Buffer
	if err := png.Encode(&sample, image.NewGray(image.Rect(0, 0, 16, 16))); err != nil {
		return err
	}
	for typeName, t := range cfg.Types {
		for sizeName, size := range t.Sizes {
			if _, err := Resize(sample.Bytes(), size, Edit{}); err != nil {
				return fmt.Errorf("types.%s.sizes.%s: no se puede generar %s: %s", typeName, sizeName, size.Format, firstLine(err))
			}
		}
	}
	return nil
}

// Shutdown libera libvips.
func Shutdown() { vips.Shutdown() }

// Inspect lee solo la cabecera y rechaza lo que no se deba procesar.
func Inspect(data []byte, maxMegapixels int) (Info, error) {
	contentType, ok := accepted[vips.DetermineImageType(data)]
	if !ok {
		return Info{}, ErrUnsupported
	}

	img, err := vips.NewImageFromBuffer(data)
	if err != nil {
		return Info{}, corrupt(err)
	}
	defer img.Close()

	w, h := img.Width(), img.Height()
	frames := 1
	if canAnimate(data) {
		frames = max(1, img.Pages())
	}
	// Cada fotograma cuenta: una animación pequeña pero larga también cuesta.
	if int64(w)*int64(h)*int64(frames) > int64(maxMegapixels)*1_000_000 {
		return Info{}, ErrTooManyPixels
	}
	// Orientaciones EXIF 5 a 8: la foto se ve girada un cuarto de vuelta.
	if img.Orientation() >= 5 {
		w, h = h, w
	}
	return Info{ContentType: contentType, Width: w, Height: h, Animated: frames > 1}, nil
}

// dimensions lee de la cabecera las medidas de una imagen, tal y como se ve.
func dimensions(data []byte) (int, int, error) {
	img, err := vips.NewImageFromBuffer(data)
	if err != nil {
		return 0, 0, corrupt(err)
	}
	defer img.Close()
	w, h := img.Width(), img.PageHeight()
	// Orientaciones EXIF 5 a 8: la foto se ve girada un cuarto de vuelta.
	if img.Orientation() >= 5 {
		w, h = h, w
	}
	return w, h, nil
}

// Resize genera un tamaño: endereza la imagen, le aplica los retoques, la pasa a
// sRGB, la reduce sin agrandarla nunca y quita los metadatos, incluida la
// ubicación. Las animaciones solo se mantienen en WebP; en lo demás queda el
// primer fotograma.
func Resize(data []byte, size config.Size, edit Edit) (Output, error) {
	animated := size.Format == config.WebP && !size.Still && canAnimate(data)
	img, err := render(data, size, edit, animated)
	if err != nil {
		return Output{}, err
	}
	defer img.Close()

	out, err := export(img, size)
	if err != nil {
		// libvips trabaja al exportar: aquí salen los datos cortados o rotos.
		return Output{}, corrupt(err)
	}
	height := img.Height()
	if animated {
		height = img.GetPageHeight() // los fotogramas van uno debajo de otro
	}
	return Output{Data: out, Width: img.Width(), Height: height}, nil
}

// canAnimate dice si el formato admite animación. Los demás también pueden traer
// varias imágenes, pero no son fotogramas.
func canAnimate(data []byte) bool {
	t := vips.DetermineImageType(data)
	return t == vips.ImageTypeGIF || t == vips.ImageTypeWEBP
}

// load abre la imagen ya reducida, derecha y en sRGB. Con allFrames trae la
// animación entera. Hay que cerrarla.
func load(data []byte, width, height int, allFrames bool) (*vips.ImageRef, error) {
	params := vips.NewImportParams()
	params.FailOnError.Set(true) // una subida cortada es un error, no media foto
	if allFrames {
		params.NumPages.Set(-1)
	}
	img, err := vips.LoadThumbnailFromBuffer(data, width, height, vips.InterestingNone, vips.SizeDown, params)
	if err != nil {
		return nil, corrupt(err)
	}

	// Sin esto, al quitar el perfil de color cambiarían los colores de las
	// fotos en P3 o CMYK.
	if img.HasICCProfile() {
		// El que trae libvips. Los de govips son ficheros que escribe en /tmp, y
		// fallaría en un contenedor de solo lectura.
		err = img.TransformICCProfileWithFallback("srgb", "srgb")
	}
	if err == nil && img.Interpretation() != vips.InterpretationSRGB {
		err = img.ToColorSpace(vips.InterpretationSRGB)
	}
	if err != nil {
		img.Close()
		return nil, corrupt(err)
	}
	return img, nil
}

func corrupt(err error) error {
	// No es culpa de la imagen: el servidor no puede leer o escribir un fichero.
	if _, ok := errors.AsType[*fs.PathError](err); ok {
		return err
	}
	return fmt.Errorf("%w: %s", ErrCorrupt, firstLine(err))
}

// firstLine quita la traza que govips añade a sus errores.
func firstLine(err error) string {
	line, _, _ := strings.Cut(err.Error(), "\n")
	return line
}

func export(img *vips.ImageRef, size config.Size) (data []byte, err error) {
	switch size.Format {
	case config.WebP:
		data, _, err = img.ExportWebp(&vips.WebpExportParams{
			Quality: size.Quality, ReductionEffort: 4, Keep: vips.ForeignKeepNone,
		})
	case config.AVIF:
		data, _, err = img.ExportAvif(&vips.AvifExportParams{
			Quality: size.Quality, Bitdepth: 8, Effort: 4, Keep: vips.ForeignKeepNone,
		})
	case config.PNG:
		data, _, err = img.ExportPng(&vips.PngExportParams{
			Compression: 6, Keep: vips.ForeignKeepNone,
		})
	case config.JPEG:
		// JPEG no tiene transparencia: se pone fondo blanco, no negro.
		if img.HasAlpha() {
			if err := img.Flatten(&vips.Color{R: 255, G: 255, B: 255}); err != nil {
				return nil, err
			}
		}
		data, _, err = img.ExportJpeg(&vips.JpegExportParams{
			Quality: size.Quality, Interlace: true, OptimizeCoding: true, Keep: vips.ForeignKeepNone,
		})
	default:
		err = fmt.Errorf("formato desconocido: %q", size.Format)
	}
	return data, err
}
