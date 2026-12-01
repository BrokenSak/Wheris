package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestIsAuthError(t *testing.T) {
	for msg, want := range map[string]bool{
		"ServerFaultCode: Cannot complete login due to an incorrect user name or password.": true,
		"Prism HTTP 401":                      true,
		"ServerFaultCode: NotAuthenticated":   true,
		"the password has expired":            true,
		"dial tcp 10.0.0.1:443: i/o timeout":  false,
		"context deadline exceeded":           false,
		"Prism HTTP 500":                      false,
		"x509: certificate signed by unknown": false,
	} {
		if got := isAuthError(errors.New(msg)); got != want {
			t.Errorf("isAuthError(%q) = %v, atteso %v", msg, got, want)
		}
	}
}

// Con la password scaduta si prova una sola sorgente dell'utenza, le altre
// non vengono contattate e le scansioni successive restano sospese finché la
// password non cambia; gli errori di rete non sospendono niente.
func TestScanSuspendsUserWithRejectedPassword(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cfg := LoadConfig()
	cfg.UsersVcenters = map[string][]string{
		"scaduta@d": {"a1", "a2", "a3", "a4", "a5"},
		"ok@d":      {"b1", "b2", "b3"},
		"rete@d":    {"c1", "c2"},
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	calls := map[string]int{}
	oldFetch, oldNotify := fetchSource, notifyRejected
	defer func() { fetchSource, notifyRejected = oldFetch, oldNotify }()
	fetchSource = func(a *App, e endpoint, pwd string) ([]VMInfo, error) {
		mu.Lock()
		calls[e.User]++
		mu.Unlock()
		switch e.User {
		case "scaduta@d":
			return nil, errors.New("ServerFaultCode: Cannot complete login due to an incorrect user name or password.")
		case "rete@d":
			return nil, errors.New("dial tcp: i/o timeout")
		}
		return []VMInfo{{Name: "vm-" + e.Host}}, nil
	}
	var notified []string
	notifyRejected = func(a *App, user string) { notified = append(notified, user) }

	a := &App{ctx: context.Background()}
	<-a.refreshInventory()

	if calls["scaduta@d"] != 1 || calls["ok@d"] != 3 || calls["rete@d"] != 2 {
		t.Fatalf("tentativi = %v: con la password rifiutata doveva esserci un solo login", calls)
	}
	if len(notified) != 1 || notified[0] != "scaduta@d" {
		t.Fatalf("avvisi = %v, atteso solo scaduta@d", notified)
	}
	res := a.searchInventory("vm-")
	suspended := 0
	for _, r := range res.Rows {
		if r.IsError && strings.Contains(r.State, "sospese") {
			suspended++
		}
	}
	if suspended != 4 { // a2..a5 non contattate
		t.Fatalf("righe sospese = %d, attese 4", suspended)
	}

	// seconda scansione: nessun nuovo tentativo per l'utenza sospesa
	<-a.refreshInventory()
	if calls["scaduta@d"] != 1 || len(notified) != 1 {
		t.Fatalf("dopo la seconda scansione tentativi=%d avvisi=%d: doveva restare sospesa", calls["scaduta@d"], len(notified))
	}
	if p := a.GetPasswordProblems(); len(p) != 1 || p[0].User != "scaduta@d" {
		t.Fatalf("problemi password = %+v", p)
	}

	// password aggiornata: l'utenza torna a essere interrogata
	a.invalidateUser("scaduta@d")
	<-a.refreshInventory()
	if calls["scaduta@d"] != 2 {
		t.Fatalf("dopo il cambio password tentativi=%d, atteso un nuovo tentativo", calls["scaduta@d"])
	}
}
