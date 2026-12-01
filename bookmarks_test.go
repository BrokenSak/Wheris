package main

import "testing"

// File Bookmarks con una radice non-cartella e cartelle annidate: le
// cartelle diventano solo il percorso, mai un endpoint.
func TestParseBookmarks(t *testing.T) {
	data := []byte(`{
	  "checksum": "x",
	  "roots": {
	    "bookmark_bar": {"type": "folder", "name": "Barra dei preferiti", "children": [
	      {"type": "folder", "name": "vCenter", "children": [
	        {"type": "url", "name": "VC prod", "url": "https://vc-prd.example.local/ui/"},
	        {"type": "folder", "name": "DR", "children": [
	          {"type": "url", "name": "", "url": "https://vc-dr.example.local/"}
	        ]}
	      ]},
	      {"type": "url", "name": "Intranet", "url": "http://intranet.example.local"},
	      {"type": "url", "name": "Script", "url": "javascript:void(0)"}
	    ]},
	    "other": {"type": "folder", "name": "Altri", "children": [
	      {"type": "url", "name": "Doppione", "url": "https://vc-prd.example.local/other"}
	    ]},
	    "sync_transaction_version": "42"
	  },
	  "version": 1
	}`)

	var out []Bookmark
	parseBookmarks(data, &out, map[string]bool{})

	want := map[string]string{ // host -> cartella
		"vc-prd.example.local":   "vCenter",
		"vc-dr.example.local":    "vCenter / DR",
		"intranet.example.local": "",
	}
	if len(out) != len(want) {
		t.Fatalf("trovati %d segnalibri, attesi %d: %+v", len(out), len(want), out)
	}
	for _, b := range out {
		folder, ok := want[b.Host]
		if !ok {
			t.Errorf("host inatteso %q (cartella trattata come endpoint?)", b.Host)
		} else if b.Folder != folder {
			t.Errorf("%s: cartella %q, attesa %q", b.Host, b.Folder, folder)
		}
	}
}
