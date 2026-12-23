package netutil

import (
	"net"
	"testing"
)

func TestGetFirstIPByVersion(t *testing.T) {
	addrs := []net.Addr{
		&net.IPNet{IP: net.ParseIP("127.0.0.1"), Mask: net.CIDRMask(8, 32)},
		&net.IPNet{IP: net.ParseIP("192.168.1.20"), Mask: net.CIDRMask(24, 32)},
		&net.IPNet{IP: net.ParseIP("2001:db8::20"), Mask: net.CIDRMask(64, 128)},
	}

	if got := getFirstIP(4, addrs); got != "192.168.1.20" {
		t.Errorf("getFirstIP(4) = %q, want %q", got, "192.168.1.20")
	}
	if got := getFirstIP(6, addrs); got != "2001:db8::20" {
		t.Errorf("getFirstIP(6) = %q, want %q", got, "2001:db8::20")
	}
	// No version limit: return the bare IP, not the CIDR notation.
	if got := getFirstIP(0, addrs); got != "192.168.1.20" {
		t.Errorf("getFirstIP(0) = %q, want %q", got, "192.168.1.20")
	}
	// No address of the requested version.
	if got := getFirstIP(6, addrs[:2]); got != "" {
		t.Errorf("getFirstIP(6, ipv4 only) = %q, want empty", got)
	}
}
