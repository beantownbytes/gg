package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) updateDiff(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.diffSearching {
		if kmsg, ok := msg.(tea.KeyMsg); ok {
			switch kmsg.String() {
			case "esc":
				m.diffSearching = false
				m.diffSearchQuery = ""
				m.diffMatches = nil
				m.diffMatchIdx = 0
				m.searchInput.Blur()
				m.viewport.SetContent(colorizeDiff(m.diffRawContent))
				return m, nil
			case "enter":
				m.diffSearching = false
				m.diffSearchQuery = m.searchInput.Value()
				m.searchInput.Blur()
				if m.diffSearchQuery != "" {
					m.diffMatches = findMatchLines(m.diffRawContent, m.diffSearchQuery)
					m.diffMatchIdx = 0
					m.viewport.SetContent(renderDiffContent(m.diffRawContent, m.diffSearchQuery))
					if len(m.diffMatches) > 0 {
						m.viewport.SetYOffset(m.diffMatches[0])
					}
				}
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h := msg.Height - 4
		if h < 1 {
			h = 1
		}
		if m.diffReady {
			m.viewport.Width = msg.Width
			m.viewport.Height = h
		}
		return m, nil

	case gitDiffMsg:
		m.diffTitle = msg.title
		m.diffRawContent = msg.content
		m.diffSearchQuery = ""
		m.diffSearching = false
		m.diffMatches = nil
		m.diffMatchIdx = 0
		h := m.height - 4
		if h < 1 {
			h = 1
		}
		if !m.diffReady {
			m.viewport = viewport.New(m.width, h)
			m.diffReady = true
		}
		m.viewport.SetContent(colorizeDiff(msg.content))
		m.viewport.GotoTop()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", " ":
			m.mode = modeStatus
			m.lastKeyG = false
			return m, m.refreshPreview()
		case "esc":
			if m.diffSearchQuery != "" {
				m.diffSearchQuery = ""
				m.diffMatches = nil
				m.diffMatchIdx = 0
				m.viewport.SetContent(colorizeDiff(m.diffRawContent))
				return m, nil
			}
			m.mode = modeStatus
			m.lastKeyG = false
			return m, m.refreshPreview()
		case "/":
			m.diffSearching = true
			m.searchInput.SetValue("")
			cmd := m.searchInput.Focus()
			return m, cmd
		case "n":
			if len(m.diffMatches) > 0 {
				m.diffMatchIdx = (m.diffMatchIdx + 1) % len(m.diffMatches)
				m.viewport.SetYOffset(m.diffMatches[m.diffMatchIdx])
			}
			return m, nil
		case "N":
			if len(m.diffMatches) > 0 {
				m.diffMatchIdx = (m.diffMatchIdx - 1 + len(m.diffMatches)) % len(m.diffMatches)
				m.viewport.SetYOffset(m.diffMatches[m.diffMatchIdx])
			}
			return m, nil
		case "x":
			if m.diffSearchQuery != "" {
				m.diffSearchQuery = ""
				m.diffMatches = nil
				m.diffMatchIdx = 0
				m.viewport.SetContent(colorizeDiff(m.diffRawContent))
				return m, nil
			}
		case "G":
			m.viewport.GotoBottom()
			m.lastKeyG = false
			return m, nil
		case "g":
			if m.lastKeyG {
				m.viewport.GotoTop()
				m.lastKeyG = false
			} else {
				m.lastKeyG = true
			}
			return m, nil
		default:
			m.lastKeyG = false
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m model) viewDiff() string {
	if !m.diffReady {
		return "  Loading..."
	}

	title := "  " + titleStyle.Render(m.diffTitle)

	var footer string
	if m.diffSearching {
		footer = "  / " + m.searchInput.View()
	} else if m.diffSearchQuery != "" {
		matchInfo := fmt.Sprintf("[%d/%d]", m.diffMatchIdx+1, len(m.diffMatches))
		if len(m.diffMatches) == 0 {
			matchInfo = "[0/0]"
		}
		footer = "  " + helpStyle.Render(m.diffSearchQuery+" "+matchInfo+"  [n/N] next/prev  [esc] clear  [q] back")
	} else {
		footer = "  " + helpStyle.Render(diffHelp)
	}

	return title + "\n\n" + m.viewport.View() + "\n\n" + footer
}

func colorizeDiff(s string) string {
	return renderDiffContent(s, "")
}

func renderDiffContent(s string, query string) string {
	lines := strings.Split(s, "\n")
	q := strings.ToLower(query)
	var b strings.Builder
	for i, line := range lines {
		displayed := line
		if q != "" && strings.Contains(strings.ToLower(line), q) {
			displayed = highlightMatches(line, query)
		}
		switch {
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			b.WriteString(addStyle.Render(displayed))
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			b.WriteString(delStyle.Render(displayed))
		default:
			b.WriteString(displayed)
		}
		if i < len(lines)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func highlightMatches(line string, query string) string {
	q := strings.ToLower(query)
	lower := strings.ToLower(line)
	idx := strings.Index(lower, q)
	if idx == -1 {
		return line
	}
	var result strings.Builder
	for idx != -1 {
		result.WriteString(line[:idx])
		result.WriteString("\033[7m" + line[idx:idx+len(query)] + "\033[27m")
		line = line[idx+len(query):]
		lower = strings.ToLower(line)
		idx = strings.Index(lower, q)
	}
	result.WriteString(line)
	return result.String()
}

func findMatchLines(content string, query string) []int {
	q := strings.ToLower(query)
	var matches []int
	for i, line := range strings.Split(content, "\n") {
		if strings.Contains(strings.ToLower(line), q) {
			matches = append(matches, i)
		}
	}
	return matches
}
