package app

import (
	"os/exec"
	"sysh/internal/nav"

	tea "charm.land/bubbletea/v2"
)

func (m model) typing() bool {
	if m.addForm.showing {
		return m.selected == nav.AddName || m.selected == nav.AddHostname
	}
	return m.selected == nav.MainSearch
}

func (m *model) handleKeybindsMain(key string) (tea.Cmd, bool) {
	switch key {
	case "ctrl+c":
		return tea.Quit, true
	case "q":
		if !m.typing() {
			return tea.Quit, true
		}

	case "tab", "shift+tab":
		d := 1
		if key == "shift+tab" {
			d = -1
		}

		m.selected = (m.selected + d + nav.MainLength) % nav.MainLength
		if m.selected == nav.MainSearch {
			return m.search.Focus(), true
		}
		m.search.Blur()
		return nil, true

	case "/":
		if !m.typing() {
			m.selected = nav.MainSearch
			return m.search.Focus(), true
		}

	case "a":
		if m.selected == nav.MainList {
			m.addForm.showing = true
			m.selected = nav.AddName
			return m.addForm.name.Focus(), true
		}

	case "d":
		if m.selected == nav.MainList {
			// TODO
			// m.addForm.showing = true
			// m.selected = nav.MainList
			return nil, true
		}

	case "enter":
		if m.selected == nav.MainSearch {
			m.selected = nav.MainList
			m.search.Blur()
			return nil, true
		}

		if len(m.servers) == 0 {
			return nil, true
		}

		// SSH into selected server
		server := m.servers[m.listIndex]
		cmdName := "ssh"
		args := []string{server.Hostname, "-p", server.Port}

		// Use kitty's ssh if installed
		if _, err := exec.LookPath("kitty"); err == nil {
			cmdName = "kitty"
			args = append([]string{"+kitten", "ssh"}, args...)
		}
		if !server.UsingPassword {
			args = append(args, "-i", server.IdentityFile)
		}

		cmd := exec.Command(cmdName, args...)
		return tea.ExecProcess(cmd, func(err error) tea.Msg {
			return err
		}), true

	case "up", "down":
		if m.selected == nav.MainList {
			d := 1
			if key == "up" {
				d = -1
			}
			m.moveListIndex(d)
			return nil, true
		}

	case "home", "end":
		// only handle when not typing, so the search input gets home/end
		if !m.typing() {
			if key == "home" {
				m.listIndex = 0
			} else {
				m.listIndex = max(len(m.filtered())-1, 0)
			}
			return nil, true
		}
	}

	return nil, false
}

func (m *model) handleKeybindsAdd(key string) (tea.Cmd, bool) {
	switch key {
	case "ctrl+c":
		return tea.Quit, true
	case "q":
		if !m.typing() {
			return tea.Quit, true
		}

	case "esc":
		// TODO: show are you sure message
		m.selected = nav.AddCancel
		return nil, true

	case "tab", "shift+tab", "up", "down":
		d := 1
		if key == "shift+tab" || key == "up" {
			d = -1
		}

		switch {
		case !m.typing() && key == "up":
			// on a button: up goes to hostname
			m.selected = nav.AddHostname
		case !m.typing() && key == "down":
			// on a button: down goes back to name
			m.selected = nav.AddName
		default:
			m.selected = (m.selected + d + nav.AddLength) % nav.AddLength
		}

		// Blur and focus inputs
		m.addForm.name.Blur()
		m.addForm.hostname.Blur()

		switch m.selected {
		case nav.AddName:
			return m.addForm.name.Focus(), true
		case nav.AddHostname:
			return m.addForm.hostname.Focus(), true
		}
		return nil, true
	case "left", "right":
		if m.typing() {
			return nil, false // let the text input move its cursor
		}

		if key == "left" {
			m.selected = nav.AddCancel
		} else {
			m.selected = nav.AddSubmit
		}
		return nil, true

	case "enter":
		if m.typing() {
			// TODO: go to next element
		}

		if m.selected == nav.AddCancel {
			m.setModal(nav.CancelModal)
		}
		return nil, true

	case "home", "end":
		// TODO
		return nil, true
	}

	return nil, false
}

func (m *model) handleKeybindsModal(key string) (tea.Cmd, bool) {
	switch key {
	case "ctrl+c", "q":
		return tea.Quit, true

	case "esc":
		m.setModal(0)
		return nil, true

	case "tab", "shift+tab", "left", "right":
		d := 1
		if key == "shift+tab" || key == "left" {
			d = -1
		}

		m.selected = 998 + (m.selected+d+2)%2
		return nil, true

	case "enter":
		if m.selected == nav.ModalYes {
			switch m.modalIndex {
			case nav.CancelModal:
				m.setModal(0)
				m.addForm.showing = false
				m.selected = 1
			case nav.DeletionModal:
				// TODO
			}
		} else {
			m.setModal(0)
		}
		return nil, true
	}

	return nil, false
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
