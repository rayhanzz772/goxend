// Package discovery finds this host's reachable LAN addresses and announces
// the service. Browsers cannot browse mDNS; the QR flow remains primary.
package discovery

import (
	"context"
	"net"
	"strings"
	"time"
)

// Primary returns the best advertise IP, or 127.0.0.1 when none is found.
func Primary(candidates []string) string {
	if len(candidates) > 0 {
		return candidates[0]
	}
	return "127.0.0.1"
}

// Candidates lists reachable IPv4 addresses, best first: the default-route
// interface (e.g. the Wi-Fi adapter joined to a phone hotspot), then other
// private addresses. Virtual/tunnel adapters and CGNAT ranges are skipped.
func Candidates() []string {
	var sources []ifaceSource
	if ifaces, err := net.Interfaces(); err == nil {
		descs := ifaceDescriptions()
		for _, ifc := range ifaces {
			addrs, err := ifc.Addrs()
			if err != nil {
				continue
			}
			src := ifaceSource{name: ifc.Name, desc: descs[ifc.Index], flags: ifc.Flags}
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok {
					src.ips = append(src.ips, ipNet.IP.String())
				}
			}
			sources = append(sources, src)
		}
	}
	return selectCandidates(defaultRouteIP(), sources)
}

type ifaceSource struct {
	name  string
	desc  string
	flags net.Flags
	ips   []string
}

func selectCandidates(routeIP string, sources []ifaceSource) []string {
	var out []string
	seen := map[string]bool{}
	add := func(ip string) {
		if ip != "" && !seen[ip] {
			seen[ip] = true
			out = append(out, ip)
		}
	}
	add(routeIP)
	for _, src := range sources {
		if src.flags&net.FlagUp == 0 || src.flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		if isVirtualName(src.name) || isVirtualName(src.desc) {
			continue
		}
		for _, s := range src.ips {
			ip := net.ParseIP(s)
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLinkLocalUnicast() || isCGNAT(ip4) {
				continue
			}
			add(ip4.String())
		}
	}
	return out
}

func isCGNAT(ip net.IP) bool { // 100.64.0.0/10 (Tailscale etc.)
	return ip[0] == 100 && ip[1]&0xc0 == 0x40
}

var virtualNameHints = []string{
	"virtualbox", "vmware", "hyper-v", "vethernet", "docker",
	"wsl", "tailscale", "zerotier", "tap", "tun", "loopback", "vbox",
}

func isVirtualName(name string) bool {
	n := strings.ToLower(name)
	for _, hint := range virtualNameHints {
		if strings.Contains(n, hint) {
			return true
		}
	}
	return false
}

// defaultRouteIP returns the source IPv4 the OS picks for the default route.
// A UDP "dial" only consults the routing table (no packets are sent), so this
// needs no subprocess — spawning route.exe from the GUI build flashed a
// console window on every watcher poll.
func defaultRouteIP() string {
	conn, err := net.DialTimeout("udp", "8.8.8.8:80", 500*time.Millisecond)
	if err != nil {
		return ""
	}
	defer conn.Close()
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || addr.IP == nil {
		return ""
	}
	if ip := addr.IP.To4(); ip != nil && !ip.IsLoopback() {
		return ip.String()
	}
	return ""
}

// Watcher polls Candidates and invokes onChange only when the list changes.
type Watcher struct {
	interval time.Duration
	detect   func() []string
	onChange func([]string)
}

func NewWatcher(interval time.Duration, onChange func([]string)) *Watcher {
	return &Watcher{interval: interval, detect: Candidates, onChange: onChange}
}

func (w *Watcher) Start(ctx context.Context) {
	prev := w.detect()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cur := w.detect()
			if !equalStrings(cur, prev) {
				prev = cur
				w.onChange(cur)
			}
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
