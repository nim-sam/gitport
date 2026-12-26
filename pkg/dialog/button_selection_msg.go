package dialog

import tea "github.com/charmbracelet/bubbletea"

// Button Selection Message, sent when a dialog button is pressed
type ButtonSelectionMsg struct {
	confirm bool
}

// ButtonSelectionMsg getter, true when the confirm button was pressed and
// false when the cancel button was
func (msg ButtonSelectionMsg) GetConfirm() bool {
	return msg.confirm
}

// Create ButtonSelectionMsg reporting which button was pressed
func newButtonSelectionMsg(confirm bool) tea.Cmd {
	return func() tea.Msg {
		return ButtonSelectionMsg{
			confirm: confirm,
		}
	}
}
