package main

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type mode int

const (
	modeStatus mode = iota
	modeDiff
	modeCommit
)

type fileEntry struct {
	path   string
	status string
}

type fileItem struct {
	entry     fileEntry
	staged    bool
	section   string
	isDir     bool
	expanded  bool
	depth     int
	parentDir string
}

type gitStatusMsg struct {
	staged    []fileEntry
	unstaged  []fileEntry
	untracked []fileEntry
}

type gitDiffMsg struct {
	content string
	title   string
}

type gitResultMsg struct {
	output string
}

type gitErrMsg struct {
	err error
}

type gitBranchMsg struct {
	branch string
}

type previewDiffMsg struct {
	content string
	file    string
}

type model struct {
	mode   mode
	width  int
	height int

	files   []fileItem
	visible []int
	cursor  int

	viewport       viewport.Model
	diffTitle      string
	diffReady      bool
	diffRawContent string
	lastKeyG       bool

	diffSearching   bool
	diffSearchQuery string
	diffMatches     []int
	diffMatchIdx    int

	textinput textinput.Model

	previewOn      bool
	previewContent string
	previewFile    string

	searching   bool
	searchInput textinput.Model
	searchQuery string

	confirming        bool
	confirmMsg        string
	confirmAction     string
	advancePastStaged bool

	lastStatus   gitStatusMsg
	expandedDirs map[string]bool

	branch    string
	err       string
	statusMsg string
}

func newModel() model {
	ti := textinput.New()
	ti.Placeholder = "Commit message..."
	ti.CharLimit = 200

	si := textinput.New()
	si.Placeholder = "Search files..."
	si.CharLimit = 100

	return model{
		mode:         modeStatus,
		textinput:    ti,
		searchInput:  si,
		previewOn:    true,
		expandedDirs: make(map[string]bool),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(gitStatus(), gitBranch())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case gitStatusMsg:
		m.lastStatus = msg
		m.files = buildFileList(msg, m.expandedDirs)
		m.visible, m.cursor = rebuildVisible(m.files, m.searchQuery, m.cursor)
		if m.advancePastStaged {
			m.advancePastStaged = false
			for vi := m.cursor; vi < len(m.visible); vi++ {
				if m.files[m.visible[vi]].section != "staged" {
					m.cursor = vi
					break
				}
			}
		}
		if m.previewOn {
			if f, ok := m.currentFile(); ok {
				return m, gitPreviewDiff(f.entry.path, f.staged)
			}
		}
		m.previewContent = ""
		m.previewFile = ""
		return m, nil

	case previewDiffMsg:
		if f, ok := m.currentFile(); ok && f.entry.path == msg.file {
			m.previewContent = msg.content
			m.previewFile = msg.file
		}
		return m, nil

	case gitErrMsg:
		m.err = msg.err.Error()
		return m, nil

	case gitBranchMsg:
		m.branch = msg.branch
		return m, nil

	case gitResultMsg:
		m.statusMsg = msg.output
		m.err = ""
		return m, gitStatus()

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	switch m.mode {
	case modeStatus:
		return m.updateStatus(msg)
	case modeDiff:
		return m.updateDiff(msg)
	case modeCommit:
		return m.updateCommit(msg)
	}

	return m, nil
}

func (m model) View() string {
	switch m.mode {
	case modeStatus:
		return m.viewStatus()
	case modeDiff:
		return m.viewDiff()
	case modeCommit:
		return m.viewCommit()
	}
	return ""
}

func buildFileList(msg gitStatusMsg, expandedDirs map[string]bool) []fileItem {
	var items []fileItem
	for _, f := range msg.staged {
		items = append(items, fileItem{entry: f, staged: true, section: "staged"})
	}
	for _, f := range msg.unstaged {
		items = append(items, fileItem{entry: f, staged: false, section: "unstaged"})
	}
	for _, f := range msg.untracked {
		item := fileItem{entry: f, staged: false, section: "untracked"}
		if strings.HasSuffix(f.path, "/") {
			item.isDir = true
			item.expanded = expandedDirs[f.path]
		}
		items = append(items, item)
		if item.isDir && item.expanded {
			items = append(items, expandDir(f.path, 1, expandedDirs)...)
		}
	}
	return items
}

func expandDir(dirPath string, depth int, expandedDirs map[string]bool) []fileItem {
	var items []fileItem
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		childPath := dirPath + e.Name()
		if e.IsDir() {
			childPath += "/"
			expanded := expandedDirs[childPath]
			items = append(items, fileItem{
				entry:     fileEntry{path: childPath, status: "?"},
				section:   "untracked",
				isDir:     true,
				expanded:  expanded,
				depth:     depth,
				parentDir: dirPath,
			})
			if expanded {
				items = append(items, expandDir(childPath, depth+1, expandedDirs)...)
			}
		} else {
			items = append(items, fileItem{
				entry:     fileEntry{path: childPath, status: "?"},
				section:   "untracked",
				depth:     depth,
				parentDir: dirPath,
			})
		}
	}
	return items
}

func rebuildVisible(files []fileItem, query string, cursor int) ([]int, int) {
	var visible []int
	q := strings.ToLower(query)
	for i, f := range files {
		if q == "" || strings.Contains(strings.ToLower(f.entry.path), q) {
			visible = append(visible, i)
		}
	}
	if cursor >= len(visible) {
		cursor = max(0, len(visible)-1)
	}
	return visible, cursor
}

func (m model) currentFile() (fileItem, bool) {
	if len(m.visible) == 0 || m.cursor < 0 || m.cursor >= len(m.visible) {
		return fileItem{}, false
	}
	return m.files[m.visible[m.cursor]], true
}

func (m model) refreshPreview() tea.Cmd {
	if !m.previewOn {
		return nil
	}
	f, ok := m.currentFile()
	if !ok {
		return nil
	}
	return gitPreviewDiff(f.entry.path, f.staged)
}
