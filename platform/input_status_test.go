package platform

import "testing"

func TestInputStatus(t *testing.T) {
	for _, tc := range []struct {
		state inputAccess
		want  string
	}{
		{inputAccess{protected: true, needAccessibility: true}, "protected"},
		{inputAccess{protected: true, running: true}, "protected"},
		{inputAccess{needAccessibility: true, needMonitor: true, needPost: true}, "accessibility"},
		{inputAccess{needMonitor: true, needPost: true}, "monitoring"},
		{inputAccess{needPost: true, running: true}, "post"},
		{inputAccess{}, "retry"},
		{inputAccess{running: true}, "ready"},
	} {
		if got := tc.state.status(); got != tc.want {
			t.Errorf("input state %+v gave %q, want %q", tc.state, got, tc.want)
		}
	}
}
