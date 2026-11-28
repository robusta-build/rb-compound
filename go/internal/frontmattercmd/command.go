// Package frontmattercmd — the subcommand `frontmatter`: migrates and checks the documents of a Claude project.
//
// Design: features/frontmatter/frontmatter-migrate/frontmatter-migrate.design.md
// Requirements: R-FRONTMIGRATE-61, R-FRONTMIGRATE-62, R-FRONTMIGRATE-63, R-FRONTMIGRATE-64, R-FRONTMIGRATE-65, R-FRONTMIGRATE-66, R-FRONTMIGRATE-67, R-FRONTMIGRATE-68
package frontmattercmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

const usage = "usage: rb-compound frontmatter migrate <target> [--dry-run] [--json]\n       rb-compound frontmatter check <target> [--json]\n"

// Command is the subcommand `frontmatter`. Dir is where the project search starts; the working directory when "".
type Command struct {
	Dir string
}

func (Command) Name() string { return "frontmatter" }

type options struct {
	command string
	target  string
	dryRun  bool
	asJSON  bool
}

func parseArgs(args []string) (options, error) {
	var o options
	if len(args) == 0 {
		return o, errors.New("no command")
	}
	o.command = args[0]
	if o.command != "migrate" && o.command != "check" {
		return o, fmt.Errorf("unknown command %q", o.command)
	}
	for _, a := range args[1:] {
		switch {
		case a == "--json":
			o.asJSON = true
		case a == "--dry-run" && o.command == "migrate":
			o.dryRun = true
		case strings.HasPrefix(a, "-"):
			return o, fmt.Errorf("unknown flag %q", a)
		case o.target != "":
			return o, errors.New("a second target")
		default:
			o.target = a
		}
	}
	if o.target == "" {
		return o, errors.New("no target")
	}
	return o, nil
}

// Run runs `migrate` or `check`; exit 1 usage, 2 outside the Claude project, 3 findings or conflicts, 4 write failure.
func (c Command) Run(args []string, stdio cli.Stdio) int {
	opts, err := parseArgs(args)
	if err != nil {
		return usageError(stdio.Err, err.Error())
	}
	scope, code := c.resolve(opts.target, stdio.Err)
	if code != 0 {
		return code
	}
	docs, err := walk(scope)
	if err != nil {
		fmt.Fprintf(stdio.Err, "rb-compound frontmatter: %v\n", err)
		return 4
	}
	if opts.command == "check" {
		return runCheck(docs, opts, stdio)
	}
	return runMigrate(docs, opts, stdio)
}

func usageError(w io.Writer, message string) int {
	fmt.Fprintf(w, "rb-compound frontmatter: %s\n%s", message, usage)
	return 1
}

type scope struct {
	root, target string
}

// resolve finds the project root and the target; code 1 for an unusable target, 2 for one outside the project.
func (c Command) resolve(target string, errOut io.Writer) (scope, int) {
	base := c.Dir
	if base == "" {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(errOut, "rb-compound frontmatter: %v\n", err)
			return scope{}, 2
		}
		base = wd
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(base, target)
	}
	info, err := os.Stat(target)
	if err != nil {
		return scope{}, usageError(errOut, "target does not exist: "+target)
	}
	if !info.IsDir() {
		return scope{}, usageError(errOut, "target is not a directory: "+target)
	}
	realTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		return scope{}, usageError(errOut, err.Error())
	}
	realBase, err := filepath.EvalSymlinks(base)
	root := ""
	if err == nil {
		root = findRoot(realBase)
	}
	if root == "" {
		fmt.Fprintf(errOut, "rb-compound frontmatter: no Claude project (CLAUDE.md or .claude) above %s\n", base)
		return scope{}, 2
	}
	if !within(root, realTarget) {
		fmt.Fprintf(errOut, "rb-compound frontmatter: %s is outside the Claude project %s\n", target, root)
		return scope{}, 2
	}
	return scope{root: root, target: realTarget}, 0
}

// findRoot is the nearest ancestor of dir holding CLAUDE.md or .claude; "" when none.
func findRoot(dir string) string {
	for {
		for _, marker := range []string{"CLAUDE.md", ".claude"} {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func within(root, path string) bool {
	if runtime.GOOS == "windows" {
		root, path = strings.ToLower(root), strings.ToLower(path)
	}
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func printJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}
