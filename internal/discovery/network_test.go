package discovery

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSelectCandidatesFiltersAndOrders(t *testing.T) {
	sources := []ifaceSource{
		{name: "Ethernet 2", desc: "", flags: net.FlagUp | net.FlagBroadcast, ips: []string{"192.168.56.1"}},
		{name: "Wi-Fi", desc: "Intel Wireless", flags: net.FlagUp | net.FlagBroadcast, ips: []string{"10.18.109.22"}},
		{name: "Tailscale", flags: net.FlagUp | net.FlagPointToPoint, ips: []string{"100.75.134.125"}},
		{name: "Wi-Fi 6", flags: net.FlagUp | net.FlagBroadcast, ips: []string{"169.254.1.1", "127.0.0.1", "192.168.43.5"}},
	}
	got := selectCandidates("10.18.109.22", sources)
	want := []string{"10.18.109.22", "192.168.56.1", "192.168.43.5"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d]=%s want %s (all: %v)", i, got[i], want[i], got)
		}
	}
}

func TestWatcherEmitsOnlyOnChangeAndStops(t *testing.T) {
	seq := [][]string{{"1.1.1.1"}, {"2.2.2.2"}, {"2.2.2.2"}, {"3.3.3.3"}}
	calls := 0
	var seen [][]string
	w := &Watcher{interval: 5 * time.Millisecond, onChange: func(ips []string) {
		calls++
		seen = append(seen, append([]string{}, ips...))
	}}
	idx := 0
	w.detect = func() []string {
		v := seq[idx]
		if idx < len(seq)-1 {
			idx++
		}
		return v
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Start(ctx); close(done) }()
	time.Sleep(60 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watcher did not stop on ctx cancel")
	}
	if len(seen) != 2 {
		t.Fatalf("onChange fired %d times (%v), want 2 (only real changes)", len(seen), seen)
	}
	if seen[0][0] != "2.2.2.2" || seen[1][0] != "3.3.3.3" {
		t.Errorf("seen=%v", seen)
	}
}

func TestHelpers(t *testing.T) {
	if !isCGNAT(net.ParseIP("100.75.134.125").To4()) {
		t.Error("100.75.x should be CGNAT")
	}
	if isCGNAT(net.ParseIP("10.0.0.1").To4()) {
		t.Error("10.x should not be CGNAT")
	}
	if !isVirtualName("VMware Network Adapter") || isVirtualName("Wi-Fi") {
		t.Error("virtual name detection wrong")
	}
	got := selectCandidates("", []ifaceSource{
		{name: "Ethernet 2", desc: "VirtualBox Host-Only Ethernet Adapter", flags: net.FlagUp | net.FlagBroadcast, ips: []string{"192.168.56.1"}},
	})
	if len(got) != 0 {
		t.Errorf("virtual adapter description not filtered: %v", got)
	}
	if Primary(nil) != "127.0.0.1" || Primary([]string{"1.2.3.4"}) != "1.2.3.4" {
		t.Error("Primary wrong")
	}
}
