package liveinv

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
)

// Proxmox VE: Knoten aus /cluster/status, Gäste aus
// /cluster/resources?type=vm. Adressen der Gäste kommen vom Gast-Agent
// (VMs) bzw. aus /lxc/{id}/interfaces (Container), sonst aus einer festen
// IP in der Konfiguration (ipconfigN, netN). Rechte: PVEAuditor reicht,
// für den Gast-Agent zusätzlich VM.Monitor (bzw. VM.GuestAgent.Audit).

type pveResource struct {
	VMID     int    `json:"vmid"`
	Name     string `json:"name"`
	Node     string `json:"node"`
	Status   string `json:"status"`
	Type     string `json:"type"` // qemu, lxc
	Template int    `json:"template"`
	Tags     string `json:"tags"`
}

type pveNode struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	IP     string `json:"ip"`
	Online int    `json:"online"`
}

type pveAddr struct {
	IP   string `json:"ip-address"`
	Type string `json:"ip-address-type"`
}

type pveIface struct {
	Name  string    `json:"name"`
	Inet  string    `json:"inet"`
	Inet6 string    `json:"inet6"`
	Addrs []pveAddr `json:"ip-addresses"`
}

// pveParallel: so viele Gäste werden gleichzeitig nach ihrer Adresse gefragt.
const pveParallel = 8

func (c *client) pveAuth() map[string]string {
	tok := c.secret
	if id := strings.TrimSpace(c.src.TokenID); id != "" && !strings.Contains(tok, "!") {
		tok = id + "=" + tok
	}
	if !strings.HasPrefix(tok, "PVEAPIToken=") {
		tok = "PVEAPIToken=" + tok
	}
	return map[string]string{"Authorization": tok}
}

func (c *client) pveGet(ctx context.Context, path string, v any) error {
	return c.getJSON(ctx, baseURL(c.src.URL, 8006)+"/api2/json"+path, c.pveAuth(), v)
}

func (c *client) proxmox(ctx context.Context) (Result, error) {
	var res Result
	var status struct {
		Data []pveNode `json:"data"`
	}
	if err := c.pveGet(ctx, "/cluster/status", &status); err != nil {
		return res, err
	}
	for _, n := range status.Data {
		if n.Type != "node" {
			continue
		}
		it := Item{Key: "node/" + n.Name, Name: n.Name, Host: n.IP, Role: "Proxmox VE", OS: "Proxmox VE", Node: true, State: "online", Tags: []string{"proxmox-node"}}
		if n.Online == 0 {
			it.State = "offline"
			if !c.src.Stopped {
				continue
			}
		}
		if it.Host == "" {
			it.Host = n.Name // Knoten ohne IP im Clusterstatus (Einzelknoten): Name per DNS
		}
		res.Items = append(res.Items, it)
	}
	var vms struct {
		Data []pveResource `json:"data"`
	}
	if err := c.pveGet(ctx, "/cluster/resources?type=vm", &vms); err != nil {
		return res, err
	}
	var guests []pveResource
	for _, g := range vms.Data {
		if g.Template == 1 || (g.Type != "qemu" && g.Type != "lxc") {
			continue
		}
		if g.Status != "running" && !c.src.Stopped {
			continue
		}
		guests = append(guests, g)
	}
	items := make([]Item, len(guests))
	sem := make(chan struct{}, pveParallel)
	var wg sync.WaitGroup
	for i, g := range guests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			items[i] = c.pveGuest(ctx, g)
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return res, err
	}
	for _, it := range items {
		if it.Host == "" {
			res.NoAddr = append(res.NoAddr, it)
		} else {
			res.Items = append(res.Items, it)
		}
	}
	return res, nil
}

func (c *client) pveGuest(ctx context.Context, g pveResource) Item {
	name := g.Name
	if name == "" {
		name = fmt.Sprintf("%s-%d", g.Type, g.VMID)
	}
	it := Item{Key: fmt.Sprintf("%s/%d", g.Type, g.VMID), Name: name, Sub: g.Node, State: g.Status, Role: map[string]string{"qemu": "VM", "lxc": "LXC"}[g.Type]}
	it.Tags = strings.FieldsFunc(g.Tags, func(r rune) bool { return r == ';' || r == ',' || r == ' ' })
	base := fmt.Sprintf("/nodes/%s/%s/%d", url.PathEscape(g.Node), g.Type, g.VMID)
	var cfg struct {
		Data map[string]any `json:"data"`
	}
	if err := c.pveGet(ctx, base+"/config", &cfg); err == nil {
		if os, ok := cfg.Data["ostype"].(string); ok {
			it.OS = os
			it.Windows = isWindows(os)
		}
	}
	if g.Status == "running" {
		var ifs []pveIface
		if g.Type == "qemu" {
			var r struct {
				Data struct {
					Result []pveIface `json:"result"`
				} `json:"data"`
			}
			if c.pveGet(ctx, base+"/agent/network-get-interfaces", &r) == nil {
				ifs = r.Data.Result
			}
		} else {
			var r struct {
				Data []pveIface `json:"data"`
			}
			if c.pveGet(ctx, base+"/interfaces", &r) == nil {
				ifs = r.Data
			}
		}
		it.Host = pickIface(ifs)
	}
	if it.Host == "" {
		it.Host = staticIP(cfg.Data)
	}
	return it
}

// skipIface: Schnittstellen, deren Adressen von außen nichts nützen.
func skipIface(name string) bool {
	for _, p := range []string{"lo", "docker", "br-", "veth", "virbr", "cni", "flannel", "cali", "vxlan", "kube-", "podman", "lxcbr", "Loopback"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// pickIface: erste brauchbare IPv4-Adresse, sonst IPv6.
func pickIface(ifs []pveIface) string {
	var v6 string
	for _, f := range ifs {
		if skipIface(f.Name) {
			continue
		}
		cand := []string{f.Inet, f.Inet6}
		for _, a := range f.Addrs {
			cand = append(cand, a.IP)
		}
		for _, a := range cand {
			a = stripCIDR(a)
			if !usableIP(a) {
				continue
			}
			if isV4(a) {
				return a
			}
			if v6 == "" {
				v6 = a
			}
		}
	}
	return v6
}

// staticIP: „ip=10.0.0.5/24,gw=…“ aus ipconfig0…9 (Cloud-Init) bzw. net0…9 (LXC).
func staticIP(cfg map[string]any) string {
	var keys []string
	for k := range cfg {
		if strings.HasPrefix(k, "ipconfig") || (strings.HasPrefix(k, "net") && len(k) <= 5) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var v6 string
	for _, k := range keys {
		s, _ := cfg[k].(string)
		for _, part := range strings.Split(s, ",") {
			key, val, ok := strings.Cut(part, "=")
			if !ok {
				continue
			}
			switch key {
			case "ip":
				if usableIP(val) {
					return stripCIDR(val)
				}
			case "ip6":
				if v6 == "" && usableIP(val) {
					v6 = stripCIDR(val)
				}
			}
		}
	}
	return v6
}
