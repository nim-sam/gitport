package invitepopup

import tea "github.com/charmbracelet/bubbletea"

// InviteDismissalMsg is emitted when the invite pop-up is closed.
type InviteDismissalMsg struct{}

func newInviteDismissalMsg() tea.Cmd {
	return func() tea.Msg {
		return InviteDismissalMsg{}
	}
}
