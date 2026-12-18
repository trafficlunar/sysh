package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	// TODO: show message if width is too small
	width := min(m.width, 64)
	height := max(m.height-2, 0)

	// Footer
	badge := lipgloss.NewStyle().
		Background(lipgloss.Cyan).
		Foreground(lipgloss.Black).
		Padding(0, 1).
		Render(gitCommit())
	name := lipgloss.NewStyle().
		Bold(true).
		Render("sysh")
	right := lipgloss.JoinHorizontal(lipgloss.Top, badge, " ", name)
	left := lipgloss.NewStyle().
		Width(width - lipgloss.Width(right)).
		Foreground(lipgloss.BrightBlue).
		Render("/: search · ⏎: ssh · q: quit")
	footer := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	// Search
	search := titledBox(m, "search", m.search.View(), width, 3, 0)

	// Main (list)
	bodyHeight := height - lipgloss.Height(search) - lipgloss.Height(footer)
	main := titledBox(m, "servers", renderList(m, max(width-4, 0), max(bodyHeight-2, 0)), width, bodyHeight, 1)

	layout := lipgloss.JoinVertical(lipgloss.Left, search, main, footer)
	centered := lipgloss.PlaceHorizontal(m.width, lipgloss.Center, layout)

	v := tea.NewView(lipgloss.NewStyle().Padding(1, 0).Render(centered))
	v.AltScreen = true
	return v
}

// Overlaps the title on top border
func titledBox(m model, title string, content string, width int, height int, selectIndex int) string {
	highlighted := lipgloss.White
	if m.selected == selectIndex {
		highlighted = lipgloss.Yellow
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Width(width).
		Height(height).
		BorderForeground(highlighted).
		Padding(0, 1).
		Render(content)

	titleText := lipgloss.NewStyle().
		Foreground(highlighted).
		Bold(m.selected == selectIndex).
		Render(title)

	return lipgloss.NewCompositor(
		lipgloss.NewLayer(box),
		lipgloss.NewLayer(" "+titleText+" ").X(2).Z(1),
	).Render()
}

func renderList(m model, width int, height int) string {
	items := m.filtered()
	if len(items) == 0 {
		return lipgloss.NewStyle().Faint(true).Render("no servers found")
	}

	// scroll
	// TODO: add scrollbar
	start := 0
	if height > 0 && m.listIndex >= height {
		start = m.listIndex - height + 1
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
		if i == m.listIndex && m.selected == 1 {
			lines = append(lines, active.Render(items[i]))
		} else if i == m.listIndex {
			lines = append(lines, unselectedActive.Render(items[i]))
		} else {
			lines = append(lines, items[i])
		}
	}
	return strings.Join(lines, "\n")
}
