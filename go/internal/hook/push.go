package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
	"github.com/robusta-build/rb-compound/go/internal/trace"
)

var protectedBranches = []string{"develop", "main", "master"}

// branchFunc returns the current branch of a directory; an error or an empty name means it cannot be read.
type branchFunc func(dir string) (string, error)

type dirState struct {
	dir   string
	known bool
}

// runPushGuard refuses a push of a protected branch from a Bash or PowerShell command while an ATW run binds the worktree; the trace follows the verdict.
func runPushGuard(stdio cli.Stdio, deps Deps, ev Event) int {
	decision := pushGuard(stdio, deps, ev)
	record(deps, ev, decision)
	return 0
}

func pushGuard(stdio cli.Stdio, deps Deps, ev Event) *trace.Decision {
	command := commandField(ev.ToolInput)
	if !strings.Contains(strings.ToLower(command), "push") {
		return nil
	}
	binds, err := pushGuardBinds(deps, ev.Cwd)
	if err != nil {
		fmt.Fprintf(stdio.Err, "rbc hook: %s\n", strings.Join(strings.Fields(err.Error()), " "))
		return nil
	}
	if !binds {
		return nil
	}
	reason := pushVerdict(ev.ToolName, command, ev.Cwd, gitBranch)
	if reason == "" {
		return nil
	}
	appendRefusal(stdio, deps, ev, harness.SourceGuard, command, reason)
	enc := json.NewEncoder(stdio.Out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(outputOf("PreToolUse", Verdict{Block: true, Reason: reason}))
	return &trace.Decision{Guard: trace.Push, Reason: trace.PushRefused, Blocked: true}
}

// pushGuardBinds reads the state file of the worktree of cwd: absent, finished or pmf lets through, anything else binds.
func pushGuardBinds(deps Deps, cwd string) (bool, error) {
	if deps.Open == nil {
		return false, nil
	}
	store, err := deps.Open(cwd)
	if errors.Is(err, harness.ErrNotRepository) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	state, err := store.Read()
	if errors.Is(err, harness.ErrAbsent) {
		return false, nil
	}
	if err != nil {
		return true, nil
	}
	if state.Finished {
		return false, nil
	}
	for _, p := range state.Presets {
		if p == string(harness.PMF) {
			return false, nil
		}
	}
	return true, nil
}

// runPermissionDenied journals a refusal of the auto mode classifier and never changes the decision.
func runPermissionDenied(stdio cli.Stdio, deps Deps, ev Event) int {
	appendRefusal(stdio, deps, ev, harness.SourceClassifier, commandOf(ev.ToolInput), ev.Reason)
	return 0
}

func appendRefusal(stdio cli.Stdio, deps Deps, ev Event, source harness.RefusalSource, command, reason string) {
	if deps.Journal == nil {
		return
	}
	journal, err := deps.Journal(ev.Cwd)
	if errors.Is(err, harness.ErrNotRepository) {
		return
	}
	if err == nil {
		err = journal.Append(harness.RefusalLine{Date: nowOf(deps).UTC().Format(time.RFC3339),
			Source: source, Tool: ev.ToolName, Command: command, Reason: reason})
	}
	if err != nil {
		fmt.Fprintf(stdio.Err, "rbc hook: journal: %s\n", strings.Join(strings.Fields(err.Error()), " "))
	}
}

func commandField(input json.RawMessage) string {
	var fields struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal(input, &fields)
	return fields.Command
}

// commandOf is tool_input.command, else tool_input as compact JSON.
func commandOf(input json.RawMessage) string {
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) == nil {
		var command string
		if json.Unmarshal(fields["command"], &command) == nil && command != "" {
			return command
		}
	}
	if len(bytes.TrimSpace(input)) == 0 {
		return ""
	}
	var value any
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.UseNumber()
	if dec.Decode(&value) != nil {
		return string(input)
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(value)
	return strings.TrimRight(out.String(), "\n")
}

// gitBranch is `git -C dir symbolic-ref --quiet --short HEAD`.
func gitBranch(dir string) (string, error) {
	args := []string{"symbolic-ref", "--quiet", "--short", "HEAD"}
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	out, err := exec.Command("git", args...).Output()
	branch := strings.TrimSpace(string(out))
	if err == nil && branch == "" {
		err = errors.New("detached HEAD")
	}
	return branch, err
}

// pushVerdict is the refusal reason of a command, or empty when it passes; it reads the command, never runs it.
func pushVerdict(tool, command, cwd string, branch branchFunc) string {
	d := posix
	if tool == "PowerShell" {
		d = powershell
	}
	r := pushReader{branch: branch}
	reason, err := r.read(command, d, dirState{cwd, true}, 0)
	if err != nil {
		lower := strings.ToLower(command)
		if strings.Contains(lower, "git") && strings.Contains(lower, "push") {
			return fmt.Sprintf("push refused: the command cannot be read (%s) and contains git push.", err)
		}
		return ""
	}
	return reason
}

type pushReader struct{ branch branchFunc }

func (r *pushReader) read(text string, d dialect, cur dirState, depth int) (string, error) {
	if depth > maxNesting {
		return "", errors.New("nesting too deep")
	}
	segs, err := readCommand(text, d)
	if err != nil {
		return "", err
	}
	return r.segments(segs, d, &cur, depth)
}

func (r *pushReader) segments(segs []shellSegment, d dialect, cur *dirState, depth int) (string, error) {
	for _, s := range segs {
		for _, sub := range s.subs {
			inner := *cur
			if reason, err := r.segments(sub, d, &inner, depth); reason != "" || err != nil {
				return reason, err
			}
		}
		if reason, err := r.segment(s.words, d, cur, depth); reason != "" || err != nil {
			return reason, err
		}
	}
	return "", nil
}

// programName is the base name of a word, lower case, without `.exe`.
func programName(text string) string {
	if i := strings.LastIndexAny(text, `/\`); i >= 0 {
		text = text[i+1:]
	}
	return strings.TrimSuffix(strings.ToLower(text), ".exe")
}

var (
	posixCd      = []string{"cd", "pushd"}
	powershellCd = []string{"cd", "chdir", "sl", "set-location", "pushd", "push-location"}
	posixShells  = []string{"bash", "sh", "zsh", "dash"}
	evals        = []string{"eval", "invoke-expression", "iex"}
)

func oneOf(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (r *pushReader) segment(words []shellWord, d dialect, cur *dirState, depth int) (string, error) {
	cds := posixCd
	if d == powershell {
		cds = powershellCd
	}
	for k, w := range words {
		name := programName(w.text)
		rest := words[k+1:]
		switch {
		case k == 0 && oneOf(cds, strings.ToLower(w.text)):
			*cur = changeDir(*cur, directoryArgument(rest))
			return "", nil
		case name == "git":
			return r.git(rest, *cur)
		case oneOf(posixShells, name):
			if command, ok := optionCommand(rest); ok {
				return r.read(command, posix, *cur, depth+1)
			}
		case name == "powershell" || name == "pwsh":
			if command, ok := powershellCommand(rest); ok {
				return r.read(command, powershell, *cur, depth+1)
			}
		case oneOf(evals, name):
			return r.read(joinWords(rest), d, *cur, depth+1)
		}
	}
	return "", nil
}

func joinWords(words []shellWord) string {
	texts := make([]string, len(words))
	for i, w := range words {
		texts[i] = w.text
	}
	return strings.Join(texts, " ")
}

// optionCommand finds the command word after a single-dash option of a POSIX shell holding `c`.
func optionCommand(words []shellWord) (string, bool) {
	for i, w := range words {
		if strings.HasPrefix(w.text, "-") && !strings.HasPrefix(w.text, "--") && strings.Contains(w.text, "c") {
			if i+1 < len(words) {
				return words[i+1].text, true
			}
			return "", false
		}
	}
	return "", false
}

// powershellCommand joins the words after an option that abbreviates -Command.
func powershellCommand(words []shellWord) (string, bool) {
	for i, w := range words {
		if lower := strings.ToLower(w.text); len(lower) >= 2 && strings.HasPrefix("-command", lower) {
			return joinWords(words[i+1:]), i+1 < len(words)
		}
	}
	return "", false
}

// directoryArgument is the word `cd` goes to: alone or after -Path or -LiteralPath; none when absent.
func directoryArgument(words []shellWord) *shellWord {
	for i := 0; i < len(words); i++ {
		lower := strings.ToLower(words[i].text)
		switch {
		case lower == "-path" || lower == "-literalpath":
			if i+1 < len(words) {
				return &words[i+1]
			}
			return nil
		case strings.HasPrefix(lower, "-") && len(lower) > 1:
		default:
			return &words[i]
		}
	}
	return nil
}

func changeDir(cur dirState, arg *shellWord) dirState {
	if arg == nil || !arg.literal || arg.text == "-" || arg.text == "" {
		return dirState{}
	}
	if isAbsolute(arg.text) {
		return dirState{arg.text, true}
	}
	if !cur.known {
		return dirState{}
	}
	if cur.dir == "" {
		return dirState{arg.text, true}
	}
	return dirState{cur.dir + "/" + arg.text, true}
}

func isAbsolute(path string) bool {
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) {
		return true
	}
	if len(path) >= 3 && path[1] == ':' && (path[2] == '/' || path[2] == '\\') {
		c := path[0] | 0x20
		return c >= 'a' && c <= 'z'
	}
	return false
}

type gitOptions struct {
	dir   dirState
	risky bool
}

// git reads the global options of one git invocation and hands a push to the push reader.
func (r *pushReader) git(args []shellWord, cur dirState) (string, error) {
	opts := gitOptions{dir: cur}
	i := 0
scan:
	for ; i < len(args); i++ {
		a := args[i].text
		name, _, hasValue := strings.Cut(a, "=")
		switch {
		case a == "-C":
			if i++; i < len(args) {
				opts.dir = changeDir(opts.dir, &args[i])
			}
		case a == "-c" || name == "--config-env":
			value := ""
			if name == "--config-env" && hasValue {
				value = a[len("--config-env="):]
			} else if i++; i < len(args) {
				value = args[i].text
			}
			opts.risky = opts.risky || riskyConfig(value)
		case name == "--git-dir" || name == "--work-tree":
			opts.risky = true
			if !hasValue {
				i++
			}
		case name == "--namespace":
			if !hasValue {
				i++
			}
		case strings.HasPrefix(a, "-"):
		default:
			break scan
		}
	}
	if i >= len(args) || args[i].text != "push" || !args[i].literal {
		return "", nil
	}
	return r.push(args[i+1:], opts), nil
}

func riskyConfig(setting string) bool {
	key, _, _ := strings.Cut(strings.ToLower(setting), "=")
	return key == "push.default" || strings.HasPrefix(key, "remote.") && strings.HasSuffix(key, ".push")
}

func isProtected(branch string) bool { return oneOf(protectedBranches, branch) }

func refusedBranch(branch string) string {
	return fmt.Sprintf("push to protected branch %s refused: an ATW run is active. Push the feature branch, or stop on a motive of the stop list; another form of the same push is refused too.", branch)
}

func refusedNonLiteral(target string) string {
	return fmt.Sprintf("push refused: the target %s is not a literal branch name and may be a protected branch. Write the branch name.", target)
}

// push reads the arguments of git push and returns the refusal reason, or empty.
func (r *pushReader) push(args []shellWord, opts gitOptions) string {
	var positional []shellWord
	tags, endOptions := false, false
	for i := 0; i < len(args); i++ {
		t := args[i].text
		switch {
		case endOptions:
			positional = append(positional, args[i])
		case t == "--":
			endOptions = true
		case t == "--all" || t == "--branches" || t == "--mirror":
			return fmt.Sprintf("push refused: %s pushes every local branch, develop, main and master included.", t)
		case t == "--tags":
			tags = true
		case t == "-o" || t == "--push-option" || t == "--repo" || t == "--receive-pack" || t == "--exec":
			i++
		case strings.HasPrefix(t, "-") && len(t) > 1:
		default:
			positional = append(positional, args[i])
		}
	}
	var specs []shellWord
	if len(positional) > 1 {
		specs = positional[1:]
	}
	needCurrent, count := false, 0
	for j := 0; j < len(specs); j++ {
		s := specs[j]
		if s.literal && s.text == "tag" && j+1 < len(specs) {
			j++
			count++
			continue
		}
		if !s.literal {
			return refusedNonLiteral(s.text)
		}
		text := strings.TrimPrefix(s.text, "+")
		if strings.HasPrefix(text, "^") {
			continue
		}
		count++
		dst := text
		if at := strings.LastIndex(text, ":"); at >= 0 {
			dst = text[at+1:]
		}
		switch {
		case dst == "" || strings.Contains(dst, "*"):
			return refusedNonLiteral(s.text)
		case dst == "HEAD" || dst == "@":
			needCurrent = true
			continue
		}
		dst = strings.TrimPrefix(dst, "refs/heads/")
		if strings.HasPrefix(dst, "refs/") {
			continue
		}
		if isProtected(dst) {
			return refusedBranch(dst)
		}
	}
	if count == 0 && !tags {
		needCurrent = true
	}
	if !needCurrent {
		return ""
	}
	return r.currentBranchVerdict(opts)
}

func (r *pushReader) currentBranchVerdict(opts gitOptions) string {
	dir := opts.dir.dir
	if !opts.dir.known {
		dir = "an unknown directory"
	}
	unreadable := fmt.Sprintf("push refused: the current branch of %s cannot be read, so the target of this push is unknown.", dir)
	if opts.risky || !opts.dir.known {
		return unreadable
	}
	branch, err := r.branch(opts.dir.dir)
	if err != nil || branch == "" {
		return unreadable
	}
	if isProtected(branch) {
		return refusedBranch(branch)
	}
	return ""
}
