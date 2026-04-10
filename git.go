package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func gitStatus() tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil {
			return gitErrMsg{err: fmt.Errorf("not a git repository")}
		}
		return parseStatusOutput(string(out))
	}
}

func parseStatusOutput(output string) gitStatusMsg {
	var staged, unstaged, untracked []fileEntry
	for _, line := range strings.Split(output, "\n") {
		if len(line) < 3 {
			continue
		}
		x := line[0]
		y := line[1]
		path := line[3:]

		if idx := strings.Index(path, " -> "); idx != -1 {
			path = path[idx+4:]
		}

		if x == '?' && y == '?' {
			untracked = append(untracked, fileEntry{path: path, status: "?"})
		} else {
			if x != ' ' && x != '?' {
				staged = append(staged, fileEntry{path: path, status: string(x)})
			}
			if y != ' ' && y != '?' {
				unstaged = append(unstaged, fileEntry{path: path, status: string(y)})
			}
		}
	}
	return gitStatusMsg{staged: staged, unstaged: unstaged, untracked: untracked}
}

func gitAdd(file string) tea.Cmd {
	return func() tea.Msg {
		if out, err := exec.Command("git", "add", "--", file).CombinedOutput(); err != nil {
			return gitErrMsg{err: fmt.Errorf("%s", strings.TrimSpace(string(out)))}
		}
		out, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil {
			return gitErrMsg{err: err}
		}
		return parseStatusOutput(string(out))
	}
}

func gitReset(file string) tea.Cmd {
	return func() tea.Msg {
		if out, err := exec.Command("git", "restore", "--staged", "--", file).CombinedOutput(); err != nil {
			return gitErrMsg{err: fmt.Errorf("%s", strings.TrimSpace(string(out)))}
		}
		out, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil {
			return gitErrMsg{err: err}
		}
		return parseStatusOutput(string(out))
	}
}

func gitAddAll() tea.Cmd {
	return func() tea.Msg {
		if out, err := exec.Command("git", "add", "-A").CombinedOutput(); err != nil {
			return gitErrMsg{err: fmt.Errorf("%s", strings.TrimSpace(string(out)))}
		}
		out, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil {
			return gitErrMsg{err: err}
		}
		return parseStatusOutput(string(out))
	}
}

func gitResetAll() tea.Cmd {
	return func() tea.Msg {
		if out, err := exec.Command("git", "restore", "--staged", ".").CombinedOutput(); err != nil {
			return gitErrMsg{err: fmt.Errorf("%s", strings.TrimSpace(string(out)))}
		}
		out, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil {
			return gitErrMsg{err: err}
		}
		return parseStatusOutput(string(out))
	}
}

func gitDiff(file string, staged bool) tea.Cmd {
	return func() tea.Msg {
		if strings.HasSuffix(file, "/") {
			return gitDiffMsg{content: listDirContents(file), title: file}
		}
		args := []string{"diff", "--color=never"}
		if staged {
			args = append(args, "--staged")
		}
		args = append(args, "--", file)
		out, _ := exec.Command("git", args...).CombinedOutput()
		content := string(out)
		if content == "" {
			out, _ = exec.Command("git", "diff", "--no-index", "--color=never", "/dev/null", file).CombinedOutput()
			content = string(out)
		}
		title := file
		if staged {
			title += " [staged]"
		}
		return gitDiffMsg{content: content, title: title}
	}
}

func gitDiffAll() tea.Cmd {
	return func() tea.Msg {
		stagedOut, _ := exec.Command("git", "diff", "--staged", "--color=never").CombinedOutput()
		unstagedOut, _ := exec.Command("git", "diff", "--color=never").CombinedOutput()

		var parts []string
		if s := strings.TrimSpace(string(stagedOut)); s != "" {
			parts = append(parts, "=== Staged Changes ===\n\n"+s)
		}
		if s := strings.TrimSpace(string(unstagedOut)); s != "" {
			parts = append(parts, "=== Unstaged Changes ===\n\n"+s)
		}
		content := strings.Join(parts, "\n\n")
		if content == "" {
			content = "No changes"
		}
		return gitDiffMsg{content: content, title: "All Changes"}
	}
}

func gitPreviewDiff(file string, staged bool) tea.Cmd {
	return func() tea.Msg {
		if strings.HasSuffix(file, "/") {
			return previewDiffMsg{content: listDirContents(file), file: file}
		}
		args := []string{"diff", "--color=never"}
		if staged {
			args = append(args, "--staged")
		}
		args = append(args, "--", file)
		out, _ := exec.Command("git", args...).CombinedOutput()
		content := string(out)
		if content == "" {
			out, _ = exec.Command("git", "diff", "--no-index", "--color=never", "/dev/null", file).CombinedOutput()
			content = string(out)
		}
		return previewDiffMsg{content: content, file: file}
	}
}

func listDirContents(dirPath string) string {
	var b strings.Builder
	listDirRecursive(&b, dirPath, "")
	content := b.String()
	if content == "" {
		return "(empty directory)"
	}
	return content
}

func listDirRecursive(b *strings.Builder, dirPath string, indent string) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		fmt.Fprintf(b, "%serror: %v\n", indent, err)
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			fmt.Fprintf(b, "%s%s/\n", indent, e.Name())
			listDirRecursive(b, dirPath+e.Name()+"/", indent+"  ")
		} else {
			fmt.Fprintf(b, "%s%s\n", indent, e.Name())
		}
	}
}

func gitCommit(msg string) tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("git", "commit", "-m", msg).CombinedOutput()
		if err != nil {
			return gitErrMsg{err: fmt.Errorf("%s", strings.TrimSpace(string(out)))}
		}
		return gitResultMsg{output: "Committed!"}
	}
}

func gitPush() tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("git", "push").CombinedOutput()
		if err != nil {
			return gitErrMsg{err: fmt.Errorf("%s", strings.TrimSpace(string(out)))}
		}
		return gitResultMsg{output: "Pushed!"}
	}
}

func gitBranch() tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("git", "branch", "--show-current").Output()
		if err != nil {
			return gitBranchMsg{branch: ""}
		}
		return gitBranchMsg{branch: strings.TrimSpace(string(out))}
	}
}
