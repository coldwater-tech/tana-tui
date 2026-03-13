# tana-tui

A terminal user interface for [Tana](https://tana.inc) built with Go and the
[Charm](https://charm.sh) stack. Connects to Tana desktop's local MCP server
for full read/write access to your workspace.

## Prerequisites

- [Go](https://go.dev) 1.22+
- [Tana desktop](https://tana.inc) running with MCP enabled
- Claude Code configured with tana-local MCP server (token in `~/.claude.json`)

## Install

```bash
go install github.com/coldwater-tech/tana-tui@latest
```

Or build from source:

```bash
git clone git@github.com:coldwater-tech/tana-tui.git && cd tana-tui
go install .
```

## Usage

```
tana-tui
```

## Keybindings

| Key | Action |
|-----|--------|
| j/k, arrows | Navigate |
| Enter, l/h | Expand/collapse |
| Tab | Switch panel |
| / | Search |
| n | Create node |
| e | Edit node |
| t | Tag/untag |
| x | Check/uncheck |
| d | Trash (with confirm) |
| m | Move node |
| o | Open in Tana |
| gt | Go to today |
| T | Tag management |
| 1/2/3 | Home/Inbox/Library |
| ? | Help |
| q | Quit |

## License

MIT
