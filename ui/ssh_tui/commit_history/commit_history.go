package commithistory

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nim-sam/gitport/internal/model"
	_ "github.com/nim-sam/gitport/pkg/sizable"
	"github.com/nim-sam/gitport/ui"
)

/*
 * Commit history is a bubbles list wrapper used to visualize the repo's most recent
 * commits. It is located in the left panel of the commit history dashboard tab.
 * It also provides helper methods to get the currently selected commit from
 * the list model . It also passes messages to the commit viewport, such that it can
 * update its content according to the currently selected commit item.
 */

// Commit History Model
type Model struct {
	ListModel list.Model
	commits   []model.Commit
	width     int
	height    int
	focused   bool

	// Hash of the commit last announced through a CommitSelectionMsg. A new
	// message is only emitted when the selection moves away from it.
	selectedHash string
}

// Dimension setters
func (m *Model) Width(width int)   { m.width = width }
func (m *Model) Height(height int) { m.height = height }

func (c Model) Init() tea.Cmd {
	// Sends currently selected commit instance through a CommitSelectionMsg upon
	// model initialization
	return newCommitSelectionMsg(
		c.GetCurrentCommit(),
	)

}

func (c Model) Update(msg tea.Msg) (Model, tea.Cmd) {

	var cmd tea.Cmd

	// Update list model
	c.ListModel.SetSize(c.width, c.height)

	// The selection message is addressed to the commit viewport. Reacting to it
	// here would emit another one, starting a message loop that never ends and
	// piles up with every selection (#3).
	if _, ok := msg.(CommitSelectionMsg); ok {
		return c, nil
	}

	if c.focused {
		var listCmd tea.Cmd
		c.ListModel, listCmd = c.ListModel.Update(msg)

		// Announce the selected commit only when the selection actually changed
		if commit := c.GetCurrentCommit(); commit.Hash != c.selectedHash {
			c.selectedHash = commit.Hash
			cmd = newCommitSelectionMsg(commit)
		}

		cmd = tea.Batch(listCmd, cmd)
	}

	return c, cmd
}
func (c Model) View() string {

	container := lipgloss.NewStyle().
		Width(c.width)

	return container.Render(c.ListModel.View())
}

func New(commits []model.Commit) Model {

	// Initializing commit items
	var commitItems []list.Item
	for _, commit := range commits {
		commitItems = append(commitItems,
			CommitItem{
				id:      commit.Hash,
				author:  commit.Author,
				hash:    commit.Hash[:6],
				message: commit.Message,
				date:    commit.Date.Format(model.DateLayout),
			},
		)
	}

	// Defining new delegate
	delegate := list.NewDefaultDelegate()

	// Selected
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

	// Normal
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.
		Foreground(ui.Palette.FgHighlight)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.
		Italic(true).
		Foreground(ui.Palette.FgMuted)

	// Dimmed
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

	// Creating list model
	model := list.New(commitItems, delegate, 0, 0)
	model.SetShowHelp(false)
	model.SetShowTitle(false)
	model.SetShowStatusBar(true)
	model.SetShowPagination(false)
	model.SetStatusBarItemName("commit", "commits")
	model.SetShowFilter(true)

	m := Model{
		commits:   commits,
		ListModel: model,
	}

	// Init announces the initially selected commit, so it counts as announced
	m.selectedHash = m.GetCurrentCommit().Hash

	return m
}

// Sets m.focused value
func (m *Model) SetFocused(value bool) {
	m.focused = value
}

// Returns currenty selected commit. Returns the zero commit when the list is
// empty, which is the case for a repository with no commits. The selected list
// item is resolved back to a commit by hash, so the result stays correct while
// a filter is applied (the list's index is relative to the filtered view, not
// to m.commits).
func (m Model) GetCurrentCommit() model.Commit {
	item, ok := m.ListModel.SelectedItem().(CommitItem)
	if !ok {
		return model.Commit{}
	}

	for _, commit := range m.commits {
		if commit.Hash == item.id {
			return commit
		}
	}
	return model.Commit{}
}
