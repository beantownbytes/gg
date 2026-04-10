package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"
)

var sectionLabels = map[string]string{
	"staged":    "Staged",
	"unstaged":  "Unstaged",
	"untracked": "Untracked",
}

func (m model) updateStatus(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.confirming {
		if kmsg, ok := msg.(tea.KeyMsg); ok {
			switch kmsg.String() {
			case "y":
				m.confirming = false
				switch m.confirmAction {
				case "stage_all":
					return m, gitAddAll()
				case "unstage_all":
					return m, gitResetAll()
				}
			case "n", "esc":
				m.confirming = false
			}
		}
		return m, nil
	}

	if m.searching {
		if kmsg, ok := msg.(tea.KeyMsg); ok {
			switch kmsg.String() {
			case "esc":
				m.searching = false
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.searchInput.Blur()
				m.visible, m.cursor = rebuildVisible(m.files, "", 0)
				return m, m.refreshPreview()
			case "enter":
				m.searching = false
				m.searchInput.Blur()
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		newQuery := m.searchInput.Value()
		if newQuery != m.searchQuery {
			m.searchQuery = newQuery
			m.visible, m.cursor = rebuildVisible(m.files, m.searchQuery, 0)
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.statusMsg = ""
		prevCursor := m.cursor

		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "j", "down":
			if m.cursor < len(m.visible)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "a":
			if f, ok := m.currentFile(); ok && !f.staged {
				m.advancePastStaged = true
				return m, gitAdd(f.entry.path)
			}
		case "u":
			if f, ok := m.currentFile(); ok && f.staged {
				return m, gitReset(f.entry.path)
			}
		case "tab":
			if f, ok := m.currentFile(); ok && f.isDir {
				dirPath := f.entry.path
				if f.expanded {
					for key := range m.expandedDirs {
						if strings.HasPrefix(key, dirPath) {
							delete(m.expandedDirs, key)
						}
					}
				} else {
					m.expandedDirs[dirPath] = true
				}
				m.files = buildFileList(m.lastStatus, m.expandedDirs)
				m.visible, m.cursor = rebuildVisible(m.files, m.searchQuery, m.cursor)
				for vi, fileIdx := range m.visible {
					if m.files[fileIdx].entry.path == dirPath {
						m.cursor = vi
						break
					}
				}
				return m, m.refreshPreview()
			}
		case "x":
			if m.searchQuery != "" {
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.visible, m.cursor = rebuildVisible(m.files, "", 0)
				return m, m.refreshPreview()
			}
		case "A":
			if len(m.files) > 0 {
				m.confirming = true
				m.confirmMsg = "Stage all files?"
				m.confirmAction = "stage_all"
			}
			return m, nil
		case "U":
			hasStaged := false
			for _, f := range m.files {
				if f.staged {
					hasStaged = true
					break
				}
			}
			if hasStaged {
				m.confirming = true
				m.confirmMsg = "Unstage all files?"
				m.confirmAction = "unstage_all"
			}
			return m, nil
		case " ", "d":
			if f, ok := m.currentFile(); ok {
				m.mode = modeDiff
				m.diffReady = false
				return m, gitDiff(f.entry.path, f.staged)
			}
		case "D":
			m.mode = modeDiff
			m.diffReady = false
			return m, gitDiffAll()
		case "c":
			hasStaged := false
			for _, f := range m.files {
				if f.staged {
					hasStaged = true
					break
				}
			}
			if !hasStaged {
				m.err = "No staged changes to commit"
				return m, nil
			}
			m.mode = modeCommit
			m.textinput.SetValue("")
			cmd := m.textinput.Focus()
			return m, cmd
		case "P":
			m.statusMsg = "Pushing..."
			return m, gitPush()
		case "p":
			m.previewOn = !m.previewOn
			if m.previewOn {
				return m, m.refreshPreview()
			}
			m.previewContent = ""
			return m, nil
		case "/":
			m.searching = true
			m.searchInput.SetValue("")
			m.searchQuery = ""
			m.visible, m.cursor = rebuildVisible(m.files, "", 0)
			cmd := m.searchInput.Focus()
			return m, cmd
		case "r":
			return m, tea.Batch(gitStatus(), gitBranch())
		}

		if m.cursor != prevCursor {
			return m, m.refreshPreview()
		}
	}

	return m, nil
}

func (m model) viewStatus() string {
	var s strings.Builder

	header := titleStyle.Render("gtui")
	if m.branch != "" {
		header += "  " + helpStyle.Render("("+m.branch+")")
	}
	s.WriteString("  " + header + "\n\n")

	fileLines, cursorLine := buildFileLines(m)

	if len(fileLines) == 0 {
		if m.searchQuery != "" {
			s.WriteString("  No matching files\n")
		} else {
			s.WriteString("  Nothing to commit, working tree clean\n")
		}
	} else {
		maxListHeight := len(fileLines)
		if m.previewOn && m.height > 15 {
			maxListHeight = min(maxListHeight, max(5, m.height*2/5))
		}

		start, end := scrollWindow(len(fileLines), cursorLine, maxListHeight)
		for _, line := range fileLines[start:end] {
			s.WriteString(line + "\n")
		}
	}

	if m.previewOn && m.previewContent != "" && m.height > 15 {
		usedLines := strings.Count(s.String(), "\n")
		footerLines := 4
		previewInner := m.height - usedLines - footerLines - 3
		if previewInner > 2 {
			s.WriteString("\n")

			previewTitle := m.previewFile
			if f, ok := m.currentFile(); ok && f.staged {
				previewTitle += " [staged]"
			}
			s.WriteString("  " + titleStyle.Render(previewTitle) + "\n")

			rawLines := strings.Split(m.previewContent, "\n")
			if len(rawLines) > previewInner {
				rawLines = rawLines[:previewInner]
			}
			colored := colorizeDiff(strings.Join(rawLines, "\n"))

			boxWidth := m.width - 4
			if boxWidth < 20 {
				boxWidth = 20
			}
			box := lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("8")).
				Width(boxWidth).
				Render(colored)
			s.WriteString(box + "\n")
		}
	}

	s.WriteString("\n")

	if m.err != "" {
		s.WriteString("  " + errStyle.Render(m.err) + "\n")
	}
	if m.statusMsg != "" {
		s.WriteString("  " + successStyle.Render(m.statusMsg) + "\n")
	}

	if m.confirming {
		s.WriteString("\n  " + m.confirmMsg + " " + helpStyle.Render("[y/n]"))
	} else if m.searching {
		s.WriteString("\n  / " + m.searchInput.View())
	} else {
		s.WriteString("\n  " + helpStyle.Render(statusHelp))
	}

	return s.String()
}

func buildFileLines(m model) ([]string, int) {
	var lines []string
	cursorLine := 0

	lastSection := ""
	counts := map[string]int{}
	for _, idx := range m.visible {
		counts[m.files[idx].section]++
	}

	for vi, fileIdx := range m.visible {
		f := m.files[fileIdx]
		if f.section != lastSection {
			if lastSection != "" {
				lines = append(lines, "")
			}
			label := sectionLabels[f.section]
			lines = append(lines, "  "+sectionStyle.Render(fmt.Sprintf("%s (%d)", label, counts[f.section])))
			lastSection = f.section
		}

		cursor := "  "
		if vi == m.cursor {
			cursor = cursorStyle.Render("> ")
			cursorLine = len(lines)
		}

		indent := strings.Repeat("  ", f.depth)
		displayName := f.entry.path
		if f.depth > 0 {
			name := strings.TrimSuffix(f.entry.path, "/")
			if idx := strings.LastIndex(name, "/"); idx != -1 {
				name = name[idx+1:]
			}
			displayName = name
			if f.isDir {
				displayName += "/"
			}
		}

		dirIndicator := ""
		if f.isDir {
			if f.expanded {
				dirIndicator = "v "
			} else {
				dirIndicator = "> "
			}
		}

		var lineText string
		switch f.section {
		case "staged":
			lineText = stagedStyle.Render(fmt.Sprintf("%s  %s%s%s", f.entry.status, indent, dirIndicator, displayName))
		case "untracked":
			lineText = fmt.Sprintf("?  %s%s%s", indent, dirIndicator, displayName)
		default:
			lineText = fmt.Sprintf("%s  %s%s%s", f.entry.status, indent, dirIndicator, displayName)
		}
		lines = append(lines, "  "+cursor+lineText)
	}

	return lines, cursorLine
}

func scrollWindow(totalLines int, cursorLine int, maxHeight int) (int, int) {
	if totalLines <= maxHeight {
		return 0, totalLines
	}
	start := cursorLine - maxHeight/2
	if start < 0 {
		start = 0
	}
	if start+maxHeight > totalLines {
		start = totalLines - maxHeight
	}
	return start, start + maxHeight
}
