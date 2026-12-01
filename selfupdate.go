package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

// Aggiornamento automatico ("Aggiorna ora"): Wheris scarica il nuovo
// wheris.exe dalla release di GitHub, ne verifica l'impronta SHA-256
// dichiarata da GitHub, sostituisce il proprio exe e si riavvia.
//
// Windows non permette di sovrascrivere un exe in esecuzione, ma permette di
// rinominarlo: wheris.exe → wheris.exe.old, il nuovo prende il nome wheris.exe, il
// nuovo processo parte con --after-update <pid>, aspetta che il vecchio sia
// chiuso e cancella wheris.exe.old. Percorso, avvio automatico e
// configurazione restano quelli di prima.

const afterUpdateFlag = "--after-update"

// downloadVerified scarica url in dest controllando dimensione, impronta
// SHA-256 ("sha256:<hex>") e intestazione di un eseguibile Windows.
func downloadVerified(ctx context.Context, url, dest, digest string, size int64, progress func(pct int)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Wheris-update")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New(tr("upd.http", res.Status))
	}
	total := size
	if total <= 0 {
		total = res.ContentLength
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	h := sha256.New()
	var written int64
	lastPct := -1
	buf := make([]byte, 64<<10)
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			h.Write(buf[:n])
			written += int64(n)
			if total > 0 && progress != nil {
				if pct := int(written * 100 / total); pct != lastPct {
					lastPct = pct
					progress(pct)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}

	if size > 0 && written != size {
		return errors.New(tr("upd.incomplete", written, size))
	}
	if want, ok := strings.CutPrefix(digest, "sha256:"); ok {
		if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
			return errors.New(tr("upd.badDigest"))
		}
	} else {
		return errors.New(tr("upd.noDigest"))
	}
	head := make([]byte, 2)
	if f, err := os.Open(dest); err == nil {
		io.ReadFull(f, head)
		f.Close()
	}
	if string(head) != "MZ" {
		return errors.New(tr("upd.notExe"))
	}
	return nil
}

// replaceExecutable mette newFile al posto di exe (in esecuzione) tenendo il
// vecchio come exe.old; in caso di errore ripristina la situazione iniziale.
func replaceExecutable(exe, newFile string) error {
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return errors.New(tr("upd.cantReplace", filepath.Base(exe), err))
	}
	if err := os.Rename(newFile, exe); err != nil {
		os.Rename(old, exe)
		return errors.New(tr("upd.cantInstall", err))
	}
	return nil
}

// InstallUpdate (pulsante "Aggiorna ora") restituisce "" se il riavvio sulla
// nuova versione è partito, altrimenti il motivo dell'errore.
func (a *App) InstallUpdate() string {
	info := a.GetUpdateInfo()
	if !info.Available || info.DownloadURL == "" {
		return tr("upd.none")
	}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return err.Error()
	}
	logf("aggiornamento a %s: download di %s", info.Latest, info.DownloadURL)

	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Minute)
	defer cancel()
	tmp := exe + ".new"
	defer os.Remove(tmp) // se tutto va bene è già stato rinominato
	err = downloadVerified(ctx, info.DownloadURL, tmp, info.Digest, info.Size, func(pct int) {
		wruntime.EventsEmit(a.ctx, "updateProgress", pct)
	})
	if err != nil {
		logf("aggiornamento non riuscito: %v", err)
		return err.Error()
	}
	if err := replaceExecutable(exe, tmp); err != nil {
		logf("aggiornamento non riuscito: %v", err)
		return err.Error()
	}

	cmd := exec.Command(exe, afterUpdateFlag, strconv.Itoa(os.Getpid()))
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		os.Rename(exe+".old", exe) // si torna alla versione in uso
		logf("aggiornamento: avvio della nuova versione non riuscito: %v", err)
		return tr("upd.cantStart", err)
	}
	cmd.Process.Release()
	logf("aggiornamento a %s installato, riavvio", info.Latest)
	go func() {
		time.Sleep(300 * time.Millisecond) // il frontend fa in tempo a mostrare "Riavvio..."
		wruntime.Quit(a.ctx)
	}()
	return ""
}

// waitForPreviousInstance, nel processo partito con --after-update <pid>,
// aspetta che la versione vecchia sia chiusa (altrimenti l'istanza singola
// rimanderebbe a lei). Restituisce true se è un riavvio dopo aggiornamento.
func waitForPreviousInstance() bool {
	if len(os.Args) < 3 || os.Args[1] != afterUpdateFlag {
		return false
	}
	if pid, err := strconv.Atoi(os.Args[2]); err == nil {
		if h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid)); err == nil {
			windows.WaitForSingleObject(h, 15000)
			windows.CloseHandle(h)
		}
	}
	return true
}

// justUpdated vale true nel primo avvio dopo un aggiornamento.
var justUpdated bool

// cleanupAfterUpdate cancella il vecchio exe (dopo un aggiornamento, o
// rimasto da un aggiornamento interrotto).
func cleanupAfterUpdate() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	old := exe + ".old"
	for i := 0; i < 10; i++ { // il vecchio processo potrebbe non aver ancora rilasciato il file
		if err := os.Remove(old); err == nil || errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// GetStartupNotice: messaggio da mostrare all'avvio ("" se nessuno).
func (a *App) GetStartupNotice() string {
	if justUpdated {
		return tr("msg.updated", appVersion())
	}
	return ""
}
