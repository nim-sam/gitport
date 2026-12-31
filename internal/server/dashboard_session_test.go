package server

import (
	"strings"
	"testing"
)

func TestDashboardHint(t *testing.T) {
	const connect = "ssh -p 2222 example.test"
	for _, terminal := range []bool{false, true} {
		hint := dashboardHint([]string{"statsu", "private-argument"}, terminal, connect)
		if !strings.Contains(hint, "statsu") || !strings.Contains(hint, connect) || strings.Contains(hint, "private-argument") {
			t.Errorf("unexpected command hint: %q", hint)
		}
	}
	if hint := dashboardHint(nil, false, connect); !strings.Contains(hint, "terminal") || !strings.Contains(hint, connect) {
		t.Errorf("unexpected terminal hint: %q", hint)
	}
	if hint := dashboardHint(nil, true, connect); hint != "" {
		t.Errorf("interactive dashboard refused: %q", hint)
	}
}
