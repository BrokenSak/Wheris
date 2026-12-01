package main

import (
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/session"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/soap"
	"github.com/vmware/govmomi/vim25/types"
)

// VMInfo usa le stesse chiavi JSON della tabella (name, vcenter, cluster, ...).
type VMInfo struct {
	Name      string `json:"name"`
	IP        string `json:"ip"`
	VCenter   string `json:"vcenter"`
	Cluster   string `json:"cluster"`
	Host      string `json:"host"`
	State     string `json:"state"`
	OS        string `json:"type"`
	CPU       string `json:"cpu"`
	RAM       string `json:"ram"`
	Space     string `json:"allocated_space"`
	Datastore string `json:"datastore"`
	IsError   bool   `json:"is_error"`
	UIURL     string `json:"ui_url"` // console di login della sorgente
}

const vcTimeout = 60 * time.Second

func connect(ctx context.Context, host, username, password string) (*govmomi.Client, error) {
	u, err := soap.ParseURL(host)
	if err != nil {
		return nil, err
	}

	// insecure=true: i vCenter interni usano quasi sempre certificati self-signed
	sc := soap.NewClient(u, true)
	legacyTLS(sc.DefaultTransport().TLSClientConfig)

	// Versione API: govmomi parla di default la 9.x, che i vCenter 5.5/6.x non
	// conoscono. Si usa quella dichiarata dal server; se non risponde si tiene
	// il default e ci pensa il login a dare l'errore vero.
	negotiateVersion(ctx, sc)
	logf("    %s: versione API negoziata %q (%s)", host, sc.Version, sc.Namespace)

	vc, err := vim25.NewClient(ctx, sc)
	if err != nil {
		return nil, err
	}
	about := vc.ServiceContent.About
	logf("    %s: %s %s build %s", host, about.Name, about.Version, about.Build)
	knownVersions.Store(host, about.Version)
	c := &govmomi.Client{Client: vc, SessionManager: session.NewManager(vc)}
	if err := c.Login(ctx, url.UserPassword(username, password)); err != nil {
		return nil, err
	}
	return c, nil
}

// legacyTLS apre il client TLS ai vCenter 5.5: TLS 1.0/1.1 e cifrari con
// scambio chiavi RSA o 3DES, che Go non propone più di default. Il server
// sceglie comunque il cifrario più forte che conosce, quindi i vCenter
// recenti continuano a negoziare TLS 1.2/1.3 come prima.
func legacyTLS(cfg *tls.Config) {
	cfg.MinVersion = tls.VersionTLS10
	var ids []uint16
	for _, s := range tls.CipherSuites() {
		ids = append(ids, s.ID)
	}
	for _, s := range tls.InsecureCipherSuites() {
		ids = append(ids, s.ID)
	}
	cfg.CipherSuites = ids
}

// negotiateVersion legge /sdk/vimServiceVersions.xml (come UseServiceVersion
// di govmomi, ma con il context, così un host muto non blocca la ricerca).
func negotiateVersion(ctx context.Context, sc *soap.Client) {
	u := sc.URL()
	u.Path = "/sdk/vimServiceVersions.xml"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return
	}
	res, err := sc.Client.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return
	}
	// Il file elenca più namespace: i vCenter 5.5 hanno anche urn:vim2
	// (API 2.0, senza ViewManager), a volte per primo. Si usa solo urn:vim25.
	var v struct {
		Namespaces []struct {
			Name    string `xml:"name"`
			Version string `xml:"version"`
		} `xml:"namespace"`
	}
	if xml.NewDecoder(res.Body).Decode(&v) != nil {
		return
	}
	for _, ns := range v.Namespaces {
		if ns.Name == "urn:vim25" && ns.Version != "" {
			sc.Namespace = ns.Name
			sc.Version = ns.Version
			return
		}
	}
}

// FetchVMs recupera tutte le VM di un vCenter con cluster, host, stato,
// OS, vCPU, RAM, spazio allocato e datastore.
func FetchVMs(parent context.Context, host, username, password string) ([]VMInfo, error) {
	ctx, cancel := context.WithTimeout(parent, vcTimeout)
	defer cancel()

	c, err := connect(ctx, host, username, password)
	if err != nil {
		return nil, err
	}
	defer c.Logout(ctx)

	// senza ViewManager (API troppo vecchia) view.NewManager andrebbe in panic
	if c.Client.ServiceContent.ViewManager == nil {
		return nil, errors.New(tr("err.noViewMgr", c.Client.Version))
	}
	m := view.NewManager(c.Client)
	root := c.Client.ServiceContent.RootFolder

	// VM con le sole proprietà che servono, via property collector
	vmView, err := m.CreateContainerView(ctx, root, []string{"VirtualMachine"}, true)
	if err != nil {
		return nil, err
	}
	defer vmView.Destroy(ctx)

	var vms []mo.VirtualMachine
	err = vmView.Retrieve(ctx, []string{"VirtualMachine"}, []string{
		"name", "runtime.powerState", "runtime.host",
		"config.hardware.numCPU", "config.hardware.memoryMB",
		"summary.config.guestFullName", "summary.storage", "datastore",
		"guest.ipAddress", "guest.net",
	}, &vms)
	if err != nil {
		return nil, err
	}
	logf("    %s: lette %d VM", host, len(vms))

	// Host: nome e parent (cluster) per risolvere i riferimenti delle VM
	hostView, err := m.CreateContainerView(ctx, root, []string{"HostSystem"}, true)
	if err != nil {
		return nil, err
	}
	defer hostView.Destroy(ctx)

	var hosts []mo.HostSystem
	if err := hostView.Retrieve(ctx, []string{"HostSystem"}, []string{"name", "parent"}, &hosts); err != nil {
		logf("    %s: lettura host non riuscita: %v", host, err)
	}
	logf("    %s: letti %d host", host, len(hosts))

	hostName := map[string]string{}
	hostParent := map[string]*types.ManagedObjectReference{}
	for _, h := range hosts {
		hostName[h.Self.Value] = h.Name
		hostParent[h.Self.Value] = h.Parent
	}

	// Nomi di cluster e datastore risolti in un'unica chiamata
	var refs []types.ManagedObjectReference
	seen := map[string]bool{}
	addRef := func(r types.ManagedObjectReference) {
		if !seen[r.Value] {
			seen[r.Value] = true
			refs = append(refs, r)
		}
	}
	for _, p := range hostParent {
		if p != nil {
			addRef(*p)
		}
	}
	for _, vm := range vms {
		for _, ds := range vm.Datastore {
			addRef(ds)
		}
	}

	entityName := map[string]string{}
	if len(refs) > 0 {
		var entities []mo.ManagedEntity
		pc := property.DefaultCollector(c.Client)
		if err := pc.Retrieve(ctx, refs, []string{"name"}, &entities); err == nil {
			for _, e := range entities {
				entityName[e.Self.Value] = e.Name
			}
		}
	}

	logf("    %s: risolti %d nomi di cluster/datastore", host, len(entityName))
	ui := vcenterUIURL(host, c.Client.ServiceContent.About.Version)
	results := make([]VMInfo, 0, len(vms))
	for _, vm := range vms {
		info := VMInfo{
			Name: vm.Name, VCenter: host, UIURL: ui,
			IP: "-", Cluster: "-", Host: "-", State: "-", OS: "-",
			CPU: "-", RAM: "-", Space: "-", Datastore: "-",
		}

		if vm.Guest != nil {
			if ips := collectIPs(vm.Guest); len(ips) > 0 {
				info.IP = strings.Join(ips, ", ")
			}
		}

		if vm.Runtime.PowerState != "" {
			info.State = strings.TrimPrefix(string(vm.Runtime.PowerState), "powered")
		}
		if vm.Runtime.Host != nil {
			if n, ok := hostName[vm.Runtime.Host.Value]; ok {
				info.Host = n
			}
			if p := hostParent[vm.Runtime.Host.Value]; p != nil {
				if n, ok := entityName[p.Value]; ok {
					info.Cluster = n
				}
			}
		}
		if vm.Config != nil {
			if vm.Config.Hardware.NumCPU > 0 {
				info.CPU = fmt.Sprintf("%d", vm.Config.Hardware.NumCPU)
			}
			if vm.Config.Hardware.MemoryMB > 0 {
				info.RAM = fmt.Sprintf("%d", vm.Config.Hardware.MemoryMB/1024)
			}
		}
		if vm.Summary.Config.GuestFullName != "" {
			info.OS = vm.Summary.Config.GuestFullName
		}
		if s := vm.Summary.Storage; s != nil {
			gb := float64(s.Committed+s.Uncommitted) / (1 << 30)
			info.Space = fmt.Sprintf("%.0f", gb)
		}
		var dsNames []string
		for _, ds := range vm.Datastore {
			if n, ok := entityName[ds.Value]; ok {
				dsNames = append(dsNames, n)
			}
		}
		if len(dsNames) > 0 {
			sort.Strings(dsNames)
			info.Datastore = strings.Join(dsNames, ", ")
		}

		results = append(results, info)
	}

	return results, nil
}

// collectIPs raccoglie gli IP riportati dai VMware Tools: prima l'IP primario,
// poi quelli delle altre interfacce, senza duplicati né link-local.
func collectIPs(guest *types.GuestInfo) []string {
	var ips []string
	seen := map[string]bool{}
	add := func(ip string) {
		if ip == "" || seen[ip] ||
			strings.HasPrefix(ip, "169.254.") || strings.HasPrefix(strings.ToLower(ip), "fe80") {
			return
		}
		seen[ip] = true
		ips = append(ips, ip)
	}

	add(guest.IpAddress)
	for _, nic := range guest.Net {
		for _, ip := range nic.IpAddress {
			add(ip)
		}
	}
	return ips
}

// TestConnection verifica il login su un vCenter.
func TestConnection(parent context.Context, host, username, password string) error {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()

	c, err := connect(ctx, host, username, password)
	if err != nil {
		return err
	}
	c.Logout(ctx)
	return nil
}
