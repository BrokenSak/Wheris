// vCenter 5.5: firme SHA-1 in TLS 1.2 e certificati con numero di serie
// negativo, che il Go recente rifiuta di default (vedi legacyTLS in vmware.go).
//go:debug tlssha1=1
//go:debug x509negativeserial=1

package main

import (
	"embed"
	"os"
	"slices"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// sentinella dei crash (lanciata dall'istanza principale)
	if len(os.Args) > 2 && os.Args[1] == watchdogFlag {
		runWatchdog(os.Args[2])
		return
	}
	// riavvio dopo "Aggiorna ora": si aspetta che la versione vecchia esca
	justUpdated = waitForPreviousInstance()
	// avvio automatico in modalità amministratore: parte l'operazione
	// pianificata elevata e questa copia non elevata esce
	if relaunchElevatedViaTask() {
		return
	}
	if handOffToElevatedInstance() {
		return
	}
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "Wheris - Alessio Sacconi",
		Width:  1100,
		Height: 700,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// --tray (collegamento in shell:startup): parte nascosta nella tray.
		// La X nasconde la finestra; per uscire c'è "Esci" nel menu della tray.
		StartHidden:       slices.Contains(os.Args[1:], trayArg),
		HideWindowOnClose: true,
		// un secondo avvio dell'exe riapre la finestra invece di creare
		// un'altra icona e altre combinazioni di tasti
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               instanceID,
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { app.ShowWindow() },
		},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 27, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme: windows.Dark,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
