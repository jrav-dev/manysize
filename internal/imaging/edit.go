package imaging

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"

	"github.com/davidbyttow/govips/v2/vips"

	"github.com/jrav-dev/manysize/internal/config"
)

// Edit son los retoques de una imagen. Se aplican al generar cada tamaño; el
// original no se toca. Primero se gira y después se recorta.
//
// Las medidas van de 0 a 1, no en píxeles: así valen también para una copia
// reducida del original.
type Edit struct {
	// Rotate son los grados, en el sentido de las agujas del reloj.
	Rotate float64 `json:"rotate,omitempty"`
	// Crop es la parte que se queda, medida sobre la imagen ya girada.
	Crop *Area `json:"crop,omitempty"`
	// Focus es el punto que no se debe perder en los tamaños que recortan,
	// medido sobre lo que queda tras Rotate y Crop. Sin él, el centro.
	Focus *Point `json:"focus,omitempty"`
}

// Area es un rectángulo.
type Area struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Point es un punto.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Los editores calculan con decimales: 0,3 + 0,7 puede pasar de 1 por muy poco.
const slack = 1e-6

const (
	// maxCoord es la medida más grande que admite libvips.
	maxCoord = 10_000_000
	// edge son los píxeles que se añaden alrededor antes de girar.
	edge = 2
)

// ParseEdit lee los retoques de un JSON y los valida.
func ParseEdit(data []byte) (Edit, error) {
	var e Edit
	if data = bytes.TrimSpace(data); len(data) == 0 || data[0] != '{' {
		return e, errors.New("debe ser un objeto JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return Edit{}, errors.New("el JSON no es correcto o lleva un campo que no existe")
	}
	if _, err := dec.Token(); err != io.EOF {
		return Edit{}, errors.New("sobra contenido al final")
	}
	if e.Rotate < -360 || e.Rotate > 360 {
		return Edit{}, errors.New("rotate debe estar entre -360 y 360")
	}
	if c := e.Crop; c != nil && (c.X < 0 || c.Y < 0 || c.Width <= 0 || c.Height <= 0 ||
		c.X+c.Width > 1+slack || c.Y+c.Height > 1+slack) {
		return Edit{}, errors.New("crop debe quedar dentro de la imagen, con medidas de 0 a 1")
	}
	if f := e.Focus; f != nil && (f.X < 0 || f.X > 1 || f.Y < 0 || f.Y > 1) {
		return Edit{}, errors.New("focus debe llevar x e y de 0 a 1")
	}
	return e, nil
}

// IsZero dice si no hay ningún retoque.
func (e Edit) IsZero() bool { return e == Edit{} }

// String es el JSON con el que se guarda, o nada si no hay retoques.
func (e Edit) String() string {
	if e.IsZero() {
		return ""
	}
	data, _ := json.Marshal(e) // solo lleva números: no puede fallar
	return string(data)
}

// Apply devuelve info con las medidas que tiene la imagen ya retocada.
func (e Edit) Apply(info Info) Info {
	r := e.region(info.Width, info.Height)
	info.Width, info.Height = r.pixels()
	return info
}

// region es la parte de la imagen girada que se usa, en píxeles del original.
type region struct {
	// Medidas de la imagen entera después de girarla.
	fullW, fullH float64
	// Centro y medidas de la parte que se usa.
	cx, cy, w, h float64
	// corners: hay esquinas vacías a la vista.
	corners bool
}

func (r region) pixels() (int, int) {
	return max(1, int(math.Round(r.w))), max(1, int(math.Round(r.h)))
}

// quarters son los cuartos de vuelta de e.Rotate, de 0 a 3, si son exactos.
func (e Edit) quarters() (int, bool) {
	q := e.Rotate / 90
	return (int(q)%4 + 4) % 4, q == math.Trunc(q)
}

func (e Edit) region(width, height int) region {
	w, h := float64(width), float64(height)
	quarters, exact := e.quarters()
	sin, cos := math.Sincos(e.Rotate * math.Pi / 180)
	if exact {
		sin, cos = float64(quarters%2), float64(1-quarters%2)
	}
	absSin, absCos := math.Abs(sin), math.Abs(cos)

	r := region{fullW: w*absCos + h*absSin, fullH: w*absSin + h*absCos}
	r.cx, r.cy, r.w, r.h = r.fullW/2, r.fullH/2, r.fullW, r.fullH
	switch {
	case e.Crop != nil:
		r.w, r.h = e.Crop.Width*r.fullW, e.Crop.Height*r.fullH
		r.cx, r.cy = e.Crop.X*r.fullW+r.w/2, e.Crop.Y*r.fullH+r.h/2
		if !exact {
			// Se deshace el giro de cada esquina: si cae fuera, ahí no hay imagen.
			for _, c := range [4][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				dx, dy := r.cx+c[0]*r.w/2-r.fullW/2, r.cy+c[1]*r.h/2-r.fullH/2
				x, y := dx*cos+dy*sin, dy*cos-dx*sin
				if math.Abs(x) > w/2+1 || math.Abs(y) > h/2+1 {
					r.corners = true
				}
			}
		}
	case !exact:
		r.w, r.h = inscribed(w, h, absSin, absCos)
	}
	return r
}

// inscribed es el rectángulo recto más grande que cabe en uno de w × h girado:
// así, al enderezar una foto, no quedan esquinas vacías.
func inscribed(w, h, sin, cos float64) (float64, float64) {
	long, short := max(w, h), min(w, h)
	if short <= 2*sin*cos*long || math.Abs(sin-cos) < 1e-9 {
		// Solo tocan dos esquinas, en los lados largos.
		half := short / 2
		if w >= h {
			return half / sin, half / cos
		}
		return half / cos, half / sin
	}
	d := cos*cos - sin*sin
	return (w*cos - h*sin) / d, (h*cos - w*sin) / d
}

// plan dice qué parte de la imagen se usa para un tamaño, cuánto se reduce y
// qué medidas salen.
type plan struct {
	region
	scale         float64
	width, height int
}

func (e Edit) plan(width, height int, size config.Size) plan {
	r := e.region(width, height)
	if size.Crop {
		// Se queda con el trozo más grande que tenga la proporción pedida, lo más
		// centrado que se pueda en el punto importante.
		w, h, focus := r.w, r.h, Point{0.5, 0.5}
		if e.Focus != nil {
			focus = *e.Focus
		}
		ratio := float64(size.Width) / float64(size.Height)
		if w/h > ratio {
			r.w = h * ratio
		} else {
			r.h = w / ratio
		}
		r.cx += clamp((focus.X-0.5)*w, (w-r.w)/2)
		r.cy += clamp((focus.Y-0.5)*h, (h-r.h)/2)
	}
	maxW, maxH := float64(limit(size.Width)), float64(limit(size.Height))
	p := plan{region: r, scale: min(1, maxW/r.w, maxH/r.h)}
	r.w, r.h = r.w*p.scale, r.h*p.scale
	p.width, p.height = r.pixels()
	return p
}

// Needs dice cuánto se puede reducir una imagen (de 0 a 1) sin quedarse corta
// para generar size con estos retoques.
func (e Edit) Needs(info Info, size config.Size) float64 {
	return e.plan(info.Width, info.Height, size).scale
}

func clamp(v, limit float64) float64 { return max(-limit, min(limit, v)) }

// limit es la medida máxima; sin ella manda el tope de WebP.
func limit(v int) int {
	if v == 0 {
		return config.MaxDimension
	}
	return v
}

// render abre la imagen con los retoques puestos y las medidas de size. Hay que
// cerrarla.
func render(data []byte, size config.Size, e Edit, allFrames bool) (*vips.ImageRef, error) {
	// Sin nada que recortar ni girar, libvips lo hace todo en un paso.
	if !size.Crop && e.Rotate == 0 && e.Crop == nil {
		return load(data, limit(size.Width), limit(size.Height), allFrames)
	}

	w, h, err := dimensions(data)
	if err != nil {
		return nil, err
	}
	p := e.plan(w, h, size)
	// Se abre ya reducida, por si acaso un píxel de más, y luego se corta justo.
	img, err := load(data, int(math.Ceil(float64(w)*p.scale)), maxCoord, allFrames)
	if err != nil {
		return nil, err
	}
	defer img.Close()
	out, err := cut(img, e, p, float64(img.Width())/float64(w))
	if err != nil {
		return nil, corrupt(err)
	}
	return out, nil
}

// cut gira y recorta img, que ya viene reducida a scale.
func cut(img *vips.ImageRef, e Edit, p plan, scale float64) (*vips.ImageRef, error) {
	extract := func(img *vips.ImageRef) error {
		fullW, fullH := img.Width(), img.PageHeight()
		w, h := min(p.width, fullW), min(p.height, fullH)
		// Se mide desde el centro, que es lo único que no se mueve al girar.
		left := math.Round(float64(fullW-w)/2 + (p.cx-p.fullW/2)*scale)
		top := math.Round(float64(fullH-h)/2 + (p.cy-p.fullH/2)*scale)
		return img.ExtractArea(max(0, min(int(left), fullW-w)), max(0, min(int(top), fullH-h)), w, h)
	}

	quarters, exact := e.quarters()
	if exact {
		out, err := img.Copy()
		if err != nil {
			return nil, err
		}
		angles := [4]vips.Angle{vips.Angle0, vips.Angle90, vips.Angle180, vips.Angle270}
		if quarters != 0 {
			err = out.Rotate(angles[quarters])
		}
		if err == nil {
			err = extract(out)
		}
		if err != nil {
			out.Close()
			return nil, err
		}
		return out, nil
	}

	// Donde quedan esquinas vacías a la vista tiene que haber transparencia.
	if p.corners {
		if err := img.AddAlpha(); err != nil {
			return nil, err
		}
	}
	if err := img.Cast(vips.BandFormatUchar); err != nil {
		return nil, err
	}
	// Girar necesita la imagen entera en memoria: al abrirla, libvips solo la
	// lee de arriba abajo. Los fotogramas van uno debajo de otro y se giran por
	// separado.
	pixels, err := img.ToBytes()
	if err != nil {
		return nil, err
	}
	width, height, bands := img.Width(), img.PageHeight(), img.Bands()
	frame := width * height * bands
	var frames []*vips.ImageRef
	defer func() {
		for _, f := range frames {
			f.Close()
		}
	}()
	for start := 0; start+frame <= len(pixels); start += frame {
		f, err := vips.NewImageFromMemory(pixels[start:start+frame], width, height, bands, vips.BandFormatUchar, vips.InterpretationSRGB)
		if err != nil {
			return nil, err
		}
		frames = append(frames, f)
		if !p.corners {
			// Se alargan los bordes para que el giro no los mezcle con el fondo.
			if err := f.Embed(edge, edge, width+2*edge, height+2*edge, vips.ExtendCopy); err != nil {
				return nil, err
			}
		}
		if err := f.Similarity(1, e.Rotate, &vips.ColorRGBA{R: 255, G: 255, B: 255}, 0, 0, 0, 0); err != nil {
			return nil, err
		}
		if err := extract(f); err != nil {
			return nil, err
		}
	}
	out, err := frames[0].Copy()
	if err != nil || len(frames) == 1 {
		return out, err
	}
	delay, err := img.PageDelay()
	pageHeight := out.Height()
	if err == nil {
		err = out.ArrayJoin(frames[1:], 1)
	}
	if err == nil {
		err = out.SetPageHeight(pageHeight)
	}
	if err == nil {
		err = out.SetPages(len(frames))
	}
	if err == nil {
		err = out.SetPageDelay(delay)
	}
	if err == nil {
		err = out.SetLoop(img.Loop())
	}
	if err != nil {
		out.Close()
		return nil, err
	}
	return out, nil
}
