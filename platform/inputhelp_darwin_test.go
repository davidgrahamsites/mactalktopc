package platform

import (
	"slices"
	"testing"
)

func TestInputHelpArgs(t *testing.T) {
	const bundle = "/Example folder/Glidepair.app"
	const binary = bundle + "/Contents/MacOS/Glidepair"
	const settings = "x-apple.systempreferences:com.apple.preference.security?"
	for target, want := range map[string][]string{
		"accessibility": {settings + "Privacy_Accessibility"},
		"monitoring":    {settings + "Privacy_ListenEvent"},
		"reveal":        {"-R", bundle},
	} {
		if got, err := inputHelpArgs(target, binary); err != nil || !slices.Equal(got, want) {
			t.Errorf("%q gave %q, %v", target, got, err)
		}
	}
	for _, target := range []string{"", "monitoring ", "post", "Reveal", "-R", "https://example.org", binary} {
		if _, err := inputHelpArgs(target, binary); err == nil {
			t.Errorf("accepted action %q", target)
		}
	}
	for _, invalid := range []string{"", binary[1:], binary + ".copy", bundle,
		"/Another.app/Contents/MacOS/Glidepair", bundle + "/Contents/Resources/Glidepair",
		bundle + "/Contents/MacOS/../MacOS/Glidepair"} {
		if _, err := inputHelpArgs("reveal", invalid); err == nil {
			t.Errorf("accepted path %q", invalid)
		}
	}
}
