package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownloadVerified(t *testing.T) {
	exe := append([]byte("MZ"), []byte(strings.Repeat("dove", 50000))...)
	sum := sha256.Sum256(exe)
	good := "sha256:" + hex.EncodeToString(sum[:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wheris.exe":
			w.Write(exe)
		case "/troncato.exe":
			w.Write(exe[:1000])
		case "/testo.exe":
			w.Write([]byte("<html>non sono un exe</html>"))
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	ctx := context.Background()

	var last int
	dest := filepath.Join(dir, "ok.new")
	if err := downloadVerified(ctx, srv.URL+"/wheris.exe", dest, good, int64(len(exe)), func(p int) { last = p }); err != nil {
		t.Fatalf("download corretto rifiutato: %v", err)
	}
	if last != 100 {
		t.Errorf("avanzamento finale %d%%, atteso 100%%", last)
	}

	bad := "sha256:" + strings.Repeat("0", 64)
	for name, c := range map[string]struct {
		path, digest string
		size         int64
	}{
		"impronta sbagliata": {"/wheris.exe", bad, int64(len(exe))},
		"senza impronta":     {"/wheris.exe", "", int64(len(exe))},
		"file troncato":      {"/troncato.exe", good, int64(len(exe))},
		"non è un exe":       {"/testo.exe", "sha256:" + hexSum([]byte("<html>non sono un exe</html>")), 0},
	} {
		if err := downloadVerified(ctx, srv.URL+c.path, filepath.Join(dir, "x.new"), c.digest, c.size, nil); err == nil {
			t.Errorf("%s: download accettato, doveva essere rifiutato", name)
		}
	}
}

func hexSum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestReplaceExecutable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "wheris.exe")
	newFile := filepath.Join(dir, "wheris.exe.new")
	os.WriteFile(exe, []byte("vecchio"), 0o644)
	os.WriteFile(newFile, []byte("nuovo"), 0o644)

	if err := replaceExecutable(exe, newFile); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "nuovo" {
		t.Fatalf("wheris.exe = %q, atteso il nuovo", b)
	}
	if b, _ := os.ReadFile(exe + ".old"); string(b) != "vecchio" {
		t.Fatalf("wheris.exe.old = %q, atteso il vecchio", b)
	}

	// se il nuovo file manca si ripristina il vecchio exe
	os.WriteFile(exe, []byte("in uso"), 0o644)
	if err := replaceExecutable(exe, filepath.Join(dir, "inesistente.new")); err == nil {
		t.Fatal("doveva fallire")
	}
	if b, _ := os.ReadFile(exe); string(b) != "in uso" {
		t.Fatalf("dopo l'errore wheris.exe = %q, doveva restare quello in uso", b)
	}
}
