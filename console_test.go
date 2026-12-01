package main

import "testing"

// OpenSourceURL apre solo sorgenti configurate, con schemi ammessi: tutti i
// casi qui vengono rifiutati prima di lanciare qualunque programma.
func TestOpenSourceURLRejects(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cfg := LoadConfig()
	cfg.UsersVcenters = map[string][]string{"u@d": {"vc1.dominio"}}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a := &App{}
	for _, raw := range []string{
		"https://altro.dominio/ui/",        // host non configurato
		"vpxclient://altro.dominio",        // idem, per il vSphere Client
		"file:///C:/Windows/System32/calc", // schema non ammesso
		"javascript:alert(1)",
		"http://vc1.dominio/ui/", // solo https per il browser
	} {
		if err := a.OpenSourceURL(raw); err == "" {
			t.Errorf("OpenSourceURL(%q) accettato, doveva essere rifiutato", raw)
		}
	}
	if err := openInDefaultBrowser("file:///C:/Windows/System32/calc.exe"); err == nil {
		t.Error("openInDefaultBrowser deve accettare solo http/https")
	}
}

// Un 5.5 che dà errore di login viene comunque aperto nel vSphere Client,
// usando la versione vista all'ultimo collegamento riuscito.
func TestUIURLUsesLastKnownVersion(t *testing.T) {
	knownVersions.Store("vc55.dominio", "5.5.0")
	defer knownVersions.Delete("vc55.dominio")
	row := errorRow(endpoint{"vcenter", "u@d", "vc55.dominio"}, errTest)
	if row.UIURL != "vpxclient://vc55.dominio" {
		t.Fatalf("UIURL = %q", row.UIURL)
	}
}

var errTest = errString("login fallito")

type errString string

func (e errString) Error() string { return string(e) }
