package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	appName = "Wheris"
	// legacyAppName: nome delle versioni precedenti (Dove), da cui si migra
	// configurazione e password al primo avvio di Wheris
	legacyAppName = "DoveVM"
)

// Config è compatibile con il config.json scritto dalla versione Python:
// {"users_vcenters": {"utente@dominio": ["vcenter1", "vcenter2"]}}
// users_prisms usa lo stesso schema per i Prism Central Nutanix.
type Config struct {
	UsersVcenters map[string][]string `json:"users_vcenters"`
	UsersPrisms   map[string][]string `json:"users_prisms"`
	EasyLogins    []EasyLogin         `json:"easy_logins"`
	// controllo aggiornamenti su GitHub: attivo se assente (false)
	DisableUpdateCheck bool `json:"disable_update_check"`
	// lingua dell'interfaccia: "it" (predefinita) o "en"; vuota finché
	// l'utente non l'ha scelta al primo avvio
	Language string `json:"language"`
}

// lang restituisce la lingua in uso ("it" se non scelta).
func (c Config) lang() string {
	if c.Language == "en" {
		return "en"
	}
	return "it"
}

// EasyLogin: una combinazione di tasti che scrive utenza e/o password nella
// finestra attiva. La password resta nel Credential Manager, qui c'è solo
// il nome utenza.
type EasyLogin struct {
	User  string `json:"user"`
	Mods  uint32 `json:"mods"`
	VK    uint32 `json:"vk"`
	Keys  string `json:"keys"`  // etichetta, es. "Ctrl+Alt+L"
	Mode  string `json:"mode"`  // "user" (utenza) | "pass" (password) | "login" (utente Tab password Invio) | "user_pass" (vecchie versioni)
	Enter bool   `json:"enter"` // Invio alla fine
}

func configPath() string {
	dir := filepath.Join(os.Getenv("APPDATA"), appName)
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "config.json")
	// primo avvio di Wheris dopo Dove: si porta con sé la configurazione
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		legacy := filepath.Join(os.Getenv("APPDATA"), legacyAppName, "config.json")
		if data, err := os.ReadFile(legacy); err == nil {
			os.WriteFile(path, data, 0o644)
		}
	}
	return path
}

func LoadConfig() Config {
	cfg := Config{
		UsersVcenters: map[string][]string{},
		UsersPrisms:   map[string][]string{},
		EasyLogins:    []EasyLogin{},
	}

	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	// un config.json salvato con il BOM UTF-8 (Blocco note, PowerShell 5)
	// faceva fallire la lettura: l'app partiva vuota e al primo salvataggio
	// sovrascriveva la configurazione vera
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	json.Unmarshal(data, &cfg)
	if cfg.EasyLogins == nil {
		cfg.EasyLogins = []EasyLogin{}
	}
	if cfg.UsersVcenters == nil {
		cfg.UsersVcenters = map[string][]string{}
	}
	if cfg.UsersPrisms == nil {
		cfg.UsersPrisms = map[string][]string{}
	}
	return cfg
}

func SaveConfig(cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0o644)
}
