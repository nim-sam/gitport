package commithistory

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gitport-dev/gitport/internal/model"
	_ "github.com/gitport-dev/gitport/pkg/sizable"
	"github.com/gitport-dev/gitport/ui"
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
	listModel list.Model
	commits   []model.Commit
	width     int
	height    int
	focused   bool

	// Hash of the commit last announced through a CommitSelectionMsg. A new
	// message is only emitted when the selection moves away from it.
	selectedHash string

	// Whether the list was last announced as capturing input (filtering)
	filtering bool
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
	c.listModel.SetSize(c.width, c.height)

	// The selection message is addressed to the commit viewport. Reacting to it
	// here would emit another one, starting a message loop that never ends and
	// piles up with every selection (#3).
	if _, ok := msg.(CommitSelectionMsg); ok {
		return c, nil
	}

	if c.focused {
		var listCmd tea.Cmd
		c.listModel, listCmd = c.listModel.Update(msg)

		// Announce the selected commit only when the selection actually changed
		if commit := c.GetCurrentCommit(); commit.Hash != c.selectedHash {
			c.selectedHash = commit.Hash
			cmd = newCommitSelectionMsg(commit)
		}

		cmd = tea.Batch(listCmd, cmd, c.announceFiltering())
	}

	return c, cmd
}

// announceFiltering returns an InputCaptureMsg command when the list starts or
// stops taking filter input, and nil otherwise.
func (c *Model) announceFiltering() tea.Cmd {
	filtering := c.listModel.FilterState() == list.Filtering
	if filtering == c.filtering {
		return nil
	}
	c.filtering = filtering
	return ui.NewInputCaptureMsg(filtering)
}
func (c Model) View() string {

	container := lipgloss.NewStyle().
		Width(c.width)

	return container.Render(c.listModel.View())
}

// commitItems converts commits into list items, in the same order.
func commitItems(commits []model.Commit) []list.Item {
	var items []list.Item
	for _, commit := range commits {
		items = append(items,
			CommitItem{
				id:      commit.Hash,
				author:  commit.Author,
				hash:    commit.Hash[:6],
				message: commit.Message,
				date:    commit.Date.Format(model.DateLayout),
			},
		)
	}
	return items
}

// SetCommits replaces the listed commits, keeping the selected commit selected
// when it is still present and no filter is applied. A CommitSelectionMsg is
// returned when the selected commit changes as a result.
func (c *Model) SetCommits(commits []model.Commit) tea.Cmd {
	c.commits = commits
	cmd := c.listModel.SetItems(commitItems(commits))

	if c.listModel.FilterState() == list.Unfiltered {
		for i, commit := range commits {
			if commit.Hash == c.selectedHash {
				c.listModel.Select(i)
				break
			}
		}
	}
	if n := len(c.listModel.VisibleItems()); n > 0 && c.listModel.Index() >= n {
		c.listModel.Select(n - 1)
	}

	if commit := c.GetCurrentCommit(); commit.Hash != c.selectedHash {
		c.selectedHash = commit.Hash
		cmd = tea.Batch(cmd, newCommitSelectionMsg(commit))
	}
	return cmd
}

func New(commits []model.Commit) Model {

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
	model := list.New(commitItems(commits), delegate, 0, 0)
	model.SetShowHelp(false)
	model.SetShowTitle(false)
	model.SetShowStatusBar(true)
	model.SetShowPagination(false)
	model.SetStatusBarItemName("commit", "commits")
	model.SetShowFilter(true)

	m := Model{
		commits:   commits,
		listModel: model,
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
	item, ok := m.listModel.SelectedItem().(CommitItem)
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
