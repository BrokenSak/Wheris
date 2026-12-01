package main

import (
	"encoding/xml"
	"strings"
	"testing"
	"unsafe"
)

// SHELLEXECUTEINFOW su Windows a 64 bit è di 112 byte: con una dimensione
// sbagliata ShellExecuteEx rifiuta la chiamata.
func TestShellExecuteInfoSize(t *testing.T) {
	if s := unsafe.Sizeof(shellExecuteInfo{}); s != 112 {
		t.Fatalf("sizeof(SHELLEXECUTEINFOW) = %d, attesi 112", s)
	}
}

// L'XML dell'operazione pianificata deve restare valido anche con
// caratteri speciali nel percorso.
func TestTaskXMLWellFormed(t *testing.T) {
	exe := `C:\Utenti\R&D <prova>\Wheris\wheris.exe`
	def := taskDefinition(`DOMINIO\utente`, exe)
	// encoding="UTF-16" nella dichiarazione: per il parser Go si toglie
	def = strings.Replace(def, ` encoding="UTF-16"`, "", 1)

	var task struct {
		Command  string   `xml:"Actions>Exec>Command"`
		Args     string   `xml:"Actions>Exec>Arguments"`
		RunLevel string   `xml:"Principals>Principal>RunLevel"`
		Battery  string   `xml:"Settings>DisallowStartIfOnBatteries"`
		Limit    string   `xml:"Settings>ExecutionTimeLimit"`
		Triggers []string `xml:"Triggers"`
	}
	if err := xml.Unmarshal([]byte(def), &task); err != nil {
		t.Fatalf("XML non valido: %v", err)
	}
	// --from-task impedisce che l'istanza lanciata dall'operazione la rilanci
	if task.Command != exe || task.Args != trayArg+" "+fromTaskArg || task.RunLevel != "HighestAvailable" ||
		task.Battery != "false" || task.Limit != "PT0S" || len(task.Triggers) != 0 {
		t.Fatalf("contenuto inatteso: %+v", task)
	}
}

func TestRunCommandQuoted(t *testing.T) {
	got := runCommand(`C:\Program Files\Wheris\wheris.exe`)
	if want := `"C:\Program Files\Wheris\wheris.exe" --tray`; got != want {
		t.Fatalf("voce Run = %s, attesa %s", got, want)
	}
}
