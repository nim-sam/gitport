package invitepopup

import tea "github.com/charmbracelet/bubbletea"

// InviteRevocationMsg is emitted when the revoke button is chosen on a pending
// invite.
type InviteRevocationMsg struct {
	inviteID uint
}

// GetInviteID returns the ID of the invite to revoke.
func (m InviteRevocationMsg) GetInviteID() uint { return m.inviteID }

func newInviteRevocationMsg(inviteID uint) tea.Cmd {
	return func() tea.Msg {
		return InviteRevocationMsg{inviteID: inviteID}
	}
}
