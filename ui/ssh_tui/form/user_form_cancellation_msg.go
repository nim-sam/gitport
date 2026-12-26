package form

import tea "github.com/charmbracelet/bubbletea"

// User Form Cancellation Message, sent when the form is closed without
// submitting
type UserFormCancellationMsg struct{}

// Create UserFormCancellationMsg
func newUserFormCancellationMsg() tea.Cmd {
	return func() tea.Msg {
		return UserFormCancellationMsg{}
	}
}
