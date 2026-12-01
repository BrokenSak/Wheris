package main

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/vmware/govmomi/vim25/soap"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Apertura delle console delle sorgenti (link nella colonna Sorgente).

// vpxScheme indica un vCenter da aprire nel vSphere Client installato invece
// che nel browser (i 5.5: niente client HTML5 utilizzabile).
const vpxScheme = "vpxclient"

// openInDefaultBrowser apre l'URL nel browser predefinito dell'utente. Si
// passa da explorer.exe: anche quando Wheris è elevato, l'URL lo apre la shell
// dell'utente, quindi con il suo browser predefinito e senza privilegi
// (aprirlo direttamente da un processo elevato avvia il browser elevato,
// spesso non quello predefinito).
func openInDefaultBrowser(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New(tr("err.badAddress"))
	}
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe "` + u.String() + `"`}
	return cmd.Start() // explorer.exe esce con codice 1 anche quando riesce
}

// findVpxClient cerca VpxClient.exe (vSphere Client per Windows).
func findVpxClient() string {
	rel := `VMware\Infrastructure\Virtual Infrastructure Client\Launcher\VpxClient.exe`
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), rel),
		filepath.Join(os.Getenv("ProgramFiles"), rel),
	}
	for _, k := range []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\VpxClient.exe`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\App Paths\VpxClient.exe`,
	} {
		if key, err := registry.OpenKey(registry.LOCAL_MACHINE, k, registry.QUERY_VALUE); err == nil {
			if p, _, err := key.GetStringValue(""); err == nil {
				candidates = append(candidates, strings.Trim(p, `"`))
			}
			key.Close()
		}
	}
	// cartella di installazione registrata dal programma di installazione
	for _, root := range []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, root, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			sk, err := registry.OpenKey(registry.LOCAL_MACHINE, root+`\`+n, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			name, _, _ := sk.GetStringValue("DisplayName")
			loc, _, _ := sk.GetStringValue("InstallLocation")
			sk.Close()
			if loc != "" && strings.Contains(strings.ToLower(name), "vsphere client") {
				candidates = append(candidates,
					filepath.Join(loc, `Launcher\VpxClient.exe`), filepath.Join(loc, "VpxClient.exe"))
			}
		}
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
}

// openInVpxClient apre il vSphere Client già puntato sul vCenter, con
// l'utenza compilata. La password non viene passata (sarebbe visibile tra
// gli argomenti del processo): la si inserisce a mano o con Easy Login.
func openInVpxClient(host, user string) error {
	exe := findVpxClient()
	if exe == "" {
		return errors.New(tr("err.noVpxClient"))
	}
	cmd := exec.Command(exe, "-s", host, "-u", user)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		return err
	}
	cmd.Process.Release()
	return nil
}

// endpointHostname è il nome host di una sorgente configurata.
func endpointHostname(t endpoint) string {
	if t.Kind == "prism" {
		pu, err := url.Parse(prismBaseURL(t.Host))
		if err != nil {
			return ""
		}
		return pu.Hostname()
	}
	su, err := soap.ParseURL(t.Host)
	if err != nil {
		return ""
	}
	return su.Hostname()
}

// OpenSourceURL apre la console di una sorgente: nel browser predefinito, o
// nel vSphere Client per i vCenter 5.5. Solo per host configurati (il
// frontend non può aprire indirizzi qualsiasi). Restituisce "" o l'errore.
func (a *App) OpenSourceURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != vpxScheme) {
		return tr("err.badAddress")
	}
	for _, t := range configuredEndpoints() {
		h := endpointHostname(t)
		if h == "" || !strings.EqualFold(h, u.Hostname()) {
			continue
		}
		if u.Scheme == vpxScheme {
			err = openInVpxClient(u.Host, t.User)
		} else {
			err = openInDefaultBrowser(raw)
		}
		if err != nil {
			logf("apertura console %s non riuscita: %v", raw, err)
			return err.Error()
		}
		return ""
	}
	return tr("err.notConfig")
}
