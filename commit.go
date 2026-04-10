package main

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) updateCommit(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.mode = modeStatus
			m.textinput.Blur()
			return m, m.refreshPreview()
		case "enter":
			value := strings.TrimSpace(m.textinput.Value())
			if value == "" {
				return m, nil
			}
			m.mode = modeStatus
			m.textinput.Blur()
			return m, gitCommit(value)
		}
	}

	var cmd tea.Cmd
	m.textinput, cmd = m.textinput.Update(msg)
	return m, cmd
}

func (m model) viewCommit() string {
	title := "  " + titleStyle.Render("Commit Message")
	help := "  " + helpStyle.Render(commitHelp)

	return title + "\n\n  " + m.textinput.View() + "\n\n" + help
}
