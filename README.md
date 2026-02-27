# codebase-dispatcher

A CLI tool that dispatches AI agents to review your codebase directory-by-directory using [Claude Code](https://docs.anthropic.com/en/docs/claude-code).

Agents are defined as `.md` files with simple YAML frontmatter, making them easy to customize, share, and version control. Three agents ship out of the box: **review**, **security**, and **docs**.

## Install

```bash
go build -o codebase-dispatcher .
```

Place the binary somewhere on your `PATH`. The `agents/` directory should sit alongside the binary so `init` can copy them into your projects.

## Quick start

```bash
# set up agents in your project
codebase-dispatcher init --root /path/to/project

# run a review
codebase-dispatcher --root /path/to/project --agent review

# or just run interactively (prompts for root and agent)
codebase-dispatcher
```

## Usage

```
codebase-dispatcher [flags] [directories...]
codebase-dispatcher init [--root <path>]
```

### Flags

| Flag | Description |
|---|---|
| `--root <path>` | Set codebase root (default: prompt interactively) |
| `--agent <name>` | Select agent by name (default: prompt interactively) |
| `--list-agents` | List available agents and exit |
| `--dry-run` | Show review queue without invoking agents |
| `--reset` | Clear history and findings for the selected agent |
| `--no-color` | Disable colored output |
| `--help, -h` | Show help |

### Subcommands

| Command | Description |
|---|---|
| `init` | Create `.dispatcher/agents/` and copy bundled agents into your project |

## Agents

Agents are Markdown files with YAML frontmatter that define how a review is performed. They are searched in two locations (first match wins):

1. `<root>/.dispatcher/agents/` — project-local, takes priority
2. `<exe-dir>/agents/` — bundled with the binary

### Frontmatter fields

| Field | Default | Description |
|---|---|---|
| `model` | `sonnet` | Claude model to use |
| `effort` | `medium` | Effort level |
| `allowedTools` | `Read,Grep` | Comma-separated Claude Code tools |
| `extensions` | *(all files)* | File extensions to review, e.g. `.go,.js,.ts` |
| `exclude` | *(none)* | Extra directories to skip, e.g. `.godot,.mono` |
| `cooldown` | `36000` | Seconds before re-reviewing a directory (default 10 hours) |

### Bundled agents

- **review** — General code review: bugs, performance, dead code, naming, thread safety
- **security** — Security audit: injection, hardcoded secrets, auth issues, path traversal
- **docs** — Documentation review: missing docs, misleading comments, unclear signatures

### Writing custom agents

Create a `.md` file in `.dispatcher/agents/`:

```markdown
---
model: sonnet
effort: high
allowedTools: Read,Grep
extensions: .go,.py
exclude: testdata,fixtures
cooldown: 7200
---
Review the following directory: {{DIR}}

## Files
{{FILES}}

## PREVIOUS FINDINGS
{{PREVIOUS_FINDINGS}}

## Instructions
Your review instructions here...
```

Template variables:
- `{{DIR}}` — the directory being reviewed
- `{{FILES}}` — list of files in the directory
- `{{PREVIOUS_FINDINGS}}` — previous findings to avoid duplicates

## How it works

1. Discovers all directories in your codebase (respecting exclude lists)
2. Filters to directories that need review (based on file modification times and cooldown)
3. For each directory, builds a prompt from the agent template and invokes `claude` CLI
4. Saves findings to `.dispatcher/findings/` and tracks review timestamps in `.dispatcher/history/`

## Project layout

```
.dispatcher/
  agents/          # project-local agent definitions
  history/         # review timestamps (gitignored)
  findings/        # review output (gitignored)
```

## Requirements

- Go 1.21+
- [Claude Code CLI](https://docs.anthropic.com/en/docs/claude-code) (`claude` on PATH)

## License

MIT
