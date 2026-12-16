package link

import (
	"net"
	"strings"
	"testing"
)

func TestMacAddress(t *testing.T) {
	networks := []subnet{
		{net.IPv4(172, 19, 3, 4).To4(), net.CIDRMask(24, 32)},
		{net.IPv4(192, 168, 40, 9).To4(), net.CIDRMask(23, 32)},
	}
	// A /23 reaches the next third octet. A /24-only comparison would fail.
	if got := pcAddresses(networks); got != "172.19.3.4/24, 192.168.40.9/23" {
		t.Errorf("wrong PC address list %q", got)
	}
	const mac = "192.168.41.42"
	for _, in := range []string{
		mac, "  " + mac + "\t", mac + ":8787", mac + ":49172",
		"http://" + mac + ":8787", "http://" + mac + ":8787/",
		"\nhttp://" + mac + ":8787/Glidepair.exe\r\n",
	} {
		if got, err := macAddress(in, networks); err != nil || got != mac {
			t.Errorf("input %q gave %q, %v", in, got, err)
		}
	}
	for _, in := range []string{
		"", " ", "192.168.41", "192.168.41.256", "192.168.041.042", "Mac.local",
		"::1", "::ffff:" + mac, "fd00::1", "127.0.0.1", "8.8.8.8", "169.254.1.1",
		"192.168.42.4", mac + ":", mac + ":80", mac + ":49172/path",
		"http://" + mac, "https://" + mac + ":8787/", "http://" + mac + ":49172/",
		"http://" + mac + ":8787/foo", "http://" + mac + ":8787/Glidepair.exe?x",
		"http://" + mac + ":8787/#secret", "http://user@" + mac + ":8787/",
		"http://" + mac + ":8787@host:8787/", mac + "\n192.168.40.1",
	} {
		if got, err := macAddress(in, networks); got != "" || err == nil {
			t.Errorf("accepted %q as %q", in, got)
		}
	}
}

func TestMacAddressGuidance(t *testing.T) {
	networks := []subnet{
		{net.IPv4(10, 9, 2, 1).To4(), net.CIDRMask(24, 32)},
		{net.IPv4(10, 9, 2, 2).To4(), net.CIDRMask(24, 32)},
	}
	for _, tc := range []struct {
		in   string
		nets []subnet
		want []string
	}{
		{"10.9.2.2", networks, []string{"this PC", "Glidepair on the Mac"}},
		{"10.9.8.2", networks, []string{"10.9.8.2", "subnet", "10.9.2.1", "10.9.2.2", "same Wi-Fi"}},
		{"10.9.2.3", nil, []string{"no private IPv4", "Wi-Fi"}},
		{"1.1.1.1", networks, []string{"private", "Mac"}},
	} {
		got, err := macAddress(tc.in, tc.nets)
		if got != "" || err == nil {
			t.Errorf("unexpected success for %q", tc.in)
			continue
		}
		for _, part := range tc.want {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("guidance for %q is missing %q in %q", tc.in, part, err)
			}
		}
	}
}

func TestPCChangesNetwork(t *testing.T) {
	const mac = "192.168.70.11"
	pc := []subnet{{net.IPv4(10, 9, 20, 22).To4(), net.CIDRMask(24, 32)}}
	if got := pcAddresses(pc); got != "10.9.20.22/24" {
		t.Fatalf("wrong PC address %q", got)
	}
	got, err := macAddress(mac, pc)
	if err == nil || got != "" {
		t.Fatal("accepted a Mac on a different subnet")
	}
	for _, part := range []string{mac, "10.9.20.22/24", "subnet", "same Wi-Fi", "Ethernet"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("message %q is missing %q", err, part)
		}
	}
	pc[0].ip = net.IPv4(192, 168, 70, 22).To4()
	if got, err := macAddress(mac, pc); err != nil || got != mac {
		t.Errorf("after joining the Mac network got %q, %v", got, err)
	}
}

func TestPrivateSubnet(t *testing.T) {
	// Windows supplies a mapped net.IP with a four-byte IPv4 mask.
	ip := net.IPv4(192, 168, 1, 8)
	mask := net.CIDRMask(25, 32)
	for _, a := range []net.IP{ip, ip.To4()} {
		s, ok := privateSubnet(&net.IPNet{IP: a, Mask: mask})
		if !ok || len(s.ip) != 4 || !ip.Equal(s.ip) || len(s.mask) != 4 {
			t.Fatal("private IPv4 subnet was lost")
		}
		if checkLocal("192.168.1.126", []subnet{s}) != nil || checkLocal("192.168.1.129", []subnet{s}) == nil {
			t.Fatal("ignored /25 mask")
		}
	}
	for _, a := range []net.Addr{
		&net.IPAddr{IP: ip}, &net.IPNet{IP: ip}, &net.IPNet{IP: ip, Mask: net.CIDRMask(0, 32)},
		&net.IPNet{IP: ip, Mask: net.IPMask{255, 0, 255, 0}},
		&net.IPNet{IP: net.ParseIP("fd00::1"), Mask: net.CIDRMask(64, 128)},
		&net.IPNet{IP: net.IPv4(8, 8, 8, 8), Mask: mask},
	} {
		if _, ok := privateSubnet(a); ok {
			t.Errorf("accepted %v", a)
		}
	}
}
