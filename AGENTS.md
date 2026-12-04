# AGENTS.md — jira-cli

Interactive Jira CLI (`jira`), written in Go using Cobra, Viper, Survey, and tview.
Primary audience: both human terminal users and AI agents (non-TTY `--help` defaults to plain-text `full` man-page; interactive TTY defaults to `compact`).

## Repository Overview
- `cmd/jira/main.go`: CLI entrypoint (`root.NewCmdRoot().ExecuteC()`).
- `internal/cmd/root/`: Root command, global flags, token/config pre-run guard, and the CLI help system (`help.go`, `help_catalog.go`, `help_test.go`).
- `internal/cmd/<group>/`: Command groups and leaves (`init`, `issue`, `epic`, `sprint`, `board`, `project`, `release`, `open`, `me`, `serverinfo`, `completion`, `version`, `man`).
- `internal/cmdcommon/`: Shared command flag builders (e.g., `SetCreateFlags`).
- `internal/config/`, `internal/query/`, `internal/view/`, `internal/cmdutil/`: Config generation, JQL/flag query parsing, output rendering, and utilities.
- `api/`, `pkg/jira/`, `pkg/tui/`, `pkg/adf/`, `pkg/md/`: Jira REST client, ADF/Markdown conversion, and TUI primitives.

## Development & Verification Commands
```bash
go test ./...                  # Run all unit tests (including help contract tests)
go build -o /tmp/jira ./cmd/jira  # Build binary
bash /home/bs/projects/personal/ynsr-skills/skills/cli-app-generator/templates/verify-cli /tmp/jira
```

## Runtime & Environment
- Config file: `~/.config/.jira/.config.yml` (override with `-c/--config` or `JIRA_CONFIG_FILE`).
- Auth: `JIRA_API_TOKEN` env var or `.netrc` (except `mtls`/`cf-access`, or `JIRA_AUTH_TYPE`).
- Help mode: `JIRA_HELP=full|compact|json` (fallback `CLI_HELP_MODE`). Help flags (`-h`, `--help`, `--help-full`, `--help-compact`, `--help-json`) and `--version` never require config or `JIRA_API_TOKEN`.
- Other env vars: `JIRA_EDITOR`/`VISUAL`/`EDITOR`, `JIRA_PAGER`/`PAGER`, `JIRA_BROWSER`/`BROWSER`, `NO_COLOR`.

## CLI Help Contract
- `-h` / `--help` is TTY-aware at every depth (root, group, nested group, leaf): non-TTY → plain-text `full` man-page (`--help-full`); TTY → `compact` (`--help-compact` / `--help --compact` / `--help --concise`). Also support `--help-json` at root and all subcommands. Override with `JIRA_HELP=full|compact|json`.
- Zero ANSI escape sequences and zero box-drawing characters (`╭╰│├└`) in `full` and `json` modes.
- Strict `full` section order (recursive & root-deduped):
  - Root: `NAME:` + `USAGE:` → `WORKFLOWS` → `COMMANDS` → `CONTRACT & GOTCHAS` (ending with `Exit codes:` with inline recovery hints).
  - Group: `NAME:` + `USAGE:` (+ `SAFETY:` if runnable) → `SUBCOMMANDS` (direct child groups as 2-line stubs; direct child leaves as dense 2–3 line blocks). Omit duplicated root `EXIT CODES:` unless `ExtraExitCodes` is set.
  - Leaf: `NAME:` + `USAGE:` → `SAFETY:` (`read-only`, `mutates-local`, `mutates-remote`, `destructive`, `invokes-harness`, `idempotent`; `read-only` and `idempotent` mutually exclusive; omit `| CONSTRAINTS:` when empty/`none`) → optional `INPUT:` → optional `OUTPUT:` → optional `ENV:` → optional `ARGUMENTS` → optional `OPTIONS` (excluding `-h/--help`, `--help-full`, `--help-compact`, `--help-json`, `--compact`, `--concise`, `--version`, `--verbose`, `--quiet`, and root global flags) → optional `EXAMPLES:` (sanitized examples only). Omit duplicated root `EXIT CODES:` unless `ExtraExitCodes` is set.
- One block per command: every direct subcommand gets its own entry in root `COMMANDS` / group `SUBCOMMANDS`, generated from the Cobra command tree + `commandCatalog` in `internal/cmd/root/help_catalog.go` (never hand-written, never merged as `a / b`, never omitted).
- Budgets: root ≤120 lines / ≤12,000 chars; group ≤80 lines / ≤6,500 chars; leaf ≤55 lines / ≤4,500 chars.
- Any change adding/modifying commands, flags, workflows, or constraints MUST update `internal/cmd/root/help_catalog.go` and pass `go test ./...` + `verify-cli`.
