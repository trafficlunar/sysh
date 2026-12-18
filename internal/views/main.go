package views

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func Main(s State) tea.View {
	// TODO: show message if width is too small
	width := min(s.Width, 64)
	height := max(s.Height-2, 0)

	// Footer
	badge := lipgloss.NewStyle().
		Background(lipgloss.Cyan).
		Foreground(lipgloss.Black).
		Padding(0, 1).
		Render(s.Commit)
	name := lipgloss.NewStyle().
		Bold(true).
		Render("sysh")
	right := lipgloss.JoinHorizontal(lipgloss.Top, badge, " ", name)

	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.BrightBlue).Bold(true)
	descStyle := lipgloss.NewStyle().Faint(true)

	keybind := func(k, d string) string { return keyStyle.Render(k) + " " + descStyle.Render(d) }
	keybindsText := strings.Join([]string{
		keybind("/", "search"), keybind("⏎", "ssh"), keybind("a", "add"), keybind("d", "del"), keybind("q", "quit"),
	}, descStyle.Render(" · "))

	left := lipgloss.NewStyle().
		Width(width - lipgloss.Width(right)).
		Render(keybindsText)
	footer := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	// Search
	search := titledBox(s, "search", s.Search.View(), width, 3, 0)

	// Main (list)
	bodyHeight := height - lipgloss.Height(search) - lipgloss.Height(footer)
	main := titledBox(s, "servers", renderList(s, max(width-4, 0), max(bodyHeight-2, 0)), width, bodyHeight, 1)

	layout := lipgloss.JoinVertical(lipgloss.Left, search, main, footer)
	centered := lipgloss.PlaceHorizontal(s.Width, lipgloss.Center, layout)

	v := tea.NewView(lipgloss.NewStyle().Padding(1, 0).Render(centered))
	v.AltScreen = true
	return v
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
