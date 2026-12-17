package app

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	width, height int
	selected      int // 0 = search, 1 = list
	search        textinput.Model
	listIndex     int
	servers       []string
}

func New() model {
	ti := textinput.New()
	ti.Placeholder = "type here to search"
	ti.Prompt = ""
	ti.Focus()

	return model{
		search:  ti,
		servers: []string{"apple", "banana", "cherry", "date", "elderberry", "fig", "grape"},
	}
}

// Filters the servers matching the current search query
func (m model) filtered() []string {
	q := strings.ToLower(strings.TrimSpace(m.search.Value()))
	if q == "" {
		return m.servers
	}

	var out []string
	for _, s := range m.servers {
		if strings.Contains(strings.ToLower(s), q) {
			out = append(out, s)
		}
	}

	return out
}

// Move list index with limits
func (m *model) moveListIndex(delta int) {
	n := len(m.filtered())
	if n == 0 { // None
		m.listIndex = 0
		return
	}
	m.listIndex = ((m.listIndex+delta)%n + n) % n
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "q":
			if m.selected != 0 { // let "q" be typed in the search box
				return m, tea.Quit
			}

		case "tab":
			m.selected = (m.selected + 1) % 2
			if m.selected == 0 {
				return m, m.search.Focus()
			}
			m.search.Blur()
			return m, nil

		case "/":
			m.selected = 0
			m.search.Focus()
			return m, nil

		case "enter":
			if m.selected == 0 {
				m.selected = 1
				return m, nil
			}
			// TODO

		case "up":
			if m.selected == 1 {
				m.moveListIndex(-1)
				return m, nil
			}

		case "down":
			if m.selected == 1 {
				m.moveListIndex(1)
				return m, nil
			}
		}
	}

	// everything else (typing, paste, cursor blink) goes to the input
	prev := m.search.Value()
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(message)
	if m.search.Value() != prev {
		m.listIndex = 0 // results changed, start from the top
	}
	return m, cmd
}
