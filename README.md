# gg

Minimal TUI for git staging, diffing, and committing with vim-style keybindings.

## Install

```
go install github.com/beantownbytes/gg@latest
```

## Usage

Run `gg` from any git repository.

### Keybindings

#### Status view

| Key | Action |
|-----|--------|
| `j` / `k` | Navigate files |
| `a` | Stage file |
| `u` | Unstage file |
| `A` | Stage all (confirms) |
| `U` | Unstage all (confirms) |
| `space` / `d` | View diff fullscreen |
| `D` | View all diffs |
| `tab` | Expand/collapse directory |
| `c` | Commit staged changes |
| `P` | Push to remote |
| `/` | Search files |
| `x` | Clear search |
| `p` | Toggle diff preview panel |
| `r` | Refresh |
| `q` | Quit |

#### Diff view

| Key | Action |
|-----|--------|
| `j` / `k` | Scroll |
| `ctrl+d` / `ctrl+u` | Half page down/up |
| `gg` / `G` | Top / bottom |
| `/` | Search in diff |
| `n` / `N` | Next / previous match |
| `space` / `q` | Back to status |
| `esc` | Clear search or back |

#### Commit view

| Key | Action |
|-----|--------|
| `enter` | Commit |
| `esc` | Cancel |
