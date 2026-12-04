package main

import (
	"fmt"
	"sync/atomic"
)

// Testi del backend mostrati all'utente (menu della tray, finestre di
// Windows, errori in tabella) in italiano (predefinito) e inglese.

var curLang atomic.Value // "it" | "en"

func setLang(l string) {
	if l != "en" {
		l = "it"
	}
	curLang.Store(l)
}

func lang() string {
	if v, ok := curLang.Load().(string); ok {
		return v
	}
	return LoadConfig().lang() // processi senza interfaccia (sentinella)
}

// tr restituisce il testo nella lingua in uso, formattato con args.
func tr(key string, args ...any) string {
	m, ok := messages[key]
	if !ok {
		return key
	}
	s := m[0]
	if lang() == "en" {
		s = m[1]
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

var messages = map[string][2]string{
	// tray
	"tray.open":       {"Apri Wheris", "Open Wheris"},
	"tray.openTip":    {"Mostra la finestra", "Show the window"},
	"tray.update":     {"Aggiornamento disponibile", "Update available"},
	"tray.updateFmt":  {"Aggiornamento disponibile: %s", "Update available: %s"},
	"tray.updateTip":  {"Apre Wheris per aggiornarlo", "Opens Wheris to update it"},
	"tray.tipUpdate":  {"Wheris - aggiornamento %s disponibile", "Wheris - update %s available"},
	"tray.saveLog":    {"Salva log per l'assistenza", "Save support log"},
	"tray.saveLogTip": {"Crea sul Desktop un file con i log da mandare", "Creates a log file on the Desktop to send"},
	"tray.quit":       {"Esci", "Quit"},
	"tray.quitTip":    {"Chiude Wheris e disattiva Easy Login", "Closes Wheris and disables Easy Login"},
	"tray.admin":      {" (amministratore)", " (administrator)"},
	"tray.logManual":  {"richiesta manuale dalla tray", "manual request from the tray"},
	"msg.logSaveFail": {"Impossibile salvare il log: %s", "Could not save the log: %s"},
	"msg.crashTitle":  {"Wheris - errore", "Wheris - error"},
	"msg.crash":       {"Wheris si è chiuso per un errore (codice 0x%X).\n\nVuoi salvare il file di log sul Desktop?\nCosì puoi mandarlo per capire cosa è successo.", "Wheris closed because of an error (code 0x%X).\n\nDo you want to save the log file on the Desktop?\nYou can send it so we can find out what happened."},
	"msg.crashReason": {"crash (codice di uscita 0x%X)", "crash (exit code 0x%X)"},
	"msg.pwdTitle":    {"Wheris - password rifiutata", "Wheris - password rejected"},
	"msg.pwdRejected": {"I vCenter rifiutano la password di %s: probabilmente è scaduta o è stata cambiata.\n\nPer non bloccare l'account, Wheris ha sospeso le scansioni con questa utenza.\n\nVuoi aggiornare la password adesso?", "Your vCenters reject the password of %s: it has probably expired or been changed.\n\nTo avoid locking the account, Wheris has paused scans with this user.\n\nDo you want to update the password now?"},
	"msg.updated":     {"Wheris è stato aggiornato alla versione %s.", "Wheris has been updated to version %s."},

	"dlg.exportTitle": {"Esporta i risultati in CSV", "Export results to CSV"},

	// errori in tabella / Configurazione
	"err.rowPrefix":   {"ERRORE ", "ERROR "},
	"err.noPassword":  {"Nessuna password salvata per %s", "No password saved for %s"},
	"err.suspended":   {"non interrogato: la password di %s è stata rifiutata (probabilmente è scaduta). Scansioni sospese per non bloccare l'account: aggiornala in Configurazione. Errore: %s", "not queried: the password of %s was rejected (it has probably expired). Scans are paused to avoid locking the account: update it in Settings. Error: %s"},
	"err.internal":    {"errore interno di Wheris (%v): dettagli nel log", "Wheris internal error (%v): details in the log"},
	"err.noViewMgr":   {"il vCenter non espone il ViewManager (API %s): versione non supportata", "the vCenter does not expose the ViewManager (API %s): unsupported version"},
	"err.badAddress":  {"indirizzo non valido", "invalid address"},
	"err.notConfig":   {"la sorgente non è tra quelle configurate", "this source is not configured"},
	"err.noVpxClient": {"vSphere Client non trovato su questo PC: serve per aprire i vCenter 5.5 (VpxClient.exe)", "vSphere Client not found on this PC: it is needed to open 5.5 vCenters (VpxClient.exe)"},

	// Easy Login
	"hk.missing":  {"combinazione mancante", "missing key combination"},
	"hk.taken":    {"combinazione già usata da un'altra applicazione", "key combination already used by another application"},
	"hk.rejected": {"Windows ha rifiutato la combinazione: %v", "Windows rejected the key combination: %v"},

	// avvio automatico
	"auto.cancelled":   {"richiesta di amministratore annullata", "administrator request cancelled"},
	"auto.noProcess":   {"processo amministratore non avviato", "administrator process not started"},
	"auto.noAnswer":    {"schtasks non ha risposto", "schtasks did not respond"},
	"auto.exitCode":    {"schtasks ha restituito il codice %d", "schtasks returned code %d"},
	"auto.unknownMode": {"modalità sconosciuta %q", "unknown mode %q"},

	// aggiornamento automatico
	"upd.none":        {"nessun aggiornamento disponibile", "no update available"},
	"upd.http":        {"download: GitHub ha risposto %s", "download: GitHub answered %s"},
	"upd.incomplete":  {"file incompleto: %d byte invece di %d", "incomplete file: %d bytes instead of %d"},
	"upd.badDigest":   {"l'impronta del file scaricato non corrisponde a quella pubblicata: aggiornamento annullato", "the downloaded file's fingerprint does not match the published one: update cancelled"},
	"upd.noDigest":    {"GitHub non ha fornito l'impronta del file: aggiornamento annullato", "GitHub did not provide the file fingerprint: update cancelled"},
	"upd.notExe":      {"il file scaricato non è un eseguibile Windows", "the downloaded file is not a Windows executable"},
	"upd.cantReplace": {"impossibile sostituire %s (cartella protetta? serve avviare Wheris come amministratore): %v", "cannot replace %s (protected folder? Wheris must run as administrator): %v"},
	"upd.cantInstall": {"impossibile installare la nuova versione: %v", "cannot install the new version: %v"},
	"upd.cantStart":   {"impossibile avviare la nuova versione: %v", "cannot start the new version: %v"},
}
