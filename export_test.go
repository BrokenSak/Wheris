package main

import (
	"bytes"
	"encoding/csv"
	"testing"
)

// Il CSV deve aprirsi in Excel: BOM UTF-8, separatore scelto, virgolette e
// separatori dentro i valori gestiti, accenti intatti.
func TestBuildCSV(t *testing.T) {
	headers := []string{"Nome", "IP", "Sistema operativo"}
	rows := [][]string{
		{"web-prod-01", "10.0.0.1, 10.0.0.2", `Windows "Server"; 2022`},
		{"città-01", "-", "Ubuntu"},
	}
	data, err := buildCSV(headers, rows, ';')
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("manca il BOM UTF-8")
	}
	r := csv.NewReader(bytes.NewReader(data[3:]))
	r.Comma = ';'
	got, err := r.ReadAll()
	if err != nil {
		t.Fatalf("CSV non rileggibile: %v", err)
	}
	if len(got) != 3 || got[1][2] != `Windows "Server"; 2022` || got[2][0] != "città-01" || got[1][1] != "10.0.0.1, 10.0.0.2" {
		t.Fatalf("contenuto inatteso: %q", got)
	}
}
