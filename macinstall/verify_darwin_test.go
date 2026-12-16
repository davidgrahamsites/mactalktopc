package macinstall

import (
	"debug/macho"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSigningRequirement(t *testing.T) {
	const sample = "Identifier=local.glidepair.desktop\nAuthority=Apple Development: Fixture\ndesignated => anchor apple generic\n"
	if designatedRequirement(sample) != "anchor apple generic" {
		t.Fatal("missed development requirement")
	}
	for _, bad := range []string{
		strings.Replace(sample, "Apple Development:", "Other:", 1),
		strings.Replace(sample, "local.glidepair.desktop", "local.other", 1),
		strings.Replace(sample, "designated =>", "", 1),
		sample + "designated => true",
	} {
		if designatedRequirement(bad) != "" {
			t.Fatal("accepted wrong signing details")
		}
	}
}

func TestStrictlyNewer(t *testing.T) {
	if !newer("0.10.0", "0.9.99") || !newer("1.0.0", "0.9.9") {
		t.Fatal("version order")
	}
	for _, bad := range []string{"0.5.0", "0.4.99", "0.6", "0.6.0.0", "0.6.0-beta", "0.06.0", "1.2.4294967296"} {
		if newer(bad, "0.5.0") {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestBundleMetadata(t *testing.T) {
	_, app := makeBundle(t)
	write := func(path string, data []byte) {
		path = filepath.Join(app, "Contents", path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0755); err != nil {
			t.Fatal(err)
		}
	}
	const plist = `<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>local.glidepair.desktop</string>
<key>CFBundleExecutable</key><string>Glidepair</string>
<key>CFBundleShortVersionString</key><string>0.5.0</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>Glidepair.icns</string>
</dict></plist>`
	write("Info.plist", []byte(plist))
	write("Resources/Glidepair.icns", []byte("fixture"))
	// Header only. No instructions, code signature or launchable image.
	header := make([]byte, 32)
	binary.LittleEndian.PutUint32(header, macho.Magic64)
	binary.LittleEndian.PutUint32(header[4:], uint32(macho.CpuArm64))
	binary.LittleEndian.PutUint32(header[12:], uint32(macho.TypeExec))
	write("MacOS/Glidepair", header)
	if got, err := verifyContents(app); err != nil || got != "0.5.0" {
		t.Fatalf("unexpected metadata %q, %v", got, err)
	}
	if _, err := verifyBundle(app, ""); err == nil {
		t.Fatal("accepted unsigned fixture")
	}
	for _, bad := range []string{
		strings.Replace(plist, "local.glidepair.desktop", "local.other", 1),
		strings.Replace(plist, "<string>Glidepair</string>", "<string>Other</string>", 1),
	} {
		write("Info.plist", []byte(bad))
		if _, err := verifyContents(app); err == nil {
			t.Fatal("accepted wrong app metadata")
		}
	}
	write("Info.plist", []byte(plist))
	binary.LittleEndian.PutUint32(header[4:], uint32(macho.CpuAmd64))
	write("MacOS/Glidepair", header)
	if _, err := verifyContents(app); err == nil {
		t.Fatal("accepted wrong architecture")
	}
}
