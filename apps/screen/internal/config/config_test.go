package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCreatesDefault(t *testing.T) {
	dir := t.TempDir()
	cfg, warn, err := Load(dir)
	if err != nil || warn != "" {
		t.Fatalf("err=%v warn=%q", err, warn)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err != nil {
		t.Error("debía crear config.json")
	}
	if !cfg.CheckPIN(DefaultPIN) || cfg.CheckPIN("0000") {
		t.Error("PIN por defecto mal verificado")
	}
}

func TestLoadCorruptRestoresDefault(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, FileName), []byte("{no json"), 0o600)
	cfg, warn, err := Load(dir)
	if err != nil || warn == "" || cfg.Source != SourceQuintaTimer {
		t.Fatalf("cfg=%+v warn=%q err=%v", cfg, warn, err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName+".bad")); err != nil {
		t.Error("debía conservar copia del archivo dañado")
	}
}

func TestSaveRoundTripAndValidate(t *testing.T) {
	dir := t.TempDir()
	cfg := Default()
	cfg.Source, cfg.EventSlug = SourceQuintaTimer, "otro-evento-2027"
	if err := Save(dir, cfg); err != nil {
		t.Fatal(err)
	}
	got, _, err := Load(dir)
	if err != nil || got.EventSlug != "otro-evento-2027" {
		t.Fatalf("%+v %v", got, err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, FileName))
	if strings.Contains(string(raw), DefaultPIN) {
		t.Error("el PIN no debe guardarse en texto plano")
	}
}

func TestValidate(t *testing.T) {
	bad := []func(*Config){
		func(c *Config) { c.EventSlug = "Con Espacios" },
		func(c *Config) { c.APIBase = "ftp://x" },
		func(c *Config) { c.IntervalSec = 1 },
		func(c *Config) { c.Source = "otra" },
		func(c *Config) { c.Source, c.NetFilePath = SourceNetFile, "" },
		func(c *Config) { c.Source, c.NetFilePath = SourceNetFile, `\\srv\r\datos.txt` },
		func(c *Config) { c.BackgroundMode = "otra" },
	}
	for i, mut := range bad {
		c := Default()
		mut(&c)
		if c.Validate() == nil {
			t.Errorf("caso %d: esperaba error", i)
		}
	}
	ok := Default()
	ok.Source, ok.NetFilePath = SourceNetFile, `\\srv\r\datos.csv`
	if err := ok.Validate(); err != nil {
		t.Errorf("ruta UNC válida rechazada: %v", err)
	}
	ok.NetFilePath = `/datos/carrera.RaceCheck`
	if err := ok.Validate(); err != nil {
		t.Errorf(".racecheck rechazado: %v", err)
	}
}

func TestLoadOldConfigKeepsAutoBackground(t *testing.T) {
	dir := t.TempDir()
	old := `{"source":"mock","apiBase":"https://api.quintatimer.cl/api","eventSlug":"evento-2026","intervalSec":5,"idleReturnSec":15,"rotationSec":12,"arrivalSec":10,"mockStepSec":4}`
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, warn, err := Load(dir)
	if err != nil || warn != "" {
		t.Fatalf("err=%v warn=%q", err, warn)
	}
	if cfg.BackgroundMode != BackgroundAuto {
		t.Errorf("modo de fondo = %q, esperaba %q", cfg.BackgroundMode, BackgroundAuto)
	}
}

func TestValidatePIN(t *testing.T) {
	for pin, valid := range map[string]bool{"1234": true, "12345678": true, "123": false, "12a4": false, "123456789": false} {
		if (ValidatePIN(pin) == nil) != valid {
			t.Errorf("ValidatePIN(%q) inesperado", pin)
		}
	}
}
