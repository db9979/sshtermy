package liveinv

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
)

// Hetzner Cloud: /v1/servers, seitenweise. Ein Lese-Token reicht.

const hetznerAPI = "https://api.hetzner.cloud/v1"

type hzServer struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	PublicNet struct {
		IPv4 *struct {
			IP string `json:"ip"`
		} `json:"ipv4"`
		IPv6 *struct {
			IP string `json:"ip"`
		} `json:"ipv6"`
	} `json:"public_net"`
	PrivateNet []struct {
		IP string `json:"ip"`
	} `json:"private_net"`
	Labels     map[string]string `json:"labels"`
	Datacenter *struct {
		Location *struct {
			Name string `json:"name"`
		} `json:"location"`
	} `json:"datacenter"`
	Image *struct {
		OSFlavor string `json:"os_flavor"`
		Name     string `json:"name"`
	} `json:"image"`
	ServerType *struct {
		Name string `json:"name"`
	} `json:"server_type"`
}

type hzPage struct {
	Servers []hzServer `json:"servers"`
	Meta    struct {
		Pagination struct {
			NextPage *int `json:"next_page"`
		} `json:"pagination"`
	} `json:"meta"`
}

func (c *client) hetzner(ctx context.Context) (Result, error) {
	var res Result
	base := hetznerAPI
	if c.src.URL != "" {
		base = baseURL(c.src.URL, 0)
	}
	hdr := map[string]string{"Authorization": "Bearer " + strings.TrimPrefix(strings.TrimSpace(c.secret), "Bearer ")}
	for page := 1; page > 0 && page < 1000; {
		var p hzPage
		if err := c.getJSON(ctx, fmt.Sprintf("%s/servers?per_page=50&page=%d", base, page), hdr, &p); err != nil {
			return res, err
		}
		for _, s := range p.Servers {
			if s.Status != "running" && !c.src.Stopped {
				continue
			}
			it := hzItem(s, c.src.Private)
			if it.Host == "" {
				res.NoAddr = append(res.NoAddr, it)
			} else {
				res.Items = append(res.Items, it)
			}
		}
		page = 0
		if n := p.Meta.Pagination.NextPage; n != nil {
			page = *n
		}
	}
	return res, nil
}

func hzItem(s hzServer, private bool) Item {
	it := Item{Key: fmt.Sprintf("srv/%d", s.ID), Name: s.Name, State: s.Status}
	var pub, priv string
	if s.PublicNet.IPv4 != nil && usableIP(s.PublicNet.IPv4.IP) {
		pub = s.PublicNet.IPv4.IP
	} else if s.PublicNet.IPv6 != nil {
		pub = v6Host(s.PublicNet.IPv6.IP)
	}
	for _, n := range s.PrivateNet {
		if usableIP(n.IP) {
			priv = n.IP
			break
		}
	}
	it.Host = pub
	if (private && priv != "") || pub == "" {
		it.Host = priv
	}
	if s.Datacenter != nil && s.Datacenter.Location != nil {
		it.Sub = s.Datacenter.Location.Name
	}
	if s.Image != nil {
		it.OS = s.Image.OSFlavor
		if it.OS == "" {
			it.OS = s.Image.Name
		}
		it.Windows = isWindows(it.OS)
	}
	if s.ServerType != nil {
		it.Role = s.ServerType.Name
	}
	keys := make([]string, 0, len(s.Labels))
	for k := range s.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v := s.Labels[k]; v != "" {
			it.Tags = append(it.Tags, k+"="+v)
		} else {
			it.Tags = append(it.Tags, k)
		}
	}
	return it
}

// v6Host: Hetzner meldet das Netz „2a01:4f8:…::/64“; der Server hat
// darin standardmäßig die Adresse …::1.
func v6Host(s string) string {
	ip, n, err := net.ParseCIDR(strings.TrimSpace(s))
	if err != nil {
		if usableIP(s) {
			return stripCIDR(s)
		}
		return ""
	}
	if ones, _ := n.Mask.Size(); ones == 128 {
		return ip.String()
	}
	a := n.IP.To16()
	h := make(net.IP, len(a))
	copy(h, a)
	h[15] |= 1
	return h.String()
}
