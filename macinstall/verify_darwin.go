package macinstall

import (
	"context"
	"debug/macho"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type bundleIdentity struct {
	requirement string
	version     string
}

var (
	errIdentity = errors.New("Glidepair could not confirm the Mac update's Apple Development signature.")
	errBundle   = errors.New("Glidepair needs the signed Apple silicon app with its original identifier and icon.")
)

func command(bin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, bin, args...).CombinedOutput()
}

// Require Apple's chain on the running app. On the replacement, also apply
// the *installed* designated requirement, never one supplied by the feed.
func verifyBundle(app, required string) (bundleIdentity, error) {
	rule := "anchor apple generic"
	if required != "" {
		rule += " and (" + required + ")"
	}
	if _, err := command("/usr/bin/codesign", "--verify", "--strict", "--deep", "-R", "="+rule, app); err != nil {
		return bundleIdentity{}, errIdentity
	}
	detail, err := command("/usr/bin/codesign", "--display", "--verbose=4", "-r-", app)
	req := designatedRequirement(string(detail))
	if err != nil || req == "" || required != "" && required != req {
		return bundleIdentity{}, errIdentity
	}
	version, err := verifyContents(app)
	return bundleIdentity{req, version}, err
}

// Never propagate codesign output. It includes the developer's identity.
func designatedRequirement(detail string) string {
	var req string
	var developer, identifier bool
	for _, line := range strings.Split(detail, "\n") {
		switch {
		case strings.HasPrefix(line, "Authority=Apple Development:"):
			developer = true
		case line == "Identifier=local.glidepair.desktop":
			identifier = true
		case strings.HasPrefix(line, "designated => "):
			if req != "" {
				return ""
			}
			req = strings.TrimSpace(strings.TrimPrefix(line, "designated => "))
		}
	}
	if !developer || !identifier {
		return ""
	}
	return req
}

func verifyContents(app string) (string, error) {
	var info struct {
		CFBundleIdentifier, CFBundleExecutable, CFBundleShortVersionString string
		CFBundlePackageType, CFBundleIconFile                              string
	}
	data, err := command("/usr/bin/plutil", "-convert", "json", "-o", "-", filepath.Join(app, "Contents/Info.plist"))
	if err != nil || json.Unmarshal(data, &info) != nil || info.CFBundleIdentifier != "local.glidepair.desktop" ||
		info.CFBundleExecutable != "Glidepair" || info.CFBundlePackageType != "APPL" || info.CFBundleIconFile != "Glidepair.icns" {
		return "", errBundle
	}
	icon, err := os.Lstat(filepath.Join(app, "Contents/Resources/Glidepair.icns"))
	if err != nil || !icon.Mode().IsRegular() || icon.Size() == 0 {
		return "", errBundle
	}
	binary := filepath.Join(app, executable)
	stat, err := os.Lstat(binary)
	if err != nil || !stat.Mode().IsRegular() || stat.Mode().Perm()&0100 == 0 {
		return "", errBundle
	}
	file, err := macho.Open(binary)
	if err != nil {
		return "", errBundle
	}
	defer file.Close()
	if file.Type != macho.TypeExec || file.Cpu != macho.CpuArm64 {
		return "", errBundle
	}
	return info.CFBundleShortVersionString, nil
}

func newer(version, installed string) bool {
	parse := func(s string) ([3]uint64, bool) {
		var numbers [3]uint64
		parts := strings.Split(s, ".")
		if len(parts) != 3 {
			return numbers, false
		}
		for i, p := range parts {
			n, err := strconv.ParseUint(p, 10, 32)
			if err != nil || strconv.FormatUint(n, 10) != p {
				return numbers, false
			}
			numbers[i] = n
		}
		return numbers, true
	}
	a, valid := parse(version)
	b, known := parse(installed)
	if !valid || !known {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return v > b[i]
		}
	}
	return false
}
