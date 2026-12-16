package platform

import "testing"

func TestMacKeyPositions(t *testing.T) {
	seen := map[int]int{}
	for code, usage := range macToUSB {
		if usage == 0 {
			continue
		}
		if prev, ok := seen[int(usage)]; ok {
			t.Errorf("duplicate usage %d at %d and %d", usage, prev, code)
		}
		seen[int(usage)] = code
		if usbToMac[int(usage)] != code {
			t.Errorf("key %d failed round trip", code)
		}
	}
	for code, usage := range map[int]int{0: 4, 53: 41, 55: 227, 56: 225, 59: 224, 60: 229, 62: 228, 123: 80, 124: 79} {
		if int(macToUSB[code]) != usage {
			t.Errorf("code %d should map to usage %d", code, usage)
		}
	}
}

func TestMacRejectsInvalidInputBeforePosting(t *testing.T) {
	for _, e := range []Event{{Kind: "key", Key: -1}, {Kind: "key", Key: 333}, {Kind: "move", X: 1 << 25}, {Kind: "button", Button: 4}, {Kind: "unknown"}} {
		if Inject(e) == nil {
			t.Errorf("accepted invalid event type %s", e.Kind)
		}
	}
	for _, target := range []string{"http://127.0.0.1.example.org", "file:///tmp", "https://example.org", "relative/path"} {
		if Open(target) == nil {
			t.Error("opened invalid local target")
		}
	}
}
