package bulker

import (
	"fmt"
	"io"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

const version = "0.6.0"

const usage = `bulker — the Compound bulk round trip, as a deterministic command

  bulker <target> [--json] [--dry-run]                         gather the Open Questions & Gaps into <epic>.bulk.md
  bulker resolve <target> [--json] [--dry-run] [--if-exists]   copy filled Resolutions into their sources, then rebuild the bulk
  bulker --help | --version

--if-exists (resolve only): with no bulk on disk, exit 0 and write nothing.

<target> is required and never inferred: an epic folder, an <epic>.epic.md or an
<epic>.bulk.md, relative or absolute, with either path separator.

Exit codes are the machine contract:
  0  success, a no-op run included
  1  usage error: unknown option, no target, two targets, or a target that cannot be read
  2  safety refusal: the target resolves outside the current Claude project
  3  preflight failure (resolve only) — nothing was written
  4  I/O failure during the write phase; the report lists the files already replaced`

// Command is the subcommand `bulker`; its zero value is the production command.
type Command struct {
	Cwd   string // "" reads the working directory
	Today string // "" takes the current UTC date
}

// Name returns "bulker".
func (Command) Name() string { return "bulker" }

type parsedArgs struct {
	command  string // "refresh", "resolve", "help", "version"
	target   string
	json     bool
	dryRun   bool
	ifExists bool
	err      string
}

// parseArgs: flags anywhere; a first positional other than `resolve` or `refresh` is the target of a gathering.
func parseArgs(args []string) parsedArgs {
	var p parsedArgs
	var positional []string
	for _, arg := range args {
		switch {
		case arg == "--json":
			p.json = true
		case arg == "--dry-run":
			p.dryRun = true
		case arg == "--if-exists":
			p.ifExists = true
		case arg == "--help" || arg == "-h":
			if p.command == "" {
				p.command = "help"
			}
		case arg == "--version" || arg == "-V":
			if p.command == "" {
				p.command = "version"
			}
		case strings.HasPrefix(arg, "-"):
			p.err = "unknown option " + arg
		default:
			positional = append(positional, arg)
		}
	}
	if p.command == "help" || p.command == "version" {
		return p
	}
	// `refresh` is a hidden alias of the gathering: parsed, never named back to a human.
	p.command = "refresh"
	targets := positional
	if len(positional) > 0 && positional[0] == "resolve" {
		p.command = "resolve"
		targets = positional[1:]
	} else if len(positional) > 0 && positional[0] == "refresh" {
		targets = positional[1:]
	}
	if p.ifExists && p.command != "resolve" {
		p.err = "--if-exists applies to resolve only"
		return p
	}
	invocation := "bulker"
	if p.command == "resolve" {
		invocation = "resolve"
	}
	switch {
	case len(targets) == 0 && p.command == "resolve":
		p.err = "resolve needs a target"
	case len(targets) == 0:
		p.err = "no target given"
	case len(targets) > 1:
		p.err = fmt.Sprintf("%s takes exactly one target, got %d", invocation, len(targets))
	default:
		p.target = targets[0]
	}
	return p
}

func line(w io.Writer, text string) { fmt.Fprint(w, text+"\n") }

// Run parses args, runs Gather or Resolve, prints the report, returns its exit code; it never calls os.Exit.
func (c Command) Run(args []string, stdio cli.Stdio) int {
	p := parseArgs(args)
	switch {
	case p.command == "help":
		line(stdio.Out, usage)
		return 0
	case p.command == "version":
		line(stdio.Out, version)
		return 0
	case p.err != "":
		line(stdio.Err, p.err+"\n\n"+usage)
		return 1
	}

	opts := Options{Cwd: c.Cwd, Today: c.Today, DryRun: p.dryRun, IfExists: p.ifExists}
	var report Report
	if p.command == "resolve" {
		report = Resolve(p.target, opts)
	} else {
		report = Gather(p.target, opts)
	}
	if p.json {
		fmt.Fprint(stdio.Out, jsonReport(report))
	} else {
		line(stdio.Out, renderReport(report, p.dryRun))
		if report.ExitCode != 0 {
			line(stdio.Err, strings.Join(report.Warnings, "\n"))
		}
	}
	return report.ExitCode
}
