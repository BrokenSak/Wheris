package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client per Nutanix Prism Central (REST API v3).

const prismPageSize = 500

func prismBaseURL(host string) string {
	host = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://"), "/")
	if !strings.Contains(host, ":") {
		host += ":9440"
	}
	return "https://" + host
}

func prismHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 45 * time.Second,
		Transport: &http.Transport{
			// come per i vCenter: certificati self-signed sugli apparati interni
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
}

func prismPost(ctx context.Context, client *http.Client, url, user, pwd string, payload any, out any) error {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.SetBasicAuth(user, pwd)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("Prism HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type ntnxVMList struct {
	Metadata struct {
		TotalMatches int `json:"total_matches"`
	} `json:"metadata"`
	Entities []struct {
		Status struct {
			Name             string `json:"name"`
			ClusterReference struct {
				Name string `json:"name"`
			} `json:"cluster_reference"`
			Resources struct {
				PowerState        string `json:"power_state"`
				NumSockets        int    `json:"num_sockets"`
				NumVcpusPerSocket int    `json:"num_vcpus_per_socket"`
				MemorySizeMib     int64  `json:"memory_size_mib"`
				HostReference     struct {
					UUID string `json:"uuid"`
					Name string `json:"name"`
				} `json:"host_reference"`
				NicList []struct {
					IPEndpointList []struct {
						IP string `json:"ip"`
					} `json:"ip_endpoint_list"`
				} `json:"nic_list"`
				DiskList []struct {
					DiskSizeBytes    int64 `json:"disk_size_bytes"`
					DeviceProperties struct {
						DeviceType string `json:"device_type"`
					} `json:"device_properties"`
				} `json:"disk_list"`
				GuestTools struct {
					NGT struct {
						GuestOsVersion string `json:"guest_os_version"`
					} `json:"nutanix_guest_tools"`
				} `json:"guest_tools"`
			} `json:"resources"`
		} `json:"status"`
	} `json:"entities"`
}

type ntnxHostList struct {
	Entities []struct {
		Metadata struct {
			UUID string `json:"uuid"`
		} `json:"metadata"`
		Status struct {
			Name string `json:"name"`
		} `json:"status"`
	} `json:"entities"`
}

// FetchNutanixVMs recupera tutte le VM di un Prism Central.
func FetchNutanixVMs(parent context.Context, host, username, password string) ([]VMInfo, error) {
	ctx, cancel := context.WithTimeout(parent, vcTimeout)
	defer cancel()

	base := prismBaseURL(host)
	client := prismHTTPClient()

	// nomi degli host AHV per risolvere host_reference (best effort)
	hostNames := map[string]string{}
	var hosts ntnxHostList
	if err := prismPost(ctx, client, base+"/api/nutanix/v3/hosts/list", username, password,
		map[string]any{"kind": "host", "length": prismPageSize}, &hosts); err == nil {
		for _, h := range hosts.Entities {
			hostNames[h.Metadata.UUID] = h.Status.Name
		}
	}

	var results []VMInfo
	offset := 0
	for {
		var page ntnxVMList
		err := prismPost(ctx, client, base+"/api/nutanix/v3/vms/list", username, password,
			map[string]any{"kind": "vm", "length": prismPageSize, "offset": offset}, &page)
		if err != nil {
			return nil, err
		}

		for _, e := range page.Entities {
			r := e.Status.Resources
			info := VMInfo{
				Name: e.Status.Name, VCenter: host, UIURL: prismUIURL(host),
				IP: "-", Cluster: "-", Host: "-", State: "-", OS: "-",
				CPU: "-", RAM: "-", Space: "-", Datastore: "-",
			}

			if s := r.PowerState; s != "" {
				// "ON"/"OFF" → "On"/"Off", coerente con vSphere
				info.State = strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
			}
			if e.Status.ClusterReference.Name != "" {
				info.Cluster = e.Status.ClusterReference.Name
			}
			if r.HostReference.Name != "" {
				info.Host = r.HostReference.Name
			} else if n, ok := hostNames[r.HostReference.UUID]; ok && n != "" {
				info.Host = n
			}
			if cpu := r.NumSockets * r.NumVcpusPerSocket; cpu > 0 {
				info.CPU = fmt.Sprintf("%d", cpu)
			}
			if r.MemorySizeMib > 0 {
				info.RAM = fmt.Sprintf("%d", r.MemorySizeMib/1024)
			}
			if os := r.GuestTools.NGT.GuestOsVersion; os != "" {
				info.OS = os
			}

			var ips []string
			seen := map[string]bool{}
			for _, nic := range r.NicList {
				for _, ep := range nic.IPEndpointList {
					if ep.IP != "" && !seen[ep.IP] {
						seen[ep.IP] = true
						ips = append(ips, ep.IP)
					}
				}
			}
			if len(ips) > 0 {
				info.IP = strings.Join(ips, ", ")
			}

			var diskBytes int64
			for _, d := range r.DiskList {
				if d.DeviceProperties.DeviceType != "CDROM" {
					diskBytes += d.DiskSizeBytes
				}
			}
			if diskBytes > 0 {
				info.Space = fmt.Sprintf("%.0f", float64(diskBytes)/(1<<30))
			}

			results = append(results, info)
		}

		offset += len(page.Entities)
		if len(page.Entities) == 0 || offset >= page.Metadata.TotalMatches {
			break
		}
	}

	return results, nil
}

// TestNutanixConnection verifica il login su un Prism Central.
func TestNutanixConnection(parent context.Context, host, username, password string) error {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()

	var out ntnxVMList
	return prismPost(ctx, prismHTTPClient(), prismBaseURL(host)+"/api/nutanix/v3/vms/list",
		username, password, map[string]any{"kind": "vm", "length": 1}, &out)
}
