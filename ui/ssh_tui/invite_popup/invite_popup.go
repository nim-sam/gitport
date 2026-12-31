package invitepopup

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gitport-dev/gitport/internal/model"
	_ "github.com/gitport-dev/gitport/pkg/sizable"
	"github.com/gitport-dev/gitport/ui"
)

/*
 * The invite pop-up shows an invite in one of two modes:
 *
 *   - Created, right after issuing: the command the invitee runs to connect
 *     once and register their key. Only the code's hash is stored, so this is
 *     the one place the plain code is ever shown; the pop-up forgets it when
 *     cleared.
 *   - Existing, opened on a pending invite from the user list: the same screen
 *     without the code, which cannot be recovered, and with buttons to replace
 *     the code with a new one or to revoke the invite.
 */

type button int

// Buttons of the existing mode, left to right
const (
	closeButton button = iota
	renewButton
	revokeButton

	buttonCount = 3
)

type Model struct {
	width  int
	height int

	inviteID  uint
	name      string
	access    model.AccessLevel
	code      string
	command   string
	expiresAt time.Time

	// existing is set when showing a pending invite rather than a new one;
	// it hides the code and offers the new code and revoke buttons.
	existing bool
	selected button
}

// Dimension setters
func (m *Model) Width(width int)   { m.width = width }
func (m *Model) Height(height int) { m.height = height }

// ShowCreated loads a freshly issued invite, with its plain code and the
// command built from it.
func (m *Model) ShowCreated(name string, access model.AccessLevel, code, command string, expiresAt time.Time) {
	m.Clear()
	m.name = name
	m.access = access
	m.code = code
	m.command = command
	m.expiresAt = expiresAt
}

// ShowExisting loads a pending invite. Its code is not known, so the pop-up
// shows its details and offers to replace the code or revoke the invite.
func (m *Model) ShowExisting(inv model.Invite) {
	m.Clear()
	m.inviteID = inv.ID
	m.name = inv.Name
	m.access = inv.AccessLevel
	m.expiresAt = inv.ExpiresAt
	m.existing = true
}

// Clear forgets the invite, so the plain code does not outlive the pop-up.
func (m *Model) Clear() {
	*m = Model{width: m.width, height: m.height}
}

func (m Model) Init() tea.Cmd { return nil }

// Update closes the pop-up on esc, or on enter over the close button. Showing
// an existing invite, left/right/tab move between the buttons, and enter on
// new code or revoke asks for the invite to be renewed or revoked.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "esc":
		return m, newInviteDismissalMsg()
	case "enter":
		if m.existing {
			switch m.selected {
			case renewButton:
				return m, newInviteRenewalMsg(m.inviteID)
			case revokeButton:
				return m, newInviteRevocationMsg(m.inviteID)
			}
		}
		return m, newInviteDismissalMsg()
	case "left", "h":
		if m.existing && m.selected > closeButton {
			m.selected--
		}
	case "right", "l":
		if m.existing && m.selected < buttonCount-1 {
			m.selected++
		}
	case "tab":
		if m.existing {
			m.selected = (m.selected + 1) % buttonCount
		}
	}
	return m, nil
}

func (m Model) View() string {

	inner := max(1, m.width-2)

	titleStyle := lipgloss.NewStyle().
		Width(inner).
		Bold(true).
		Foreground(ui.Palette.FgHighlight).
		AlignHorizontal(lipgloss.Center).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(ui.Palette.Border)

	line := lipgloss.NewStyle().Width(inner).AlignHorizontal(lipgloss.Center)
	text := line.Foreground(ui.Palette.Fg)
	muted := line.Foreground(ui.Palette.FgMuted).Italic(true)
	command := line.Foreground(ui.Palette.Accent).Bold(true)
	buttonLine := lipgloss.NewStyle().Width(m.width).AlignHorizontal(lipgloss.Center)
	focused := lipgloss.NewStyle().Foreground(ui.Palette.Accent)
	blurred := lipgloss.NewStyle().Foreground(ui.Palette.FgMuted)

	var title, buttons string
	var body []string

	if m.existing {
		title = "Pending Invite"

		expiry := "Expires " + m.expiresAt.Format("Jan 2 at 15:04")
		if !time.Now().Before(m.expiresAt) {
			expiry = "Expired " + m.expiresAt.Format("Jan 2 at 15:04")
		}

		body = []string{
			text.Render(fmt.Sprintf("%s has not connected yet.", m.name)),
			"",
			muted.Render(fmt.Sprintf("%s access · %s", accessName(m.access), expiry)),
			muted.Render(""),
			muted.Render("The code was only shown when created."),
			muted.Render("Choose New code to replace it."),
		}

		labels := [buttonCount]string{"[ Close ]", "[ New code ]", "[ Revoke ]"}
		rendered := make([]string, buttonCount)
		for i, label := range labels {
			style := blurred
			if button(i) == m.selected {
				style = focused
			}
			rendered[i] = style.Render(label)
		}
		buttons = strings.Join(rendered, "  ")
	} else {
		title = "Invite Created"
		body = []string{
			text.Render(fmt.Sprintf("Send this command to %s:", m.name)),
			"",
			command.Render(m.command),
			"",
			muted.Render(fmt.Sprintf("Code %s · %s access", m.code, accessName(m.access))),
			muted.Render("Expires " + m.expiresAt.Format("Jan 2 at 15:04")),
			muted.Render(""),
			muted.Render("This code is shown only once."),
		}
		buttons = focused.Render("[ DONE ]")
	}

	content := lipgloss.NewStyle().
		Width(m.width).
		Height(max(1, m.height-4)).
		AlignVertical(lipgloss.Center).
		Render(lipgloss.JoinVertical(lipgloss.Top, body...))

	return lipgloss.JoinVertical(lipgloss.Top,
		lipgloss.NewStyle().Width(m.width).AlignHorizontal(lipgloss.Center).Render(titleStyle.Render(title)),
		content,
		buttonLine.Render(buttons),
	)
}

// accessName renders an access level for the pop-up.
func accessName(level model.AccessLevel) string {
	switch level {
	case model.ReadOnly:
		return "Read-only"
	case model.ReadWrite:
		return "Read & write"
	case model.Admin:
		return "Admin"
	}
	return "Unknown"
}

// New returns an empty invite pop-up. Load an invite with ShowCreated or
// ShowExisting before showing it.
func New() Model {
	return Model{}
}
