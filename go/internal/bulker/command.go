package bulker

import (
	"fmt"
	"io"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

const version = "0.7.0"

const usage = `bulker — the Compound bulk round trip, as a deterministic command

  bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]   gather the Open Questions & Gaps into the forms named
  bulker show <target>                                                       print the YAML bulk on stdout and the JSON report on stderr
  bulker resolve <target> [--json] [--dry-run] [--if-exists]                 copy filled Answers into their sources, then rebuild each form on disk
  bulker convert <bulk file> --to yaml|md [--json] [--dry-run]               write the other form of a bulk file
  bulker --help | --version

A gathering names its form: --yaml writes <epic>.bulk.yaml, --markdown writes
<epic>.bulk.md, both flags write both; --if-exists alone names none and rewrites
the forms on disk only. Every run but show also rewrites each form on disk, after
reading the Answers of each.

--if-exists (a gathering or resolve): with no form on disk, exit 0 and write nothing.

show takes no option, reads the sources alone, never a form on disk, and writes no
file. With exit 0, stdout holds the YAML bulk and stderr the JSON report. With any
other code, stderr gives the cause and stdout is empty, or maybe truncated with 4.
To gather a folder named show, write ./show: bulker ./show --yaml.

<target> is required and never inferred: an epic folder, an <epic>.epic.md, an
<epic>.bulk.md or an <epic>.bulk.yaml, relative or absolute, with either path
separator. <bulk file> is an <epic>.bulk.md or an <epic>.bulk.yaml on disk.

Exit codes are the machine contract:
  0  success, a no-op run included
  1  usage error: unknown option, option given to show, no target, two targets, no form, or a target
     that cannot be read; or a gathering or a conversion refused — nothing was written
  2  safety refusal: the target resolves outside the current Claude project
  3  preflight failure (resolve only) — nothing was written
  4  I/O failure during the write phase; the report lists the files already replaced;
     or show failed to write the bulk to stdout — no report`

// Command is the subcommand `bulker`; its zero value is the production command.
type Command struct {
	Cwd     string // "" reads the working directory
	Today   string // "" takes the current UTC date
	Version string // "" takes rbcversion.Current()
}

// Name returns "bulker".
func (Command) Name() string { return "bulker" }

type parsedArgs struct {
	command  string // "refresh", "show", "resolve", "convert", "help", "version"
	option   string // the first option of the call, as written
	target   string
	forms    []Form
	to       string
	hasTo    bool
	json     bool
	dryRun   bool
	ifExists bool
	err      string
}

// scanArgs reads the flags anywhere and keeps the positionals in order; `--to` takes the next argument, or its value after `=`.
func scanArgs(args []string) (p parsedArgs, positional []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if p.option == "" && strings.HasPrefix(arg, "-") {
			p.option = arg
		}
		switch {
		case arg == "--json":
			p.json = true
		case arg == "--dry-run":
			p.dryRun = true
		case arg == "--if-exists":
			p.ifExists = true
		case arg == "--yaml":
			p.forms = append(p.forms, FormYAML)
		case arg == "--markdown":
			p.forms = append(p.forms, FormMarkdown)
		case arg == "--to" && i+1 < len(args):
			p.to, p.hasTo = args[i+1], true
			i++
		case strings.HasPrefix(arg, "--to="):
			p.to, p.hasTo = strings.TrimPrefix(arg, "--to="), true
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
	return p, positional
}

func showArgs(option string, targets []string) parsedArgs {
	p := parsedArgs{command: "show"}
	switch {
	case option != "":
		p.err = "show takes no option, got " + option
	case len(targets) == 0:
		p.err = "show needs a target"
	case len(targets) > 1:
		p.err = fmt.Sprintf("show takes exactly one target, got %d", len(targets))
	default:
		p.target = targets[0]
	}
	return p
}

// parseArgs: a first positional other than `show`, `resolve`, `convert` or `refresh` is the target of a gathering.
func parseArgs(args []string) parsedArgs {
	p, positional := scanArgs(args)
	if len(positional) > 0 && positional[0] == "show" {
		return showArgs(p.option, positional[1:])
	}
	if p.command == "help" || p.command == "version" || p.err != "" {
		return p
	}
	// `refresh` is a hidden alias of the gathering: parsed, never named back to a human.
	p.command = "refresh"
	targets := positional
	if len(positional) > 0 && (positional[0] == "resolve" || positional[0] == "convert" || positional[0] == "refresh") {
		p.command = positional[0]
		targets = positional[1:]
	}
	if p.err = flagError(p); p.err != "" {
		return p
	}
	switch {
	case len(targets) == 0:
		p.err = map[string]string{"refresh": "no target given", "resolve": "resolve needs a target", "convert": "convert needs a bulk file"}[p.command]
	case len(targets) > 1:
		p.err = fmt.Sprintf("%s takes exactly one %s, got %d", invocationName(p.command), targetName(p.command), len(targets))
	default:
		p.target = targets[0]
		p.err = formError(p)
	}
	return p
}

func invocationName(command string) string {
	if command == "refresh" {
		return "bulker"
	}
	return command
}

func targetName(command string) string {
	if command == "convert" {
		return "bulk file"
	}
	return "target"
}

// flagError is a flag given to a command it does not apply to.
func flagError(p parsedArgs) string {
	switch {
	case p.ifExists && p.command == "convert":
		return "--if-exists applies to a gathering or resolve only"
	case len(p.forms) > 0 && p.command != "refresh":
		return "--yaml and --markdown apply to a gathering only"
	case p.hasTo && p.command != "convert":
		return "--to applies to convert only"
	}
	return ""
}

// formError checks the forms once the target is known: a gathering names one or `--if-exists`, a conversion turns a bulk file into the other.
func formError(p parsedArgs) string {
	switch p.command {
	case "refresh":
		if len(p.forms) == 0 && !p.ifExists {
			return noFormMessage
		}
	case "convert":
		if !p.hasTo {
			return "convert needs --to yaml or --to md"
		}
		return convertRefusal(p.target, p.toForm())
	}
	return ""
}

// toForm is the form `--to` names, its raw value when it names none.
func (p parsedArgs) toForm() Form {
	if form, ok := formsByFlag[p.to]; ok {
		return form
	}
	return Form(p.to)
}

func line(w io.Writer, text string) { fmt.Fprint(w, text+"\n") }

// Run parses args, runs a gathering, `show`, a resolve or a conversion, prints its outputs, returns its exit code; it never calls os.Exit.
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

	opts := Options{Cwd: c.Cwd, Today: c.Today, Version: c.Version, DryRun: p.dryRun, IfExists: p.ifExists}
	if p.command == "show" {
		return printShown(p.target, opts, stdio)
	}
	var report Report
	switch p.command {
	case "resolve":
		report = Resolve(p.target, opts)
	case "convert":
		report = Convert(p.target, p.toForm(), opts)
	default:
		report = Gather(p.target, p.forms, opts)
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
