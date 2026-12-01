package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v1.5.0", "1.4.1", true},
		{"v1.4.1", "1.4.1", false},
		{"v1.4.0", "1.4.1", false},
		{"v1.10.0", "1.9.9", true}, // confronto numerico, non alfabetico
		{"v2.0", "1.99.99", true},
		{"v1.4.1.1", "1.4.1", true},
		{"v1.5.0-beta", "1.4.1", true},
		{"latest", "1.4.1", false}, // tag non numerico: nessun avviso
		{"v1.5.0", "", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.latest, c.current); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v, atteso %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestAppVersionFromWailsJSON(t *testing.T) {
	v := appVersion()
	if newerVersion("v"+v, "0.0.0") != true {
		t.Fatalf("productVersion di wails.json non valida: %q", v)
	}
}

// Risposta finta dell'API GitHub: versione più nuova con wheris.exe allegato.
func TestFetchLatestRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			http.Error(w, "serve lo User-Agent", http.StatusForbidden)
			return
		}
		fmt.Fprint(w, `{"tag_name":"v99.0.0","html_url":"https://github.com/BrokenSak/Wheris/releases/tag/v99.0.0",
		  "draft":false,"prerelease":false,
		  "assets":[{"name":"wheris.exe","browser_download_url":"https://github.com/BrokenSak/Wheris/releases/download/v99.0.0/wheris.exe"}]}`)
	}))
	defer srv.Close()
	old := latestReleaseURL
	latestReleaseURL = srv.URL
	defer func() { latestReleaseURL = old }()

	info, err := fetchLatestRelease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Latest != "99.0.0" || info.Current != appVersion() ||
		info.DownloadURL != "https://github.com/BrokenSak/Wheris/releases/download/v99.0.0/wheris.exe" {
		t.Fatalf("esito inatteso: %+v", info)
	}
}
