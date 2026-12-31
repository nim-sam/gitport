package dashboard

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"strings"

	overlay "github.com/floatpane/bubble-overlay"
	"github.com/gitport-dev/gitport/internal/invite"
	"github.com/gitport-dev/gitport/internal/logger"
	"github.com/gitport-dev/gitport/internal/model"
	"github.com/gitport-dev/gitport/internal/repository"
	"github.com/gitport-dev/gitport/pkg/dialog"
	"github.com/gitport-dev/gitport/pkg/navigator"

	"github.com/gitport-dev/gitport/ui"
	commitgraph "github.com/gitport-dev/gitport/ui/ssh_tui/commit_graph"
	commithistory "github.com/gitport-dev/gitport/ui/ssh_tui/commit_history"
	commitviewport "github.com/gitport-dev/gitport/ui/ssh_tui/commit_viewport"
	"github.com/gitport-dev/gitport/ui/ssh_tui/form"
	"github.com/gitport-dev/gitport/ui/ssh_tui/help"
	invitepopup "github.com/gitport-dev/gitport/ui/ssh_tui/invite_popup"
	serverlogs "github.com/gitport-dev/gitport/ui/ssh_tui/server_logs"
	serversettings "github.com/gitport-dev/gitport/ui/ssh_tui/server_settings"
	userdetail "github.com/gitport-dev/gitport/ui/ssh_tui/user_detail"
	userlist "github.com/gitport-dev/gitport/ui/ssh_tui/user_list"
)

/*
 * The Dashboard model is the ssh-accessible Terminal User Interface (TUI) that handles
 * GitPort server management. The TUI provides admin users the ability to manage users
 * (creating, editing, deleting), view most recent commits done on the repository along
 * their respective commit diffs, and a table of timestamped server logs.
 */

// Dashboard states

type dashboardState int

const (
	DefaultState dashboardState = iota
	CreateState
	EditState
	DeleteState
	InputCaptureState // a sub-model is capturing typed input (see ui.InputCaptureMsg)
	InviteState       // showing a freshly issued invite code
)

// Dashboard Focus states
type dashboardFocus int

const (
	leftPanel dashboardFocus = iota
	rightPanel
	fullPanel
	popUpPanel
)

// Tab states
type tabFocus int

const (
	serverSettings tabFocus = iota
	userManagement
	commitHistory
	serverLogs
)

// Dashboard Model

type Model struct {

	// Stores panel dimensions and handles resizing
	dimensions DimensionSpecs

	// UserList-related specs
	userList userlist.Model

	// UserDetail is the right panel of the user management tab. It mirrors the
	// user announced by userList through a UserSelectionMsg.
	userDetail userdetail.Model

	// commits is the repo's commits newest first, held so the user detail panel
	// can filter them to the selected user's authorship.
	commits []model.Commit

	// Dashboard-related specs
	screenWidth  int
	screenHeight int
	innerWidth   int
	innerHeight  int
	state        dashboardState
	focus        dashboardFocus
	tab          tabFocus

	// The user whose key authorized this session. Only its ID is trusted; the
	// current access level is re-read from the database on every gated action
	// so demotions and deletions take effect without a reconnect.
	currentUser model.User

	// Panel widths
	leftWidth  int
	rightWidth int

	// Server settings window
	serverSettings serversettings.Model

	// Commit graph
	commitGraph commitgraph.Model

	// Git diff commitViewport
	commitViewport commitviewport.Model

	// Navigator
	navigator navigator.Model

	// Dialog windows
	confirmUserDeletionDialog dialog.Model

	// Form for new user creation
	userCreationForm form.Model

	// Form for user information modification
	userModificationForm form.Model

	// Pop-up showing a freshly issued invite
	invitePopup invitepopup.Model

	// Refresh state (see refresh.go): the ID of the newest log shown, and the
	// fingerprint of the commits shown
	lastLogID          uint
	commitsFingerprint string

	// Address invitees connect to, used to build the command in the invite
	// pop-up. Set by the server through SetEndpoint.
	endpointHost string
	endpointPort string

	// Commit History
	commitHistory commithistory.Model

	// Server Logs
	serverLogs serverlogs.Model

	// Help
	help help.Model
}

// Fallback terminal geometry, used when a session reports no usable PTY
// dimensions. Without it, sub-model widths would derive from zero and the
// dashboard would render collapsed.
const (
	fallbackWidth  = 80
	fallbackHeight = 24
)

// Smallest terminal the dashboard lays out in. Below it panels and pop-ups no
// longer fit their content, so a message asking for a larger terminal is shown
// instead.
const (
	minWidth  = 100
	minHeight = 30
)

// Inititializes and instantiates dashboard mdoel
//
// width and height are the dimensions of the terminal the dashboard is being
// rendered into. Over ssh they come from the session's PTY, since Bubble Tea
// cannot detect the size of a non-local terminal on startup.
//
// Each commit carries its diff, so the commit viewport renders straight from
// the commit in the selection message rather than resolving hashes through an
// injected lookup.
//
// invites are the open invites, listed after the users in the user management
// tab.
func New(users []model.User, invites []model.Invite, commits []model.Commit, logs []model.Log, width, height int, current model.User) Model {

	dim := DimensionSpecs{}

	nav := navigator.New()
	nav.Title = "GitPort"
	nav.SetTabs(" Overview", " User Management", " Commit History", "󱘲 Logs")

	dia := dialog.New()

	u := userlist.New(users)
	u.UpdateInvites(invites)

	so := serversettings.New()
	so.SetEditable(current.AccessLevel.CanManage())

	cg := commitgraph.New(commits)

	ucf := form.NewUserCreationFormModel()

	umf := form.NewUserModificationFormModel()

	ch := commithistory.New(commits)

	sl := serverlogs.New(logs)

	h := help.New(current.AccessLevel.CanManage())

	v := commitviewport.New()

	ud := userdetail.New()

	ip := invitepopup.New()

	// Return new dashboard model
	m := Model{
		dimensions:                dim,
		commitViewport:            v,
		navigator:                 nav,
		serverSettings:            so,
		commitGraph:               cg,
		userList:                  u,
		userDetail:                ud,
		commits:                   commits,
		commitHistory:             ch,
		serverLogs:                sl,
		userCreationForm:          ucf,
		userModificationForm:      umf,
		invitePopup:               ip,
		confirmUserDeletionDialog: dia,
		help:                      h,
		currentUser:               current,
		lastLogID:                 lastID(logs),
	}

	// Lay the dashboard out immediately so the very first frame is sized
	// correctly instead of waiting for a tea.WindowSizeMsg that only arrives
	// once the terminal is resized.
	m.resize(width, height)

	return m
}

// resize propagates a terminal resize down to every sub-model, deriving the
// dashboard, inner interface and panel dimensions from the given screen size.
func (m *Model) resize(width, height int) {

	m.screenWidth, m.screenHeight = width, height

	// Update dimensions
	m.dimensions.Update(width, height)

	// Overview Tab
	m.dimensions.ServerSettings.ApplyTo(&m.serverSettings)
	m.dimensions.CommitGraph.ApplyTo(&m.commitGraph)

	// User Management Tab
	m.dimensions.UserList.ApplyTo(&m.userList)
	m.dimensions.UserDetails.ApplyTo(&m.userDetail)
	m.dimensions.UserCreationForm.ApplyTo(&m.userCreationForm)
	m.dimensions.UserModificationForm.ApplyTo(&m.userModificationForm)
	m.dimensions.ConfirmUserDeletionForm.ApplyTo(&m.confirmUserDeletionDialog)
	m.dimensions.InvitePopup.ApplyTo(&m.invitePopup)

	// Commit History
	m.dimensions.CommitHistory.ApplyTo(&m.commitHistory)
	m.dimensions.CommitViewport.ApplyTo(&m.commitViewport)

	// Server Logs
	m.dimensions.ServerLogs.ApplyTo(&m.serverLogs)

	// UI Elements
	m.dimensions.Navigator.ApplyTo(&m.navigator)
	m.dimensions.Help.ApplyTo(&m.help)
}

// SetEndpoint sets the host and port invitees connect to, shown in the command
// of the invite pop-up.
func (m *Model) SetEndpoint(host, port string) {
	m.endpointHost = host
	m.endpointPort = port
}

// inviteCommand returns the command an invitee runs to redeem code.
func (m Model) inviteCommand(code string) string {
	target := invite.UserPrefix + code + "@" + m.endpointHost
	if m.endpointPort == "" || m.endpointPort == "22" {
		return "ssh " + target
	}
	return fmt.Sprintf("ssh -p %s %s", m.endpointPort, target)
}

// reloadUsers refreshes the user list's users and open invites from the
// database.
func (m *Model) reloadUsers() {
	m.userList.UpdateUsers(repository.UserRepo.Load())
	m.userList.UpdateInvites(repository.OpenInvites())
}

// issueInvite records an invite for the user submitted through the creation
// form and opens the pop-up showing its code. On failure the form is closed
// and the error logged.
func (m *Model) issueInvite(user model.User) {
	code, err := invite.Issue(user.Name, user.Email, user.AccessLevel, invite.DefaultTTL)
	m.closePopUp()
	if err != nil {
		logger.Error("could not issue invite", "name", user.Name, "err", err)
		return
	}

	logger.Info("invite issued", "name", user.Name, "by", m.currentUser.Name)
	m.reloadUsers()

	m.invitePopup.ShowCreated(user.Name, user.AccessLevel, code, m.inviteCommand(code), time.Now().Add(invite.DefaultTTL))
	m.state = InviteState
	m.focus = popUpPanel
}

// tooSmall reports whether the terminal is below the minimum size the
// dashboard lays out in.
func (m Model) tooSmall() bool {
	return m.screenWidth < minWidth || m.screenHeight < minHeight
}

// tooSmallView asks for a larger terminal, showing the current and required
// sizes. It is rendered in place of the dashboard while tooSmall holds.
func (m Model) tooSmallView() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(ui.Palette.FgHighlight)
	text := lipgloss.NewStyle().Foreground(ui.Palette.Fg)
	muted := lipgloss.NewStyle().Foreground(ui.Palette.FgMuted).Italic(true)

	return lipgloss.Place(m.screenWidth, m.screenHeight, lipgloss.Center, lipgloss.Center,
		lipgloss.JoinVertical(lipgloss.Center,
			title.Render("Terminal too small"),
			"",
			text.Render(fmt.Sprintf("Current size  %d × %d", m.screenWidth, m.screenHeight)),
			text.Render(fmt.Sprintf("Required size %d × %d", minWidth, minHeight)),
			"",
			muted.Render("Enlarge the window, or press ctrl+q to quit."),
		),
	)
}

// currentRole re-reads the authenticated user's access level from the database
// so a change made through another session takes effect immediately. It reports
// false when the user can no longer be resolved (deleted, or no key), which
// callers treat as having no privileges.
func (m Model) currentRole() (model.AccessLevel, bool) {
	if m.currentUser.ID == 0 {
		return model.ReadOnly, false
	}
	for _, u := range repository.UserRepo.Load() {
		if u.ID == m.currentUser.ID {
			return u.AccessLevel, true
		}
	}
	return model.ReadOnly, false
}

// canManage reports whether the authenticated user may create, edit or delete
// users. Admins and Owners can; ReadOnly and ReadWrite cannot.
func (m Model) canManage() bool {
	role, ok := m.currentRole()
	return ok && role.CanManage()
}

// lookupUser reloads a user by ID so gating decisions use the current role
// rather than a possibly stale list row.
func (m Model) lookupUser(id uint) (model.User, bool) {
	if id == 0 {
		return model.User{}, false
	}
	for _, u := range repository.UserRepo.Load() {
		if u.ID == id {
			return u, true
		}
	}
	return model.User{}, false
}

// selectedUserID returns the ID of the user highlighted in the list, or zero
// when the list is empty so lookups safely fail.
func (m Model) selectedUserID() uint {
	if u, ok := m.userList.GetSelectedUser(); ok {
		return u.ID
	}
	return 0
}

// userCommits returns the commits authored by user, newest first. Commits carry
// the git author name (not a user id), so the match is on that name; the panel
// caps how many it shows.
func (m Model) userCommits(user model.User) []model.Commit {
	if user.Name == "" {
		return nil
	}
	var out []model.Commit
	for _, c := range m.commits {
		if c.Author == user.Name {
			out = append(out, c)
		}
	}
	return out
}

// showUser loads user into the user detail panel, along with their activity
// record and authored commits. The zero user clears the panel.
func (m *Model) showUser(user model.User) {
	m.userDetail.SetUser(user)

	if user.ID == 0 {
		m.userDetail.SetActivity(model.Activity{})
		m.userDetail.SetCommits(nil)
		return
	}

	activity, _ := repository.ActivityRepo.First("user_id = ?", user.ID)
	m.userDetail.SetActivity(activity)
	m.userDetail.SetCommits(m.userCommits(user))
}

// closePopUp closes whichever pop-up is open, resetting it for the next time it
// opens, and returns the dashboard to its default state. Every way a pop-up can
// end (confirmed, cancelled, or toggled shut with its shortcut) goes through
// here.
func (m *Model) closePopUp() {
	switch m.state {
	case CreateState:
		m.userCreationForm.ClearInputs()
		m.userCreationForm.ResetSelection()
	case EditState:
		m.userModificationForm.ClearInputs()
		m.userModificationForm.SetAccessLocked(false, model.ReadOnly)
	case DeleteState:
		m.confirmUserDeletionDialog.ResetSelection()
	case InviteState:
		m.invitePopup.Clear()
	}
	m.state = DefaultState
	m.focus = leftPanel
}

// protectedOwner reports whether target is the Owner and not the current user.
// Such users may not be edited or deleted by anyone else.
func (m Model) protectedOwner(target model.User) bool {
	return target.AccessLevel == model.Owner && target.ID != m.currentUser.ID
}

// Model's Model implementation

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.navigator.Init(),
		m.serverSettings.Init(),
		m.commitGraph.Init(),
		m.userList.Init(),
		m.userDetail.Init(),
		m.userCreationForm.Init(),
		m.userModificationForm.Init(),
		m.confirmUserDeletionDialog.Init(),
		m.invitePopup.Init(),
		m.commitHistory.Init(),
		m.commitViewport.Init(),
		m.serverLogs.Init(),
		m.help.Init(),
		m.scheduleRefresh(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmds tea.BatchMsg

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:

		// Propagate the new terminal dimensions to every sub-model
		m.resize(msg.Width, msg.Height)

	// A snapshot of the database arrived: update what changed and schedule
	// the next one
	case refreshMsg:
		cmd := m.applyRefresh(msg)
		return m, tea.Batch(cmd, m.scheduleRefresh())

	// Selection messages are addressed to the panel mirroring the list, so they
	// are delivered there directly, whichever tab is open. This also covers the
	// selections announced on Init, while the overview tab is showing.
	case userlist.UserSelectionMsg:
		m.showUser(msg.GetUser())
		return m, nil

	case commithistory.CommitSelectionMsg:
		var cmd tea.Cmd
		m.commitViewport, cmd = m.commitViewport.Update(msg)
		return m, cmd

	// A sub-model started or stopped capturing typed input. While it does, the
	// dashboard only forwards keys to it: no tab switching or shortcuts.
	case ui.InputCaptureMsg:
		if msg.GetActive() && m.state == DefaultState {
			m.state = InputCaptureState
		} else if !msg.GetActive() && m.state == InputCaptureState {
			m.state = DefaultState
		}
		return m, nil

	case tea.KeyMsg:

		// Keys act on a layout the user cannot see while the terminal is too
		// small, so only quitting is allowed
		if m.tooSmall() && msg.String() != "ctrl+q" {
			return m, nil
		}

		switch msg.String() {
		case "ctrl+q":
			return m, tea.Quit
		// CREATE RESOURCE
		case "ctrl+n":
			if m.canManage() {
				switch m.tab {
				// Handling User Creation
				case userManagement:
					switch m.state {
					case CreateState:
						m.closePopUp()
					case DefaultState:
						m.state = CreateState
					}
				}
			}
		// EDIT RESOURCE
		case "ctrl+e":
			if m.canManage() {
				switch m.tab {
				// Handling User Information Modifications
				case userManagement:
					switch m.state {
					case EditState, InviteState:
						m.closePopUp()
					case DefaultState:
						// A pending invite opens its pop-up, which offers to
						// revoke it
						if inv, ok := m.userList.GetSelectedInvite(); ok {
							m.invitePopup.ShowExisting(inv)
							m.state = InviteState
							break
						}
						// Fetch currently selected user from the database so the
						// owner check reflects its current, not listed, role.
						if target, ok := m.lookupUser(m.selectedUserID()); ok && !m.protectedOwner(target) {
							m.state = EditState
							m.userModificationForm.ResetSelection()
							m.userModificationForm.SetUserFields(target)

							// The Owner may edit their own record but never its
							// access level.
							selfOwner := target.ID == m.currentUser.ID && target.AccessLevel == model.Owner
							m.userModificationForm.SetAccessLocked(selfOwner, target.AccessLevel)
						}
					}
				}
			}
		// DELETE RESOURCE
		case "ctrl+d":
			if m.canManage() {
				switch m.tab {
				case userManagement:
					switch m.state {
					case DefaultState:
						// Nobody may delete the Owner.
						if user, ok := m.lookupUser(m.selectedUserID()); ok && user.AccessLevel != model.Owner {
							m.state = DeleteState

							// Set dialog data catered for user deletion
							m.confirmUserDeletionDialog.ResetSelection()
							m.confirmUserDeletionDialog.Title = "Delete User"
							m.confirmUserDeletionDialog.Prompt = fmt.Sprintf("Are you sure you want to delete %s?", user.Name)
							m.confirmUserDeletionDialog.ConfirmMsg = "[ Confirm ]"
							m.confirmUserDeletionDialog.CancelMsg = "[ Cancel ]"
						}
					}
				}
			}
		// Pop-ups and input-capturing sub-models handle esc themselves; here it
		// only returns focus from the commit diff to the commit list
		case "esc":
			if m.tab == commitHistory && m.state == DefaultState {
				m.focus = leftPanel
			}
		// Switching focus between left and right panels
		case "enter":
			switch m.tab {
			// Panel focus swithcing now only relevant for commit history tab
			case commitHistory:
				switch m.state {
				case DefaultState:
					switch m.focus {
					case leftPanel:
						m.focus = rightPanel
					case rightPanel:
						m.focus = leftPanel
					}
				}
			}
		}
	// Handles user deletion dialog
	case dialog.ButtonSelectionMsg:
		if msg.GetConfirm() && m.state == DeleteState && m.canManage() {
			// Re-check the target's role so a user promoted to Owner after the
			// dialog opened cannot be deleted.
			if user, ok := m.lookupUser(m.selectedUserID()); ok && user.AccessLevel != model.Owner {
				repository.UserRepo.Delete(user.ID)
				if activity, err := repository.ActivityRepo.First("user_id = ?", user.ID); err == nil {
					repository.ActivityRepo.Delete(activity.ID)
				}
				m.reloadUsers()
			}
		}
		m.closePopUp()
	// Handles user creation/modification forms
	case form.UserFormConfirmationMsg:
		if m.canManage() {
			switch m.state {
			case CreateState:
				// New users are invited: the account is created with their key
				// when they first connect with the code. The dashboard can only
				// assign up to Admin; Owner is reserved for the founder.
				newUser := msg.GetUser()
				if newUser.AccessLevel > model.Admin {
					newUser.AccessLevel = model.Admin
				}
				m.issueInvite(newUser)
			case EditState:
				// Updates fields of currently selected user and reload
				// users from database. The target's role is re-read so a user
				// promoted to Owner mid-dialog is protected, and the Owner's own
				// access level is pinned regardless of what the form submitted.
				if target, ok := m.lookupUser(m.selectedUserID()); ok && !m.protectedOwner(target) {
					updatedUser := msg.GetUser()
					updatedUser.ID = target.ID
					if target.AccessLevel == model.Owner {
						updatedUser.AccessLevel = model.Owner
					}
					repository.UserRepo.Save(updatedUser)
					m.reloadUsers()
				}

				m.closePopUp()
			}
		}
	// A form was cancelled
	case form.UserFormCancellationMsg:
		m.closePopUp()
	// The invite pop-up was closed
	case invitepopup.InviteDismissalMsg:
		m.closePopUp()
	// New code was chosen on a pending invite's pop-up: the pop-up switches
	// to showing the new code, as for a freshly created invite
	case invitepopup.InviteRenewalMsg:
		if m.state == InviteState && m.canManage() {
			inv, err := repository.InviteRepo.First(msg.GetInviteID())
			var code string
			var expiresAt time.Time
			if err == nil {
				code, expiresAt, err = invite.Renew(inv.ID, invite.DefaultTTL)
			}
			if err != nil {
				logger.Error("could not renew invite", "name", inv.Name, "err", err)
				m.closePopUp()
				break
			}
			logger.Info("invite renewed", "name", inv.Name, "by", m.currentUser.Name)
			m.reloadUsers()
			m.invitePopup.ShowCreated(inv.Name, inv.AccessLevel, code, m.inviteCommand(code), expiresAt)
		}
	// Revoke was chosen on a pending invite's pop-up
	case invitepopup.InviteRevocationMsg:
		if m.state == InviteState && m.canManage() {
			inv, _ := repository.InviteRepo.First(msg.GetInviteID())
			if err := repository.RevokeInvite(msg.GetInviteID()); err != nil {
				logger.Error("could not revoke invite", "name", inv.Name, "err", err)
			} else {
				logger.Info("invite revoked", "name", inv.Name, "by", m.currentUser.Name)
			}
			m.reloadUsers()
		}
		m.closePopUp()
	case navigator.TabSelectionMsg:
		if m.state == DefaultState {
			previousTab := m.tab
			m.tab = tabFocus(msg.GetCurrentTab())

			// Reset Focus when switching tabs
			if m.tab != previousTab {
				switch m.tab {
				case userManagement, commitHistory:
					m.focus = leftPanel
				case serverLogs:
					m.focus = fullPanel
				}
			}

			// Re-check the permission to edit the server config whenever the
			// overview tab is entered, so a role change applies without a
			// reconnect.
			if m.tab == serverSettings {
				m.serverSettings.SetEditable(m.canManage())
			}
		}
	}

	// Passing messages to dashboard sub-models
	var SubmodelUpdateCmd tea.Cmd
	switch m.tab {
	case serverSettings:
		m.serverSettings, SubmodelUpdateCmd = m.serverSettings.Update(msg)
		cmds = append(cmds, SubmodelUpdateCmd)
	case userManagement:

		switch m.state {
		// Broswing users
		case DefaultState, InputCaptureState:
			if m.focus == leftPanel {
				m.userList, SubmodelUpdateCmd = m.userList.Update(msg)
			}
			var userDetailCmd tea.Cmd
			m.userDetail, userDetailCmd = m.userDetail.Update(msg)
			cmds = append(cmds, userDetailCmd)
		// Creating user
		case CreateState:
			m.focus = popUpPanel
			m.userCreationForm, SubmodelUpdateCmd = m.userCreationForm.Update(msg)
		// Editing user
		case EditState:
			m.focus = popUpPanel
			m.userModificationForm, SubmodelUpdateCmd = m.userModificationForm.Update(msg)
		// Deleting user dialog
		case DeleteState:
			m.focus = popUpPanel
			m.confirmUserDeletionDialog, SubmodelUpdateCmd = m.confirmUserDeletionDialog.Update(msg)
		// Showing an issued invite
		case InviteState:
			m.focus = popUpPanel
			m.invitePopup, SubmodelUpdateCmd = m.invitePopup.Update(msg)
		}
		cmds = append(cmds, SubmodelUpdateCmd)

	case commitHistory:

		if m.focus == leftPanel {
			m.commitHistory.SetFocused(true)
			m.commitViewport.SetFocused(false)
		} else {
			m.commitHistory.SetFocused(false)
			m.commitViewport.SetFocused(true)
		}

		// Update commit history list model
		var commitHistoryMessage tea.Cmd
		m.commitHistory, commitHistoryMessage = m.commitHistory.Update(msg)
		cmds = append(cmds, commitHistoryMessage)

		// Update commit viewport
		var commitViewportMessage tea.Cmd
		m.commitViewport, commitViewportMessage = m.commitViewport.Update(msg)
		cmds = append(cmds, commitViewportMessage)

	case serverLogs:
		m.focus = fullPanel
		m.serverLogs, SubmodelUpdateCmd = m.serverLogs.Update(msg)
		cmds = append(cmds, SubmodelUpdateCmd)
	}

	// Tabs only switch in the default state, so pop-ups and captured input
	// (list filters, the server config form) cannot be abandoned accidentally
	if m.state == DefaultState {
		var navCmd tea.Cmd
		m.navigator, navCmd = m.navigator.Update(msg)
		cmds = append(cmds, navCmd)
	}

	m.help, _ = m.help.Update(msg)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {

	if m.tooSmall() {
		return m.tooSmallView()
	}

	var leftPanelContent string
	var rightPanelContent string
	var fullPanelContent string

	// Tab View Content Management

	switch m.tab {
	// Server Overview Tab
	case serverSettings:
		leftPanelContent = m.serverSettings.View()
		rightPanelContent = m.commitGraph.View()
	// User Management Tab
	case userManagement:
		switch m.state {
		default:
			leftPanelContent = m.userList.View()
			// m.userDetail.SetFocused(m.focus == rightPanel)
			rightPanelContent = m.userDetail.View()
		}
	// Commit History Tab
	case commitHistory:
		switch m.state {
		default:
			leftPanelContent = m.commitHistory.View()
			rightPanelContent = m.commitViewport.View()
		}
	// Server Logs Tab
	case serverLogs:
		switch m.state {
		default:
			fullPanelContent = m.serverLogs.View()
		}
	}

	// Navigator styling

	m.navigator.Styles.Title = m.navigator.Styles.Title.Foreground(ui.Palette.Accent)
	m.navigator.Styles.TabBlurred = m.navigator.Styles.TabBlurred.Foreground(ui.Palette.FgMuted)
	m.navigator.Styles.TabFocused = m.navigator.Styles.TabFocused.Foreground(ui.Palette.Fg).BorderForeground(ui.Palette.Fg)
	m.navigator.Styles.Separator = m.navigator.Styles.Separator.Foreground(ui.Palette.FgMuted).Bold(true)
	m.navigator.Styles.TabSeparator = m.navigator.Styles.TabSeparator.Foreground(ui.Palette.FgMuted).Bold(true)
	navigatorContainer := lipgloss.NewStyle().Padding(0, 1)

	// Panel Styling

	var fullPanelStyle lipgloss.Style
	var leftPanelStyle lipgloss.Style
	var rightPanelStyle lipgloss.Style

	panelStyleBlurred := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.Palette.Border).
		Height(m.dimensions.InnerWindow.Height()).
		AlignHorizontal(lipgloss.Left)

	panelStyleFocused := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.Palette.SelectedBorder).
		Height(m.dimensions.InnerWindow.Height()).
		AlignHorizontal(lipgloss.Left)

	blankStyle := lipgloss.NewStyle().
		Width(m.dimensions.RightHalf.Width()).
		Height(m.dimensions.InnerWindow.Height())

	// Panel styling per tab and panel focus

	switch m.tab {
	case serverSettings:
		leftPanelStyle = blankStyle.Width(m.dimensions.LeftThird.Width())
		rightPanelStyle = blankStyle.Width(m.dimensions.RightTwoThirds.Width())
	case userManagement:
		leftPanelStyle = panelStyleBlurred.Width(m.dimensions.LeftHalf.Width())
		rightPanelStyle = blankStyle
	case commitHistory:
		switch m.focus {
		case leftPanel:
			leftPanelStyle = panelStyleFocused.Width(m.dimensions.LeftHalf.Width())
		default:
			leftPanelStyle = panelStyleBlurred.Width(m.dimensions.LeftHalf.Width())
		}
		rightPanelStyle = blankStyle
	case serverLogs:
		switch m.focus {
		case fullPanel:
			fullPanelStyle = panelStyleBlurred.
				Width(m.dimensions.InnerWindow.Width()).
				AlignVertical(lipgloss.Center).
				AlignHorizontal(lipgloss.Center).
				Foreground(ui.Palette.FgMuted)
		}
	}

	// Pop-up window styling
	popUpStyle := lipgloss.NewStyle().
		Width(m.dimensions.RightHalf.Width()).
		Height(int(float32(m.dimensions.InnerWindow.Height()) * 2.0 / 3.0)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.Palette.Border)

	if m.focus == popUpPanel {
		popUpStyle = popUpStyle.BorderForeground(ui.Palette.SelectedBorder)
	}

	// HelpBar Styling
	helpBarStyle := lipgloss.NewStyle().
		Width(m.dimensions.InnerWindow.Width()).
		Padding(1, 0, 0, 0)

	// Confirm User Deletion dialog window styling
	m.confirmUserDeletionDialog.Style.Title = lipgloss.NewStyle().
		Foreground(ui.Palette.FgHighlight).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(ui.Palette.Border).
		Bold(true)
	m.confirmUserDeletionDialog.Style.Prompt = lipgloss.NewStyle().
		Foreground(ui.Palette.Fg)
	m.confirmUserDeletionDialog.Style.ConfirmMsgNormal = lipgloss.NewStyle().
		Foreground(ui.Palette.FgMuted)
	m.confirmUserDeletionDialog.Style.ConfirmMsgSelected = lipgloss.NewStyle().
		Foreground(ui.Palette.Accent)
	m.confirmUserDeletionDialog.Style.CancelMsgNormal = lipgloss.NewStyle().
		Foreground(ui.Palette.FgMuted)
	m.confirmUserDeletionDialog.Style.CancelMsgSelected = lipgloss.NewStyle().
		Foreground(ui.Palette.Accent)

	// Terminal window-sized application container, that will be containing
	// the left and right panels, centered vertically and horizontally
	dashBoardStyle := lipgloss.NewStyle().
		Width(m.dimensions.TerminalWindow.Width()).
		Height(m.dimensions.TerminalWindow.Height()).
		Align(lipgloss.Center, lipgloss.Center)

	// Aggregating panels and UI elements to form dashboard view

	var screenSetup string

	fullScreenSetup := fullPanelStyle.Render(fullPanelContent)

	splitScreenSetup := lipgloss.JoinHorizontal(
		lipgloss.Left,
		leftPanelStyle.Render(leftPanelContent),
		rightPanelStyle.Render(rightPanelContent),
	)

	// Setup configuarion with respect to tab focused

	switch m.tab {
	case serverSettings:
		screenSetup = splitScreenSetup
	case userManagement:
		screenSetup = splitScreenSetup
	case commitHistory:
		screenSetup = splitScreenSetup
	case serverLogs:
		screenSetup = fullScreenSetup
	}

	output := dashBoardStyle.Render(
		lipgloss.JoinVertical(lipgloss.Top,
			navigatorContainer.Render(m.navigator.View()),
			screenSetup,
			helpBarStyle.Render(m.help.View()),
		))

	// Injecting Pop-up window
	var popUpContent string
	var popUpWidth int
	var popUpHeight int

	switch m.state {
	case CreateState:
		popUpContent = m.userCreationForm.View()
		popUpWidth = m.dimensions.RightHalf.Width()
		popUpHeight = int(float32(m.dimensions.InnerWindow.Height()) * 2 / 3)
	case EditState:
		popUpContent = m.userModificationForm.View()
		popUpWidth = m.dimensions.RightHalf.Width()
		popUpHeight = int(float32(m.dimensions.InnerWindow.Height()) * 2 / 3)
	case DeleteState:
		popUpContent = m.confirmUserDeletionDialog.View()
		popUpWidth = m.dimensions.RightHalf.Width()
		popUpHeight = int(float32(m.dimensions.InnerWindow.Height()) * 2 / 3)
	case InviteState:
		popUpContent = m.invitePopup.View()
		popUpWidth = m.dimensions.RightHalf.Width()
		popUpHeight = int(float32(m.dimensions.InnerWindow.Height()) * 2 / 3)
	}
	toInject := strings.Split(popUpStyle.Render(popUpContent), "\n")

	x_coord := int((1.0 / 2.0) * float32(m.dimensions.TerminalWindow.Width()-popUpWidth-2))
	y_coord := int((1.0 / 2.0) * float32(m.dimensions.TerminalWindow.Height()-popUpHeight-2))

	if m.state == CreateState || m.state == EditState || m.state == DeleteState || m.state == InviteState {
		output = overlay.Block(output, toInject, y_coord, x_coord)
	}

	return output
}
