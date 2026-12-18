package app

import (
	"os/exec"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	width, height int
	selected      int // 0 = search, 1 = list
	search        textinput.Model
	listIndex     int
	servers       []Server
}

func New() model {
	ti := textinput.New()
	ti.Placeholder = "type here to search"
	ti.Prompt = ""

	s := ti.Styles()
	s.Focused.Placeholder = s.Focused.Placeholder.UnsetForeground().Faint(true)
	s.Blurred.Placeholder = s.Blurred.Placeholder.UnsetForeground().Faint(true)
	ti.SetStyles(s)

	return model{
		selected: 1,
		search:   ti,
		servers:  LoadConfig(),
	}
}

// Filters the servers matching the current search query
func (m model) filtered() []string {
	q := strings.ToLower(strings.TrimSpace(m.search.Value()))

	var out []string
	for _, s := range m.servers {
		// TODO: search all properties
		if q == "" || strings.Contains(strings.ToLower(s.Name), q) {
			out = append(out, s.Name)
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

			// SSH into selected server
			server := m.servers[m.listIndex]
			cmdName := "ssh"
			args := []string{"ssh", server.Hostname, "-p", server.Port}

			// Use kitty's ssh if installed
			if _, err := exec.LookPath("kitty"); err == nil {
				cmdName = "kitty"
				args = append([]string{"+kitten"}, args...)
			}
			if !server.UsingPassword {
				args = append(args, "-i", server.IdentityFile)
			}

			cmd := exec.Command(cmdName, args...)
			tea.ClearScreen()
			return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
				return err
			})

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

		case "home":
			if m.selected != 0 {
				m.listIndex = 0
			}
			return m, nil
		case "end":
			if m.selected != 0 { // TODO: this is meant to allow home and end in search but it doesn't work
				m.listIndex = len(m.filtered()) - 1
			}
			return m, nil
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
