package commitviewport

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/x/ansi"
	_ "github.com/gitport-dev/gitport/pkg/sizable"
	"github.com/gitport-dev/gitport/ui"
	commithistory "github.com/gitport-dev/gitport/ui/ssh_tui/commit_history"
)

/*
 * The commit viewport is the component found in the right panel of the commit history
 * tab of the GitPort dashboard. The commit viewport displays the commit diff of the
 * currently selected commit by the commit history model. The reason as to why a plain
 * viewport wasn't used was for better message passing management and decluttering
 * the dashboard code from lipgloss styling
 */

// Styles

var (
	normalText  = lipgloss.NewStyle().Foreground(ui.Palette.FgMuted)
	addedLine   = lipgloss.NewStyle().Foreground(ui.Palette.FgHighlight).Bold(true)
	removedLine = lipgloss.NewStyle().Foreground(ui.Palette.Fg).Italic(true)
)

// Apply styles to diff text
func stylizeDiff(diff string) string {

	diffLines := strings.Split(diff, "\n")
	var out []string

	for _, line := range diffLines {
		// Skip if line is empty
		if len(line) == 0 {
			continue
		}
		switch line[0] {
		case '+':
			line = addedLine.Render(line)
		case '-':
			line = removedLine.Render(line)
		default:
			line = normalText.Render(line)
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n")
}

// Viewport wrapper to visualize git diffs
type Model struct {
	viewport viewport.Model
	width    int
	height   int
	focused  bool

	// Takes care of keeping the offset of each viewport from
	// resetting each time a CommitSelectionMsg is emitted
	offset             map[string]int
	selectedCommitHash string

	// Display data
	commitHashShort string
	commitMsg       string
}

// Dimension setters
func (m *Model) Width(width int)   { m.width = width }
func (m *Model) Height(height int) { m.height = height }

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {

	// Set dimensions
	m.viewport.Height = m.height - 2
	m.viewport.Width = m.width - 4

	switch msg := msg.(type) {

	// Recieves CommitSelectionMsg from commit history model and sets
	// viewport content with commit diff based on the commit contained
	// in the message
	case commithistory.CommitSelectionMsg:

		commit := msg.GetCommit()
		m.selectedCommitHash = commit.Hash

		// The diff travels on the commit itself, so no lookup is needed
		diff := commit.Diff
		if diff == "" {
			diff = "No diff available."
		}
		m.SetContent(diff)

		m.viewport.SetYOffset(m.offset[m.selectedCommitHash])

		// Setting commit display values. Only the subject line is used so a
		// multi-line message (subject + body) cannot push the title out of the
		// viewport or dodge truncation.
		m.commitHashShort = shortHash(commit.Hash)
		m.commitMsg = subject(commit.Message)
	}

	if m.focused {
		m.viewport, _ = m.viewport.Update(msg)
		m.offset[m.selectedCommitHash] = m.viewport.YOffset
	}

	return m, nil
}

func (m Model) View() string {

	diffContainer := lipgloss.NewStyle().
		Height(m.height-2).
		Width(m.width-2).
		Padding(0, 1)

	diffTitle := truncateTitle("["+m.commitHashShort+"] "+m.commitMsg, m.width-4)

	diffTitleRender := lipgloss.NewStyle().
		Width(m.width - 4).
		Height(1).
		Align(lipgloss.Center).
		Bold(true).
		Foreground(ui.Palette.Fg).
		// Border(lipgloss.NormalBorder(), false, false, true, false).
		// BorderForeground(ui.Palette.Border).
		Render(diffTitle)

	titleCentered := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Center).
		Width(m.width - 4).
		Render(diffTitleRender)

	contentContainer := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderRow(true).
		BorderStyle(lipgloss.NewStyle().Foreground(ui.Palette.Border)).
		Width(m.width).
		Height(m.height-2).
		Rows(
			[]string{
				titleCentered,
			},
			[]string{
				diffContainer.Render(m.viewport.View()),
			},
		)

	if m.focused {
		contentContainer = contentContainer.BorderStyle(
			lipgloss.NewStyle().Foreground(ui.Palette.SelectedBorder),
		)
	}

	return contentContainer.Render()
}

// subject returns the first line of a commit message. go-git stores the whole
// message (subject plus optional body) on a single string, so anything that
// renders it as a title has to take the subject explicitly.
func subject(message string) string {
	subject, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(subject)
}

// truncateTitle clips title to width display cells, appending an ellipsis when
// it is too long. Truncation is done by rendered width (not bytes) so wide
// runes and ANSI escapes are measured correctly, and the ellipsis is counted
// inside width by ansi.Truncate.
func truncateTitle(title string, width int) string {
	if width <= 0 {
		return title
	}
	return ansi.Truncate(title, width, "…")
}

// shortHash returns the abbreviated hash shown in the viewport title. The
// zero commit of an empty repository has an empty hash, so shorter inputs are
// returned unchanged instead of panicking on a slice bound.
func shortHash(hash string) string {
	if len(hash) > 6 {
		return hash[:6]
	}
	return hash
}

// Styles git diff string and sets viewport's content
func (m *Model) SetContent(diff string) {
	m.viewport.SetContent(stylizeDiff(diff))
}

// Sets m.focused value
func (m *Model) SetFocused(value bool) { m.focused = value }

// Create new commit viewport
func New() Model {
	return Model{
		viewport: viewport.New(0, 0),
		height:   0,
		width:    0,
		offset:   make(map[string]int),
	}
}
