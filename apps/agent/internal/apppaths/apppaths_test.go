package apppaths

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewUUIDV4(t *testing.T) {
	id, err := NewUUIDV4()
	if err != nil {
		t.Fatalf("NewUUIDV4() error = %v", err)
	}
	if !uuidRe.MatchString(id) {
		t.Fatalf("NewUUIDV4() = %q, no es un UUID v4 válido", id)
	}
	other, err := NewUUIDV4()
	if err != nil {
		t.Fatalf("NewUUIDV4() #2 error = %v", err)
	}
	if id == other {
		t.Fatalf("NewUUIDV4() devolvió el mismo UUID dos veces: %q", id)
	}
}

func TestLoadOrCreateInstallID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "installation_id")

	id, err := LoadOrCreateInstallID(path)
	if err != nil {
		t.Fatalf("LoadOrCreateInstallID() error = %v", err)
	}
	if !uuidRe.MatchString(id) {
		t.Fatalf("id = %q no es un UUID v4", id)
	}

	again, err := LoadOrCreateInstallID(path)
	if err != nil {
		t.Fatalf("LoadOrCreateInstallID() #2 error = %v", err)
	}
	if again != id {
		t.Fatalf("id no es estable: first=%q second=%q", id, again)
	}
}

func TestMigrateLegacy(t *testing.T) {
	exeDir := t.TempDir()
	// En Windows DataDir = %ProgramData%\QuintaTimer\Uploader; en el resto de
	// plataformas DataDir = exeDir. Configuramos ProgramData dentro del temp
	// para que la prueba sea determinista en cualquier SO.
	t.Setenv("ProgramData", filepath.Join(exeDir, "pd"))

	legacyCfg := filepath.Join(exeDir, "config", "config.json")
	legacyState := filepath.Join(exeDir, "state.json")
	if err := os.MkdirAll(filepath.Dir(legacyCfg), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyCfg, []byte(`{"upload_endpoint":"http://legacy"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyState, []byte(`{"files":{}}`), 0644); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacy(exeDir); err != nil {
		t.Fatalf("MigrateLegacy() error = %v", err)
	}

	cfg, err := os.ReadFile(ConfigPath(exeDir))
	if err != nil {
		t.Fatalf("config no migrado: %v", err)
	}
	if string(cfg) != `{"upload_endpoint":"http://legacy"}` {
		t.Fatalf("config migrado incorrecto: %s", cfg)
	}
	st, err := os.ReadFile(StatePath(exeDir))
	if err != nil {
		t.Fatalf("state no migrado: %v", err)
	}
	if string(st) != `{"files":{}}` {
		t.Fatalf("state migrado incorrecto: %s", st)
	}

	// Idempotente y no pisa la versión nueva existente.
	if err := os.WriteFile(ConfigPath(exeDir), []byte(`{"upload_endpoint":"http://nuevo"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := MigrateLegacy(exeDir); err != nil {
		t.Fatalf("MigrateLegacy() #2 error = %v", err)
	}
	cfg2, err := os.ReadFile(ConfigPath(exeDir))
	if err != nil {
		t.Fatal(err)
	}
	if string(cfg2) != `{"upload_endpoint":"http://nuevo"}` {
		t.Fatalf("migración pisó la versión nueva: %s", cfg2)
	}
}
