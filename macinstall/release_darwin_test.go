package macinstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Check the exact archive that will ship using the production extractor.
// Never run a replacement against the installed app in this test.
func TestReleaseArchive(t *testing.T) {
	if os.Getenv("GLIDEPAIR_VERIFY_RELEASE") != "1" {
		t.Skip("requires packaged release")
	}
	const name = "../release/Glidepair-mac-arm64.zip"
	expected, err := verifyBundle("../release/Glidepair.app", "")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(name + ".sha256")
	if err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()
	if err := unpack(name, strings.Fields(string(data))[0], stage); err != nil {
		t.Fatal(err)
	}
	got, err := verifyBundle(filepath.Join(stage, appName), expected.requirement)
	if err != nil || got != expected {
		t.Fatalf("delivered Mac bundle failed verification: %v", err)
	}
}
