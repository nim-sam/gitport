package form

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/gitport-dev/gitport/internal/model"
)

// User Form Confirmation Message, sent when the form is submitted
type UserFormConfirmationMsg struct {
	user model.User
}

// UserFormConfirmationMsg user getter
func (msg UserFormConfirmationMsg) GetUser() model.User {
	return msg.user
}

// Create UserFormConfirmationMsg containing the submitted user
func newUserFormConfirmationMsg(user model.User) tea.Cmd {
	return func() tea.Msg {
		return UserFormConfirmationMsg{
			user: user,
		}
	}
}
