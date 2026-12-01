package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

// applyEasyLogins registra le combinazioni della configurazione salvata e
// restituisce, per ogni voce, "" se è attiva o l'errore.
func (a *App) applyEasyLogins() []string {
	cfg := LoadConfig()
	a.easyMu.Lock()
	a.easy = cfg.EasyLogins
	a.easyMu.Unlock()

	keys := make([]Hotkey, len(cfg.EasyLogins))
	for i, e := range cfg.EasyLogins {
		vk := layoutVK(e)
		if vk != e.VK {
			logf("Easy Login: %s, codice tasto corretto per il layout (0x%X → 0x%X)", e.Keys, e.VK, vk)
		}
		keys[i] = Hotkey{Mods: e.Mods, VK: vk}
	}
	errs := a.hk.Set(keys)
	for i, e := range cfg.EasyLogins {
		if errs[i] != "" {
			logf("Easy Login: %s per %s (%s) NON registrata: %s", e.Keys, e.User, e.Mode, errs[i])
		} else {
			logf("Easy Login: %s per %s (%s) registrata", e.Keys, e.User, e.Mode)
		}
	}
	return errs
}

// layoutVK ricava il virtual key dal carattere dell'etichetta (es. "Ù" in
// "Ctrl+Ù") secondo il layout di tastiera in uso. Le versioni 1.2-1.6
// salvavano per i tasti accentati il codice del layout americano, che sulla
// tastiera italiana corrisponde a un altro tasto: la combinazione non
// scattava mai. Lettere, cifre e tasti con nome (F9, Insert...) restano
// come sono.
func layoutVK(e EasyLogin) uint32 {
	k := e.Keys
	if strings.HasSuffix(k, "++") {
		k = "+"
	} else if i := strings.LastIndex(k, "+"); i >= 0 {
		k = k[i+1:]
	}
	if utf8.RuneCountInString(k) != 1 {
		return e.VK
	}
	r := []rune(k)[0]
	if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
		return e.VK
	}
	hkl, _, _ := procGetKeyboardLayout.Call(0)
	res, _, _ := procVkKeyScanExW.Call(uintptr(unicode.ToLower(r)), hkl)
	if int16(res) == -1 {
		return e.VK
	}
	return uint32(res & 0xFF)
}

// onEasyLogin parte quando Windows segnala una combinazione registrata.
func (a *App) onEasyLogin(index int) {
	a.easyMu.Lock()
	if index < 0 || index >= len(a.easy) {
		a.easyMu.Unlock()
		return
	}
	e := a.easy[index]
	a.easyMu.Unlock()

	_, pid := foregroundTarget()
	target := processName(pid)

	var text string
	switch e.Mode {
	case "user": // tasto per l'utente
		text = e.User
	case "pass": // tasto per la password
		text = GetPassword(e.User)
		if text == "" {
			logf("Easy Login: nessuna password salvata per %s", e.User)
			return
		}
	case "login": // login completo: utente, Tab, password, Invio
		pwd := GetPassword(e.User)
		if pwd == "" {
			logf("Easy Login: nessuna password salvata per %s", e.User)
			return
		}
		text = e.User + "\t" + pwd + "\n"
	default: // "user_pass" delle versioni 1.2-1.5
		pwd := GetPassword(e.User)
		if pwd == "" {
			logf("Easy Login: nessuna password salvata per %s", e.User)
			return
		}
		text = e.User + "\t" + pwd
	}
	if e.Enter {
		text += "\n"
	}
	// si scrive subito, senza aspettare che l'utente lasci Ctrl/Alt/Shift
	// (typeText li rilascia via software)
	sent, expected := typeText(text, slowTarget(target))
	if sent < expected {
		logf("Easy Login: %s (%s, %s) in %s: Windows ha accettato %d eventi su %d (finestra aperta come amministratore?)",
			e.Keys, e.User, e.Mode, target, sent, expected)
	} else {
		logf("Easy Login: %s (%s, %s) in %s: scritti %d caratteri", e.Keys, e.User, e.Mode, target, len([]rune(text)))
	}
}

// slowTarget: client remoti e console di VM, che perdono i tasti se arrivano
// tutti insieme; lì si scrive un carattere ogni pochi millisecondi.
func slowTarget(process string) bool {
	p := strings.ToLower(process)
	for _, s := range []string{"mstsc", "remotedesktopmanager", "vmconnect", "vmrc", "vmware", "vpxclient", "citrix", "wfica", "javaw"} {
		if strings.Contains(p, s) {
			return true
		}
	}
	return false
}

// ── Metodi per il frontend ──

// ApplyEasyLogins va chiamato dopo aver salvato la configurazione.
func (a *App) ApplyEasyLogins() []string {
	return a.applyEasyLogins()
}

// SuspendHotkeys spegne/riaccende le combinazioni mentre se ne cattura una.
func (a *App) SuspendHotkeys(s bool) {
	a.hk.Suspend(s)
}

func (a *App) HasPassword(username string) bool {
	return GetPassword(username) != ""
}

// GetAutostart: "off", "normal" (collegamento in shell:startup) o "admin"
// (operazione pianificata con privilegi elevati).
func (a *App) GetAutostart() string {
	return autostartMode()
}

func (a *App) SetAutostart(mode string) error {
	return setAutostartMode(mode)
}

func (a *App) IsElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}
