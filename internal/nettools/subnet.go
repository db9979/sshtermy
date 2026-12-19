// Package nettools: kleine Netzwerk-Helfer ohne Gerät (Subnetzrechner,
// Cron-Vorschau, Port-Check). Idee aus Netrix (Werkzeugkasten).
package nettools

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// Subnet: Ergebnis des Subnetzrechners.
type Subnet struct {
	Input     string
	Addr      netip.Addr   // eingegebene Adresse
	Prefix    netip.Prefix // Netz
	Mask      string       // 255.255.254.0 (nur IPv4)
	Wildcard  string       // 0.0.1.255 (nur IPv4)
	Broadcast string       // nur IPv4
	First     string       // erste nutzbare Adresse
	Last      string       // letzte nutzbare Adresse
	Hosts     string       // nutzbare Adressen (als Text, IPv6 kann riesig sein)
}

// ParseSubnet versteht „10.0.20.17/23“, „10.0.20.17 255.255.254.0“,
// „10.0.20.17/255.255.254.0“ und IPv6 „2001:db8::1/64“.
func ParseSubnet(s string) (Subnet, error) {
	in := strings.TrimSpace(s)
	f := strings.Fields(strings.ReplaceAll(in, "/", " "))
	if len(f) == 0 {
		return Subnet{}, errors.New("empty")
	}
	addr, err := netip.ParseAddr(f[0])
	if err != nil {
		return Subnet{}, err
	}
	bits := addr.BitLen()
	if len(f) > 1 {
		if n, err := strconv.Atoi(f[1]); err == nil {
			bits = n
		} else if m := net.ParseIP(f[1]).To4(); m != nil && addr.Is4() {
			ones, total := net.IPMask(m).Size()
			if total == 0 {
				return Subnet{}, fmt.Errorf("invalid mask %s", f[1])
			}
			bits = ones
		} else {
			return Subnet{}, fmt.Errorf("invalid prefix %s", f[1])
		}
	}
	if bits < 0 || bits > addr.BitLen() {
		return Subnet{}, fmt.Errorf("invalid prefix /%d", bits)
	}
	p, err := addr.Prefix(bits)
	if err != nil {
		return Subnet{}, err
	}
	r := Subnet{Input: in, Addr: addr, Prefix: p}
	if addr.Is4() {
		net4 := binary.BigEndian.Uint32(p.Addr().AsSlice())
		mask := uint32(0)
		if bits > 0 {
			mask = ^uint32(0) << (32 - bits)
		}
		bc := net4 | ^mask
		r.Mask, r.Wildcard, r.Broadcast = ip4(mask), ip4(^mask), ip4(bc)
		switch bits {
		case 32:
			r.First, r.Last, r.Hosts = ip4(net4), ip4(net4), "1"
		case 31: // Punkt-zu-Punkt (RFC 3021): beide nutzbar
			r.First, r.Last, r.Hosts = ip4(net4), ip4(bc), "2"
			r.Broadcast = ""
		default:
			r.First, r.Last = ip4(net4+1), ip4(bc-1)
			r.Hosts = strconv.FormatUint(uint64(bc-net4-1), 10)
		}
		return r, nil
	}
	n := new(big.Int).Lsh(big.NewInt(1), uint(128-bits))
	r.Hosts = n.String()
	r.First = p.Addr().String()
	last := new(big.Int).SetBytes(p.Addr().AsSlice())
	last.Add(last, n).Sub(last, big.NewInt(1))
	b := last.FillBytes(make([]byte, 16))
	r.Last = netip.AddrFrom16([16]byte(b)).String()
	return r, nil
}

func ip4(v uint32) string {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return netip.AddrFrom4(b).String()
}
