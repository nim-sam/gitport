package ui

import tea "github.com/charmbracelet/bubbletea"

// Input Capture Message, sent by a component when it starts or stops capturing
// keyboard input for typing (filtering a list, editing a form). While input is
// captured, the dashboard keeps keys such as tab from switching tabs.
type InputCaptureMsg struct {
	active bool
}

// InputCaptureMsg getter, true when the sender started capturing input and
// false when it stopped
func (msg InputCaptureMsg) GetActive() bool {
	return msg.active
}

// Create InputCaptureMsg reporting whether input is being captured. Unlike the
// constructors of component-specific messages it is exported, since every
// component that captures input sends it.
func NewInputCaptureMsg(active bool) tea.Cmd {
	return func() tea.Msg {
		return InputCaptureMsg{
			active: active,
		}
	}
}
