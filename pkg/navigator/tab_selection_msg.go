package navigator

import tea "github.com/charmbracelet/bubbletea"

// Tab Selection Message
type TabSelectionMsg struct {
	currentTab int
}

// TabSelectionMsg current tab index getter
func (msg TabSelectionMsg) GetCurrentTab() int {
	return msg.currentTab
}

// Create TabSelectionMsg containing the index of the currently selected tab
func newTabSelectionMsg(currentTab int) tea.Cmd {
	return func() tea.Msg {
		return TabSelectionMsg{
			currentTab: currentTab,
		}
	}
}
