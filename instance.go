package main

import (
	"encoding/json"
	"errors"
	"os"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/options"
	"golang.org/x/sys/windows"
)

// Istanza singola anche quando Wheris gira da amministratore.
//
// Wails riconosce il secondo avvio con un mutex e gli fa mandare un
// WM_COPYDATA alla sua finestra nascosta. Se la prima istanza è elevata e
// la seconda no, però, Windows nega l'accesso al mutex (e Wails avvia una
// seconda copia completa) e blocca i messaggi verso la finestra elevata.
// Qui si copre quel caso con lo stesso protocollo di Wails.

const instanceID = "wheris-brokensak-6f1c2a"

var (
	procFindWindowExW               = user32.NewProc("FindWindowExW")
	procSendMessageW                = user32.NewProc("SendMessageW")
	procChangeWindowMessageFilterEx = user32.NewProc("ChangeWindowMessageFilterEx")
)

const (
	wmCopyData             = 0x004A
	wailsSingleInstanceMsg = 1542        // WMCOPYDATA_SINGLE_INSTANCE_DATA di Wails
	hwndMessage            = ^uintptr(2) // HWND_MESSAGE = (HWND)-3
)

func wailsNames() (mutex, class, window string) {
	id := "wails-app-" + instanceID
	return id + "sim", id + "-sic", id + "-siw"
}

func findInstanceWindow() uintptr {
	_, class, window := wailsNames()
	c, _ := windows.UTF16PtrFromString(class)
	w, _ := windows.UTF16PtrFromString(window)
	h, _, _ := procFindWindowExW.Call(hwndMessage, 0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(w)))
	return h
}

// handOffToElevatedInstance va chiamata prima di wails.Run: se c'è già
// un'istanza amministratore, le chiede di mostrarsi e restituisce true
// (questo processo deve uscire).
func handOffToElevatedInstance() bool {
	mutex, _, _ := wailsNames()
	name, _ := windows.UTF16PtrFromString(mutex)
	h, err := windows.OpenMutex(windows.SYNCHRONIZE, false, name)
	if err == nil {
		windows.CloseHandle(h) // accessibile: ci pensa Wails
		return false
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return false // nessuna istanza in esecuzione
	}

	hwnd := findInstanceWindow()
	if hwnd == 0 {
		return false
	}
	wd, _ := os.Getwd()
	data, _ := json.Marshal(options.SecondInstanceData{Args: os.Args[1:], WorkingDirectory: wd})
	text, _ := windows.UTF16FromString(string(data))
	cds := struct {
		dwData uintptr
		cbData uint32
		lpData uintptr
	}{wailsSingleInstanceMsg, uint32(len(text) * 2), uintptr(unsafe.Pointer(&text[0]))}
	procSendMessageW.Call(hwnd, wmCopyData, 0, uintptr(unsafe.Pointer(&cds)))
	return true
}

// allowMessagesFromNonElevated, chiamata all'avvio, lascia arrivare il
// WM_COPYDATA di un secondo avvio non elevato alla finestra di Wails.
func allowMessagesFromNonElevated() {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return
	}
	if hwnd := findInstanceWindow(); hwnd != 0 {
		const msgfltAllow = 1
		procChangeWindowMessageFilterEx.Call(hwnd, wmCopyData, msgfltAllow, 0)
	}
}
