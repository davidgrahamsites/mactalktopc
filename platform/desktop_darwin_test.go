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

// Exercise the actual event bridge with a fake positioning adapter. No tap
// is installed, no event is posted and no desktop coordinate is changed.
func TestMacTapKeepsDeltasDuringHold(t *testing.T) {
	oldHandle, oldPin := onPhysical, sender.pin
	t.Cleanup(func() { sender.set(false); sender.pin = oldPin; onPhysical = oldHandle })
	var pins, dx int
	sender.pin = func(p pointerPosition) bool {
		if p != (pointerPosition{0, 424}) {
			t.Fatal("changed anchor", p)
		}
		pins++
		return true
	}
	onPhysical = func(e Event) bool {
		if sender.hold.Load() == nil {
			sender.set(true)
		} else {
			dx += e.DX
		}
		return true
	}
	// GPMove is the second value of the native event enum.
	if goGlideEvent(1, 0, 424, -6, 0, 0, 0) != 1 {
		t.Fatal("entry reached Mac")
	}
	for i := 0; i < 2200; i++ {
		if goGlideEvent(1, 0, 424, -1, 0, 0, 0) != 1 {
			t.Fatal("clamped movement lost")
		}
	}
	for i := 0; i < 2100; i++ {
		if goGlideEvent(1, 1, 424, 1, 0, 0, 0) != 1 {
			t.Fatal("reverse leaked")
		}
	}
	if pins != 2101 || dx != -100 {
		t.Fatal("duplicated or lost movement", pins, dx)
	}
	sender.set(false)
	onPhysical = func(Event) bool { return false }
	if goGlideEvent(1, 2, 424, 1, 0, 0, 0) != 0 {
		t.Fatal("local input still blocked")
	}
}
