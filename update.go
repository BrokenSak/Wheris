package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Avviso aggiornamenti: all'avvio e poi ogni 12 ore si chiede a GitHub
// l'ultima release. Nessun dato dell'utente viene inviato: è una GET
// anonima all'API pubblica delle release.

//go:embed wails.json
var wailsJSON []byte

var (
	latestReleaseURL = "https://api.github.com/repos/BrokenSak/Wheris/releases/latest"
	updateEvery      = 12 * time.Hour
)

// appVersion è la productVersion di wails.json, la stessa che finisce nelle
// proprietà dell'exe: un solo posto da aggiornare a ogni release.
func appVersion() string {
	var w struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	json.Unmarshal(wailsJSON, &w)
	return w.Info.ProductVersion
}

type UpdateInfo struct {
	Available   bool   `json:"available"`
	Current     string `json:"current"`
	Latest      string `json:"latest"`
	PageURL     string `json:"pageUrl"`     // pagina della release con le novità
	DownloadURL string `json:"downloadUrl"` // wheris.exe
	Digest      string `json:"digest"`      // "sha256:..." di wheris.exe, dichiarato da GitHub
	Size        int64  `json:"size"`
}

// newerVersion dice se latest (es. "v1.5.0") è più recente di current ("1.4.1").
func newerVersion(latest, current string) bool {
	parse := func(v string) []int {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		if i := strings.IndexAny(v, "-+"); i >= 0 { // 1.5.0-beta → 1.5.0
			v = v[:i]
		}
		var out []int
		for _, p := range strings.Split(v, ".") {
			n, err := strconv.Atoi(p)
			if err != nil {
				return nil
			}
			out = append(out, n)
		}
		return out
	}
	l, c := parse(latest), parse(current)
	if l == nil || c == nil {
		return false
	}
	for i := 0; i < len(l) || i < len(c); i++ {
		var a, b int
		if i < len(l) {
			a = l[i]
		}
		if i < len(c) {
			b = c[i]
		}
		if a != b {
			return a > b
		}
	}
	return false
}

func fetchLatestRelease(ctx context.Context) (UpdateInfo, error) {
	info := UpdateInfo{Current: appVersion()}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleaseURL, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Wheris-update-check")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return info, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return info, fmt.Errorf("GitHub ha risposto %s", res.Status)
	}

	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Draft   bool   `json:"draft"`
		Pre     bool   `json:"prerelease"`
		Assets  []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
			Size   int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(res.Body).Decode(&rel); err != nil {
		return info, err
	}
	if rel.Draft || rel.Pre {
		return info, nil
	}
	info.Latest = strings.TrimPrefix(rel.TagName, "v")
	info.PageURL = rel.HTMLURL
	info.DownloadURL = rel.HTMLURL
	for _, a := range rel.Assets {
		if strings.EqualFold(a.Name, "wheris.exe") {
			info.DownloadURL = a.URL
			info.Digest = a.Digest
			info.Size = a.Size
		}
	}
	info.Available = newerVersion(rel.TagName, info.Current)
	return info, nil
}

// checkUpdatesLoop gira per tutta la vita dell'app.
func (a *App) checkUpdatesLoop() {
	time.Sleep(10 * time.Second) // non rallentare l'avvio
	for {
		a.CheckForUpdates()
		time.Sleep(updateEvery)
	}
}

// ── Metodi per il frontend ──

// CheckForUpdates controlla subito (se il controllo non è disattivato) e
// restituisce lo stato; se c'è una versione nuova avvisa finestra e tray.
func (a *App) CheckForUpdates() UpdateInfo {
	if LoadConfig().DisableUpdateCheck {
		return UpdateInfo{Current: appVersion()}
	}
	info, err := fetchLatestRelease(a.ctx)
	if err != nil {
		logf("controllo aggiornamenti non riuscito: %v", err)
		return info // rete assente, proxy, limite API: si riprova al prossimo giro
	}
	logf("controllo aggiornamenti: ultima %s, in uso %s, nuova=%v", info.Latest, info.Current, info.Available)
	a.updMu.Lock()
	a.upd = info
	a.updMu.Unlock()
	if info.Available {
		wruntime.EventsEmit(a.ctx, "updateAvailable", info)
		a.showTrayUpdate(info)
	}
	return info
}

// GetUpdateInfo restituisce l'ultimo esito senza rifare la richiesta
// (serve al frontend quando si carica dopo il controllo).
func (a *App) GetUpdateInfo() UpdateInfo {
	a.updMu.Lock()
	defer a.updMu.Unlock()
	if a.upd.Current == "" {
		return UpdateInfo{Current: appVersion()}
	}
	return a.upd
}

func (a *App) GetVersion() string {
	return appVersion()
}

func (a *App) OpenURL(url string) {
	// solo i link dell'app (release su GitHub, profilo LinkedIn dell'autore)
	if strings.HasPrefix(url, "https://github.com/BrokenSak/Wheris/") ||
		url == "https://www.linkedin.com/in/alessio-sacconi-472857234/" {
		openInDefaultBrowser(url)
	}
}
