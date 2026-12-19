package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"sysh/internal/nav"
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
	out := lipgloss.NewStyle().Padding(1, 0).Render(centered)

	switch m.modalIndex {
	case nav.CancelModal:
		out = m.viewModal(state, out)
	}

	v := tea.NewView(out)
	v.AltScreen = true
	return v
}

func (m model) viewModal(s views.State, background string) string {
	no := views.Button(s, "no", 998)
	yes := views.Button(s, "yes", 999)
	buttons := lipgloss.JoinHorizontal(lipgloss.Center, no, "  ", yes)

	const mw, mh = 36, 7
	center := lipgloss.NewStyle().Width(mw - 4).Align(lipgloss.Center)
	content := lipgloss.JoinVertical(lipgloss.Left, "", center.Render("This action can't be undone!"), "", center.Render(buttons))

	modal := views.TitledBox(s, "Are you sure?", content, mw, mh, -2)

	x := max((m.width-mw)/2, 0)
	y := max((m.height-mh)/2, 0)

	return lipgloss.NewCompositor(
		lipgloss.NewLayer(background),
		lipgloss.NewLayer(modal).X(x).Y(y).Z(1),
	).Render()
}
