package hook

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/audit"
)

var assignmentRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// shellLines reads a command with the shell reader and gives one line per git or bulker segment; it runs nothing.
func shellLines(command string, d dialect, cwd string, base audit.Line) []audit.Line {
	segs, err := readCommand(command, d)
	if err != nil {
		return nil
	}
	cur := dirState{cwd, true}
	return (&auditReader{base: base, cwd: cwd}).segments(segs, d, &cur, 0)
}

type auditReader struct {
	base audit.Line
	cwd  string
}

func (r *auditReader) segments(segs []shellSegment, d dialect, cur *dirState, depth int) []audit.Line {
	var out []audit.Line
	for _, s := range segs {
		for _, sub := range s.subs {
			inner := *cur
			out = append(out, r.segments(sub, d, &inner, depth)...)
		}
		out = append(out, r.segment(s.words, d, cur, depth)...)
	}
	return out
}

func (r *auditReader) segment(words []shellWord, d dialect, cur *dirState, depth int) []audit.Line {
	for len(words) > 0 && (assignmentRe.MatchString(words[0].text) || programName(words[0].text) == "rtk") {
		words = words[1:]
	}
	if len(words) == 0 {
		return nil
	}
	cds := posixCd
	if d == powershell {
		cds = powershellCd
	}
	name, rest := programName(words[0].text), words[1:]
	switch {
	case oneOf(cds, strings.ToLower(words[0].text)):
		*cur = changeDir(*cur, directoryArgument(rest))
	case name == "git":
		return r.git(rest, *cur)
	case name == "gh" && positionals(rest, 2) == "pr create", name == "glab" && positionals(rest, 2) == "mr create":
		return r.line(audit.KindGit, "pr", "", *cur, rest)
	case name == "rbc":
		return r.bulker(rest, *cur)
	case oneOf(posixShells, name) && depth < maxNesting:
		if command, ok := optionCommand(rest); ok {
			return r.nested(command, posix, *cur, depth)
		}
	case (name == "powershell" || name == "pwsh") && depth < maxNesting:
		if command, ok := powershellCommand(rest); ok {
			return r.nested(command, powershell, *cur, depth)
		}
	}
	return nil
}

func (r *auditReader) nested(command string, d dialect, cur dirState, depth int) []audit.Line {
	segs, err := readCommand(command, d)
	if err != nil {
		return nil
	}
	return r.segments(segs, d, &cur, depth+1)
}

// positionals joins the first n words that are not options.
func positionals(words []shellWord, n int) string {
	var out []string
	for _, w := range words {
		if !strings.HasPrefix(w.text, "-") {
			if out = append(out, w.text); len(out) == n {
				break
			}
		}
	}
	return strings.Join(out, " ")
}

func hasFlag(words []shellWord, flags ...string) bool {
	for _, w := range words {
		if oneOf(flags, w.text) {
			return true
		}
	}
	return false
}

// dirOf is the directory the segment runs in: the one a cd or -C set when known, else the event cwd.
func (r *auditReader) dirOf(cur dirState) string {
	if cur.known && cur.dir != "" {
		return cur.dir
	}
	return r.cwd
}

func (r *auditReader) line(kind audit.Kind, agent, target string, cur dirState, args []shellWord) []audit.Line {
	if hasFlag(args, "--dry-run") {
		return nil
	}
	l := r.base
	l.Kind, l.Agent, l.Target, l.Feature = kind, ptr(agent), nilIfEmpty(target), nil
	l.Project = findProject(r.dirOf(cur))
	return []audit.Line{l}
}

func (r *auditReader) git(args []shellWord, cur dirState) []audit.Line {
	i := 0
scan:
	for ; i < len(args); i++ {
		a := args[i].text
		name, _, hasValue := strings.Cut(a, "=")
		switch {
		case a == "-C":
			if i++; i < len(args) {
				cur = changeDir(cur, &args[i])
			}
		case a == "-c" || name == "--config-env" && !hasValue || name == "--namespace" && !hasValue:
			i++
		case name == "--git-dir" || name == "--work-tree":
			if !hasValue {
				i++
			}
		case strings.HasPrefix(a, "-"):
		default:
			break scan
		}
	}
	if i >= len(args) {
		return nil
	}
	sub, rest := args[i].text, args[i+1:]
	switch sub {
	case "commit":
		return r.line(audit.KindGit, "commit", "", cur, rest)
	case "push":
		if hasFlag(rest, "-n") {
			return nil
		}
		return r.line(audit.KindGit, "push", "", cur, rest)
	case "merge":
		if hasFlag(rest, "--abort", "--quit") {
			return nil
		}
		return r.line(audit.KindGit, "merge", "", cur, rest)
	case "worktree":
		switch positionals(rest, 1) {
		case "add":
			return r.line(audit.KindGit, "worktree-add", "", cur, rest)
		case "remove":
			return r.line(audit.KindGit, "worktree-remove", "", cur, rest)
		}
	}
	return nil
}

func (r *auditReader) bulker(args []shellWord, cur dirState) []audit.Line {
	if len(args) == 0 || args[0].text != "bulker" {
		return nil
	}
	rest := args[1:]
	if hasFlag(rest, "--dry-run", "--help", "-h", "--version") {
		return nil
	}
	var pos []string
	for _, w := range rest {
		if !strings.HasPrefix(w.text, "-") {
			pos = append(pos, w.text)
		}
	}
	mode := "gather"
	if len(pos) > 0 && (pos[0] == "resolve" || pos[0] == "refresh") {
		if pos[0] == "resolve" {
			mode = "resolve"
		}
		pos = pos[1:]
	}
	if len(pos) == 0 {
		return nil
	}
	target := filepath.ToSlash(pos[0])
	if strings.HasSuffix(target, ".epic.md") || strings.HasSuffix(target, ".bulk.md") {
		if slash := strings.LastIndex(target, "/"); slash >= 0 {
			target = target[:slash+1]
		} else if abs, err := filepath.Abs(r.dirOf(cur)); err == nil {
			target = filepath.ToSlash(abs)
		}
	}
	target = strings.Trim(target, "/")
	target = target[strings.LastIndex(target, "/")+1:]
	if target == "" || target == "." {
		return nil
	}
	return r.line(audit.KindBulker, mode, target, cur, nil)
}
