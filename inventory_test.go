package main

import (
	"errors"
	"os"
	"testing"
	"time"
)

func TestVcenterUIURL(t *testing.T) {
	cases := []struct{ host, version, want string }{
		{"vc01.dominio", "8.0.2", "https://vc01.dominio/ui/"},
		{"vc01.dominio", "6.5.0", "https://vc01.dominio/ui/"},
		{"vc01.dominio", "6.7.0", "https://vc01.dominio/ui/"},
		{"vc01.dominio", "6.0.0", "https://vc01.dominio/vsphere-client/"},
		{"vc01.dominio", "5.5.0", "vpxclient://vc01.dominio"}, // vSphere Client installato
		{"vc01.dominio", "", "https://vc01.dominio/ui/"},      // versione ignota (errore di login)
		{"https://vc01.dominio:8443/sdk", "7.0.3", "https://vc01.dominio:8443/ui/"},
	}
	for _, c := range cases {
		if got := vcenterUIURL(c.host, c.version); got != c.want {
			t.Errorf("vcenterUIURL(%q, %q) = %q, atteso %q", c.host, c.version, got, c.want)
		}
	}
	if got := prismUIURL("pc01.dominio"); got != "https://pc01.dominio:9440/" {
		t.Errorf("prismUIURL = %q", got)
	}
}

// Con l'inventario già in memoria la ricerca non contatta nessun vCenter:
// filtra per nome, IP o host, mostra gli endpoint in errore e ignora
// quelli tolti dalla configurazione.
func TestSearchInventoryFromMemory(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cfg := LoadConfig()
	cfg.UsersVcenters = map[string][]string{"u@d": {"vc1", "vc2"}}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(os.Getenv("APPDATA"))

	now := time.Now()
	a := &App{}
	a.inv.entries = map[string]*invEntry{
		endpoint{"vcenter", "u@d", "vc1"}.key(): {at: now, vms: []VMInfo{
			{Name: "db-prod-01", IP: "10.0.0.5", Host: "esx-01", VCenter: "vc1"},
			{Name: "web-01", IP: "10.0.0.9", Host: "esx-02", VCenter: "vc1"},
		}},
		endpoint{"vcenter", "u@d", "vc2"}.key():     {at: now, err: errors.New("login fallito")},
		endpoint{"vcenter", "u@d", "vecchio"}.key(): {at: now, vms: []VMInfo{{Name: "db-old"}}},
	}

	res := a.searchInventory("db")
	if len(res.Rows) != 2 {
		t.Fatalf("righe = %+v", res.Rows)
	}
	var foundVM, foundErr bool
	for _, r := range res.Rows {
		switch {
		case r.Name == "db-prod-01":
			foundVM = true
		case r.IsError && r.VCenter == "vc2":
			foundErr = true
		case r.Name == "db-old":
			t.Fatal("mostrata una VM di un endpoint non più configurato")
		}
	}
	if !foundVM || !foundErr || res.Refreshing {
		t.Fatalf("esito inatteso: %+v", res)
	}
	if got := a.searchInventory("10.0.0.9"); len(got.Rows) != 2 { // web-01 + riga d'errore
		t.Fatalf("ricerca per IP = %+v", got.Rows)
	}
}
