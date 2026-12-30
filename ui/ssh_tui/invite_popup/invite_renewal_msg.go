package invitepopup

import tea "github.com/charmbracelet/bubbletea"

// InviteRenewalMsg is emitted when the new code button is chosen on a pending
// invite.
type InviteRenewalMsg struct {
	inviteID uint
}

// GetInviteID returns the ID of the invite to give a new code.
func (m InviteRenewalMsg) GetInviteID() uint { return m.inviteID }

func newInviteRenewalMsg(inviteID uint) tea.Cmd {
	return func() tea.Msg {
		return InviteRenewalMsg{inviteID: inviteID}
	}
}
