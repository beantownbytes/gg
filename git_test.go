package main

import "testing"

func TestParseStatusOutput(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		staged    int
		unstaged  int
		untracked int
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:      "mixed changes",
			input:     "M  file1.go\n M file2.go\n?? file3.go\nA  file4.go\n",
			staged:    2,
			unstaged:  1,
			untracked: 1,
		},
		{
			name:   "all staged",
			input:  "M  file1.go\nA  file2.go\nD  file3.go\n",
			staged: 3,
		},
		{
			name:     "all unstaged",
			input:    " M file1.go\n D file2.go\n",
			unstaged: 2,
		},
		{
			name:      "all untracked",
			input:     "?? file1.go\n?? file2.go\n",
			untracked: 2,
		},
		{
			name:     "modified in both index and worktree",
			input:    "MM file1.go\n",
			staged:   1,
			unstaged: 1,
		},
		{
			name:   "renamed file",
			input:  "R  old.go -> new.go\n",
			staged: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := parseStatusOutput(tt.input)
			if len(msg.staged) != tt.staged {
				t.Errorf("staged: got %d, want %d", len(msg.staged), tt.staged)
			}
			if len(msg.unstaged) != tt.unstaged {
				t.Errorf("unstaged: got %d, want %d", len(msg.unstaged), tt.unstaged)
			}
			if len(msg.untracked) != tt.untracked {
				t.Errorf("untracked: got %d, want %d", len(msg.untracked), tt.untracked)
			}
		})
	}
}

func TestParseStatusOutputPaths(t *testing.T) {
	msg := parseStatusOutput("R  old.go -> new.go\n")
	if len(msg.staged) != 1 {
		t.Fatalf("expected 1 staged, got %d", len(msg.staged))
	}
	if msg.staged[0].path != "new.go" {
		t.Errorf("renamed path: got %q, want %q", msg.staged[0].path, "new.go")
	}
}
