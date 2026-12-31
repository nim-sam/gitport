package userlist

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gitport-dev/gitport/internal/model"
	_ "github.com/gitport-dev/gitport/pkg/sizable"
	"github.com/gitport-dev/gitport/ui"
)

// User List

type Model struct {
	width     int
	height    int
	listModel list.Model
	UserData  []model.User

	// Open invites, listed after the users
	InviteData []model.Invite

	// User last announced through a UserSelectionMsg. A new message is only
	// emitted when the highlighted user differs from it.
	selectedUser model.User

	// Whether the list was last announced as capturing input (filtering)
	filtering bool
}

// Dimension setters. They resize the inner list too, which otherwise keeps the
// size it was created with.
func (m *Model) Width(width int)   { m.width = width; m.listModel.SetWidth(width) }
func (m *Model) Height(height int) { m.height = height; m.listModel.SetHeight(height) }

func (u Model) Init() tea.Cmd {
	// Announce the initially highlighted user
	return newUserSelectionMsg(u.selectedUser)
}

func (u Model) Update(msg tea.Msg) (Model, tea.Cmd) {

	// The selection message is addressed to the user detail panel; reacting to
	// it here would emit another one
	if _, ok := msg.(UserSelectionMsg); ok {
		return u, nil
	}

	var listCmd tea.Cmd
	u.listModel, listCmd = u.listModel.Update(msg)

	return u, tea.Batch(listCmd, u.announceSelection(), u.announceFiltering())
}

// announceFiltering returns an InputCaptureMsg command when the list starts or
// stops taking filter input, and nil otherwise.
func (u *Model) announceFiltering() tea.Cmd {
	filtering := u.listModel.FilterState() == list.Filtering
	if filtering == u.filtering {
		return nil
	}
	u.filtering = filtering
	return ui.NewInputCaptureMsg(filtering)
}

// announceSelection returns a UserSelectionMsg command when the highlighted
// user differs from the last one announced, and nil otherwise. The whole user
// is compared rather than its ID, so an edit to the highlighted user (applied
// through UpdateUsers) is announced as well.
func (u *Model) announceSelection() tea.Cmd {
	current, _ := u.GetSelectedUser()
	if current == u.selectedUser {
		return nil
	}
	u.selectedUser = current
	return newUserSelectionMsg(current)
}

func (u Model) View() string {
	ModelView := u.listModel.View()
	return ModelView
}

// Updates Model's users and sets the list's items
func (m *Model) UpdateUsers(users []model.User) {
	m.UserData = users
	m.refreshItems()
}

// UpdateInvites sets the open invites listed after the users
func (m *Model) UpdateInvites(invites []model.Invite) {
	m.InviteData = invites
	m.refreshItems()
}

// Refresh replaces the listed users and invites with their current state. The
// highlighted entry stays highlighted when it is still present and no filter
// is applied; otherwise the highlight keeps its position, so a redeemed invite
// is followed by the user it created. A UserSelectionMsg is returned when the
// highlighted user changes as a result, including an edit to that user.
func (m *Model) Refresh(users []model.User, invites []model.Invite) tea.Cmd {
	previous, hadPrevious := m.listModel.SelectedItem().(userItem)

	m.UserData = users
	m.InviteData = invites
	cmd := m.refreshItems()

	if hadPrevious && m.listModel.FilterState() == list.Unfiltered {
		for i, item := range m.listModel.Items() {
			if it := item.(userItem); it.id == previous.id && it.invite == previous.invite {
				m.listModel.Select(i)
				break
			}
		}
	}
	if n := len(m.listModel.VisibleItems()); n > 0 && m.listModel.Index() >= n {
		m.listModel.Select(n - 1)
	}

	return tea.Batch(cmd, m.announceSelection())
}

// refreshItems rebuilds the list's items from UserData and InviteData. It
// returns the command the list issues to re-apply an active filter.
func (m *Model) refreshItems() tea.Cmd {

	// Converting <users> list to list.Item list
	var userList []list.Item
	for _, user := range m.UserData {

		var strippedSshKey string
		if len(user.SshKey) > 30 {
			strippedSshKey = user.SshKey[:30]
			strippedSshKey += "…"
		} else {
			strippedSshKey = user.SshKey
		}

		userList = append(userList, userItem{
			id:          user.ID,
			sshKey:      strippedSshKey,
			name:        user.Name,
			email:       user.Email,
			accessLevel: user.AccessLevel,
		})
	}
	for _, inv := range m.InviteData {
		userList = append(userList, userItem{
			id:          inv.ID,
			name:        inv.Name,
			email:       inv.Email,
			accessLevel: inv.AccessLevel,
			invite:      true,
			expiresAt:   inv.ExpiresAt,
		})
	}
	cmd := m.listModel.SetItems(userList)

	// Hide status bar if list is empty
	m.listModel.SetShowStatusBar(len(userList) > 0)

	return cmd
}

func New(users []model.User) Model {

	// Defining delegate
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().
		Foreground(ui.Palette.Accent).
		Border(lipgloss.HiddenBorder(), false, false, false, true).
		Padding(0, 1).
		BorderForeground(ui.Palette.Accent).
		Bold(true)
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().
		Foreground(ui.Palette.Accent).
		Border(lipgloss.HiddenBorder(), false, false, false, true).
		Padding(0, 1).
		BorderForeground(ui.Palette.Accent).
		Italic(true)
	delegate.Styles.NormalTitle = lipgloss.NewStyle().
		Foreground(ui.Palette.Fg).
		Border(lipgloss.HiddenBorder(), false, false, false, true).
		Padding(0, 1)
	delegate.Styles.NormalDesc = lipgloss.NewStyle().
		Foreground(ui.Palette.FgMuted).
		Border(lipgloss.HiddenBorder(), false, false, false, true).
		Padding(0, 1).
		Italic(true)
	delegate.Styles.DimmedTitle = lipgloss.NewStyle().
		Foreground(ui.Palette.Fg).
		Border(lipgloss.HiddenBorder(), false, false, false, true).
		Padding(0, 1).
		Faint(true)
	delegate.Styles.DimmedDesc = lipgloss.NewStyle().
		Foreground(ui.Palette.FgMuted).
		Border(lipgloss.HiddenBorder(), false, false, false, true).
		Padding(0, 1).
		Italic(true).
		Faint(true)

	// Creating list model with configs
	listModel := list.New(make([]list.Item, 0), delegate, 60, 14)
	listModel.SetShowHelp(false)
	listModel.SetStatusBarItemName("user", "users")
	listModel.SetFilteringEnabled(true)
	listModel.SetShowTitle(false)

	ul := Model{
		UserData:  users,
		listModel: listModel,
	}

	// Injecting user data into list model
	ul.UpdateUsers(users)

	// Init announces the initially highlighted user, so it counts as announced
	ul.selectedUser, _ = ul.GetSelectedUser()

	return ul
}

// GetSelectedUser returns the user highlighted in the list. It reports false
// when the list is empty. The selected list item is resolved back to a stored
// user by ID, so the result stays correct while a filter is applied (the list's
// index is relative to the filtered view, not to UserData).
func (m Model) GetSelectedUser() (model.User, bool) {
	item, ok := m.listModel.SelectedItem().(userItem)
	if !ok || item.invite {
		return model.User{}, false
	}
	for _, u := range m.UserData {
		if u.ID == item.id {
			return u, true
		}
	}
	return model.User{}, false
}

// GetSelectedInvite returns the invite highlighted in the list. It reports
// false when the highlighted item is a user or the list is empty.
func (m Model) GetSelectedInvite() (model.Invite, bool) {
	item, ok := m.listModel.SelectedItem().(userItem)
	if !ok || !item.invite {
		return model.Invite{}, false
	}
	for _, inv := range m.InviteData {
		if inv.ID == item.id {
			return inv, true
		}
	}
	return model.Invite{}, false
}
