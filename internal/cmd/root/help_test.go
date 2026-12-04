package root

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	ansiRe       = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	boxDrawingRe = regexp.MustCompile(`[╭╰│├└─╮╯]`)
)

func execHelp(t *testing.T, args ...string) string {
	t.Helper()
	cmd := NewCmdRoot()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(args)
	_, err := cmd.ExecuteC()
	require.NoError(t, err, "args=%v", args)
	return buf.String()
}

func walkCommands(cmd *cobra.Command, fn func(*cobra.Command)) {
	fn(cmd)
	for _, sub := range visibleSubcommands(cmd) {
		walkCommands(sub, fn)
	}
}

func cmdArgsFor(cmd *cobra.Command, extra ...string) []string {
	key := catalogKey(cmd)
	var args []string
	if key != "" {
		args = append(args, strings.Fields(key)...)
	}
	return append(args, extra...)
}

func TestHelpRootModesAndEnv(t *testing.T) {
	// Non-TTY default (--help / -h) resolves to full
	for _, flag := range []string{"--help", "-h", "--help-full"} {
		out := execHelp(t, flag)
		assert.Contains(t, out, "NAME:")
		assert.Contains(t, out, "WORKFLOWS")
		assert.Contains(t, out, "COMMANDS")
		assert.Contains(t, out, "CONTRACT & GOTCHAS")
		assert.Contains(t, out, "Exit codes:")
		assert.False(t, ansiRe.MatchString(out), "ANSI in %s", flag)
		assert.False(t, boxDrawingRe.MatchString(out), "box-drawing in %s", flag)
	}

	// Compact mode via flag and env
	compact := execHelp(t, "--help-compact")
	assert.Contains(t, compact, compactFooter)

	t.Setenv("JIRA_HELP", "compact")
	envCompact := execHelp(t, "--help")
	assert.Contains(t, envCompact, compactFooter)

	t.Setenv("JIRA_HELP", "json")
	envJSON := execHelp(t, "--help")
	var parsed HelpJSON
	require.NoError(t, json.Unmarshal([]byte(envJSON), &parsed))
	assert.Equal(t, "root", parsed.Kind)

	t.Setenv("JIRA_HELP", "full")
	envFull := execHelp(t, "--help")
	assert.Contains(t, envFull, "WORKFLOWS")
}

func TestHelpAllCommandsContractsAndBudgets(t *testing.T) {
	rootCmd := NewCmdRoot()

	walkCommands(rootCmd, func(c *cobra.Command) {
		key := catalogKey(c)
		kind := commandKind(c)

		t.Run("cmd/"+c.CommandPath(), func(t *testing.T) {
			// Catalog completeness & safety tag validation
			if kind != "root" {
				meta, ok := commandCatalog[key]
				require.True(t, ok, "missing commandCatalog entry for %q", key)
				if kind == "leaf" {
					require.NotEmpty(t, meta.Safety, "leaf %q must declare safety tags", key)
				}
				hasReadOnly := false
				hasIdempotent := false
				for _, tag := range meta.Safety {
					assert.True(t, ValidSafetyTags[tag], "invalid safety tag %q on %q", tag, key)
					if tag == SafetyReadOnly {
						hasReadOnly = true
					}
					if tag == SafetyIdempotent {
						hasIdempotent = true
					}
				}
				assert.False(t, hasReadOnly && hasIdempotent, "%q has mutually exclusive read-only and idempotent", key)
				if kind == "leaf" && hasReadOnly {
					assert.NotEmpty(t, meta.Output, "read-only leaf %q must declare Output", key)
				}
			}

			// --help-full
			full := execHelp(t, cmdArgsFor(c, "--help-full")...)
			assert.False(t, ansiRe.MatchString(full), "ANSI in full help for %q", key)
			assert.False(t, boxDrawingRe.MatchString(full), "box-drawing in full help for %q", key)

			lines := strings.Count(full, "\n")
			chars := len(full)
			switch kind {
			case "root":
				assert.LessOrEqual(t, lines, 120, "root lines")
				assert.LessOrEqual(t, chars, 12000, "root chars")
				assertSectionOrder(t, full, []string{"NAME:", "USAGE:", "WORKFLOWS", "COMMANDS", "CONTRACT & GOTCHAS"})
				for _, sub := range visibleSubcommands(c) {
					assert.Contains(t, full, "  "+sub.Name()+" ")
					if len(visibleSubcommands(sub)) > 0 {
						assert.Contains(t, full, "  "+sub.Name()+" (group) —")
					}
				}
			case "group":
				assert.LessOrEqual(t, lines, 80, "group %q lines", key)
				assert.LessOrEqual(t, chars, 6500, "group %q chars", key)
				assertSectionOrder(t, full, []string{"NAME:", "USAGE:", "SUBCOMMANDS"})
				assert.NotContains(t, full, "EXIT CODES:")
				for _, sub := range visibleSubcommands(c) {
					assert.Contains(t, full, "  "+sub.Name()+" ")
				}
			case "leaf":
				assert.LessOrEqual(t, lines, 55, "leaf %q lines", key)
				assert.LessOrEqual(t, chars, 4500, "leaf %q chars", key)
				assertSectionOrder(t, full, []string{"NAME:", "USAGE:", "SAFETY:"})
				assertOptionalSectionOrder(t, full, []string{"NAME:", "USAGE:", "SAFETY:", "INPUT:", "OUTPUT:", "ENV:", "ARGUMENTS", "OPTIONS", "EXAMPLES:"})
				assert.NotContains(t, full, "EXIT CODES:")
				assert.NotContains(t, full, "CONSTRAINTS: none")
				for _, forbidden := range []string{"--help-full", "--help-compact", "--help-json", "--version"} {
					assert.NotContains(t, full, forbidden, "leaf %q OPTIONS should filter %s", key, forbidden)
				}
			}

			// --help-compact
			compact := execHelp(t, cmdArgsFor(c, "--help-compact")...)
			assert.Contains(t, compact, compactFooter)

			// --help-json
			jsonOut := execHelp(t, cmdArgsFor(c, "--help-json")...)
			assert.False(t, ansiRe.MatchString(jsonOut), "ANSI in json help for %q", key)
			var parsed HelpJSON
			require.NoError(t, json.Unmarshal([]byte(jsonOut), &parsed), "invalid json for %q", key)
			assert.Equal(t, c.Name(), parsed.Name)
			assert.Equal(t, kind, parsed.Kind)
			assert.Len(t, parsed.Commands, len(visibleSubcommands(c)))
		})
	})
}

func assertSectionOrder(t *testing.T, text string, sections []string) {
	t.Helper()
	prev := -1
	for _, sec := range sections {
		idx := strings.Index(text, sec)
		require.NotEqual(t, -1, idx, "missing section %q", sec)
		assert.Greater(t, idx, prev, "section %q out of order", sec)
		prev = idx
	}
}

func assertOptionalSectionOrder(t *testing.T, text string, sections []string) {
	t.Helper()
	prev := -1
	for _, sec := range sections {
		idx := strings.Index(text, "\n"+sec)
		if idx == -1 && strings.HasPrefix(text, sec) {
			idx = 0
		}
		if idx == -1 {
			continue
		}
		assert.Greater(t, idx, prev, "section %q out of order", sec)
		prev = idx
	}
}
