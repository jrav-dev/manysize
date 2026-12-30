package imaging

import (
	"fmt"
	"slices"

	"github.com/davidbyttow/govips/v2/vips"

	"github.com/jrav-dev/manysize/internal/config"
)

// Colors son los colores principales de una imagen, en #rrggbb. Dominant es el
// más abundante; el resto sigue los papeles de Android Palette. Uno vacío
// indica que la imagen no tiene ningún color así.
type Colors struct {
	Dominant     *string `json:"dominant"`
	Vibrant      *string `json:"vibrant"`
	DarkVibrant  *string `json:"darkVibrant"`
	LightVibrant *string `json:"lightVibrant"`
	Muted        *string `json:"muted"`
	DarkMuted    *string `json:"darkMuted"`
	LightMuted   *string `json:"lightMuted"`
}

// Para sacar los colores basta una miniatura.
const colorSample = 100

// Colores distintos, de más a menos abundantes, que se tienen en cuenta.
const maxSwatches = 48

const (
	saturationWeight = 0.24
	lightnessWeight  = 0.52
	countWeight      = 0.24
)

type swatch struct {
	r, g, b float64 // de 0 a 255
	count   float64
	s, l    float64 // saturación y luminosidad, de 0 a 1
	used    bool
}

func (s *swatch) hex() *string {
	v := fmt.Sprintf("#%02x%02x%02x", int(s.r+0.5), int(s.g+0.5), int(s.b+0.5))
	return &v
}

// ExtractColors saca los colores principales de la imagen retocada. De una
// animación, los del primer fotograma.
func ExtractColors(data []byte, edit Edit) (Colors, error) {
	img, err := render(data, config.Size{Width: colorSample, Height: colorSample}, edit, false)
	if err != nil {
		return Colors{}, err
	}
	defer img.Close()
	if !img.HasAlpha() {
		if err := img.AddAlpha(); err != nil {
			return Colors{}, corrupt(err)
		}
	}
	if err := img.Cast(vips.BandFormatUchar); err != nil {
		return Colors{}, corrupt(err)
	}
	pixels, err := img.ToBytes()
	if err != nil {
		return Colors{}, corrupt(err)
	}
	return pickColors(quantize(pixels)), nil
}

// quantize agrupa los píxeles RGBA en 4096 colores (16 niveles por canal). Los
// transparentes no cuentan: en un logo son el fondo.
func quantize(pixels []byte) []swatch {
	var buckets [4096]swatch
	for i := 0; i+4 <= len(pixels); i += 4 {
		r, g, b, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
		if a < 128 {
			continue
		}
		s := &buckets[int(r>>4)<<8|int(g>>4)<<4|int(b>>4)]
		s.r += float64(r)
		s.g += float64(g)
		s.b += float64(b)
		s.count++
	}

	var swatches []swatch
	for _, s := range buckets {
		if s.count == 0 {
			continue
		}
		s.r, s.g, s.b = s.r/s.count, s.g/s.count, s.b/s.count
		hi, lo := max(s.r, s.g, s.b)/255, min(s.r, s.g, s.b)/255
		s.l = (hi + lo) / 2
		if hi > lo {
			if s.l > 0.5 {
				s.s = (hi - lo) / (2 - hi - lo)
			} else {
				s.s = (hi - lo) / (hi + lo)
			}
		}
		swatches = append(swatches, s)
	}
	slices.SortStableFunc(swatches, func(a, b swatch) int { return int(b.count - a.count) })
	return swatches[:min(len(swatches), maxSwatches)]
}

func pickColors(swatches []swatch) Colors {
	var c Colors
	if len(swatches) == 0 {
		return c
	}
	c.Dominant = swatches[0].hex()
	most := swatches[0].count

	for _, role := range []struct {
		dst                **string
		minL, maxL, idealL float64
		vivid              bool
	}{
		{&c.Vibrant, 0.3, 0.7, 0.5, true},
		{&c.DarkVibrant, 0, 0.45, 0.26, true},
		{&c.LightVibrant, 0.55, 1, 0.74, true},
		{&c.Muted, 0.3, 0.7, 0.5, false},
		{&c.DarkMuted, 0, 0.45, 0.26, false},
		{&c.LightMuted, 0.55, 1, 0.74, false},
	} {
		// Un casi blanco no es un color vivo, ni un rojo puro uno apagado.
		minS, maxS, idealS := 0.0, 0.4, 0.3
		if role.vivid {
			minS, maxS, idealS = 0.35, 1, 1
		}
		var best *swatch
		bestScore := -1.0
		for i := range swatches {
			s := &swatches[i]
			if s.used || s.l < role.minL || s.l > role.maxL || s.s < minS || s.s > maxS {
				continue
			}
			score := saturationWeight*(1-abs(s.s-idealS)) +
				lightnessWeight*(1-abs(s.l-role.idealL)) +
				countWeight*s.count/most
			if score > bestScore {
				best, bestScore = s, score
			}
		}
		if best != nil {
			best.used = true
			*role.dst = best.hex()
		}
	}
	return c
}

func abs(v float64) float64 { return max(v, -v) }
