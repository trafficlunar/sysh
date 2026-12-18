package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"sysh/internal/views"
)

func (m model) View() tea.View {
	// TODO: show message if width is too small

	state := views.State{
		Width:     min(m.width, 64),
		Height:    max(m.height-2, 0),
		Selected:  m.selected,
		ListIndex: m.listIndex,
		Search:    m.search,
		Items:     m.filtered(),
		Commit:    GitCommit(),
		AddForm: views.AddForm{
			Name:     m.addForm.name,
			Hostname: m.addForm.hostname,
		},
	}

	content := views.Main(state)
	if m.addForm.showing {
		content = views.Add(state)
	}

	centered := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, content)

	v := tea.NewView(lipgloss.NewStyle().Padding(1, 0).Render(centered))
	v.AltScreen = true
	return v
}
