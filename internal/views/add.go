package views

import (
	"strings"
	"sysh/internal/nav"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

var (
	labelStyle  = lipgloss.NewStyle().Width(14)
	buttonStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Background(lipgloss.BrightBlack).
			Foreground(lipgloss.White)
)

func Add(s State) string {
	f := Footer(s, []string{
		"esc", "cancel",
		"q", "quit",
	})

	name := input(s, s.AddForm.Name, -1, "Name", nav.AddName)
	hostname := input(s, s.AddForm.Hostname, 20, "Hostname", nav.AddHostname)
	inputs := lipgloss.JoinVertical(lipgloss.Left, name, hostname)

	submit := Button(s, "submit", nav.AddSubmit)
	cancel := Button(s, "cancel", nav.AddCancel)
	buttons := lipgloss.JoinHorizontal(lipgloss.Left, cancel, " ", submit)

	main := lipgloss.JoinVertical(lipgloss.Left, inputs, buttons)

	h := s.Height - lipgloss.Height(f)
	box := TitledBox(s, "add", main, s.Width, h, -1)

	return lipgloss.JoinVertical(lipgloss.Left, box, f)
}

func input(s State, input textinput.Model, inputWidth int, label string, selectIndex int) string {
	ls := labelStyle
	borderColor := lipgloss.Black
	if s.Selected == selectIndex {
		ls = labelStyle.Foreground(lipgloss.Yellow).Bold(true)
		borderColor = lipgloss.Yellow
	}

	labelText := ls.Render(label)

	width := inputWidth
	if inputWidth == -1 {
		width = s.Width - lipgloss.Width(labelText) - 4
	}

	field := lipgloss.NewStyle().Width(width).MaxHeight(1).Render(input.View())
	line := lipgloss.NewStyle().Foreground(borderColor).Render(strings.Repeat("⎺", width))

	top := lipgloss.JoinHorizontal(lipgloss.Top, labelText, field)
	bottom := strings.Repeat(" ", lipgloss.Width(labelText)) + line

	return lipgloss.JoinVertical(lipgloss.Left, top, bottom)
}
