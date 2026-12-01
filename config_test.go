package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Un config.json salvato con il BOM UTF-8 (Blocco note, PowerShell 5) deve
// essere letto: prima risultava vuoto e il salvataggio successivo lo azzerava.
func TestLoadConfigWithBOM(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	data := append([]byte{0xEF, 0xBB, 0xBF},
		[]byte(`{"users_vcenters":{"mario@dominio":["vc1.dominio"]},"users_prisms":{}}`)...)
	// configPath crea anche la cartella Wheris
	if err := os.WriteFile(configPath(), data, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	if got := cfg.UsersVcenters["mario@dominio"]; len(got) != 1 || got[0] != "vc1.dominio" {
		t.Fatalf("configurazione letta = %+v", cfg)
	}
}

// Primo avvio di Wheris dopo Dove: la configurazione di %APPDATA%\DoveVM
// viene copiata in %APPDATA%\Wheris.
func TestConfigMigratedFromDove(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	legacy := filepath.Join(os.Getenv("APPDATA"), legacyAppName)
	os.MkdirAll(legacy, 0o755)
	os.WriteFile(filepath.Join(legacy, "config.json"),
		[]byte(`{"users_vcenters":{"vecchio@dominio":["vc-old"]}}`), 0o644)

	cfg := LoadConfig()
	if got := cfg.UsersVcenters["vecchio@dominio"]; len(got) != 1 || got[0] != "vc-old" {
		t.Fatalf("configurazione non migrata: %+v", cfg)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("APPDATA"), appName, "config.json")); err != nil {
		t.Fatalf("config.json di Wheris non creato: %v", err)
	}
}
