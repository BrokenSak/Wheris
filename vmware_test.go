package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vmware/govmomi/vim25/soap"
)

// Un server che parla solo TLS 1.0 con scambio chiavi RSA, come un vCenter
// 5.5 non aggiornato: il client di default di Go non ci entra, quello
// configurato da legacyTLS sì, e la versione API viene presa dal server.
func TestLegacyVCenterHandshakeAndVersion(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sdk/vimServiceVersions.xml" {
			// come un vCenter 5.5 vero: dopo urn:vim25 c'è urn:vim2 (API 2.0,
			// senza ViewManager); la 1.5.1 prendeva quest'ultimo e crashava
			fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8" ?>
<namespaces version="1.0">
  <namespace><name>urn:vim25</name><version>5.5</version>
    <priorVersions><version>5.1</version><version>5.0</version></priorVersions></namespace>
  <namespace><name>urn:vim2</name><version>2.0</version></namespace>
</namespaces>`)
			return
		}
		http.NotFound(w, r)
	}))
	srv.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS10,
		MaxVersion:   tls.VersionTLS10,
		CipherSuites: []uint16{tls.TLS_RSA_WITH_AES_128_CBC_SHA},
	}
	srv.StartTLS()
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	u, err := soap.ParseURL(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	// senza legacyTLS l'handshake deve fallire (è il problema di partenza)
	plain := soap.NewClient(u, true)
	negotiateVersion(ctx, plain)
	if plain.Version == "5.5" {
		t.Fatal("il client di default non dovrebbe riuscire a parlare TLS 1.0/RSA")
	}

	sc := soap.NewClient(u, true)
	legacyTLS(sc.DefaultTransport().TLSClientConfig)
	negotiateVersion(ctx, sc)
	if sc.Version != "5.5" || sc.Namespace != "urn:vim25" {
		t.Fatalf("versione negoziata = %q %q, attesa 5.5 urn:vim25", sc.Version, sc.Namespace)
	}
}
