package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Processo figlio che va in panic in una goroutine, come farebbe la scansione
// di un vCenter: lo stack deve finire in crash.log.
func TestHelperPanic(t *testing.T) {
	if os.Getenv("DOVE_HELPER_PANIC") == "" {
		t.Skip("solo come processo figlio")
	}
	initLogging()
	logf("prima del panic")
	done := make(chan struct{})
	go func() {
		defer close(done)
		var m map[string]int
		m["boom"] = 1 // panic: assignment to entry in nil map
	}()
	<-done
	time.Sleep(time.Second)
}

func TestCrashIsCapturedAndBundled(t *testing.T) {
	appdata := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=TestHelperPanic")
	cmd.Env = append(os.Environ(), "DOVE_HELPER_PANIC=1", "APPDATA="+appdata)
	err := cmd.Run()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 2 {
		t.Fatalf("il figlio doveva uscire con codice 2 (panic), invece: %v", err)
	}

	crashLog := filepath.Join(appdata, appName, crashName)
	b, _ := os.ReadFile(crashLog)
	if !strings.Contains(string(b), "assignment to entry in nil map") || !strings.Contains(string(b), "logging_test.go") {
		t.Fatalf("crash.log senza lo stack del panic:\n%s", b)
	}
	if !crashed(2, crashLog) {
		t.Fatal("un panic deve essere riconosciuto come crash")
	}

	t.Setenv("APPDATA", appdata)
	bundle := buildLogBundle("prova", false)
	for _, want := range []string{"assignment to entry in nil map", "prima del panic", "Motivo: prova"} {
		if !strings.Contains(bundle, want) {
			t.Errorf("il pacchetto log non contiene %q", want)
		}
	}
}

func TestCrashedRules(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "crash.log")
	os.WriteFile(empty, nil, 0o644)
	cases := []struct {
		code uint32
		want bool
	}{
		{0, false},         // Esci dalla tray
		{1, false},         // Termina attività
		{0xC0000005, true}, // violazione di accesso (crash nativo)
		{0xC0000409, true}, // stack buffer overrun
	}
	for _, c := range cases {
		if got := crashed(c.code, empty); got != c.want {
			t.Errorf("crashed(0x%X) = %v, atteso %v", c.code, got, c.want)
		}
	}
}
