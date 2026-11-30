package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type GateCheck string

const (
	GateCI       GateCheck = "ci"
	GateRegistry GateCheck = "registry"
	GateFix      GateCheck = "fix"
)

type GateResult string

const (
	GatePass    GateResult = "pass"
	GateFail    GateResult = "fail"
	GatePending GateResult = "pending"
)

type GateLine struct {
	Check  GateCheck
	Reason string
	Detail string
}

type Gate struct {
	Result GateResult
	Lines  []GateLine // in check order; empty for GatePass
}

type GateInput struct {
	Dir  string        // any directory of the worktree
	Epic string        // epic file path; empty: the epic of the branch
	CI   CIReader      // nil: the reader of DetectForge(Dir)
	Wait time.Duration // 0: one evaluation
}

const (
	gateInterval = 30 * time.Second
	registerFile = "decisions-and-questions.md"
)

// gateSleep is replaced by the tests.
var gateSleep = time.Sleep

// String is the line `<check>: <reason>[ <detail>]`, on one line.
func (l GateLine) String() string {
	line := string(l.Check) + ": " + l.Reason
	if l.Detail != "" {
		line += " " + l.Detail
	}
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(line)
}

// CheckGate evaluates ci, registry then fix on HEAD; writes nothing, keeps nothing.
func CheckGate(in GateInput) (Gate, error) {
	for elapsed := time.Duration(0); ; elapsed += gateInterval {
		gate, err := evaluateGate(in)
		if err != nil || !gateWaits(gate) || elapsed+gateInterval > in.Wait {
			return gate, err
		}
		gateSleep(gateInterval)
	}
}

func gateWaits(g Gate) bool {
	if g.Result == GatePending {
		return true
	}
	rest := withoutFix(g.Lines)
	return len(rest) == 1 && rest[0].Check == GateCI && (rest[0].Reason == "no run for" || rest[0].Reason == "pending")
}

func withoutFix(lines []GateLine) []GateLine {
	var rest []GateLine
	for _, l := range lines {
		if l.Check != GateFix {
			rest = append(rest, l)
		}
	}
	return rest
}

func evaluateGate(in GateInput) (Gate, error) {
	top, head, err := headOfWorktree(in.Dir)
	if err != nil {
		return Gate{}, err
	}
	epicFile, _, err := resolveEpic(in.Dir, in.Epic, top)
	if err != nil {
		return Gate{}, err
	}
	var lines []GateLine
	lines = append(lines, ciLines(in.CI, top, head)...)
	registry, err := registryLines(filepath.Join(filepath.Dir(epicFile), registerFile))
	if err != nil {
		return Gate{}, err
	}
	fix, err := fixLines(filepath.Join(filepath.Dir(epicFile), strings.TrimSuffix(filepath.Base(epicFile), ".epic.md")+fixSuffix))
	if err != nil {
		return Gate{}, err
	}
	return gateOf(append(append(lines, registry...), fix...)), nil
}

func gateOf(lines []GateLine) Gate {
	switch {
	case len(lines) == 0:
		return Gate{Result: GatePass}
	case len(lines) == 1 && lines[0].Check == GateCI && lines[0].Reason == "pending":
		return Gate{Result: GatePending, Lines: lines}
	}
	return Gate{Result: GateFail, Lines: lines}
}

func fixLines(file string) ([]GateLine, error) {
	keys, err := openFixKeys(file)
	if err != nil || len(keys) == 0 {
		return nil, err
	}
	return []GateLine{{GateFix, "open", strings.Join(keys, "; ")}}, nil
}

func ciLines(reader CIReader, top, head string) []GateLine {
	unreadable := func(detail string) []GateLine { return []GateLine{{GateCI, "unreadable", detail}} }
	branch, err := runGit(top, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil || branch == "" {
		return unreadable("detached HEAD")
	}
	if reader == nil {
		kind, err := DetectForge(top)
		if err != nil {
			return unreadable(err.Error())
		}
		reader = ciReaderOf(kind)
	}
	reading, err := reader.Read(top, branch)
	switch {
	case err != nil:
		return unreadable(err.Error())
	case reading.Head != head:
		return []GateLine{{GateCI, "stale", "ran on " + reading.Head + ", head " + head}}
	case len(reading.Jobs) == 0:
		return []GateLine{{GateCI, "no run for", head}}
	}
	var failed []string
	pending := false
	for _, job := range reading.Jobs {
		switch job.State {
		case CIPass:
		case CIPending:
			pending = true
		default:
			failed = append(failed, job.Name)
		}
	}
	sort.Strings(failed)
	switch {
	case len(failed) > 0:
		return []GateLine{{GateCI, "failed", strings.Join(failed, "; ")}}
	case pending:
		return []GateLine{{GateCI, "pending", ""}}
	}
	return nil
}

func headOfWorktree(dir string) (top, head string, err error) {
	top, err = runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	head, err = runGit(top, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil || head == "" {
		return "", "", fmt.Errorf("%w: no commit on HEAD", ErrNotRepository)
	}
	return top, head, nil
}

func registryLines(file string) ([]GateLine, error) {
	text, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	register := ReadRegister(string(text))
	var items []string
	for _, ruling := range register.Rulings {
		if ruling.Origin == "atw" && ruling.Cost == TouchesOutside && !arbitrated(register.Rulings, ruling) {
			items = append(items, "touches-outside D"+strconv.Itoa(ruling.Number)+" line "+strconv.Itoa(ruling.Line))
		}
	}
	for _, p := range register.Problems {
		item := string(p.Reason) + " line " + strconv.Itoa(p.Line)
		if p.Reason != Malformed {
			item += ", first line " + strconv.Itoa(p.Other)
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, nil
	}
	reason, detail, _ := strings.Cut(strings.Join(items, "; "), " ")
	return []GateLine{{GateRegistry, reason, detail}}, nil
}

// arbitrated is true when a later `user` ruling of the same key and file exists, whatever its cost.
func arbitrated(rulings []Ruling, atw Ruling) bool {
	for _, r := range rulings {
		if r.Origin == "user" && r.Line > atw.Line && r.Key == atw.Key && r.File == atw.File {
			return true
		}
	}
	return false
}

func ciReaderOf(kind ForgeKind) CIReader {
	if kind == ForgeGitLab {
		return GitLabCI{}
	}
	return GitHubCI{}
}
