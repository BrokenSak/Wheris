package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Esportazione CSV della tabella dei risultati, pensata per Excel: separatore
// di elenco delle impostazioni internazionali di Windows (";" in italiano,
// "," in inglese) e BOM UTF-8, altrimenti Excel sbaglia colonne e accenti.

// listSeparator legge il separatore di elenco dell'utente ("," se assente).
func listSeparator() rune {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\International`, registry.QUERY_VALUE)
	if err != nil {
		return ','
	}
	defer k.Close()
	s, _, err := k.GetStringValue("sList")
	if err != nil || len([]rune(s)) != 1 {
		return ','
	}
	return []rune(s)[0]
}

// buildCSV produce il contenuto del file (con BOM UTF-8).
func buildCSV(headers []string, rows [][]string, sep rune) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	w.Comma = sep
	w.UseCRLF = true
	if err := w.Write(headers); err != nil {
		return nil, err
	}
	if err := w.WriteAll(rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ExportCSV chiede dove salvare e scrive il file. Restituisce il percorso
// ("" se l'utente ha annullato).
func (a *App) ExportCSV(headers []string, rows [][]string) (string, error) {
	dir, _ := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:            tr("dlg.exportTitle"),
		DefaultDirectory: dir,
		DefaultFilename:  "wheris-" + time.Now().Format("20060102-1504") + ".csv",
		Filters:          []wruntime.FileFilter{{DisplayName: "CSV (*.csv)", Pattern: "*.csv"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if filepath.Ext(path) == "" {
		path += ".csv"
	}
	data, err := buildCSV(headers, rows, listSeparator())
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	logf("esportate %d righe in CSV", len(rows))
	return path, nil
}
