// Package testimg fabrica imágenes para las pruebas, para no guardar ficheros
// ajenos en el repositorio.
package testimg

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
)

// Canvas es un degradado; con alpha, la mitad izquierda es transparente.
func Canvas(w, h int, alpha bool) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{uint8(x * 255 / w), uint8(y * 255 / h), 120, 255}
			if alpha && x < w/2 {
				c.A = 0
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// Solid es una imagen de un solo color.
func Solid(w, h int, c color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

// PNG, JPEG y GIF codifican img.
func PNG(img image.Image) []byte {
	var b bytes.Buffer
	must(png.Encode(&b, img))
	return b.Bytes()
}

func JPEG(img image.Image) []byte {
	var b bytes.Buffer
	must(jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}))
	return b.Bytes()
}

func GIF(img image.Image) []byte {
	var b bytes.Buffer
	must(gif.Encode(&b, img, nil))
	return b.Bytes()
}

// AnimatedGIF tiene fotogramas de distinto color, con pausas de 100, 200, 300…
// milisegundos.
func AnimatedGIF(w, h, frames int) []byte {
	g := &gif.GIF{}
	for i := range frames {
		img := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.NRGBA{uint8(i * 40), 90, 160, 255}})
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, (i+1)*10)
	}
	var b bytes.Buffer
	must(gif.EncodeAll(&b, g))
	return b.Bytes()
}

// GPSMarker va dentro de los datos de ubicación de PhoneJPEG.
const GPSMarker = "UBICACION-SECRETA"

// PhoneJPEG imita la foto de un móvil: girada con la orientación EXIF 6 y con
// datos de ubicación.
func PhoneJPEG(img image.Image) []byte {
	le := binary.LittleEndian
	entry := func(b []byte, tag, typ uint16, count, value uint32) []byte {
		b = le.AppendUint16(b, tag)
		b = le.AppendUint16(b, typ)
		b = le.AppendUint32(b, count)
		return le.AppendUint32(b, value)
	}
	const gpsIFD = 8 + 2 + 2*12 + 4
	const text = gpsIFD + 2 + 12 + 4

	tiff := []byte("II*\x00\x08\x00\x00\x00")
	tiff = le.AppendUint16(tiff, 2)
	tiff = entry(tiff, 0x0112, 3, 1, 6)      // orientación
	tiff = entry(tiff, 0x8825, 4, 1, gpsIFD) // dónde empieza el GPS
	tiff = le.AppendUint32(tiff, 0)
	tiff = le.AppendUint16(tiff, 1)
	tiff = entry(tiff, 0x001D, 2, uint32(len(GPSMarker)+1), text)
	tiff = le.AppendUint32(tiff, 0)
	tiff = append(tiff, GPSMarker+"\x00"...)

	body := append([]byte("Exif\x00\x00"), tiff...)
	app1 := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(body)+2))
	app1 = append(app1, body...)

	data := JPEG(img)
	return append(append(append([]byte{}, data[:2]...), app1...), data[2:]...)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// Red es un rojo cualquiera.
var Red = color.NRGBA{200, 50, 50, 255}

// Clear es del todo transparente.
var Clear = color.NRGBA{}
