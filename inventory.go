package main

import (
	"errors"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/vmware/govmomi/vim25/soap"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Inventario in memoria: all'avvio Wheris scarica le VM di tutti gli endpoint
// e le tiene in RAM, così una ricerca filtra dati già pronti invece di
// interrogare ogni volta tutti i vCenter. L'inventario si riaggiorna in
// background; non viene mai scritto su disco.

const (
	inventoryEvery = 15 * time.Minute // aggiornamento periodico
	staleAfter     = time.Minute      // dopo una ricerca, si riaggiorna se più vecchio
)

type endpoint struct{ Kind, User, Host string }

func (e endpoint) key() string { return e.Kind + "|" + e.User + "|" + e.Host }

type invEntry struct {
	vms []VMInfo
	err error
	at  time.Time
}

type inventory struct {
	mu         sync.Mutex
	entries    map[string]*invEntry
	running    chan struct{}     // non nil mentre un aggiornamento è in corso
	authFailed map[string]string // utenza → errore: password rifiutata, scansioni sospese
}

func configuredEndpoints() []endpoint {
	cfg := LoadConfig()
	var out []endpoint
	for user, hosts := range cfg.UsersVcenters {
		for _, h := range hosts {
			out = append(out, endpoint{"vcenter", user, h})
		}
	}
	for user, hosts := range cfg.UsersPrisms {
		for _, h := range hosts {
			out = append(out, endpoint{"prism", user, h})
		}
	}
	return out
}

// inventoryLoop: prima scansione subito dopo l'avvio, poi periodica.
func (a *App) inventoryLoop() {
	time.Sleep(2 * time.Second)
	for {
		<-a.refreshInventory()
		time.Sleep(inventoryEvery)
	}
}

// refreshInventory avvia un aggiornamento completo, o si aggancia a quello
// già in corso; il canale si chiude quando è finito.
func (a *App) refreshInventory() <-chan struct{} {
	a.inv.mu.Lock()
	if a.inv.running != nil {
		ch := a.inv.running
		a.inv.mu.Unlock()
		return ch
	}
	ch := make(chan struct{})
	a.inv.running = ch
	if a.inv.entries == nil {
		a.inv.entries = map[string]*invEntry{}
	}
	a.inv.mu.Unlock()

	go func() {
		defer func() {
			a.inv.mu.Lock()
			a.inv.running = nil
			a.inv.mu.Unlock()
			close(ch)
		}()
		a.scanAll()
	}()
	return ch
}

func (a *App) scanAll() {
	targets := configuredEndpoints()

	// via gli endpoint tolti dalla configurazione
	keep := map[string]bool{}
	for _, t := range targets {
		keep[t.key()] = true
	}
	a.inv.mu.Lock()
	for k := range a.inv.entries {
		if !keep[k] {
			delete(a.inv.entries, k)
		}
	}
	a.inv.mu.Unlock()

	passwords := map[string]string{}
	for _, t := range targets {
		if _, ok := passwords[t.User]; !ok {
			passwords[t.User] = GetPassword(t.User)
		}
	}

	total := len(targets)
	logf("scansione inventario: %d sorgenti", total)
	started := time.Now()
	var done int32
	finish := func(t endpoint, vms []VMInfo, err error) {
		a.inv.mu.Lock()
		a.inv.entries[t.key()] = &invEntry{vms: vms, err: err, at: time.Now()}
		a.inv.mu.Unlock()
		n := atomic.AddInt32(&done, 1)
		a.emit("inventoryProgress", map[string]any{
			"done": n, "total": total, "vcenter": t.Host,
		})
	}
	scan := func(t endpoint) error {
		t0 := time.Now()
		logf("  %s %s (%s): inizio", t.Kind, t.Host, t.User)
		vms, err := fetchSource(a, t, passwords[t.User])
		if err != nil {
			logf("  %s %s: ERRORE dopo %s: %v", t.Kind, t.Host, time.Since(t0).Round(time.Millisecond), err)
		} else {
			logf("  %s %s: %d VM in %s", t.Kind, t.Host, len(vms), time.Since(t0).Round(time.Millisecond))
		}
		finish(t, vms, err)
		return err
	}
	parallel := func(list []endpoint, f func(endpoint)) {
		sem := make(chan struct{}, maxWorkers)
		var wg sync.WaitGroup
		for _, t := range list {
			wg.Add(1)
			go func(t endpoint) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				f(t)
			}(t)
		}
		wg.Wait()
	}

	// Una password scaduta farebbe fallire il login su tutte le sorgenti di
	// quell'utenza, a ogni scansione: troppi tentativi e Active Directory
	// blocca l'account. Quindi per ogni utenza si prova prima una sola
	// sorgente; se rifiuta le credenziali le altre non vengono contattate e le
	// scansioni con quell'utenza restano sospese finché la password non cambia.
	byUser := map[string][]endpoint{}
	var users []string
	for _, t := range targets {
		if _, ok := byUser[t.User]; !ok {
			users = append(users, t.User)
		}
		byUser[t.User] = append(byUser[t.User], t)
	}
	var probes, rest []endpoint
	for _, u := range users {
		if reason := a.authBlocked(u); reason != "" {
			for _, t := range byUser[u] {
				finish(t, nil, suspendedError(u, reason))
			}
			logf("  utenza %s: scansione sospesa (password rifiutata in precedenza)", u)
			continue
		}
		probes = append(probes, byUser[u][0])
		rest = append(rest, byUser[u][1:]...)
	}

	var newlyBlocked []string
	var mu sync.Mutex
	parallel(probes, func(t endpoint) {
		if err := scan(t); err != nil && isAuthError(err) {
			a.setAuthBlocked(t.User, err.Error())
			mu.Lock()
			newlyBlocked = append(newlyBlocked, t.User)
			mu.Unlock()
		}
	})
	var remaining []endpoint
	for _, t := range rest {
		if reason := a.authBlocked(t.User); reason != "" {
			finish(t, nil, suspendedError(t.User, reason))
		} else {
			remaining = append(remaining, t)
		}
	}
	parallel(remaining, func(t endpoint) { scan(t) })

	logf("scansione inventario finita in %s", time.Since(started).Round(time.Millisecond))
	a.emit("inventoryUpdated", time.Now().UnixMilli())
	for _, u := range newlyBlocked {
		notifyRejected(a, u)
	}
}

// emit manda un evento al frontend, se c'è (nei test non c'è e Wails
// chiuderebbe il processo).
func (a *App) emit(name string, data ...any) {
	if a.ctx == nil || a.ctx.Value("frontend") == nil {
		return
	}
	wruntime.EventsEmit(a.ctx, name, data...)
}

// fetchSource e notifyRejected sono variabili solo per poterle sostituire nei test.
var (
	fetchSource    = fetchSafely
	notifyRejected = (*App).notifyPasswordRejected
)

// ── Password rifiutata ──

// isAuthError riconosce un login rifiutato per credenziali (password errata
// o scaduta, account bloccato), distinguendolo dai problemi di rete.
func isAuthError(err error) bool {
	s := strings.ToLower(err.Error())
	for _, k := range []string{
		"incorrect user name or password", // vCenter: InvalidLogin
		"invalidlogin", "notauthenticated", "invalid credentials",
		"password has expired", "password expired", "account is locked", "account locked",
		"prism http 401", "401 unauthorized",
	} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func suspendedError(user, reason string) error {
	return errors.New(tr("err.suspended", user, reason))
}

func (a *App) authBlocked(user string) string {
	a.inv.mu.Lock()
	defer a.inv.mu.Unlock()
	return a.inv.authFailed[user]
}

func (a *App) setAuthBlocked(user, reason string) {
	a.inv.mu.Lock()
	defer a.inv.mu.Unlock()
	if a.inv.authFailed == nil {
		a.inv.authFailed = map[string]string{}
	}
	a.inv.authFailed[user] = reason
}

// PasswordProblem: utenza con la password rifiutata (per il banner).
type PasswordProblem struct {
	User  string `json:"user"`
	Error string `json:"error"`
}

// GetPasswordProblems restituisce le utenze con la password rifiutata.
func (a *App) GetPasswordProblems() []PasswordProblem {
	a.inv.mu.Lock()
	defer a.inv.mu.Unlock()
	out := []PasswordProblem{}
	for u, e := range a.inv.authFailed {
		out = append(out, PasswordProblem{u, e})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].User < out[j].User })
	return out
}

// notifyPasswordRejected avvisa con una finestra di Windows (Wheris di solito
// è nascosto nella tray) e con il banner nell'app; con "Sì" apre la modifica
// della password di quell'utenza.
func (a *App) notifyPasswordRejected(user string) {
	logf("password di %s rifiutata: scansioni sospese, avviso all'utente", user)
	a.emit("passwordRejected", user)
	go func() {
		const mbYesNo, mbIconWarning, mbTopmost, mbSetForeground, idYes = 0x4, 0x30, 0x40000, 0x10000, 6
		answer := messageBox(tr("msg.pwdRejected", user), tr("msg.pwdTitle"),
			mbYesNo|mbIconWarning|mbTopmost|mbSetForeground)
		if answer == idYes {
			a.ShowWindow()
			a.emit("editPassword", user)
		}
	}()
}

// fetchSafely scarica le VM di una sorgente; un panic (bug o risposta
// inattesa di un vCenter) diventa un errore su quella sola sorgente, con lo
// stack nel log, invece di chiudere tutta l'app.
func fetchSafely(a *App, t endpoint, pwd string) (vms []VMInfo, err error) {
	defer func() {
		if r := recover(); r != nil {
			logf("  %s %s: PANIC %v\n%s", t.Kind, t.Host, r, debug.Stack())
			vms, err = nil, errors.New(tr("err.internal", r))
		}
	}()
	if t.Kind == "prism" {
		return FetchNutanixVMs(a.ctx, t.Host, t.User, pwd)
	}
	return FetchVMs(a.ctx, t.Host, t.User, pwd)
}

// RefreshInventory ("Aggiorna ora") riscarica subito tutto, senza aspettare
// la fine: il frontend riceve "inventoryProgress" e poi "inventoryUpdated".
// È anche il modo per riprovare un'utenza sospesa per password rifiutata.
func (a *App) RefreshInventory() {
	a.inv.mu.Lock()
	a.inv.authFailed = nil
	a.inv.mu.Unlock()
	a.refreshInventory()
}

// invalidateUser fa riscaricare gli endpoint di un'utenza (es. dopo un
// cambio password, per non tenere in memoria l'errore di login vecchio) e ne
// riattiva le scansioni se erano sospese per password rifiutata.
func (a *App) invalidateUser(user string) {
	a.inv.mu.Lock()
	defer a.inv.mu.Unlock()
	delete(a.inv.authFailed, user)
	for k := range a.inv.entries {
		if strings.Split(k, "|")[1] == user {
			delete(a.inv.entries, k)
		}
	}
}

type SearchResult struct {
	Rows       []VMInfo `json:"rows"`
	UpdatedAt  int64    `json:"updatedAt"`  // ms: l'endpoint meno recente
	Refreshing bool     `json:"refreshing"` // aggiornamento in background in corso
}

// searchInventory filtra l'inventario. Se manca qualche endpoint (primo
// avvio, endpoint appena aggiunto) aspetta lo scaricamento; se i dati hanno
// più di un minuto risponde subito e li riaggiorna in background.
func (a *App) searchInventory(query string) SearchResult {
	targets := configuredEndpoints()

	a.inv.mu.Lock()
	missing, stale := false, false
	for _, t := range targets {
		e, ok := a.inv.entries[t.key()]
		switch {
		case !ok:
			missing = true
		case time.Since(e.at) > staleAfter:
			stale = true
		}
	}
	a.inv.mu.Unlock()

	if missing {
		<-a.refreshInventory()
	} else if stale {
		a.refreshInventory()
	}

	q := strings.ToLower(strings.TrimSpace(query))
	res := SearchResult{Rows: []VMInfo{}}
	a.inv.mu.Lock()
	for _, t := range targets {
		e, ok := a.inv.entries[t.key()]
		if !ok {
			continue
		}
		if ms := e.at.UnixMilli(); res.UpdatedAt == 0 || ms < res.UpdatedAt {
			res.UpdatedAt = ms
		}
		if e.err != nil {
			res.Rows = append(res.Rows, errorRow(t, e.err))
			continue
		}
		for _, vm := range e.vms {
			if strings.Contains(strings.ToLower(vm.Name), q) ||
				strings.Contains(strings.ToLower(vm.IP), q) ||
				strings.Contains(strings.ToLower(vm.Host), q) {
				res.Rows = append(res.Rows, vm)
			}
		}
	}
	res.Refreshing = a.inv.running != nil
	a.inv.mu.Unlock()

	sort.Slice(res.Rows, func(i, j int) bool {
		return strings.ToLower(res.Rows[i].Name) < strings.ToLower(res.Rows[j].Name)
	})
	return res
}

func errorRow(t endpoint, err error) VMInfo {
	ui := vcenterUIURL(t.Host, "")
	if t.Kind == "prism" {
		ui = prismUIURL(t.Host)
	}
	return VMInfo{
		Name: tr("err.rowPrefix") + t.Host, VCenter: t.Host, UIURL: ui,
		State: err.Error(), OS: "ERROR", IsError: true,
		IP: "-", Cluster: "-", Host: "-", CPU: "-", RAM: "-", Space: "-", Datastore: "-",
	}
}

// ── Link alla console di login ──

// vcenterUIURL: dalla 6.5 c'è il client HTML5 su /ui; la 6.0 ha il vSphere
// Web Client su /vsphere-client; i 5.5 si aprono nel vSphere Client
// installato (vpxclient://host, vedi console.go). Se la versione non è nota
// (errore di login) si usa l'ultima vista per quell'host.
func vcenterUIURL(host, version string) string {
	u, err := soap.ParseURL(host)
	if err != nil {
		return ""
	}
	if version == "" {
		if v, ok := knownVersions.Load(host); ok {
			version = v.(string)
		}
	}
	switch {
	case version != "" && newerVersion("6.0", version): // < 6.0
		return vpxScheme + "://" + u.Host
	case version != "" && newerVersion("6.5", version): // 6.0.x
		return "https://" + u.Host + "/vsphere-client/"
	}
	return "https://" + u.Host + "/ui/"
}

// knownVersions: versione di ogni vCenter all'ultimo collegamento riuscito.
var knownVersions sync.Map

func prismUIURL(host string) string {
	return prismBaseURL(host) + "/"
}
