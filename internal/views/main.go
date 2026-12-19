package views

import (
	"strings"
	"sysh/internal/nav"

	"charm.land/lipgloss/v2"
)

func Main(s State) string {
	f := Footer(s, []string{
		"/", "search",
		"⏎", "ssh",
		"a", "add",
		"d", "del",
		"q", "quit",
	})

	search := TitledBox(s, "search", s.Search.View(), s.Width, 3, nav.MainSearch)

	h := s.Height - lipgloss.Height(search) - lipgloss.Height(f)
	main := TitledBox(s, "servers", renderList(s, s.Width-4, h-2), s.Width, h, nav.MainList)

	return lipgloss.JoinVertical(lipgloss.Left, search, main, f)
}

func renderList(s State, width int, height int) string {
	items := s.Items
	if len(items) == 0 {
		return lipgloss.NewStyle().Faint(true).Render("no servers found")
	}

	// scroll
	// TODO: add scrollbar
	start := 0
	if height > 0 && s.ListIndex >= height {
		start = s.ListIndex - height + 1
	}
	end := len(items)
	if height > 0 {
		end = min(start+height, len(items))
	}

	active := lipgloss.NewStyle().
		Background(lipgloss.White).
		Foreground(lipgloss.Black).
		Bold(true).
		Width(width)
	unselectedActive := lipgloss.NewStyle().
		Foreground(lipgloss.Yellow)

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		if i == s.ListIndex && s.Selected == 1 {
			lines = append(lines, active.Render(items[i]))
		} else if i == s.ListIndex {
			lines = append(lines, unselectedActive.Render(items[i]))
		} else {
			lines = append(lines, items[i])
		}
	}
	return strings.Join(lines, "\n")
}
