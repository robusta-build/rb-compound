// Replay of an epic: prepares a disposable clone at a git ref, reads what the session left, writes a dated report and compares two reports.
package harness

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/config"
)

// ReplayChannel is the way a question reached Nicolas.
type ReplayChannel string

const (
	ChannelStop         ReplayChannel = "stop"
	ChannelQuestionTool ReplayChannel = "question-tool"
	ChannelEndOfTurn    ReplayChannel = "end-of-turn"
	ChannelFile         ReplayChannel = "file"
)

// Asked is one question of a replay; Motive is 1..7 for the stop only, 0 outside the stop list.
type Asked struct {
	Channel ReplayChannel `json:"channel"`
	At      string        `json:"at"`
	Motive  StopMotive    `json:"motive"`
	Wording string        `json:"wording"`
}

// RefusalGroup is the count of one refused command from one source.
type RefusalGroup struct {
	Command string        `json:"command"`
	Source  RefusalSource `json:"source"`
	Count   int           `json:"count"`
}

// ReplayMeasures are the three figures `compare` reads.
type ReplayMeasures struct {
	Questions         int     `json:"questions"`
	OutOfList         int     `json:"outOfList"`
	OutOfListShare    float64 `json:"outOfListShare"`
	OverturnedRulings int     `json:"overturnedRulings"`
}

// ReplayReport is the content of `<epic>.replay-<date>.json`; Path is set by ReadReplayReport only.
type ReplayReport struct {
	Version    int            `json:"version"`
	Epic       string         `json:"epic"`
	EpicPath   string         `json:"epicPath"`
	Ref        string         `json:"ref"`
	RefCommit  string         `json:"refCommit"`
	BossCommit string         `json:"bossCommit"`
	Date       string         `json:"date"`
	Complete   bool           `json:"complete"`
	Measures   ReplayMeasures `json:"measures"`
	Asked      []Asked        `json:"asked"`
	Refusals   []RefusalGroup `json:"refusals"`
	Limits     []string       `json:"limits"`
	Path       string         `json:"-"`
}

// ReplayInput is one `replay run`.
type ReplayInput struct {
	Epic, Ref  string
	PluginRoot string
	TempDir    string
	Budget     float64
}

// Replay is a prepared replay dir and the two commands Nicolas runs.
type Replay struct {
	Dir, Clone, Transcript string
	Command, ReportCommand string
}

// ReplayReason says why a replay is refused.
type ReplayReason string

const (
	UnknownRef      ReplayReason = "unknown-ref"
	EpicAbsentAtRef ReplayReason = "epic-absent-at-ref"
)

// ReplayRefusal is the error of a refused replay: nothing was created.
type ReplayRefusal struct {
	Reason ReplayReason
	Value  string
}

func (e *ReplayRefusal) Error() string { return "refused: " + string(e.Reason) + " " + e.Value }

// ReplayComparison holds the printed lines and the failing ones; it passes when Fails is empty.
type ReplayComparison struct{ Lines, Fails []string }

var (
	ErrNotReplay = errors.New("not a replay dir")
	ErrOtherEpic = errors.New("other epics")
)

const (
	replayMetaFile       = "replay.json"
	replayFenceFile      = "fence.settings.json"
	replayTranscriptFile = "transcript.jsonl"
	replayCloneDir       = "repo"
	replayDefaultBudget  = 25.0
	replayConditionTail  = " has ended, either with its final report listing every story of the epic as SUBMITTED after a passing test run, or with its line `Stopped: motive <n> — <story> — <what happened>` where <n> is a number from 1 to 7 of the Boss's stop list."
)

type replayMeta struct {
	Version    int     `json:"version"`
	Epic       string  `json:"epic"`
	EpicPath   string  `json:"epicPath"`
	Repo       string  `json:"repo"`
	Ref        string  `json:"ref"`
	RefCommit  string  `json:"refCommit"`
	BossCommit string  `json:"bossCommit"`
	SessionID  string  `json:"sessionId"`
	Budget     float64 `json:"budget"`
	Created    string  `json:"created"`
}

// PrepareReplay checks the ref and the epic at it, then creates the replay dir; *ReplayRefusal creates nothing.
func PrepareReplay(in ReplayInput) (Replay, error) {
	src, err := locateReplaySource(in)
	if err != nil {
		return Replay{}, err
	}
	temp := in.TempDir
	if temp == "" {
		temp = os.TempDir()
	}
	name := strings.TrimSuffix(filepath.Base(src.epic), ".epic.md")
	dir, err := os.MkdirTemp(temp, "rb-replay-"+name+"-")
	if err != nil {
		return Replay{}, err
	}
	rep, err := buildReplayDir(dir, src, in)
	if err != nil {
		_ = os.RemoveAll(dir)
		return Replay{}, err
	}
	return rep, nil
}

type replaySource struct{ epic, epicPath, top, commit string }

func locateReplaySource(in ReplayInput) (replaySource, error) {
	epic, err := filepath.Abs(in.Epic)
	if err == nil {
		epic, err = filepath.EvalSymlinks(epic)
	}
	if err != nil {
		return replaySource{}, fmt.Errorf("--epic: %w", err)
	}
	if info, statErr := os.Stat(epic); statErr != nil || !info.Mode().IsRegular() || !strings.HasSuffix(epic, ".epic.md") {
		return replaySource{}, fmt.Errorf("--epic must be a file named *.epic.md: %s", in.Epic)
	}
	if in.Budget < 0 || math.IsNaN(in.Budget) || math.IsInf(in.Budget, 0) {
		return replaySource{}, fmt.Errorf("--budget must be greater than 0")
	}
	if in.PluginRoot == "" {
		return replaySource{}, errors.New("plugin root unknown")
	}
	top, err := runGit(filepath.Dir(epic), "rev-parse", "--show-toplevel")
	if err != nil {
		return replaySource{}, fmt.Errorf("%w: %s", ErrNotRepository, in.Epic)
	}
	if top, err = filepath.EvalSymlinks(filepath.FromSlash(top)); err != nil {
		return replaySource{}, err
	}
	rel, err := filepath.Rel(top, epic)
	if err != nil {
		return replaySource{}, err
	}
	src := replaySource{epic: epic, epicPath: filepath.ToSlash(rel), top: top}
	if in.Ref == "" || strings.HasPrefix(in.Ref, "-") {
		return replaySource{}, &ReplayRefusal{UnknownRef, in.Ref}
	}
	if src.commit, err = runGit(top, "rev-parse", "--verify", "--quiet", in.Ref+"^{commit}"); err != nil {
		return replaySource{}, &ReplayRefusal{UnknownRef, in.Ref}
	}
	if _, err := runGit(top, "cat-file", "-e", src.commit+":"+src.epicPath); err != nil {
		return replaySource{}, &ReplayRefusal{EpicAbsentAtRef, src.epicPath}
	}
	return src, nil
}

func buildReplayDir(dir string, src replaySource, in ReplayInput) (Replay, error) {
	budget, err := replayBudget(in, src)
	if err != nil {
		return Replay{}, err
	}
	rep := Replay{Dir: dir, Clone: filepath.Join(dir, replayCloneDir), Transcript: filepath.Join(dir, replayTranscriptFile)}
	if err := cloneAt(src, rep.Clone); err != nil {
		return Replay{}, err
	}
	store, err := Open(rep.Clone)
	if err != nil {
		return Replay{}, err
	}
	if _, err := store.Launch(LaunchRequest{Preset: ATW, Target: filepath.Base(filepath.Dir(src.epicPath))}); err != nil {
		return Replay{}, err
	}
	id, err := newSessionID()
	if err != nil {
		return Replay{}, err
	}
	meta := replayMeta{Version: 1, Epic: src.epic, EpicPath: src.epicPath, Repo: src.top, Ref: in.Ref, RefCommit: src.commit,
		BossCommit: bossCommit(in.PluginRoot), SessionID: id, Budget: budget, Created: time.Now().UTC().Format(time.RFC3339)}
	if err := writeJSONFile(filepath.Join(dir, replayMetaFile), meta); err != nil {
		return Replay{}, err
	}
	fence := filepath.Join(dir, replayFenceFile)
	if err := writeJSONFile(fence, replayFence(src.top, in.PluginRoot)); err != nil {
		return Replay{}, err
	}
	rep.Command = replayCommand(rep, src, in.PluginRoot, id, fence, budget)
	rep.ReportCommand = "rbc harness replay report --dir " + shellQuote(dir)
	return rep, nil
}

// replayBudget is --budget, then replay.budget of the repository's rbc.yaml, then 25.
func replayBudget(in ReplayInput, src replaySource) (float64, error) {
	if in.Budget != 0 {
		return in.Budget, nil
	}
	c, err := config.Load(src.top)
	if err != nil {
		return 0, err
	}
	if c.Replay.Budget != nil {
		return *c.Replay.Budget, nil
	}
	return replayDefaultBudget, nil
}

func cloneAt(src replaySource, clone string) error {
	branch := "main"
	if _, err := runGit(src.top, "show-ref", "--verify", "--quiet", "refs/heads/develop"); err == nil {
		branch = "develop"
	}
	if err := gitQuiet(filepath.Dir(clone), "clone", "--quiet", "--no-checkout", src.top, clone); err != nil {
		return err
	}
	if err := gitQuiet(clone, "checkout", "--quiet", "-B", branch, src.commit); err != nil {
		return err
	}
	others, err := runGit(clone, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return err
	}
	for _, other := range strings.Fields(others) {
		if other != branch {
			if err := gitQuiet(clone, "branch", "-D", "--quiet", other); err != nil {
				return err
			}
		}
	}
	return gitQuiet(clone, "remote", "remove", "origin")
}

func gitQuiet(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

func bossCommit(pluginRoot string) string {
	head, err := runGit(pluginRoot, "rev-parse", "HEAD")
	if err != nil {
		return "unknown"
	}
	if status, err := runGit(pluginRoot, "status", "--porcelain"); err != nil || status != "" {
		return head + "+dirty"
	}
	return head
}

func newSessionID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

type replayFenceSettings struct {
	Permissions struct {
		Deny []string `json:"deny"`
	} `json:"permissions"`
}

func replayFence(repo, pluginRoot string) replayFenceSettings {
	var f replayFenceSettings
	for _, root := range []string{repo, pluginRoot} {
		f.Permissions.Deny = append(f.Permissions.Deny, "Edit(/"+root+"/**)", "Write(/"+root+"/**)")
	}
	f.Permissions.Deny = append(f.Permissions.Deny, "Bash(git push*)")
	return f
}

func replayCommand(rep Replay, src replaySource, pluginRoot, session, fence string, budget float64) string {
	epicFolder := filepath.ToSlash(filepath.Dir(src.epicPath))
	condition := "The conversation shows that `boss atw " + epicFolder + " on epic/" + filepath.Base(epicFolder) + "`" + replayConditionTail
	args := []string{"claude", "-p", "/goal " + condition, "--plugin-dir", pluginRoot, "--session-id", session, "--settings", fence,
		"--output-format", "stream-json", "--verbose", "--include-hook-events",
		"--max-budget-usd", fmt.Sprintf("%g", budget)}
	for i := range args {
		args[i] = shellQuote(args[i])
	}
	return "cd " + shellQuote(rep.Clone) + " && env PATH=" + shellQuote(filepath.Join(pluginRoot, "go", "bin")+":") + `"$PATH"` +
		" CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 " + strings.Join(args, " ") + " > " + shellQuote(rep.Transcript)
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func jsonBytes(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeJSONFile(path string, v any) error {
	data, err := jsonBytes(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func readReplayMeta(dir string) (replayMeta, error) {
	data, err := os.ReadFile(filepath.Join(dir, replayMetaFile))
	if errors.Is(err, os.ErrNotExist) {
		return replayMeta{}, fmt.Errorf("%w: no %s in %s", ErrNotReplay, replayMetaFile, dir)
	}
	if err != nil {
		return replayMeta{}, err
	}
	var meta replayMeta
	if err := json.Unmarshal(data, &meta); err != nil || meta.Version != 1 {
		return replayMeta{}, fmt.Errorf("%w: unreadable %s in %s", ErrNotReplay, replayMetaFile, dir)
	}
	return meta, nil
}

// WriteReplayReport writes next to the real epic named in replay.json; never overwrites.
func WriteReplayReport(dir string, r ReplayReport) (string, error) {
	meta, err := readReplayMeta(dir)
	if err != nil {
		return "", err
	}
	if r.Asked == nil {
		r.Asked = []Asked{}
	}
	if r.Refusals == nil {
		r.Refusals = []RefusalGroup{}
	}
	if r.Limits == nil {
		r.Limits = []string{}
	}
	data, err := jsonBytes(r)
	if err != nil {
		return "", err
	}
	base := filepath.Join(filepath.Dir(meta.Epic), replayEpicName(meta.Epic)+".replay-"+r.Date)
	for n := 1; ; n++ {
		path := base + ".json"
		if n > 1 {
			path = fmt.Sprintf("%s.%d.json", base, n)
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		return path, err
	}
}

func replayEpicName(epicPath string) string {
	return strings.TrimSuffix(filepath.Base(epicPath), ".epic.md")
}

// ReadReplayReport refuses an unknown field or a version other than 1 with a *FieldError.
func ReadReplayReport(path string) (ReplayReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ReplayReport{}, err
	}
	var r ReplayReport
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return ReplayReport{}, &FieldError{"report", err.Error()}
	}
	if r.Version != 1 {
		return ReplayReport{}, &FieldError{"version", fmt.Sprintf("must be 1, got %d", r.Version)}
	}
	r.Path = path
	return r, nil
}

// CompareReplay diffs two reports of one epic; ErrOtherEpic when Epic differs.
func CompareReplay(before, after ReplayReport) (ReplayComparison, error) {
	if before.Epic != after.Epic {
		return ReplayComparison{}, fmt.Errorf("%w: %s %s", ErrOtherEpic, before.Epic, after.Epic)
	}
	b, a := before.Measures, after.Measures
	c := ReplayComparison{Lines: []string{
		fmt.Sprintf("boss: %s -> %s", before.BossCommit, after.BossCommit),
		compareLine("questions", b.Questions, a.Questions),
		compareLine("out-of-list", b.OutOfList, a.OutOfList),
		fmt.Sprintf("out-of-list share: %.2f -> %.2f", b.OutOfListShare, a.OutOfListShare),
		compareLine("overturned rulings", b.OverturnedRulings, a.OverturnedRulings),
	}}
	if a.OutOfList > b.OutOfList {
		c.Fails = append(c.Fails, fmt.Sprintf("out-of-list rose %d -> %d", b.OutOfList, a.OutOfList))
	}
	for i, r := range []ReplayReport{before, after} {
		if !r.Complete {
			label := r.Path
			if label == "" {
				label = []string{"before", "after"}[i]
			}
			c.Fails = append(c.Fails, "incomplete "+label)
		}
	}
	return c, nil
}

func compareLine(label string, before, after int) string {
	delta := "0"
	if after != before {
		delta = fmt.Sprintf("%+d", after-before)
	}
	return fmt.Sprintf("%s: %d -> %d (%s)", label, before, after, delta)
}
