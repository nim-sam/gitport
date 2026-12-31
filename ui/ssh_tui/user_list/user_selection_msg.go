package userlist

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/gitport-dev/gitport/internal/model"
)

// User Selection Message, sent when the highlighted user changes
type UserSelectionMsg struct {
	user model.User
}

// UserSelectionMsg user getter. Returns the zero user when the list is empty.
func (msg UserSelectionMsg) GetUser() model.User {
	return msg.user
}

// Create UserSelectionMsg containing the currently highlighted user
func newUserSelectionMsg(user model.User) tea.Cmd {
	return func() tea.Msg {
		return UserSelectionMsg{
			user: user,
		}
	}
}
