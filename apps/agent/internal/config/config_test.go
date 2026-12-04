package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestValidate cubre las reglas acordadas en la Fase 1 (Task 05).
func TestValidate(t *testing.T) {
	base := *DefaultConfig()
	base.DirectoryToWatch = `C:\watch`
	base.CompletedDirectory = `C:\done`
	base.ErrorDirectory = `C:\err`

	if err := base.Validate(); err != nil {
		t.Fatalf("config válida dio error: %v", err)
	}

	cases := []struct {
		name string
		mut  func(*Config)
		want string
	}{
		{"carpeta vacía", func(c *Config) { c.DirectoryToWatch = " " }, "monitorear"}, {
			"carpetas repetidas watch/done",
			func(c *Config) { c.CompletedDirectory = c.DirectoryToWatch },
			"distinta de la de completados",
		}, {
			"carpetas repetidas watch/err",
			func(c *Config) { c.ErrorDirectory = c.DirectoryToWatch },
			"distinta de la de errores",
		}, {
			"carpetas repetidas done/err",
			func(c *Config) { c.ErrorDirectory = c.CompletedDirectory },
			"distinta de la de errores",
		}, {
			"endpoint sin scheme",
			func(c *Config) { c.UploadEndpoint = "api.quintatimer.cl/x" },
			"https://servidor/ruta",
		}, {
			"endpoint http remoto",
			func(c *Config) { c.UploadEndpoint = "http://api.quintatimer.cl/x" },
			"exige https",
		}, {
			"endpoint http localhost permitido",
			func(c *Config) { c.UploadEndpoint = "http://localhost:8080/upload" },
			"",
		}, {
			"intervalo corto",
			func(c *Config) { c.CheckIntervalSeconds = 1 },
			"intervalo de revisión",
		}, {
			"intervalo largo",
			func(c *Config) { c.CheckIntervalSeconds = 99999 },
			"intervalo de revisión",
		}, {
			"timeout cero",
			func(c *Config) { c.HTTPTimeoutSeconds = 0 },
			"tiempo de espera HTTP",
		}, {
			"max retries negativo",
			func(c *Config) { c.MaxRetries = -1 },
			"reintentos",
		}, {
			"retry delay grande",
			func(c *Config) { c.RetryDelaySeconds = 7200 },
			"espera entre reintentos",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.mut(&c)
			err := c.Validate()
			if tc.want == "" {
				if err != nil {
					t.Fatalf("esperaba válida, obtuve: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("esperaba error conteniendo %q, obtuve nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, no contiene %q", err, tc.want)
			}
		})
	}

	// Varios errores juntos se acumulan en un solo mensaje.
	t.Run("acumula errores", func(t *testing.T) {
		c := base
		c.DirectoryToWatch = ""
		c.UploadEndpoint = "nope"
		c.CheckIntervalSeconds = 1
		err := c.Validate()
		if err == nil {
			t.Fatal("esperaba error")
		}
		for _, part := range []string{"monitorear", "https://servidor/ruta", "intervalo de revisión"} {
			if !strings.Contains(err.Error(), part) {
				t.Fatalf("error = %q, falta %q", err, part)
			}
		}
	})
}

func TestSaveAndLoadDocumentaciónCompat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config", "config.json")

	want := DefaultConfig()
	want.DirectoryToWatch = `C:\watch`
	want.CompletedDirectory = `C:\done`
	want.ErrorDirectory = `C:\err`

	if err := want.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if *got != *want {
		t.Fatalf("roundtrip: got %+v want %+v", *got, *want)
	}

	// El archivo guardado debe quedar con contenido legible.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("el archivo quedó vacío")
	}
}

func TestIncrementalEndpoint(t *testing.T) {
	cases := map[string]string{
		"https://api.quintatimer.cl/api/events/upload":  "https://api.quintatimer.cl/api/events/upload-incremental",
		"https://api.quintatimer.cl/api/events/upload/": "https://api.quintatimer.cl/api/events/upload-incremental",
		"http://localhost:8080/api/events":              "http://localhost:8080/api/events/upload-incremental",
	}
	for in, want := range cases {
		c := &Config{UploadEndpoint: in}
		if got := c.IncrementalEndpoint(); got != want {
			t.Errorf("%s → %s, esperado %s", in, got, want)
		}
	}
}

func TestIncrementalUploadDefaultsToFalse(t *testing.T) {
	if DefaultConfig().IncrementalUpload {
		t.Error("la carga incremental debe estar desactivada por defecto")
	}
}
