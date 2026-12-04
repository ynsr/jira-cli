package root

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const compactFooter = "Tip: pass --help-full (or pipe) for full agent/man-page reference."

var filteredHelpFlags = map[string]bool{
	"help":         true,
	"help-full":    true,
	"help-compact": true,
	"help-json":    true,
	"compact":      true,
	"concise":      true,
	"version":      true,
	"verbose":      true,
	"quiet":        true,
	"config":       true,
	"project":      true,
	"debug":        true,
	"no-color":     true,
}

// HelpJSON is the structured JSON representation emitted by --help-json.
type HelpJSON struct {
	Name        string            `json:"name"`
	FullName    string            `json:"full_name"`
	Kind        string            `json:"kind"`
	Short       string            `json:"short"`
	Usage       string            `json:"usage"`
	Aliases     []string          `json:"aliases,omitempty"`
	Safety      []string          `json:"safety,omitempty"`
	Constraints string            `json:"constraints,omitempty"`
	Input       string            `json:"input,omitempty"`
	Output      string            `json:"output,omitempty"`
	Env         []string          `json:"env,omitempty"`
	Workflows   []string          `json:"workflows,omitempty"`
	Commands    []HelpCommandJSON `json:"commands,omitempty"`
	Arguments   []HelpArgJSON     `json:"arguments,omitempty"`
	Options     []HelpOptionJSON  `json:"options,omitempty"`
	Examples    []string          `json:"examples,omitempty"`
	ExitCodes   string            `json:"exit_codes,omitempty"`
}

// HelpCommandJSON describes a direct child command in --help-json.
type HelpCommandJSON struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Short       string   `json:"short"`
	Safety      []string `json:"safety,omitempty"`
	Subcommands []string `json:"subcommands,omitempty"`
}

// HelpArgJSON describes a positional argument in --help-json.
type HelpArgJSON struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// HelpOptionJSON describes a command option in --help-json.
type HelpOptionJSON struct {
	Name        string `json:"name"`
	Shorthand   string `json:"shorthand,omitempty"`
	Type        string `json:"type"`
	Default     string `json:"default,omitempty"`
	Description string `json:"description"`
}

func wrapHelpFlags(cmd *cobra.Command) {
	origArgs := cmd.Args
	if origArgs != nil {
		cmd.Args = func(c *cobra.Command, args []string) error {
			if isHelpFlagSet(c) {
				return nil
			}
			return origArgs(c, args)
		}
	}

	origRun := cmd.Run
	origRunE := cmd.RunE
	cmd.Run = nil
	cmd.RunE = func(c *cobra.Command, args []string) error {
		if f := c.Flags().Lookup("help-json"); f != nil && f.Value.String() == "true" {
			renderHelpJSON(c)
			return nil
		}
		if f := c.Flags().Lookup("help-full"); f != nil && f.Value.String() == "true" {
			renderHelpFull(c)
			return nil
		}
		if f := c.Flags().Lookup("help-compact"); f != nil && f.Value.String() == "true" {
			renderHelpCompact(c)
			return nil
		}
		if origRunE != nil {
			return origRunE(c, args)
		}
		if origRun != nil {
			origRun(c, args)
			return nil
		}
		return c.Help()
	}

	for _, sub := range cmd.Commands() {
		wrapHelpFlags(sub)
	}
}

func helpFunc(cmd *cobra.Command, _ []string) {
	switch resolveHelpMode(cmd) {
	case "json":
		renderHelpJSON(cmd)
	case "compact":
		renderHelpCompact(cmd)
	default:
		renderHelpFull(cmd)
	}
}

func isHelpFlagSet(cmd *cobra.Command) bool {
	for _, name := range []string{"help-full", "help-compact", "help-json"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Value.String() == "true" {
			return true
		}
	}
	return false
}

func resolveHelpMode(cmd *cobra.Command) string {
	if f := cmd.Flags().Lookup("help-json"); f != nil && f.Value.String() == "true" {
		return "json"
	}
	if f := cmd.Flags().Lookup("help-full"); f != nil && f.Value.String() == "true" {
		return "full"
	}
	for _, name := range []string{"help-compact", "compact", "concise"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Value.String() == "true" {
			return "compact"
		}
	}

	for _, envName := range []string{"JIRA_HELP", "CLI_HELP_MODE"} {
		if v := strings.ToLower(strings.TrimSpace(os.Getenv(envName))); v != "" {
			switch v {
			case "full", "compact", "json":
				return v
			}
		}
	}

	if isTTY(cmd.OutOrStdout()) {
		return "compact"
	}
	return "full"
}

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fd := f.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

func colorEnabled(cmd *cobra.Command) bool {
	if !isTTY(cmd.OutOrStdout()) {
		return false
	}
	if os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	if f := cmd.Flags().Lookup("no-color"); f != nil && f.Value.String() == "true" {
		return false
	}
	return true
}

func catalogKey(cmd *cobra.Command) string {
	path := cmd.CommandPath()
	rootName := cmd.Root().Name()
	if path == rootName {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(path, rootName+" "))
}

func commandKind(cmd *cobra.Command) string {
	if !cmd.HasParent() {
		return "root"
	}
	if len(visibleSubcommands(cmd)) > 0 {
		return "group"
	}
	return "leaf"
}

func visibleSubcommands(cmd *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, c := range cmd.Commands() {
		if c.Hidden || c.Name() == "help" || c.Name() == "completion" && c.Hidden {
			continue
		}
		if c.Short == "" {
			continue
		}
		out = append(out, c)
	}
	return out
}

func renderHelpFull(cmd *cobra.Command) {
	out := cmd.OutOrStdout()
	switch commandKind(cmd) {
	case "root":
		renderRootFull(out, cmd)
	case "group":
		renderGroupFull(out, cmd)
	default:
		renderLeafFull(out, cmd)
	}
}

func renderRootFull(out io.Writer, cmd *cobra.Command) {
	_, _ = fmt.Fprintf(out, "NAME: %s — %s\n", cmd.Name(), cmd.Short)
	_, _ = fmt.Fprintf(out, "USAGE: %s [OPTIONS] <command> <subcommand> [ARGS]\n\n", cmd.Name())

	_, _ = fmt.Fprintln(out, "WORKFLOWS")
	for _, wf := range rootWorkflows {
		_, _ = fmt.Fprintf(out, "  %s\n", wf)
	}
	_, _ = fmt.Fprintln(out)

	_, _ = fmt.Fprintln(out, "COMMANDS")
	for _, sub := range visibleSubcommands(cmd) {
		writeCommandBlock(out, sub)
	}
	_, _ = fmt.Fprintln(out)

	_, _ = fmt.Fprintln(out, "CONTRACT & GOTCHAS")
	for _, line := range rootContractGotchas {
		_, _ = fmt.Fprintf(out, "  %s\n", line)
	}
}

func renderGroupFull(out io.Writer, cmd *cobra.Command) {
	meta := commandCatalog[catalogKey(cmd)]

	_, _ = fmt.Fprintf(out, "NAME: %s — %s\n", cmd.CommandPath(), cmd.Short)
	_, _ = fmt.Fprintf(out, "USAGE: %s\n", cmd.UseLine())
	if len(meta.Safety) > 0 {
		writeSafetyLine(out, meta)
	}
	_, _ = fmt.Fprintln(out)

	_, _ = fmt.Fprintln(out, "SUBCOMMANDS")
	for _, sub := range visibleSubcommands(cmd) {
		writeCommandBlock(out, sub)
	}

	if meta.ExtraExitCodes != "" {
		_, _ = fmt.Fprintf(out, "\nEXIT CODES: (see root; + %s)\n", meta.ExtraExitCodes)
	}
}

func renderLeafFull(out io.Writer, cmd *cobra.Command) {
	meta := commandCatalog[catalogKey(cmd)]

	_, _ = fmt.Fprintf(out, "NAME: %s — %s\n", cmd.CommandPath(), cmd.Short)
	_, _ = fmt.Fprintf(out, "USAGE: %s\n", cmd.UseLine())
	if len(meta.Safety) > 0 {
		writeSafetyLine(out, meta)
	}
	if meta.Input != "" {
		_, _ = fmt.Fprintf(out, "INPUT: %s\n", meta.Input)
	}
	if meta.Output != "" {
		_, _ = fmt.Fprintf(out, "OUTPUT: %s\n", meta.Output)
	}
	if len(meta.Env) > 0 {
		_, _ = fmt.Fprintf(out, "ENV: %s (precedence: flag > env > default)\n", strings.Join(meta.Env, ", "))
	}

	argsList := parseArgsAnnotation(cmd)
	if len(argsList) > 0 {
		_, _ = fmt.Fprintln(out, "ARGUMENTS")
		for _, a := range argsList {
			_, _ = fmt.Fprintf(out, "  %-20s %s\n", a.Name, a.Description)
		}
	}

	opts := collectOptions(cmd)
	if len(opts) > 0 {
		_, _ = fmt.Fprintln(out, "OPTIONS")
		for _, o := range opts {
			_, _ = fmt.Fprintf(out, "  %s\n", formatOptionLine(o))
		}
	}

	if len(meta.Examples) > 0 {
		_, _ = fmt.Fprintln(out, "EXAMPLES:")
		for _, ex := range meta.Examples {
			_, _ = fmt.Fprintf(out, "  %s\n", ex)
		}
	}

	if meta.ExtraExitCodes != "" {
		_, _ = fmt.Fprintf(out, "EXIT CODES: (see root; + %s)\n", meta.ExtraExitCodes)
	}
}

func writeSafetyLine(out io.Writer, meta CommandMeta) {
	line := fmt.Sprintf("SAFETY: [%s]", strings.Join(meta.Safety, ", "))
	if meta.Constraints != "" && meta.Constraints != "none" {
		line += " | CONSTRAINTS: " + meta.Constraints
	}
	_, _ = fmt.Fprintln(out, line)
}

func writeCommandBlock(out io.Writer, sub *cobra.Command) {
	key := catalogKey(sub)
	meta := commandCatalog[key]
	children := visibleSubcommands(sub)

	if len(children) > 0 {
		var childNames []string
		for _, c := range children {
			childNames = append(childNames, c.Name())
		}
		_, _ = fmt.Fprintf(out, "  %s (group) — %s\n", sub.Name(), sub.Short)
		detail := "subs: " + strings.Join(childNames, ", ")
		if meta.Flow != "" {
			detail += " | flow: " + meta.Flow
		}
		_, _ = fmt.Fprintf(out, "    %s\n", detail)
		return
	}

	safety := strings.Join(meta.Safety, ", ")
	if safety != "" {
		_, _ = fmt.Fprintf(out, "  %s [%s] — %s\n", sub.Name(), safety, sub.Short)
	} else {
		_, _ = fmt.Fprintf(out, "  %s — %s\n", sub.Name(), sub.Short)
	}

	var parts []string
	if meta.Required != "" {
		parts = append(parts, "req: "+meta.Required)
	}
	if meta.FlagsHint != "" {
		parts = append(parts, "flags: "+meta.FlagsHint)
	}
	if meta.Note != "" {
		parts = append(parts, "note: "+meta.Note)
	}
	if len(parts) > 0 {
		_, _ = fmt.Fprintf(out, "    %s\n", strings.Join(parts, " | "))
	}
	if len(meta.Examples) > 0 {
		limit := len(meta.Examples)
		if limit > 2 {
			limit = 2
		}
		_, _ = fmt.Fprintf(out, "    ex: %s\n", strings.Join(meta.Examples[:limit], " ; "))
	}
}

func renderHelpCompact(cmd *cobra.Command) {
	out := cmd.OutOrStdout()
	bold := colorEnabled(cmd)
	hdr := func(title string) {
		if bold {
			_, _ = fmt.Fprintf(out, "\033[1m%s\033[0m\n", title)
		} else {
			_, _ = fmt.Fprintln(out, title)
		}
	}

	_, _ = fmt.Fprintf(out, "%s — %s\n\n", cmd.CommandPath(), cmd.Short)

	hdr("USAGE")
	_, _ = fmt.Fprintf(out, "  %s\n\n", cmd.UseLine())

	subs := visibleSubcommands(cmd)
	if len(subs) > 0 {
		if !cmd.HasParent() {
			hdr("COMMANDS")
		} else {
			hdr("SUBCOMMANDS")
		}
		for _, s := range subs {
			_, _ = fmt.Fprintf(out, "  %-14s %s\n", s.Name(), s.Short)
		}
		_, _ = fmt.Fprintln(out)
	}

	opts := collectOptions(cmd)
	if len(opts) > 0 {
		hdr("OPTIONS")
		for _, o := range opts {
			_, _ = fmt.Fprintf(out, "  %s\n", formatOptionLine(o))
		}
		_, _ = fmt.Fprintln(out)
	}

	_, _ = fmt.Fprintln(out, compactFooter)
}

func renderHelpJSON(cmd *cobra.Command) {
	key := catalogKey(cmd)
	meta := commandCatalog[key]
	kind := commandKind(cmd)

	payload := HelpJSON{
		Name:        cmd.Name(),
		FullName:    cmd.CommandPath(),
		Kind:        kind,
		Short:       cmd.Short,
		Usage:       cmd.UseLine(),
		Aliases:     cmd.Aliases,
		Safety:      meta.Safety,
		Constraints: meta.Constraints,
		Input:       meta.Input,
		Output:      meta.Output,
		Env:         meta.Env,
		Arguments:   parseArgsAnnotation(cmd),
		Options:     collectOptions(cmd),
		Examples:    meta.Examples,
	}

	if kind == "root" {
		payload.Workflows = rootWorkflows
		payload.ExitCodes = rootContractGotchas[len(rootContractGotchas)-1]
	} else if meta.ExtraExitCodes != "" {
		payload.ExitCodes = meta.ExtraExitCodes
	}

	for _, sub := range visibleSubcommands(cmd) {
		subMeta := commandCatalog[catalogKey(sub)]
		var subNames []string
		for _, c := range visibleSubcommands(sub) {
			subNames = append(subNames, c.Name())
		}
		payload.Commands = append(payload.Commands, HelpCommandJSON{
			Name:        sub.Name(),
			Kind:        commandKind(sub),
			Short:       sub.Short,
			Safety:      subMeta.Safety,
			Subcommands: subNames,
		})
	}

	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

func parseArgsAnnotation(cmd *cobra.Command) []HelpArgJSON {
	raw, ok := cmd.Annotations["help:args"]
	if !ok || strings.TrimSpace(raw) == "" {
		return nil
	}
	var args []HelpArgJSON
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		name := strings.TrimSpace(parts[0])
		desc := ""
		if len(parts) > 1 {
			desc = strings.TrimSpace(parts[1])
		}
		args = append(args, HelpArgJSON{Name: name, Description: desc})
	}
	return args
}

func collectOptions(cmd *cobra.Command) []HelpOptionJSON {
	var opts []HelpOptionJSON
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || filteredHelpFlags[f.Name] {
			return
		}
		desc := strings.SplitN(strings.TrimSpace(f.Usage), "\n", 2)[0]
		opts = append(opts, HelpOptionJSON{
			Name:        f.Name,
			Shorthand:   f.Shorthand,
			Type:        f.Value.Type(),
			Default:     f.DefValue,
			Description: desc,
		})
	})
	return opts
}

func formatOptionLine(o HelpOptionJSON) string {
	var flagPart string
	if o.Shorthand != "" {
		flagPart = fmt.Sprintf("-%s, --%s", o.Shorthand, o.Name)
	} else {
		flagPart = fmt.Sprintf("    --%s", o.Name)
	}
	if o.Type != "bool" {
		flagPart += " " + o.Type
	}
	return fmt.Sprintf("%-28s %s", flagPart, o.Description)
}
