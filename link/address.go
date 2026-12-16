package link

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// MacAddress accepts the text shown in the Mac's panel. Only the validated
// IPv4 address is returned. The transport always dials its own fixed port.
func MacAddress(input string) (string, error) {
	return macAddress(input, subnets())
}

func macAddress(input string, networks []subnet) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("Enter the IPv4 address shown in Glidepair on the Mac or paste its download link.")
	}
	// Match the two fixed download paths literally. Never resolve a host,
	// follow a link or accept credentials, query parameters or fragments.
	value, http := strings.CutPrefix(input, "http://")
	if http {
		var path string
		value, path, _ = strings.Cut(value, "/")
		if !strings.HasSuffix(value, ":8787") || (path != "" && path != "Glidepair.exe") {
			return "", errors.New("Copy the download link from Glidepair on the Mac. It uses port 8787.")
		}
	}
	addr, p, hasPort := strings.Cut(value, ":")
	if hasPort && p != "8787" && p != port {
		return "", errors.New("Use the Mac’s IPv4 address alone or paste the Glidepair download link.")
	}
	if err := checkLocal(addr, networks); err != nil {
		return "", err
	}
	return addr, nil
}

// Local rechecks the current interfaces for every incoming or outgoing
// connection. This boundary accepts only a bare IPv4 address.
func Local(addr string) bool {
	return checkLocal(addr, subnets()) == nil
}

// PCAddresses labels each eligible PC address with its actual prefix length.
// The Mac panel still shows bare addresses for copying into the Windows field.
func PCAddresses() string {
	return pcAddresses(subnets())
}

func pcAddresses(networks []subnet) string {
	if len(networks) == 0 {
		return "No private IPv4 address detected."
	}
	labels := make([]string, 0, len(networks))
	for _, s := range networks {
		prefix, _ := s.mask.Size()
		labels = append(labels, fmt.Sprintf("%s/%d", s.ip, prefix))
	}
	return strings.Join(labels, ", ")
}

func checkLocal(addr string, networks []subnet) error {
	a, err := netip.ParseAddr(addr)
	if err != nil || !a.Is4() {
		return errors.New("Enter the four numbers separated by dots shown in Glidepair on the Mac.")
	}
	if !a.IsPrivate() {
		return errors.New("Use the Mac’s private Wi-Fi or Ethernet IPv4 address.")
	}
	if len(networks) == 0 {
		return errors.New("This PC has no private IPv4 connection. Join the Mac’s Wi-Fi or Ethernet network.")
	}
	ip := net.IP(a.AsSlice())
	// Two adapters can share a subnet. Rule out every address of this
	// computer before accepting any match.
	for _, s := range networks {
		if ip.Equal(s.ip) {
			return fmt.Errorf("%s belongs to this PC. Enter the address shown in Glidepair on the Mac.", addr)
		}
	}
	for _, s := range networks {
		if ip.Mask(s.mask).Equal(s.ip.Mask(s.mask)) {
			return nil
		}
	}
	return fmt.Errorf("Your Mac (%s) and PC (%s) are on different subnets. Join the same Wi-Fi as the Mac. If Ethernet is active, check that it uses the same network.", addr, pcAddresses(networks))
}
