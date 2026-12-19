package app

import (
	"strings"
	"sysh/internal/nav"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type addForm struct {
	showing  bool
	name     textinput.Model
	hostname textinput.Model
}

type model struct {
	width, height int
	selected      int // See nav/indexes.go for what values mean
	modalIndex    int // ^ Same here
	search        textinput.Model
	listIndex     int
	servers       []Server
	addForm       addForm

	oldSelected int // For modals
}

func New() model {
	// note: code is not responsible for any STIs contracted
	sti := textinput.New()
	sti.Placeholder = "type here to search"
	sti.Prompt = ""

	nti := textinput.New()
	nti.Placeholder = "server name"
	nti.Prompt = ""

	hti := textinput.New()
	hti.Placeholder = "127.0.0.1"
	hti.Prompt = ""

	s := sti.Styles()
	s.Focused.Placeholder = s.Focused.Placeholder.UnsetForeground().Faint(true)
	s.Blurred.Placeholder = s.Blurred.Placeholder.UnsetForeground().Faint(true)

	sti.SetStyles(s)
	nti.SetStyles(s)
	hti.SetStyles(s)

	return model{
		selected: 1,
		search:   sti,
		servers:  LoadConfig(),
		addForm: addForm{
			name:     nti,
			hostname: hti,
		},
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

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyPressMsg:
		var handled bool

		if m.modalIndex != 0 {
			cmd, handled = m.handleKeybindsModal(msg.String())
		} else if m.addForm.showing {
			cmd, handled = m.handleKeybindsAdd(msg.String())
		} else {
			cmd, handled = m.handleKeybindsMain(msg.String())
		}
		if handled {
			return m, cmd
		}
	}

	// everything else (typing, paste, cursor blink) goes to inputs
	// Add form
	if m.addForm.showing {
		switch m.selected {
		case nav.AddName:
			m.addForm.name, cmd = m.addForm.name.Update(message)
		case nav.AddHostname:
			m.addForm.hostname, cmd = m.addForm.hostname.Update(message)
		}
		return m, cmd
	}

	// Main screen
	prev := m.search.Value()
	m.search, cmd = m.search.Update(message)
	if m.search.Value() != prev {
		m.listIndex = 0 // results changed, start from the top
	}

	return m, cmd
}

func (m *model) setModal(index int) {
	m.modalIndex = index

	// Remember where user was
	if index == 0 {
		m.selected = m.oldSelected
	} else {
		m.oldSelected = m.selected
		m.selected = 998
	}
}
