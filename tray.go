package main

import (
	"context"
	_ "embed"
	"runtime"
	"sync"

	"fyne.io/systray"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

//go:embed build/windows/icon.ico
var trayIcon []byte

// trayMenu custodisce le voci del menu della tray, create quando la tray è
// pronta (in un'altra goroutine): servono per mostrare l'aggiornamento e per
// cambiare lingua senza riavviare.
type trayMenu struct {
	mu                          sync.Mutex
	open, update, saveLog, quit *systray.MenuItem
	updateLatest                string // versione disponibile ("" se nessuna)
}

func baseTooltip() string {
	tip := "Wheris"
	if windows.GetCurrentProcessToken().IsElevated() {
		tip += tr("tray.admin")
	}
	return tip
}

// startTray mette l'icona nella system tray. Su Windows la finestra
// dell'icona e il suo ciclo di messaggi devono stare sullo stesso thread,
// quindi tutto gira in una goroutine bloccata sul proprio thread, separata
// da quello di Wails.
func (a *App) startTray() {
	go func() {
		runtime.LockOSThread()
		systray.Run(func() {
			systray.SetIcon(trayIcon)
			systray.SetTooltip(baseTooltip())
			// clic sinistro: apre la finestra; clic destro: menu
			systray.SetOnTapped(a.ShowWindow)

			a.tray.mu.Lock()
			a.tray.open = systray.AddMenuItem(tr("tray.open"), tr("tray.openTip"))
			a.tray.update = systray.AddMenuItem(tr("tray.update"), tr("tray.updateTip"))
			a.tray.update.Hide()
			systray.AddSeparator()
			a.tray.saveLog = systray.AddMenuItem(tr("tray.saveLog"), tr("tray.saveLogTip"))
			a.tray.quit = systray.AddMenuItem(tr("tray.quit"), tr("tray.quitTip"))
			open, update, saveLog, quit := a.tray.open, a.tray.update, a.tray.saveLog, a.tray.quit
			a.tray.mu.Unlock()

			if info := a.GetUpdateInfo(); info.Available { // controllo arrivato prima della tray
				a.showTrayUpdate(info)
			}
			for {
				select {
				case <-open.ClickedCh:
					a.ShowWindow()
				case <-update.ClickedCh:
					// la finestra mostra il banner con "Aggiorna ora"
					a.ShowWindow()
				case <-saveLog.ClickedCh:
					// funziona anche con la finestra bloccata: gira sul thread della tray
					logf("salvataggio log richiesto dalla tray")
					if path, err := saveLogBundle(tr("tray.logManual"), true); err == nil {
						showInExplorer(path)
					} else {
						messageBox(tr("msg.logSaveFail", err.Error()), "Wheris", 0x30)
					}
				case <-quit.ClickedCh:
					wruntime.Quit(a.ctx)
					return
				}
			}
		}, nil)
	}()
}

func (a *App) showTrayUpdate(info UpdateInfo) {
	a.tray.mu.Lock()
	defer a.tray.mu.Unlock()
	a.tray.updateLatest = info.Latest
	if a.tray.update == nil {
		return // la tray la mostrerà appena pronta
	}
	a.tray.update.SetTitle(tr("tray.updateFmt", info.Latest))
	a.tray.update.Show()
	systray.SetTooltip(tr("tray.tipUpdate", info.Latest))
}

// retranslateTray aggiorna i testi della tray dopo un cambio di lingua.
func (a *App) retranslateTray() {
	a.tray.mu.Lock()
	defer a.tray.mu.Unlock()
	if a.tray.open == nil {
		return
	}
	a.tray.open.SetTitle(tr("tray.open"))
	a.tray.open.SetTooltip(tr("tray.openTip"))
	a.tray.saveLog.SetTitle(tr("tray.saveLog"))
	a.tray.saveLog.SetTooltip(tr("tray.saveLogTip"))
	a.tray.quit.SetTitle(tr("tray.quit"))
	a.tray.quit.SetTooltip(tr("tray.quitTip"))
	a.tray.update.SetTooltip(tr("tray.updateTip"))
	if a.tray.updateLatest != "" {
		a.tray.update.SetTitle(tr("tray.updateFmt", a.tray.updateLatest))
		systray.SetTooltip(tr("tray.tipUpdate", a.tray.updateLatest))
	} else {
		a.tray.update.SetTitle(tr("tray.update"))
		systray.SetTooltip(baseTooltip())
	}
}

// shutdown toglie l'icona dalla tray, altrimenti resta "fantasma" finché
// non ci si passa sopra con il mouse.
func (a *App) shutdown(context.Context) {
	logf("chiusura regolare")
	systray.Quit()
}

// ShowWindow riporta la finestra in primo piano (dalla tray o da un
// secondo avvio dell'exe).
func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	wruntime.WindowShow(a.ctx)
	wruntime.WindowUnminimise(a.ctx)
	// piccolo trucco per portarla davanti alle altre finestre
	wruntime.WindowSetAlwaysOnTop(a.ctx, true)
	wruntime.WindowSetAlwaysOnTop(a.ctx, false)
}
