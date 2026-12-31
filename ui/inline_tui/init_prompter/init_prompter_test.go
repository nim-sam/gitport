package initprompter

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPortStep(t *testing.T) {
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	for _, port := range []string{"abc", "0", "-1", "65536", "99999", "123456"} {
		m := New(100, 24, "")
		m.step = stepPort
		m.focusInput(int(stepPort))
		m.inputs[stepPort].SetValue(port)
		next, _ := m.Update(enter)
		m = next.(Model)
		if m.step != stepPort || !strings.Contains(m.View(), "between 1 and 65535") {
			t.Errorf("expected a port hint and no advance for %q", port)
			continue
		}
		m.inputs[stepPort].SetValue("8080")
		next, _ = m.Update(enter)
		if next.(Model).step != stepAdminName {
			t.Errorf("could not correct %q", port)
		}
	}
	for _, port := range []string{"", "1", "65535"} {
		m := New(100, 24, "")
		m.step = stepPort
		m.inputs[stepPort].SetValue(port)
		next, _ := m.Update(enter)
		m = next.(Model)
		cfg, _ := m.assemble()
		if m.step != stepAdminName || (port == "" && cfg.Port != "22") {
			t.Errorf("unexpected result for %q: step %v, port %q", port, m.step, cfg.Port)
		}
	}
}
