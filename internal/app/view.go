package app

import (
	tea "charm.land/bubbletea/v2"

	"sysh/internal/views"
)

func (m model) View() tea.View {
	return views.Main(views.State{
		Width:     m.width,
		Height:    m.height,
		Selected:  m.selected,
		ListIndex: m.listIndex,
		Search:    m.search,
		Items:     m.filtered(),
		Commit:    GitCommit(),
	})
}
