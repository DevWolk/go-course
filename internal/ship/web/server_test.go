package web

import (
	"net"
	"net/netip"
	"testing"
)

func TestURL(t *testing.T) {
	t.Parallel()

	for addr, want := range map[string]string{
		"127.0.0.1:3999": "http://127.0.0.1:3999/",
		"127.0.0.2:4000": "http://127.0.0.2:4000/",
		"[::1]:3999":     "http://[::1]:3999/",
		"0.0.0.0:3999":   "http://127.0.0.1:3999/",
		"127.0.0.1:80":   "http://127.0.0.1/",
	} {
		ap, err := netip.ParseAddrPort(addr)
		if err != nil {
			t.Fatal(err)
		}

		if got := URL(net.TCPAddrFromAddrPort(ap)); got != want {
			t.Errorf("URL(%s) = %s, want %s", addr, got, want)
		}
	}
}
