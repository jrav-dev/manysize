package config

import (
	"strings"
	"testing"
)

func TestParseImagesDefaults(t *testing.T) {
	cfg, err := ParseImages([]byte(`{"types":{"avatar":{"sizes":{
		"small":{"width":80},
		"large":{"width":400,"format":"jpeg"},
		"hd":{"width":900,"format":"avif","quality":40},
		"flat":{"width":50,"format":"png"},
		"tall":{"height":1000},
		"banner":{"width":1920,"height":640,"crop":true}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxUploadMB != 10 || cfg.MaxMegapixels != 50 {
		t.Errorf("límites por defecto: %+v", cfg)
	}
	want := map[string]Size{
		"small":  {Width: 80, Format: WebP, Quality: 80},
		"large":  {Width: 400, Format: JPEG, Quality: 85},
		"hd":     {Width: 900, Format: AVIF, Quality: 40},
		"flat":   {Width: 50, Format: PNG},
		"tall":   {Height: 1000, Format: WebP, Quality: 80},
		"banner": {Width: 1920, Height: 640, Crop: true, Format: WebP, Quality: 80},
	}
	for name, w := range want {
		if got := cfg.Types["avatar"].Sizes[name]; got != w {
			t.Errorf("%s = %+v, se esperaba %+v", name, got, w)
		}
	}
}

func TestParseImagesOriginal(t *testing.T) {
	for value, want := range map[string]OriginalPolicy{
		``:                                       {},
		`"original":true,`:                       {},
		`"original":false,`:                      {Discard: true},
		`"original":{"width":100},`:              {Reduced: true, Width: 100, Quality: 90},
		`"original":{"width":200,"quality":75},`: {Reduced: true, Width: 200, Quality: 75},
	} {
		cfg, err := ParseImages([]byte(`{"types":{"a":{` + value + `"sizes":{"s":{"width":100}}}}}`))
		if err != nil {
			t.Errorf("%s: %v", value, err)
		} else if got := cfg.Types["a"].Original; got != want {
			t.Errorf("%s = %+v, se esperaba %+v", value, got, want)
		}
	}
}

func TestParseImagesErrors(t *testing.T) {
	size := func(s string) string { return `{"types":{"a":{"sizes":{"s":` + s + `}}}}` }
	tests := map[string]struct{ json, want string }{
		"json roto":            {`{`, "el JSON no es correcto"},
		"contenido de más":     {size(`{"width":1}`) + `{}`, "sobra contenido"},
		"campo desconocido":    {size(`{"widht":1}`), "widht"},
		"sin tipos":            {`{}`, "types: hace falta"},
		"sin tamaños":          {`{"types":{"a":{}}}`, "types.a.sizes: hace falta"},
		"tipo con barra":       {`{"types":{"a/b":{"sizes":{"s":{"width":1}}}}}`, "types.a/b: el nombre"},
		"tamaño con mayúscula": {`{"types":{"a":{"sizes":{"S":{"width":1}}}}}`, "types.a.sizes.S: el nombre"},
		"original reservado":   {`{"types":{"a":{"sizes":{"original":{"width":1}}}}}`, "reservado"},
		"sin ancho":            {size(`{}`), "types.a.sizes.s: hace falta width, height"},
		"ancho excesivo":       {size(`{"width":16384}`), "types.a.sizes.s.width"},
		"ancho negativo":       {size(`{"width":-1}`), "types.a.sizes.s.width"},
		"alto excesivo":        {size(`{"height":16384}`), "types.a.sizes.s.height"},
		"recorte sin alto":     {size(`{"width":10,"crop":true}`), "types.a.sizes.s.crop"},
		"formato":              {size(`{"width":1,"format":"bmp"}`), `"bmp" no existe`},
		"calidad":              {size(`{"width":1,"quality":101}`), "types.a.sizes.s.quality"},
		"calidad en png":       {size(`{"width":1,"format":"png","quality":5}`), "png no tiene calidad"},
		"peso":                 {`{"maxUploadMb":0,"types":{"a":{"sizes":{"s":{"width":1}}}}}`, "maxUploadMb"},
		"original raro":        {`{"types":{"a":{"original":"no","sizes":{"s":{"width":100}}}}}`, "original: debe ser"},
		"original nulo":        {`{"types":{"a":{"original":null,"sizes":{"s":{"width":100}}}}}`, "original: debe ser"},
		"original con errata":  {`{"types":{"a":{"original":{"widht":200},"sizes":{"s":{"width":100}}}}}`, "widht"},
		"original sin ancho":   {`{"types":{"a":{"original":{},"sizes":{"s":{"width":100}}}}}`, "types.a.original.width"},
		"original estrecho":    {`{"types":{"a":{"original":{"width":99},"sizes":{"s":{"width":100}}}}}`, "al menos 100"},
		"calidad del original": {`{"types":{"a":{"original":{"width":200,"quality":101},"sizes":{"s":{"width":100}}}}}`, "types.a.original.quality"},
		"píxeles":              {`{"maxMegapixels":-1,"types":{"a":{"sizes":{"s":{"width":1}}}}}`, "maxMegapixels"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ParseImages([]byte(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, se esperaba %q", err, tt.want)
			}
		})
	}
}

func TestParseImagesReportsEverything(t *testing.T) {
	_, err := ParseImages([]byte(`{"maxUploadMb":0,"types":{"a":{"sizes":{"s":{"width":-1,"format":"x"}}}}}`))
	if err == nil {
		t.Fatal("se esperaba un error")
	}
	for _, want := range []string{"maxUploadMb", "s.width", "s.format"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("falta %q en:\n%v", want, err)
		}
	}
}

func validEnv() map[string]string {
	return map[string]string{
		"API_KEY": "una-clave-de-prueba", "S3_ENDPOINT": "http://s3:7070", "S3_BUCKET": "b",
		"S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "s", "PUBLIC_URL": "https://img.example.com/",
	}
}

func TestLoadEnv(t *testing.T) {
	vars := validEnv()
	env, err := LoadEnv(func(k string) string { return vars[k] })
	if err != nil {
		t.Fatal(err)
	}
	if env.Addr != ":8080" || env.S3.Region != "us-east-1" || !env.S3.PathStyle {
		t.Errorf("valores por defecto: %+v", env)
	}
	if env.PublicURL != "https://img.example.com" {
		t.Errorf("PublicURL = %q", env.PublicURL)
	}
}

func TestLoadEnvErrors(t *testing.T) {
	tests := []struct{ name, value, want string }{
		{"API_KEY", "", "API_KEY: falta"},
		{"API_KEY", "corta", "API_KEY: debe tener"},
		{"S3_BUCKET", "", "S3_BUCKET: falta"},
		{"S3_ENDPOINT", "s3:7070", "S3_ENDPOINT: debe ser"},
		{"PORT", "abc", "PORT: debe ser"},
		{"S3_PATH_STYLE", "quizá", "S3_PATH_STYLE: debe ser"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			vars := validEnv()
			vars[tt.name] = tt.value
			_, err := LoadEnv(func(k string) string { return vars[k] })
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, se esperaba %q", err, tt.want)
			}
			if tt.name == "API_KEY" && tt.value != "" && strings.Contains(err.Error(), tt.value) {
				t.Error("el error enseña la clave")
			}
		})
	}
}
