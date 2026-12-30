// Package config lee y valida la configuración: los tipos de imagen, de un
// JSON; las direcciones y los secretos, de variables de entorno.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Formatos en los que se puede guardar un tamaño.
const (
	WebP = "webp"
	AVIF = "avif"
	JPEG = "jpeg"
	PNG  = "png"
)

// Original es el nombre con el que se guarda el fichero subido. Ningún tamaño
// puede llamarse así: el original no se sirve.
const Original = "original"

// MaxDimension es el lado más largo que admite WebP.
const MaxDimension = 16383

const minAPIKey = 16

// La copia reducida del original lleva más calidad que los tamaños: al
// regenerarlos se vuelve a comprimir.
const originalQuality = 90

var (
	nameRe         = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	defaultQuality = map[string]int{WebP: 80, AVIF: 60, JPEG: 85}
)

// Images es el contenido del JSON.
type Images struct {
	MaxUploadMB   int             `json:"maxUploadMb"`
	MaxMegapixels int             `json:"maxMegapixels"`
	Types         map[string]Type `json:"types"`
}

// Type es una clase de imagen (avatar, portada…) con sus tamaños.
type Type struct {
	Original OriginalPolicy  `json:"original"`
	Sizes    map[string]Size `json:"sizes"`
}

// OriginalPolicy dice qué se guarda del fichero subido. En el JSON: true (todo,
// lo normal), false (nada) o un objeto con el ancho de la copia, en WebP.
type OriginalPolicy struct {
	Discard bool
	// Reduced: se guarda una copia de Width píxeles de ancho como mucho.
	Reduced bool
	Width   int
	Quality int
}

// UnmarshalJSON admite las tres formas.
func (p *OriginalPolicy) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "true":
		*p = OriginalPolicy{}
		return nil
	case "false":
		*p = OriginalPolicy{Discard: true}
		return nil
	}
	if data[0] != '{' {
		return errors.New("original: debe ser true, false o un objeto con width")
	}
	var reduced struct {
		Width   int `json:"width"`
		Quality int `json:"quality"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&reduced); err != nil {
		return fmt.Errorf("original: %w", err)
	}
	*p = OriginalPolicy{Reduced: true, Width: reduced.Width, Quality: reduced.Quality}
	return nil
}

// Size es una de las versiones que se generan. Width y Height son las medidas
// máximas; 0 es sin límite. Una imagen más pequeña no se agranda.
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	// Crop recorta lo que sobre para que tenga la proporción de Width y Height.
	Crop    bool   `json:"crop"`
	Format  string `json:"format"`
	Quality int    `json:"quality"`
	// Still deja las animaciones en su primer fotograma.
	Still bool `json:"still"`
}

// Env son los valores que cambian con cada despliegue.
type Env struct {
	Addr      string
	APIKey    string
	PublicURL string
	S3        S3
}

// S3 dice dónde se guardan las imágenes.
type S3 struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	PathStyle bool
}

// LoadImages lee el JSON de path y devuelve juntos todos los errores que tenga.
func LoadImages(path string) (*Images, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no se puede leer la configuración: %w", err)
	}
	cfg, err := ParseImages(data)
	if err != nil {
		return nil, fmt.Errorf("configuración no válida (%s):\n%w", path, err)
	}
	return cfg, nil
}

// ParseImages interpreta el JSON, completa los valores por defecto y lo valida.
func ParseImages(data []byte) (*Images, error) {
	cfg := Images{MaxUploadMB: 10, MaxMegapixels: 50}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // una errata no puede pasar desapercibida
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("el JSON no es correcto: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("el JSON no es correcto: sobra contenido al final")
	}

	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf("- "+format, args...)) }

	if cfg.MaxUploadMB < 1 || cfg.MaxUploadMB > 1024 {
		fail("maxUploadMb: debe estar entre 1 y 1024, no %d", cfg.MaxUploadMB)
	}
	if cfg.MaxMegapixels < 1 || cfg.MaxMegapixels > 1000 {
		fail("maxMegapixels: debe estar entre 1 y 1000, no %d", cfg.MaxMegapixels)
	}
	if len(cfg.Types) == 0 {
		fail("types: hace falta al menos un tipo")
	}

	for _, typeName := range slices.Sorted(maps.Keys(cfg.Types)) {
		t := cfg.Types[typeName]
		at := "types." + typeName
		if !nameRe.MatchString(typeName) {
			fail("%s: el nombre solo puede llevar minúsculas, números, - y _", at)
		}
		if len(t.Sizes) == 0 {
			fail("%s.sizes: hace falta al menos un tamaño", at)
		}
		widest := 0
		for _, sizeName := range slices.Sorted(maps.Keys(t.Sizes)) {
			s := t.Sizes[sizeName]
			at := at + ".sizes." + sizeName
			if !nameRe.MatchString(sizeName) {
				fail("%s: el nombre solo puede llevar minúsculas, números, - y _", at)
			}
			if sizeName == Original {
				fail("%s: «original» está reservado", at)
			}
			if s.Width == 0 && s.Height == 0 {
				fail("%s: hace falta width, height o los dos", at)
			}
			if s.Width < 0 || s.Width > MaxDimension {
				fail("%s.width: debe estar entre 1 y %d, no %d", at, MaxDimension, s.Width)
			}
			if s.Height < 0 || s.Height > MaxDimension {
				fail("%s.height: debe estar entre 1 y %d, no %d", at, MaxDimension, s.Height)
			}
			if s.Crop && (s.Width == 0 || s.Height == 0) {
				fail("%s.crop: para recortar hacen falta width y height", at)
			}
			if s.Format == "" {
				s.Format = WebP
			}
			switch {
			case s.Format == PNG:
				if s.Quality != 0 {
					fail("%s.quality: png no tiene calidad, quítala", at)
				}
			case defaultQuality[s.Format] == 0:
				fail("%s.format: %q no existe; usa webp, avif, jpeg o png", at, s.Format)
			case s.Quality == 0:
				s.Quality = defaultQuality[s.Format]
			case s.Quality < 1 || s.Quality > 100:
				fail("%s.quality: debe estar entre 1 y 100, no %d", at, s.Quality)
			}
			t.Sizes[sizeName] = s
			widest = max(widest, s.Width)
		}
		if t.Original.Reduced {
			at := at + ".original"
			switch {
			case t.Original.Width < 1 || t.Original.Width > MaxDimension:
				fail("%s.width: debe estar entre 1 y %d, no %d", at, MaxDimension, t.Original.Width)
			case t.Original.Width < widest:
				fail("%s.width: debe ser al menos %d, como el tamaño más ancho, no %d", at, widest, t.Original.Width)
			}
			if t.Original.Quality == 0 {
				t.Original.Quality = originalQuality
			}
			if t.Original.Quality < 1 || t.Original.Quality > 100 {
				fail("%s.quality: debe estar entre 1 y 100, no %d", at, t.Original.Quality)
			}
			cfg.Types[typeName] = t
		}
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return &cfg, nil
}

// LoadEnv lee las variables con getenv (os.Getenv, salvo en las pruebas).
func LoadEnv(getenv func(string) string) (*Env, error) {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf("- "+format, args...)) }

	required := func(name string) string {
		v := getenv(name)
		if v == "" {
			fail("%s: falta", name)
		}
		return v
	}
	optional := func(name, def string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return def
	}
	checkURL := func(name, v string) {
		if v == "" {
			return
		}
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			fail("%s: debe ser una dirección http:// o https://", name)
		}
	}

	env := &Env{
		Addr:      ":" + optional("PORT", "8080"),
		APIKey:    required("API_KEY"),
		PublicURL: strings.TrimRight(getenv("PUBLIC_URL"), "/"),
		S3: S3{
			Endpoint:  required("S3_ENDPOINT"),
			Region:    optional("S3_REGION", "us-east-1"),
			Bucket:    required("S3_BUCKET"),
			AccessKey: required("S3_ACCESS_KEY"),
			SecretKey: required("S3_SECRET_KEY"),
		},
	}

	if env.APIKey != "" && len(env.APIKey) < minAPIKey {
		fail("API_KEY: debe tener al menos %d caracteres", minAPIKey)
	}
	if p, err := strconv.Atoi(env.Addr[1:]); err != nil || p < 1 || p > 65535 {
		fail("PORT: debe ser un puerto entre 1 y 65535")
	}
	checkURL("PUBLIC_URL", env.PublicURL)
	checkURL("S3_ENDPOINT", env.S3.Endpoint)

	pathStyle, err := strconv.ParseBool(optional("S3_PATH_STYLE", "true"))
	if err != nil {
		fail("S3_PATH_STYLE: debe ser true o false")
	}
	env.S3.PathStyle = pathStyle

	if len(errs) > 0 {
		return nil, fmt.Errorf("variables de entorno no válidas:\n%w", errors.Join(errs...))
	}
	return env, nil
}
