package main

import (
	"context"
	"strings"
	"sync"
)

const maxWorkers = 10

type App struct {
	ctx context.Context

	hk     *hotkeyManager
	easyMu sync.Mutex
	easy   []EasyLogin

	updMu sync.Mutex
	upd   UpdateInfo
	tray  trayMenu

	inv inventory
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	setLang(LoadConfig().lang())
	initLogging()
	startWatchdog()
	logStartup()
	if justUpdated {
		logf("primo avvio dopo l'aggiornamento automatico")
	}
	go cleanupAfterUpdate()
	allowMessagesFromNonElevated()
	a.hk = newHotkeyManager(a.onEasyLogin)
	a.applyEasyLogins()
	a.startTray()
	go migrateOldAutostart()
	go a.checkUpdatesLoop()
	go a.inventoryLoop()
}

// --- Ricerca ---

// Search filtra l'inventario in memoria (vedi inventory.go): istantanea
// quando l'inventario è pronto; al primo avvio aspetta lo scaricamento ed
// emette "inventoryProgress" man mano che gli endpoint rispondono.
func (a *App) Search(query string) SearchResult {
	// la ricerca vuota (= tutte le VM) non è permessa
	if strings.TrimSpace(query) == "" {
		return SearchResult{Rows: []VMInfo{}}
	}
	res := a.searchInventory(query)
	logf("ricerca: %d righe, aggiornamento in corso=%v", len(res.Rows), res.Refreshing)
	return res
}

// SetLanguage salva la lingua scelta ("it" o "en") e la applica subito ai
// testi del backend e della tray; il frontend si ricarica da solo.
func (a *App) SetLanguage(l string) error {
	cfg := LoadConfig()
	if l != "en" {
		l = "it"
	}
	cfg.Language = l
	if err := SaveConfig(cfg); err != nil {
		return err
	}
	setLang(l)
	a.retranslateTray()
	logf("lingua impostata: %s", l)
	return nil
}

// LogFrontendError registra gli errori JavaScript dell'interfaccia.
func (a *App) LogFrontendError(msg string) {
	logf("errore interfaccia: %s", msg)
}

// --- Configurazione ---

func (a *App) GetConfig() Config {
	return LoadConfig()
}

func (a *App) SaveConfigData(cfg Config) error {
	if cfg.UsersVcenters == nil {
		cfg.UsersVcenters = map[string][]string{}
	}
	if cfg.UsersPrisms == nil {
		cfg.UsersPrisms = map[string][]string{}
	}
	if cfg.EasyLogins == nil {
		cfg.EasyLogins = []EasyLogin{}
	}
	return SaveConfig(cfg)
}

// GetChromeBookmarks restituisce i segnalibri di Chrome per l'import guidato.
func (a *App) GetChromeBookmarks() []Bookmark {
	return ReadChromeBookmarks()
}

func (a *App) SaveUserPassword(username, password string) error {
	if err := SavePassword(username, password); err != nil {
		return err
	}
	// con la password nuova gli endpoint vanno riscaricati (via l'errore
	// di login rimasto in memoria, scansioni riattivate) e subito
	a.invalidateUser(username)
	go a.refreshInventory()
	return nil
}

func (a *App) RemoveUserPassword(username string) {
	DeletePassword(username)
}

// RenameUser sposta la password salvata sul nuovo nome utente.
func (a *App) RenameUser(oldName, newName string) {
	if pwd := GetPassword(oldName); pwd != "" {
		SavePassword(newName, pwd)
		DeletePassword(oldName)
	}
}

// CheckEndpoint prova il login su un vCenter o un Prism Central e restituisce
// "" se va bene, altrimenti il motivo: il frontend mostra il pallino
// verde/rosso con l'errore nel tooltip.
func (a *App) CheckEndpoint(host, username, kind string) string {
	pwd := GetPassword(username)
	if pwd == "" {
		return tr("err.noPassword", username)
	}
	// password già rifiutata: niente altri tentativi (blocco dell'account)
	if reason := a.authBlocked(username); reason != "" {
		return suspendedError(username, reason).Error()
	}
	var err error
	if kind == "prism" {
		err = TestNutanixConnection(a.ctx, host, username, pwd)
	} else {
		err = TestConnection(a.ctx, host, username, pwd)
	}
	if err != nil {
		return err.Error()
	}
	return ""
}
