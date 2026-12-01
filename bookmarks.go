package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Lettura dei segnalibri di Google Chrome (file JSON "Bookmarks" di ogni profilo).

type Bookmark struct {
	Name   string `json:"name"`
	Host   string `json:"host"`
	Folder string `json:"folder"`
}

type chromeNode struct {
	Type     string       `json:"type"`
	Name     string       `json:"name"`
	URL      string       `json:"url"`
	Children []chromeNode `json:"children"`
}

// Le radici si leggono una per una: alcune versioni di Chrome mettono in
// "roots" anche valori che non sono cartelle (es. "sync_transaction_version":
// "12"), e con una mappa tipizzata un solo valore strano faceva fallire la
// lettura di tutto il profilo, lasciando l'import vuoto.
type chromeFile struct {
	Roots map[string]json.RawMessage `json:"roots"`
}

// parseBookmarks aggiunge a out i segnalibri di un file Bookmarks.
func parseBookmarks(data []byte, out *[]Bookmark, seen map[string]bool) {
	var f chromeFile
	if json.Unmarshal(data, &f) != nil {
		return
	}
	// ordine fisso (prima la barra dei preferiti): con lo stesso host in due
	// radici vince sempre la stessa cartella, non una a caso
	names := make([]string, 0, len(f.Roots))
	for n := range f.Roots {
		names = append(names, n)
	}
	rank := map[string]int{"bookmark_bar": 0, "other": 1, "synced": 2}
	sort.Slice(names, func(i, j int) bool {
		ri, iok := rank[names[i]]
		rj, jok := rank[names[j]]
		if !iok {
			ri = 3
		}
		if !jok {
			rj = 3
		}
		if ri != rj {
			return ri < rj
		}
		return names[i] < names[j]
	})
	for _, n := range names {
		var root chromeNode
		if json.Unmarshal(f.Roots[n], &root) != nil {
			continue
		}
		// si parte dai figli delle radici, così "Barra dei preferiti" ecc.
		// non finisce nel percorso delle cartelle
		for _, c := range root.Children {
			walkBookmarks(c, "", out, seen)
		}
	}
}

func walkBookmarks(node chromeNode, folder string, out *[]Bookmark, seen map[string]bool) {
	if node.Type == "url" && node.URL != "" {
		if u, err := url.Parse(node.URL); err == nil &&
			(u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" {
			host := u.Hostname()
			if !seen[host] {
				seen[host] = true
				name := strings.TrimSpace(node.Name)
				if name == "" {
					name = host
				}
				*out = append(*out, Bookmark{Name: name, Host: host, Folder: folder})
			}
		}
		return
	}
	sub := folder
	if node.Type == "folder" && node.Name != "" {
		if sub == "" {
			sub = node.Name
		} else {
			sub += " / " + node.Name
		}
	}
	for _, c := range node.Children {
		walkBookmarks(c, sub, out, seen)
	}
}

// ReadChromeBookmarks legge i segnalibri di tutti i profili Chrome locali,
// un host per segnalibro, senza duplicati, con il percorso della cartella.
func ReadChromeBookmarks() []Bookmark {
	userData := filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "User Data")
	paths, _ := filepath.Glob(filepath.Join(userData, "*", "Bookmarks"))

	var out []Bookmark
	seen := map[string]bool{}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			parseBookmarks(data, &out, seen)
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Folder != out[j].Folder {
			return strings.ToLower(out[i].Folder) < strings.ToLower(out[j].Folder)
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}
