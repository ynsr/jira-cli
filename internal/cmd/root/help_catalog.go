package root

// Closed set of allowed safety tags per CLI Help Contract.
const (
	SafetyReadOnly       = "read-only"
	SafetyMutatesLocal   = "mutates-local"
	SafetyMutatesRemote  = "mutates-remote"
	SafetyDestructive    = "destructive"
	SafetyInvokesHarness = "invokes-harness"
	SafetyIdempotent     = "idempotent"
)

// ValidSafetyTags defines the closed set of allowed safety tags.
var ValidSafetyTags = map[string]bool{
	SafetyReadOnly:       true,
	SafetyMutatesLocal:   true,
	SafetyMutatesRemote:  true,
	SafetyDestructive:    true,
	SafetyInvokesHarness: true,
	SafetyIdempotent:     true,
}

// CommandMeta holds structured help metadata for a command or group.
type CommandMeta struct {
	Safety         []string
	Constraints    string
	Input          string
	Output         string
	Env            []string
	Flow           string
	Required       string
	FlagsHint      string
	Note           string
	Examples       []string
	ExtraExitCodes string
}

var rootWorkflows = []string{
	"1. Initial setup: jira init --installation cloud --server https://org.atlassian.net --login user@example.com",
	"2. Find and inspect issues: jira issue list --plain -> jira issue view PROJ-123 --plain",
	"3. Create and transition issue: jira issue create -tTask -s\"Fix bug\" --no-input -> jira issue move PROJ-123 \"In Progress\"",
	"4. Sprint and epic triage: jira sprint list --current --plain -> jira epic list --table --plain",
	"5. Manage attachments: jira issue attach list PROJ-123 -> jira issue attach upload PROJ-123 ./screenshot.png",
}

var rootContractGotchas = []string{
	"Config (~/.config/.jira/.config.yml or JIRA_CONFIG_FILE) and JIRA_API_TOKEN (or .netrc) are required for API commands.",
	"Interactive prompts use survey; pass --no-input or required args/flags in non-TTY / agent runs.",
	"Global flags: -c/--config <file>, -p/--project <key>, --debug, --no-color, --help-full, --help-compact, --help-json.",
	"Env: JIRA_API_TOKEN, JIRA_CONFIG_FILE, JIRA_AUTH_TYPE, JIRA_HELP=full|compact|json, NO_COLOR.",
	"Exit codes: 0 success | 1 error or missing config/token (run: jira init or export JIRA_API_TOKEN) | 2 usage/invalid args (run: jira <cmd> --help-full)",
}

// commandCatalog maps command paths (relative to root, e.g. "issue list") to metadata.
var commandCatalog = map[string]CommandMeta{
	"init": {
		Safety:    []string{SafetyMutatesLocal, SafetyIdempotent},
		FlagsHint: "--installation, --server, --login, --auth-type, --project, --board, --force, --insecure",
		Note:      "writes ~/.config/.jira/.config.yml; interactive unless flags supplied",
		Env:       []string{"JIRA_AUTH_TYPE", "JIRA_CONFIG_FILE", "JIRA_API_TOKEN"},
		Examples: []string{
			"jira init --installation cloud --server https://org.atlassian.net --login user@example.com",
			"jira init --force --project PROJ",
		},
	},
	"issue": {
		Flow: "jira issue list --plain -> jira issue view PROJ-123 -> jira issue move PROJ-123 \"In Progress\"",
	},
	"issue list": {
		Safety:    []string{SafetyReadOnly},
		Input:     "Optional positional search text or -q/--jql <JQL> filter string.",
		Output:    "Interactive TUI table by default; --plain for delimited text; --raw for Jira JSON; --csv for CSV.",
		Env:       []string{"JIRA_PAGER", "PAGER", "NO_COLOR", "TERM"},
		FlagsHint: "-t/--type, -s/--status, -a/--assignee, -q/--jql, --plain, --raw, --csv, --paginate",
		Note:      "default max 100 items via --paginate 0:100",
		Examples: []string{
			"jira issue list --plain --columns key,assignee,status",
			"jira issue list -tBug -s\"In Progress\" --raw",
			"jira issue list -q\"project = PROJ ORDER BY updated DESC\"",
		},
	},
	"issue create": {
		Safety:    []string{SafetyMutatesRemote},
		Output:    "Created issue key and URL on stdout; --raw prints Jira JSON.",
		Env:       []string{"JIRA_EDITOR", "VISUAL", "EDITOR"},
		FlagsHint: "-t/--type, -s/--summary, -b/--body, -y/--priority, -a/--assignee, -T/--template, --no-input, --raw",
		Note:      "prompts interactively for missing fields unless --no-input is set",
		Examples: []string{
			"jira issue create -tTask -s\"New task\" -b\"Details\" --no-input",
			"jira issue create -tBug -s\"Crash\" -yHigh --raw",
		},
	},
	"issue edit": {
		Safety:    []string{SafetyMutatesRemote, SafetyIdempotent},
		Env:       []string{"JIRA_EDITOR", "VISUAL", "EDITOR"},
		Required:  "ISSUE-KEY",
		FlagsHint: "-s/--summary, -b/--body, -y/--priority, -a/--assignee, -l/--label, --no-input",
		Note:      "prefix label/component/fix-version with '-' to remove",
		Examples: []string{
			"jira issue edit PROJ-123 -s\"Updated title\" --no-input",
			"jira issue edit PROJ-123 --label -stale --no-input",
		},
	},
	"issue move": {
		Safety:    []string{SafetyMutatesRemote, SafetyIdempotent},
		Required:  "ISSUE-KEY, STATE",
		FlagsHint: "--comment, -a/--assignee, -R/--resolution, --web",
		Examples: []string{
			"jira issue move PROJ-123 \"In Progress\"",
			"jira issue move PROJ-123 Done -RFixed --comment \"Shipped\"",
		},
	},
	"issue view": {
		Safety:    []string{SafetyReadOnly},
		Output:    "Rendered issue details on stdout; --plain for plain text; --raw for Jira JSON.",
		Env:       []string{"JIRA_PAGER", "PAGER", "NO_COLOR", "TERM"},
		Required:  "ISSUE-KEY",
		FlagsHint: "--comments, --plain, --raw",
		Examples: []string{
			"jira issue view PROJ-123 --plain",
			"jira issue view PROJ-123 --comments 5 --raw",
		},
	},
	"issue assign": {
		Safety:   []string{SafetyMutatesRemote, SafetyIdempotent},
		Required: "ISSUE-KEY, ASSIGNEE",
		Note:     "use 'default' for project default or 'x' to unassign",
		Examples: []string{
			"jira issue assign PROJ-123 user@example.com",
			"jira issue assign PROJ-123 x",
		},
	},
	"issue link": {
		Safety:    []string{SafetyMutatesRemote, SafetyIdempotent},
		Required:  "INWARD_ISSUE_KEY, OUTWARD_ISSUE_KEY, ISSUE_LINK_TYPE",
		FlagsHint: "--web",
		Flow:      "jira issue link PROJ-1 PROJ-2 Blocks ; jira issue link remote PROJ-1 https://example.com Title",
		Examples: []string{
			"jira issue link PROJ-1 PROJ-2 Duplicate",
			"jira issue link remote PROJ-1 https://example.com \"Design doc\"",
		},
	},
	"issue link remote": {
		Safety:   []string{SafetyMutatesRemote, SafetyIdempotent},
		Required: "ISSUE_KEY, WEBLINK_URL, WEBLINK_TITLE",
		Examples: []string{
			"jira issue link remote PROJ-1 https://example.com \"Spec\"",
		},
	},
	"issue unlink": {
		Safety:    []string{SafetyMutatesRemote, SafetyIdempotent},
		Required:  "INWARD_ISSUE_KEY, OUTWARD_ISSUE_KEY",
		FlagsHint: "--web",
		Examples: []string{
			"jira issue unlink PROJ-1 PROJ-2",
		},
	},
	"issue comment": {
		Flow: "jira issue comment add PROJ-123 \"Comment text\"",
	},
	"issue comment add": {
		Safety:    []string{SafetyMutatesRemote},
		Env:       []string{"JIRA_EDITOR", "VISUAL", "EDITOR"},
		Required:  "ISSUE-KEY",
		FlagsHint: "-T/--template, --no-input, --internal, --web",
		Note:      "reads body from positional arg, --template file, or stdin",
		Examples: []string{
			"jira issue comment add PROJ-123 \"Looks good\"",
			"jira issue comment add PROJ-123 --template comment.md --internal",
		},
	},
	"issue clone": {
		Safety:    []string{SafetyMutatesRemote},
		Required:  "ISSUE-KEY",
		FlagsHint: "-s/--summary, -y/--priority, -a/--assignee, -H/--replace, --web",
		Examples: []string{
			"jira issue clone PROJ-123",
			"jira issue clone PROJ-123 -s\"Cloned summary\" -yHigh",
		},
	},
	"issue delete": {
		Safety:      []string{SafetyMutatesRemote, SafetyDestructive},
		Constraints: "irreversible deletion; pass --cascade to delete subtasks",
		Required:    "ISSUE-KEY",
		FlagsHint:   "--cascade",
		Examples: []string{
			"jira issue delete PROJ-123",
			"jira issue delete PROJ-123 --cascade",
		},
	},
	"issue watch": {
		Safety:   []string{SafetyMutatesRemote, SafetyIdempotent},
		Required: "ISSUE-KEY, WATCHER",
		Examples: []string{
			"jira issue watch PROJ-123 user@example.com",
		},
	},
	"issue attach": {
		Flow: "jira issue attach list PROJ-123 -> jira issue attach upload PROJ-123 ./file.png",
	},
	"issue attach list": {
		Safety:   []string{SafetyReadOnly},
		Output:   "Table of attachments (ID, filename, size, author, created) on stdout.",
		Required: "ISSUE-KEY",
		Examples: []string{
			"jira issue attach list PROJ-123",
		},
	},
	"issue attach upload": {
		Safety:   []string{SafetyMutatesRemote},
		Required: "ISSUE-KEY, FILE [FILE...]",
		Examples: []string{
			"jira issue attach upload PROJ-123 ./screenshot.png ./logs.txt",
		},
	},
	"issue attach download": {
		Safety:    []string{SafetyMutatesLocal, SafetyIdempotent},
		Output:    "Attachment files saved to --dir (default .); use --all to fetch every attachment.",
		Required:  "ISSUE-KEY, [ATTACHMENT-ID...]",
		FlagsHint: "--dir, --all",
		Examples: []string{
			"jira issue attach download PROJ-123 10000 10001 --dir ./downloads",
			"jira issue attach download PROJ-123 --all --dir ./downloads",
		},
	},
	"issue attach delete": {
		Safety:      []string{SafetyMutatesRemote, SafetyDestructive},
		Constraints: "irreversible deletion of the listed attachment IDs",
		Required:    "ISSUE-KEY, ATTACHMENT-ID [ATTACHMENT-ID...]",
		Examples: []string{
			"jira issue attach delete PROJ-123 10000 10001",
		},
	},
	"issue attach update": {
		Safety:      []string{SafetyMutatesRemote, SafetyDestructive},
		Constraints: "delete-then-reupload under the same name; replacement gets a new ID; failed upload loses the old file",
		Required:    "ISSUE-KEY, [ATTACHMENT-ID], FILE",
		FlagsHint:   "--by-name",
		Examples: []string{
			"jira issue attach update PROJ-123 10000 ./screenshot.png",
			"jira issue attach update PROJ-123 ./screenshot.png --by-name",
		},
	},
	"issue worklog": {
		Flow: "jira issue worklog add PROJ-123 \"1h 30m\" --no-input",
	},
	"issue worklog add": {
		Safety:    []string{SafetyMutatesRemote},
		Env:       []string{"JIRA_EDITOR", "VISUAL", "EDITOR"},
		Required:  "ISSUE-KEY, TIME_SPENT",
		FlagsHint: "--started, --timezone, --comment, --new-estimate, --no-input",
		Examples: []string{
			"jira issue worklog add PROJ-123 \"2h 30m\" --no-input",
			"jira issue worklog add PROJ-123 1h --started \"2025-01-15 09:30:00\" --timezone UTC",
		},
	},
	"epic": {
		Flow: "jira epic list --table --plain -> jira epic create -n\"Epic\" -s\"Title\" -> jira epic add PROJ-1 PROJ-2",
	},
	"epic list": {
		Safety:    []string{SafetyReadOnly},
		Output:    "Explorer view by default; --table --plain for delimited text; --raw for Jira JSON.",
		Env:       []string{"JIRA_PAGER", "PAGER", "NO_COLOR", "TERM"},
		FlagsHint: "--table, --plain, --raw, --csv, --columns, --paginate",
		Examples: []string{
			"jira epic list --table --plain",
			"jira epic list PROJ-10 --plain",
		},
	},
	"epic create": {
		Safety:    []string{SafetyMutatesRemote},
		Env:       []string{"JIRA_EDITOR", "VISUAL", "EDITOR"},
		FlagsHint: "-n/--name, -s/--summary, -b/--body, -y/--priority, --no-input",
		Examples: []string{
			"jira epic create -n\"Q1 Goal\" -s\"Q1 Roadmap\" --no-input",
		},
	},
	"epic add": {
		Safety:    []string{SafetyMutatesRemote, SafetyIdempotent},
		Required:  "EPIC-KEY, ISSUE-1 [...ISSUE-N]",
		FlagsHint: "--skip-notify",
		Note:      "max 50 issues per call",
		Examples: []string{
			"jira epic add PROJ-10 PROJ-11 PROJ-12",
		},
	},
	"epic remove": {
		Safety:    []string{SafetyMutatesRemote, SafetyIdempotent},
		Required:  "ISSUE-1 [...ISSUE-N]",
		FlagsHint: "--skip-notify",
		Note:      "max 50 issues per call",
		Examples: []string{
			"jira epic remove PROJ-11 PROJ-12",
		},
	},
	"sprint": {
		Flow: "jira sprint list --current --plain -> jira sprint add 42 PROJ-123 -> jira sprint close 42",
	},
	"sprint list": {
		Safety:    []string{SafetyReadOnly},
		Output:    "Explorer view by default; --table --plain for delimited text; --raw for Jira JSON.",
		Env:       []string{"JIRA_PAGER", "PAGER", "NO_COLOR", "TERM"},
		FlagsHint: "--state, --current, --prev, --next, --table, --plain, --raw",
		Examples: []string{
			"jira sprint list --table --plain",
			"jira sprint list --current --plain",
		},
	},
	"sprint add": {
		Safety:   []string{SafetyMutatesRemote, SafetyIdempotent},
		Required: "SPRINT_ID, ISSUE-1 [...ISSUE-N]",
		Note:     "max 50 issues per call",
		Examples: []string{
			"jira sprint add 42 PROJ-123 PROJ-124",
		},
	},
	"sprint close": {
		Safety:   []string{SafetyMutatesRemote, SafetyIdempotent},
		Required: "SPRINT_ID",
		Examples: []string{
			"jira sprint close 42",
		},
	},
	"board": {
		Flow: "jira board list",
	},
	"board list": {
		Safety: []string{SafetyReadOnly},
		Output: "Plain table of boards (ID, name, type) on stdout.",
		Examples: []string{
			"jira board list",
		},
	},
	"project": {
		Flow: "jira project list",
	},
	"project list": {
		Safety: []string{SafetyReadOnly},
		Output: "Plain table of accessible Jira projects (key, name, type, lead) on stdout.",
		Examples: []string{
			"jira project list",
		},
	},
	"release": {
		Flow: "jira release list",
	},
	"release list": {
		Safety: []string{SafetyReadOnly},
		Output: "Plain table of project versions/releases on stdout.",
		Examples: []string{
			"jira release list",
			"jira release list -pPROJ",
		},
	},
	"open": {
		Safety:    []string{SafetyReadOnly},
		Output:    "Target Jira browse URL on stdout; opens browser unless -n/--no-browser is set.",
		Env:       []string{"JIRA_BROWSER", "BROWSER"},
		FlagsHint: "-n/--no-browser",
		Examples: []string{
			"jira open PROJ-123 --no-browser",
			"jira open",
		},
	},
	"me": {
		Safety: []string{SafetyReadOnly},
		Output: "Configured Jira login username/email on stdout.",
		Examples: []string{
			"jira me",
		},
	},
	"serverinfo": {
		Safety: []string{SafetyReadOnly},
		Output: "Jira server version and deployment metadata on stdout.",
		Examples: []string{
			"jira serverinfo",
		},
	},
	"completion": {
		Safety:   []string{SafetyReadOnly},
		Output:   "Shell completion script on stdout.",
		Required: "bash|zsh|fish|powershell",
		Examples: []string{
			"jira completion bash",
			"jira completion zsh",
		},
	},
	"version": {
		Safety: []string{SafetyReadOnly},
		Output: "Version, commit, Go version, and platform string on stdout.",
		Examples: []string{
			"jira version",
		},
	},
	"man": {
		Safety:    []string{SafetyMutatesLocal, SafetyIdempotent},
		FlagsHint: "-g/--generate, -o/--output",
		Note:      "prints help unless --generate is passed",
		Examples: []string{
			"jira man --generate --output /tmp/man-jira-cli",
		},
	},
}
