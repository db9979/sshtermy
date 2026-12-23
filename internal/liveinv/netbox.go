package liveinv

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
)

// NetBox: Geräte (/api/dcim/devices/) und VMs
// (/api/virtualization/virtual-machines/) mit primärer IP. Token v2
// („nbt_…“, ab NetBox 4.5) geht als „Bearer“, ältere als „Token“.
// Filter mit „=“ (site=fra1, tag=prod, role=switch …) gehen als
// API-Filter mit.

type nbRef struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Value string `json:"value"` // status
}

type nbIP struct {
	Address string `json:"address"`
}

type nbObj struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Display   string  `json:"display"`
	PrimaryIP *nbIP   `json:"primary_ip"`
	Primary4  *nbIP   `json:"primary_ip4"`
	Primary6  *nbIP   `json:"primary_ip6"`
	OOB       *nbIP   `json:"oob_ip"`
	Site      *nbRef  `json:"site"`
	Cluster   *nbRef  `json:"cluster"`
	Role      *nbRef  `json:"role"`
	OldRole   *nbRef  `json:"device_role"` // NetBox 3.x
	Platform  *nbRef  `json:"platform"`
	Status    *nbRef  `json:"status"`
	Tags      []nbRef `json:"tags"`
}

type nbPage struct {
	Next    *string `json:"next"`
	Results []nbObj `json:"results"`
}

// nbMaxPages: Schutz gegen eine Schleife über „next“.
const nbMaxPages = 200

func (c *client) nbAuth() map[string]string {
	tok := strings.TrimSpace(c.secret)
	switch {
	case strings.HasPrefix(tok, "Bearer ") || strings.HasPrefix(tok, "Token "):
	case strings.HasPrefix(tok, "nbt_"):
		tok = "Bearer " + tok
	default:
		tok = "Token " + tok
	}
	return map[string]string{"Authorization": tok}
}

func (c *client) netbox(ctx context.Context) (Result, error) {
	var res Result
	base := baseURL(c.src.URL, 0)
	q := url.Values{"limit": {"250"}, "exclude": {"config_context"}}
	for _, w := range strings.Fields(c.src.Filter) {
		if k, v, ok := strings.Cut(w, "="); ok && k != "" && !strings.HasPrefix(k, "-") {
			q.Add(k, v)
		}
	}
	for _, kind := range []struct{ path, key string }{{"/api/dcim/devices/", "dev"}, {"/api/virtualization/virtual-machines/", "vm"}} {
		objs, err := c.nbList(ctx, base, kind.path, q)
		if err != nil {
			var he *HTTPError
			// VMs: ein Filter, den es nur für Geräte gibt (z. B. role bei
			// älteren Versionen), oder fehlende Rechte nur für VMs
			if kind.key == "vm" && errors.As(err, &he) && (he.Status == 400 || he.Status == 403) {
				res.Warn = append(res.Warn, i18n.T("NetBox: virtuelle Maschinen nicht lesbar: ")+err.Error())
				continue
			}
			return res, err
		}
		for _, o := range objs {
			it := nbItem(o, kind.key)
			if st := strings.ToLower(it.State); st != "" && st != "active" && st != "staged" && !c.src.Stopped {
				continue // offline, geplant, ausgemustert
			}
			if it.Host == "" {
				res.NoAddr = append(res.NoAddr, it)
			} else {
				res.Items = append(res.Items, it)
			}
		}
	}
	return res, nil
}

func (c *client) nbList(ctx context.Context, base, path string, q url.Values) ([]nbObj, error) {
	bu, _ := url.Parse(base)
	next := base + path + "?" + q.Encode()
	var out []nbObj
	for page := 0; next != "" && page < nbMaxPages; page++ {
		var p nbPage
		if err := c.getJSON(ctx, next, c.nbAuth(), &p); err != nil {
			return nil, err
		}
		out = append(out, p.Results...)
		next = ""
		if p.Next != nil && *p.Next != "" {
			nu, err := url.Parse(*p.Next)
			if err != nil {
				break
			}
			// „next“ hinter einem Proxy oft mit http:// oder internem Namen:
			// immer an die eingetragene Adresse, der Token geht nirgends sonst hin.
			nu.Scheme, nu.Host = bu.Scheme, bu.Host
			next = nu.String()
		}
	}
	return out, nil
}

func nbItem(o nbObj, key string) Item {
	name := o.Name
	if name == "" {
		name = o.Display
	}
	if name == "" {
		name = fmt.Sprintf("%s-%d", key, o.ID)
	}
	it := Item{Key: fmt.Sprintf("%s/%d", key, o.ID), Name: name}
	for _, ip := range []*nbIP{o.PrimaryIP, o.Primary4, o.Primary6, o.OOB} {
		if ip != nil && usableIP(ip.Address) {
			it.Host = stripCIDR(ip.Address)
			break
		}
	}
	if o.Site != nil {
		it.Sub = o.Site.Name
	} else if o.Cluster != nil {
		it.Sub = o.Cluster.Name
	}
	var role []string
	for _, r := range []*nbRef{o.Role, o.OldRole, o.Platform} {
		if r != nil && r.Name != "" {
			role = append(role, r.Name)
		}
	}
	it.Role = strings.Join(role, " · ")
	if o.Platform != nil {
		it.OS = o.Platform.Name
		it.Windows = isWindows(o.Platform.Slug) || isWindows(o.Platform.Name)
	}
	it.Network = key == "dev" && isNetwork(it.Role)
	if o.Status != nil {
		it.State = o.Status.Value
	}
	for _, t := range o.Tags {
		if t.Slug != "" {
			it.Tags = append(it.Tags, t.Slug)
		} else if t.Name != "" {
			it.Tags = append(it.Tags, t.Name)
		}
	}
	return it
}
