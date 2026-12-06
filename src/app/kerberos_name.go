package main

import (
	"context"
	"net"
	"strings"
	"sync"
	"time"
)

// Kerberos names (AGENTS rule 185, 2026-12-06, owner after SentinelOne
// reported "Lateral movement: Pass-The-Hash detected" on a domain controller
// this application read): Windows signs in to a server reached by its IP
// address with NTLM, because Kerberos needs a name with a service principal
// name, and endpoint protection reports NTLM network sign-ins as pass the
// hash. Every remote read and step therefore reaches a server by its DNS
// name. kerberosName turns an IP address into the DNS name its reverse
// lookup gives, only when that name's forward lookup returns the same
// address, so a stale PTR record never sends a sign-in to another computer;
// anything else is returned unchanged.

var (
	kerberosLookupAddr = func(ctx context.Context, address string) ([]string, error) {
		return net.DefaultResolver.LookupAddr(ctx, address)
	}
	kerberosLookupHost = func(ctx context.Context, name string) ([]string, error) {
		return net.DefaultResolver.LookupHost(ctx, name)
	}
	kerberosNames   = map[string]kerberosNameEntry{}
	kerberosNamesMu sync.Mutex
)

type kerberosNameEntry struct {
	name string
	at   time.Time
}

const kerberosNameKeep = 10 * time.Minute

// kerberosIsAddress says whether target is an IP address (IPv4 or IPv6).
func kerberosIsAddress(target string) bool {
	target = strings.Trim(strings.TrimSpace(target), "[]")
	return net.ParseIP(target) != nil
}

func kerberosName(target string) string {
	target = strings.TrimSpace(target)
	address := strings.Trim(target, "[]")
	ip := net.ParseIP(address)
	if ip == nil || ip.IsLoopback() {
		return target
	}
	kerberosNamesMu.Lock()
	if entry, ok := kerberosNames[address]; ok && time.Since(entry.at) < kerberosNameKeep {
		kerberosNamesMu.Unlock()
		if entry.name != "" {
			return entry.name
		}
		return target
	}
	kerberosNamesMu.Unlock()
	name := kerberosLookupName(ip)
	kerberosNamesMu.Lock()
	kerberosNames[address] = kerberosNameEntry{name: name, at: time.Now()}
	kerberosNamesMu.Unlock()
	if name != "" {
		return name
	}
	return target
}

func kerberosLookupName(ip net.IP) string {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	names, err := kerberosLookupAddr(ctx, ip.String())
	if err != nil {
		return ""
	}
	for _, name := range names {
		name = strings.TrimSuffix(strings.TrimSpace(name), ".")
		if name == "" || net.ParseIP(name) != nil {
			continue
		}
		addresses, err := kerberosLookupHost(ctx, name)
		if err != nil {
			continue
		}
		for _, a := range addresses {
			if back := net.ParseIP(a); back != nil && back.Equal(ip) {
				return name
			}
		}
	}
	return ""
}
