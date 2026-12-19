package views

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// Everything the main screen needs to render
type AddForm struct {
	Name     textinput.Model
	Hostname textinput.Model
}

type State struct {
	Width, Height int
	Selected      int
	ListIndex     int
	Search        textinput.Model
	Items         []string
	Commit        string
	AddForm       AddForm
}

// Overlaps the title on top border
func TitledBox(s State, title string, content string, width int, height int, selectIndex int) string {
	highlighted := lipgloss.White
	if s.Selected == selectIndex || selectIndex == -1 { // -1 = always highlighted
		highlighted = lipgloss.Yellow
	} else if selectIndex == -2 {
		highlighted = lipgloss.Red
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

func Footer(s State, keybinds []string) string {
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

	var rendered []string
	for i := 0; i+1 < len(keybinds); i += 2 {
		k, d := keybinds[i], keybinds[i+1]
		rendered = append(rendered, keyStyle.Render(k)+" "+descStyle.Render(d))
	}
	keybindsText := strings.Join(rendered, descStyle.Render(" · "))

	left := lipgloss.NewStyle().
		Width(s.Width - lipgloss.Width(right)).
		Render(keybindsText)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func Button(s State, text string, selectIndex int) string {
	bs := buttonStyle
	if s.Selected == selectIndex {
		bs = buttonStyle.Background(lipgloss.Yellow).Foreground(lipgloss.Black)
	}
	return bs.Render(text)
}
