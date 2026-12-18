package views

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// Everything the main screen needs to render
type State struct {
	Width, Height int
	Selected      int
	ListIndex     int
	Search        textinput.Model
	Items         []string
	Commit        string
}

// Overlaps the title on top border
func titledBox(s State, title string, content string, width int, height int, selectIndex int) string {
	highlighted := lipgloss.White
	if s.Selected == selectIndex {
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
		Bold(s.Selected == selectIndex).
		Render(title)

	return lipgloss.NewCompositor(
		lipgloss.NewLayer(box),
		lipgloss.NewLayer(" "+titleText+" ").X(2).Z(1),
	).Render()
}
