/*
 * Throwaway script baseline — counts the questions the Boss asked Nicolas on recent epics.
 *
 * Design: features/harness/__done/harness-baseline/harness-baseline.design.md
 * Requirements: R-BASELINE-01 to R-BASELINE-11, R-BASELINE-21 to R-BASELINE-23,
 * R-BASELINE-41 to R-BASELINE-44, R-BASELINE-61, R-BASELINE-62
 *
 * Run from the story folder: go run baseline.go extract [--claude-dir <dir>] | report
 */
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Channel string
type Mode string
type Cause string

type Question struct {
	ID       string  `json:"id"`
	Epic     string  `json:"epic"`
	Channel  Channel `json:"channel"`
	Via      Channel `json:"via,omitempty"`
	Mode     Mode    `json:"mode"`
	At       string  `json:"at"`
	Story    string  `json:"story"`
	Answered bool    `json:"answered"`
	Wording  string  `json:"wording"`
	Session  string  `json:"session"`
}

type Replay struct {
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
	Commit string `json:"commit"`
}

type Candidate struct {
	Epic       string  `json:"epic"`
	Detected   int     `json:"detected"`
	Replay     *Replay `json:"replay"`
	PurgedRuns int     `json:"purgedRuns"`
	LastCall   string  `json:"lastCall"`
}

type Unattributed struct {
	Session  string `json:"session"`
	AgentID  string `json:"agentId"`
	Detected int    `json:"detected"`
}

type Unreadable struct {
	File  string `json:"file"`
	Lines int    `json:"lines"`
}

type Snapshot struct {
	Candidates   []Candidate    `json:"candidates"`
	Questions    []Question     `json:"questions"`
	Unattributed []Unattributed `json:"unattributed"`
	Unreadable   []Unreadable   `json:"unreadable"`
}

type Judgement struct {
	ID     string `json:"id"`
	Kept   bool   `json:"kept"`
	Stop   *int   `json:"stop"`
	Reason string `json:"reason"`
	Cause  Cause  `json:"cause"`
	Story  string `json:"story,omitempty"`
}

type Attribution struct {
	Session string `json:"session"`
	AgentID string `json:"agentId"`
	Epic    string `json:"epic"`
}

type JudgementFile struct {
	Attribution []Attribution `json:"attribution"`
	Judgements  []Judgement   `json:"judgements"`
	Conclusion  string        `json:"conclusion"`
}

const (
	snapshotFile  = "harness-baseline.questions.json"
	judgementFile = "harness-baseline.judgement.json"
	reportFile    = "harness-baseline.report.md"
	epicFile      = "harness.epic.md"
	timeLayout    = "2006-01-02T15:04:05Z"
)

/* ---------- CLI ---------- */

// cli runs one command of the script in dir and returns its exit code.
func cli(args []string, dir string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: baseline extract [--claude-dir <dir>] | baseline report")
		return 2
	}
	switch args[0] {
	case "extract":
		claudeDir := ""
		rest := args[1:]
		if len(rest) == 2 && rest[0] == "--claude-dir" {
			claudeDir = rest[1]
		} else if len(rest) != 0 {
			fmt.Fprintln(stderr, "usage: baseline extract [--claude-dir <dir>]")
			return 2
		}
		if claudeDir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			claudeDir = filepath.Join(home, ".claude")
		}
		return runExtract(claudeDir, dir, stdout, stderr)
	case "report":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "usage: baseline report")
			return 2
		}
		return runReport(dir, stdout, stderr)
	}
	fmt.Fprintln(stderr, "usage: baseline extract [--claude-dir <dir>] | baseline report")
	return 2
}

func main() {
	os.Exit(cli(os.Args[1:], ".", os.Stdout, os.Stderr))
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

/* ---------- small pure helpers ---------- */

// normalizeEpic reduces a journal target to an epic name, "" when it names none.
func normalizeEpic(target string) string {
	t := strings.TrimSpace(target)
	if t == "" || strings.HasPrefix(t, "/") {
		return ""
	}
	t = strings.TrimPrefix(t, "epic/")
	if rest, ok := strings.CutPrefix(t, "features/"); ok {
		t = rest
	}
	if i := strings.Index(t, "/"); i >= 0 {
		t = t[:i]
	}
	return t
}

var modeWord = regexp.MustCompile(`(?i)\b(atw|pmf)\b`)

// modeOf is atw when the launch prompt holds atw or pmf as a word, other otherwise.
func modeOf(prompt string) Mode {
	if modeWord.MatchString(prompt) {
		return "atw"
	}
	return "other"
}

// wording collapses whitespace and cuts the text at 100 characters.
func wording(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 100 {
		r = r[:100]
	}
	return string(r)
}

func lastNonEmptyLine(s string) string {
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return lines[i]
		}
	}
	return ""
}

// storyOf is the story folder a journal target names, "" when it names none.
func storyOf(target, agent, epic string) string {
	if rest, ok := strings.CutPrefix(target, "features/"); ok {
		var parts []string
		for _, p := range strings.Split(rest, "/") {
			if p != "" && !strings.Contains(p, ".") {
				parts = append(parts, p)
			}
		}
		if len(parts) >= 2 {
			return parts[len(parts)-1]
		}
		return ""
	}
	if agent == "boss" || target == "" || strings.Contains(target, "/") || target == epic || strings.HasSuffix(target, "-epic") {
		return ""
	}
	return target
}

/* ---------- transcripts ---------- */

type rawRecord struct {
	Type      string          `json:"type"`
	UUID      string          `json:"uuid"`
	Timestamp string          `json:"timestamp"`
	IsMeta    bool            `json:"isMeta"`
	RowSource string          `json:"rowSource"`
	CWD       string          `json:"cwd"`
	GitBranch string          `json:"gitBranch"`
	Message   json.RawMessage `json:"message"`
}

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Name      string          `json:"name"`
	ID        string          `json:"id"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
}

type event struct {
	TS       time.Time
	ID       string
	Via      Channel
	Text     string
	Wording  string
	Answered bool
}

type entryEvent struct {
	Key       string
	Head      string
	RloqEmpty bool
	Resolved  bool
	TS        time.Time
	UUID      string
}

type fileInfo struct {
	prompt, cwd, branch string
	agentIDs            []string
	entries             []entryEvent
	events              []event
	bad                 int
}

var agentIDPattern = regexp.MustCompile(`agentId: (a[0-9a-f]{6,})`)
var entryHead = regexp.MustCompile(`^\s*[-*]\s*((?:OQ|Gap)-[A-Za-z0-9]+-\d+)\s*:\s*(.*)$`)
var rloqLine = regexp.MustCompile(`^\s*[-*]\s*Rloq:\s*(true|false)`)
var resolutionLine = regexp.MustCompile(`^\s*[-*]\s*Resolution:\s*(.*)$`)

var metaPrefixes = []string{"<task-notification", "<command-", "<local-command", "<bash-", "<system-reminder", "[Request interrupted"}

func decodeContent(raw json.RawMessage) (string, []block) {
	var m struct {
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &m) != nil || len(m.Content) == 0 {
		return "", nil
	}
	var s string
	if json.Unmarshal(m.Content, &s) == nil {
		return s, nil
	}
	var bs []block
	if json.Unmarshal(m.Content, &bs) != nil {
		return "", nil
	}
	return "", bs
}

func contentText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var bs []block
	if json.Unmarshal(raw, &bs) == nil {
		var parts []string
		for _, b := range bs {
			parts = append(parts, b.Text)
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func humanText(r rawRecord, str string, bs []block) string {
	if r.Type != "user" || r.IsMeta || r.RowSource == "harness" || r.RowSource == "local" {
		return ""
	}
	text := str
	for _, b := range bs {
		if b.Type == "tool_result" {
			return ""
		}
		if b.Type == "text" {
			text += b.Text
		}
	}
	text = strings.TrimSpace(text)
	for _, p := range metaPrefixes {
		if strings.HasPrefix(text, p) {
			return ""
		}
	}
	return text
}

func parseTS(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// parseEntries finds the OQ and Gap entries of a text written to a file.
func parseEntries(text string) []entryEvent {
	var out []entryEvent
	cur := -1
	for _, line := range strings.Split(text, "\n") {
		if m := entryHead.FindStringSubmatch(line); m != nil {
			out = append(out, entryEvent{Key: m[1], Head: m[2]})
			cur = len(out) - 1
			continue
		}
		if cur < 0 {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			cur = -1
		} else if m := rloqLine.FindStringSubmatch(line); m != nil {
			out[cur].RloqEmpty = m[1] == "true"
		} else if m := resolutionLine.FindStringSubmatch(line); m != nil {
			out[cur].Resolved = strings.TrimSpace(m[1]) != ""
		}
	}
	for i := range out {
		out[i].RloqEmpty = out[i].RloqEmpty && !out[i].Resolved
	}
	return out
}

func writtenTexts(b block) []string {
	var in struct {
		FilePath  string `json:"file_path"`
		Content   string `json:"content"`
		NewString string `json:"new_string"`
		Edits     []struct {
			NewString string `json:"new_string"`
		} `json:"edits"`
	}
	if json.Unmarshal(b.Input, &in) != nil || !strings.HasSuffix(in.FilePath, ".md") {
		return nil
	}
	switch b.Name {
	case "Write":
		return []string{in.Content}
	case "Edit":
		return []string{in.NewString}
	case "MultiEdit":
		var out []string
		for _, e := range in.Edits {
			out = append(out, e.NewString)
		}
		return out
	}
	return nil
}

type lastBlock struct {
	isText bool
	ts     time.Time
	uuid   string
	text   string
}

// scanFile reads one transcript once: launch prompt, first cwd, spawned agents, written entries, questions seen by Nicolas.
func scanFile(path string) (*fileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info := &fileInfo{}
	rd := bufio.NewReaderSize(f, 1<<20)
	pending := map[string][]int{}
	var last *lastBlock
	flush := func(answered bool) {
		if last != nil && last.isText {
			line := lastNonEmptyLine(last.text)
			if strings.Contains(line, "?") {
				info.events = append(info.events, event{TS: last.ts, ID: last.uuid, Via: "end-of-turn", Text: last.text, Wording: wording(line), Answered: answered})
			}
		}
		last = nil
	}
	for {
		line, rerr := rd.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			info.scanLine(line, pending, &last, flush)
		}
		if rerr != nil {
			if rerr != io.EOF {
				return nil, rerr
			}
			break
		}
	}
	flush(false)
	return info, nil
}

func (info *fileInfo) scanLine(line []byte, pending map[string][]int, last **lastBlock, flush func(bool)) {
	var r rawRecord
	if json.Unmarshal(line, &r) != nil {
		info.bad++
		return
	}
	if info.cwd == "" && r.CWD != "" {
		info.cwd, info.branch = r.CWD, r.GitBranch
	}
	if r.Type != "user" && r.Type != "assistant" {
		return
	}
	str, bs := decodeContent(r.Message)
	ts := parseTS(r.Timestamp)
	if r.Type == "user" {
		if text := humanText(r, str, bs); text != "" {
			if info.prompt == "" {
				info.prompt = text
			}
			flush(true)
			return
		}
		for _, b := range bs {
			if b.Type != "tool_result" {
				continue
			}
			for _, m := range agentIDPattern.FindAllSubmatch(b.Content, -1) {
				info.agentIDs = append(info.agentIDs, string(m[1]))
			}
			for _, i := range pending[b.ToolUseID] {
				info.events[i].Answered = !strings.HasPrefix(strings.TrimSpace(contentText(b.Content)), "[Request interrupted")
			}
		}
		return
	}
	for _, b := range bs {
		switch b.Type {
		case "text":
			if strings.TrimSpace(b.Text) != "" {
				*last = &lastBlock{isText: true, ts: ts, uuid: r.UUID, text: b.Text}
			}
		case "tool_use":
			*last = &lastBlock{}
			for _, text := range writtenTexts(b) {
				for _, e := range parseEntries(text) {
					e.TS, e.UUID = ts, r.UUID
					info.entries = append(info.entries, e)
				}
			}
			if b.Name == "AskUserQuestion" {
				info.addAsked(b, r.UUID, ts, pending)
			}
		}
	}
}

func (info *fileInfo) addAsked(b block, uuid string, ts time.Time, pending map[string][]int) {
	var in struct {
		Questions []struct {
			Question string `json:"question"`
			Options  []struct {
				Label       string `json:"label"`
				Description string `json:"description"`
			} `json:"options"`
		} `json:"questions"`
	}
	if json.Unmarshal(b.Input, &in) != nil {
		return
	}
	for i, q := range in.Questions {
		text := q.Question
		for _, o := range q.Options {
			text += "\n" + o.Label + " " + o.Description
		}
		id := uuid
		if len(in.Questions) > 1 {
			id = fmt.Sprintf("%s#%d", uuid, i+1)
		}
		info.events = append(info.events, event{TS: ts, ID: id, Via: "question-tool", Text: text, Wording: wording(q.Question)})
		pending[b.ID] = append(pending[b.ID], len(info.events)-1)
	}
}

/* ---------- journal ---------- */

type call struct {
	At      time.Time
	Session string
	Agent   string
	Target  string
	AgentID string
}

func readJournal(claudeDir string) ([]call, []Unreadable, error) {
	files, _ := filepath.Glob(filepath.Join(claudeDir, "action-audit", "*.jsonl"))
	if len(files) == 0 {
		return nil, nil, errors.New("journal action-audit introuvable dans " + claudeDir)
	}
	sort.Strings(files)
	var calls []call
	var bad []Unreadable
	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			return nil, nil, err
		}
		rd := bufio.NewReaderSize(f, 1<<20)
		n := 0
		for {
			line, rerr := rd.ReadBytes('\n')
			if len(bytes.TrimSpace(line)) > 0 {
				var row struct {
					At      string  `json:"at"`
					Session string  `json:"session"`
					Kind    string  `json:"kind"`
					Agent   string  `json:"agent"`
					Target  *string `json:"target"`
					AgentID *string `json:"agentId"`
				}
				if json.Unmarshal(line, &row) != nil {
					n++
				} else if row.Kind == "call" {
					c := call{At: parseTS(row.At), Session: row.Session, Agent: row.Agent}
					if row.Target != nil {
						c.Target = *row.Target
					}
					if row.AgentID != nil {
						c.AgentID = *row.AgentID
					}
					calls = append(calls, c)
				}
			}
			if rerr != nil {
				if rerr != io.EOF {
					f.Close()
					return nil, nil, rerr
				}
				break
			}
		}
		f.Close()
		if n > 0 {
			bad = append(bad, Unreadable{File: filepath.Join("action-audit", filepath.Base(file)), Lines: n})
		}
	}
	return calls, bad, nil
}

/* ---------- extraction ---------- */

type bossRun struct {
	call
	epic     string
	group    string
	found    bool
	mainPath string
	bossPath string
	info     *fileInfo
	mode     Mode
	start    time.Time
	end      time.Time
}

type qrec struct {
	Question
	ts    time.Time
	text  string
	group string
}

type extractor struct {
	claudeDir string
	cache     map[string]*fileInfo
	bad       map[string]int
}

func (x *extractor) scan(path string) *fileInfo {
	if info, ok := x.cache[path]; ok {
		return info
	}
	info, err := scanFile(path)
	if err != nil {
		info = &fileInfo{}
	}
	x.cache[path] = info
	if info.bad > 0 {
		rel, _ := filepath.Rel(x.claudeDir, path)
		x.bad[rel] = info.bad
	}
	return info
}

func (x *extractor) glob(parts ...string) string {
	m, _ := filepath.Glob(filepath.Join(append([]string{x.claudeDir, "projects"}, parts...)...))
	sort.Strings(m)
	if len(m) == 0 {
		return ""
	}
	return m[0]
}

// subAgentFiles follows the agentId references of a Boss transcript to the sub-agents it launched.
func (x *extractor) subAgentFiles(r *bossRun) []string {
	dir := strings.TrimSuffix(r.mainPath, ".jsonl") + string(filepath.Separator) + "subagents"
	seen := map[string]bool{r.bossPath: true}
	queue := []string{r.bossPath}
	var out []string
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, id := range x.scan(p).agentIDs {
			sub := filepath.Join(dir, "agent-"+id+".jsonl")
			if _, err := os.Stat(sub); err == nil && !seen[sub] {
				seen[sub] = true
				out = append(out, sub)
				queue = append(queue, sub)
			}
		}
	}
	return out
}

func readAttribution(dir string) (map[string]string, error) {
	out := map[string]string{}
	b, err := os.ReadFile(filepath.Join(dir, judgementFile))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	var jf JudgementFile
	if err := json.Unmarshal(b, &jf); err != nil {
		return nil, fmt.Errorf("%s: %w", judgementFile, err)
	}
	for _, a := range jf.Attribution {
		out[a.Session+"/"+a.AgentID] = a.Epic
	}
	return out, nil
}

func gitOut(repo string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// replayAnchor is the last commit of the branch at or before the first Boss call, nil when git no longer holds it.
func replayAnchor(cwd, branch string, at time.Time) *Replay {
	if cwd == "" || branch == "" || branch == "HEAD" {
		return nil
	}
	if st, err := os.Stat(cwd); err != nil || !st.IsDir() {
		return nil
	}
	top, err := gitOut(cwd, "rev-parse", "--show-toplevel")
	if err != nil || top == "" {
		return nil
	}
	for _, ref := range []string{"refs/heads/" + branch, "refs/remotes/origin/" + branch} {
		if _, err := gitOut(top, "show-ref", "--verify", "--quiet", ref); err != nil {
			continue
		}
		commit, err := gitOut(top, "rev-list", "-1", "--before="+at.UTC().Format(time.RFC3339), ref)
		if err != nil || commit == "" {
			continue
		}
		if _, err := gitOut(top, "cat-file", "-e", commit+"^{commit}"); err == nil {
			return &Replay{Repo: top, Branch: branch, Commit: commit}
		}
	}
	return nil
}

func buildRuns(calls []call, attribution map[string]string) []*bossRun {
	var runs []*bossRun
	for _, c := range calls {
		if c.Agent != "boss" {
			continue
		}
		r := &bossRun{call: c, start: c.At}
		if e, ok := attribution[c.Session+"/"+c.AgentID]; ok {
			r.epic = e
		} else {
			r.epic = normalizeEpic(c.Target)
		}
		r.group = r.epic
		if r.epic == "" {
			r.group = "\x00" + c.Session + "/" + c.AgentID
		}
		runs = append(runs, r)
	}
	sort.SliceStable(runs, func(i, j int) bool {
		if !runs[i].At.Equal(runs[j].At) {
			return runs[i].At.Before(runs[j].At)
		}
		return runs[i].AgentID < runs[j].AgentID
	})
	bySession := map[string][]*bossRun{}
	for _, r := range runs {
		bySession[r.Session] = append(bySession[r.Session], r)
	}
	for _, rs := range bySession {
		for i := 0; i+1 < len(rs); i++ {
			rs[i].end = rs[i+1].start
		}
	}
	return runs
}

func (x *extractor) locate(r *bossRun) {
	r.mainPath = x.glob("*", r.Session+".jsonl")
	if r.AgentID == "" {
		r.bossPath = r.mainPath
	} else {
		r.bossPath = x.glob("*", r.Session, "subagents", "agent-"+r.AgentID+".jsonl")
	}
	r.found = r.bossPath != ""
	if r.found {
		r.info = x.scan(r.bossPath)
		prompt := r.info.prompt
		if r.AgentID == "" {
			prompt = x.scan(r.mainPath).prompt
		}
		r.mode = modeOf(prompt)
	}
}

func lastStory(storyCalls map[string][]call, session string, ts time.Time, epic string) string {
	cs := storyCalls[session]
	for i := len(cs) - 1; i >= 0; i-- {
		if cs[i].At.After(ts) {
			continue
		}
		if s := storyOf(cs[i].Target, cs[i].Agent, epic); s != "" {
			return s
		}
	}
	return ""
}

func buildSnapshot(claudeDir, dir string) (Snapshot, error) {
	calls, journalBad, err := readJournal(claudeDir)
	if err != nil {
		return Snapshot{}, err
	}
	attribution, err := readAttribution(dir)
	if err != nil {
		return Snapshot{}, err
	}
	runs := buildRuns(calls, attribution)
	if len(runs) == 0 {
		return Snapshot{}, errors.New("aucun lancement du Boss dans le journal")
	}
	storyCalls := map[string][]call{}
	for _, c := range calls {
		storyCalls[c.Session] = append(storyCalls[c.Session], c)
	}
	for _, cs := range storyCalls {
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].At.Before(cs[j].At) })
	}
	x := &extractor{claudeDir: claudeDir, cache: map[string]*fileInfo{}, bad: map[string]int{}}
	var recs []qrec
	for _, r := range runs {
		x.locate(r)
		if !r.found {
			continue
		}
		recs = append(recs, x.windowQuestions(r, storyCalls)...)
	}
	recs = append(recs, x.fileQuestions(runs, recs, storyCalls)...)
	return assemble(x, runs, recs, journalBad), nil
}

func (x *extractor) windowQuestions(r *bossRun, storyCalls map[string][]call) []qrec {
	if r.mainPath == "" {
		return nil
	}
	var out []qrec
	for _, ev := range x.scan(r.mainPath).events {
		if ev.TS.Before(r.start) || (!r.end.IsZero() && !ev.TS.Before(r.end)) {
			continue
		}
		q := Question{ID: ev.ID, Epic: r.epic, Channel: ev.Via, Mode: r.mode, At: ev.TS.UTC().Format(timeLayout),
			Story: lastStory(storyCalls, r.Session, ev.TS, r.epic), Answered: ev.Answered, Wording: ev.Wording, Session: r.Session}
		if r.AgentID != "" {
			q.Channel, q.Via = "relay", ev.Via
		}
		out = append(out, qrec{Question: q, ts: ev.TS, text: ev.Text, group: r.group})
	}
	return out
}

type fileEntry struct {
	entryEvent
	run *bossRun
}

func (x *extractor) fileQuestions(runs []*bossRun, asked []qrec, storyCalls map[string][]call) []qrec {
	byGroup := map[string][]fileEntry{}
	for _, r := range runs {
		if !r.found {
			continue
		}
		paths := append([]string{r.bossPath}, x.subAgentFiles(r)...)
		for _, p := range paths {
			for _, e := range x.scan(p).entries {
				byGroup[r.group] = append(byGroup[r.group], fileEntry{e, r})
			}
		}
	}
	var out []qrec
	for group, entries := range byGroup {
		sort.SliceStable(entries, func(i, j int) bool {
			if !entries[i].TS.Equal(entries[j].TS) {
				return entries[i].TS.Before(entries[j].TS)
			}
			return entries[i].UUID < entries[j].UUID
		})
		done := map[string]bool{}
		for i, e := range entries {
			if !e.RloqEmpty || done[e.Key] {
				continue
			}
			done[e.Key] = true
			answered := false
			for _, later := range entries[i+1:] {
				if later.Key == e.Key && later.Resolved {
					answered = true
				}
			}
			if askedLater(asked, group, e.Key, e.TS) {
				continue
			}
			r := e.run
			q := Question{ID: e.UUID + "#" + e.Key, Epic: r.epic, Channel: "file", Mode: r.mode, At: e.TS.UTC().Format(timeLayout),
				Story: lastStory(storyCalls, r.Session, e.TS, r.epic), Answered: answered, Wording: wording(e.Head), Session: r.Session}
			out = append(out, qrec{Question: q, ts: e.TS, group: group})
		}
	}
	return out
}

func askedLater(asked []qrec, group, key string, after time.Time) bool {
	for _, q := range asked {
		if q.group == group && q.ts.After(after) && strings.Contains(q.text, key) {
			return true
		}
	}
	return false
}

func assemble(x *extractor, runs []*bossRun, recs []qrec, journalBad []Unreadable) Snapshot {
	s := Snapshot{Candidates: []Candidate{}, Questions: []Question{}, Unattributed: []Unattributed{}, Unreadable: []Unreadable{}}
	count := map[string]int{}
	for _, q := range recs {
		count[q.group]++
		if q.Epic != "" {
			s.Questions = append(s.Questions, q.Question)
		}
	}
	sort.SliceStable(s.Questions, func(i, j int) bool {
		a, b := s.Questions[i], s.Questions[j]
		if a.At != b.At {
			return a.At < b.At
		}
		if a.Epic != b.Epic {
			return a.Epic < b.Epic
		}
		return a.ID < b.ID
	})
	cands := map[string]*Candidate{}
	for _, r := range runs {
		if r.epic == "" {
			s.Unattributed = append(s.Unattributed, Unattributed{Session: r.Session, AgentID: r.AgentID, Detected: count[r.group]})
			continue
		}
		c := cands[r.epic]
		if c == nil {
			c = &Candidate{Epic: r.epic, Detected: count[r.epic]}
			cands[r.epic] = c
			if r.found {
				c.Replay = replayAnchor(r.info.cwd, r.info.branch, r.At)
			}
		}
		if !r.found {
			c.PurgedRuns++
		}
		if at := r.At.UTC().Format(timeLayout); at > c.LastCall {
			c.LastCall = at
		}
	}
	for _, c := range cands {
		s.Candidates = append(s.Candidates, *c)
	}
	sort.Slice(s.Candidates, func(i, j int) bool { return s.Candidates[i].Epic < s.Candidates[j].Epic })
	sort.Slice(s.Unattributed, func(i, j int) bool {
		a, b := s.Unattributed[i], s.Unattributed[j]
		return a.Session+"/"+a.AgentID < b.Session+"/"+b.AgentID
	})
	s.Unreadable = append(s.Unreadable, journalBad...)
	for f, n := range x.bad {
		s.Unreadable = append(s.Unreadable, Unreadable{File: f, Lines: n})
	}
	sort.Slice(s.Unreadable, func(i, j int) bool { return s.Unreadable[i].File < s.Unreadable[j].File })
	return s
}

func runExtract(claudeDir, dir string, stdout, stderr io.Writer) int {
	s, err := buildSnapshot(claudeDir, dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := writeJSON(filepath.Join(dir, snapshotFile), s); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	cs := append([]Candidate(nil), s.Candidates...)
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Detected > cs[j].Detected })
	for _, c := range cs {
		line := fmt.Sprintf("%s %d %s", c.Epic, c.Detected, map[bool]string{true: "replayable", false: "not replayable"}[c.Replay != nil])
		if c.PurgedRuns > 0 {
			line += " lower bound"
		}
		fmt.Fprintln(stdout, line)
	}
	for _, u := range s.Unattributed {
		fmt.Fprintf(stdout, "unattributed %s %s %d\n", u.Session, u.AgentID, u.Detected)
	}
	for _, u := range s.Unreadable {
		fmt.Fprintf(stdout, "unreadable %s %d\n", u.File, u.Lines)
	}
	return 0
}

/* ---------- report ---------- */

var causes = []Cause{"rloq-in-atw", "fixable-bug", "brainstorm-reintegration", "other"}
var causeLabel = map[Cause]string{"rloq-in-atw": "RLOQ en ATW", "fixable-bug": "bug corrigeable", "brainstorm-reintegration": "réintégration d'un brainstorm", "other": "autre"}
var channels = []Channel{"question-tool", "end-of-turn", "file", "relay"}

const decisionLabel = "décision à trancher"

var stopList = regexp.MustCompile(`motifs : ([^.]+)\.`)

func stopLabels(dir string) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "..", epicFile))
	if err != nil {
		return nil, err
	}
	m := stopList.FindSubmatch(b)
	if m == nil {
		return nil, errors.New("liste des sept motifs introuvable dans " + epicFile)
	}
	labels := strings.Split(string(m[1]), ", ")
	if len(labels) != 7 {
		return nil, fmt.Errorf("%s : %d motifs lus, sept attendus", epicFile, len(labels))
	}
	return labels, nil
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

type standing struct {
	c      Candidate
	qs     []Question
	judged bool
	kept   []Question
	count  int
}

func validJudgement(j Judgement) bool {
	if j.Stop != nil && (*j.Stop < 1 || *j.Stop > 7 || strings.TrimSpace(j.Reason) == "") {
		return false
	}
	for _, c := range causes {
		if j.Cause == c {
			return true
		}
	}
	return false
}

func standings(s Snapshot, judged map[string]Judgement) []*standing {
	var out []*standing
	for _, c := range s.Candidates {
		st := &standing{c: c, judged: true}
		for _, q := range s.Questions {
			if q.Epic != c.Epic {
				continue
			}
			st.qs = append(st.qs, q)
			j, ok := judged[q.ID]
			if !ok {
				st.judged = false
			} else if j.Kept {
				st.kept = append(st.kept, q)
			}
		}
		st.count = len(st.qs)
		if st.judged {
			st.count = len(st.kept)
		}
		out = append(out, st)
	}
	return out
}

func sortStandings(sts []*standing) {
	sort.SliceStable(sts, func(i, j int) bool {
		a, b := sts[i], sts[j]
		if a.count != b.count {
			return a.count > b.count
		}
		if a.c.LastCall != b.c.LastCall {
			return a.c.LastCall > b.c.LastCall
		}
		return a.c.Epic < b.c.Epic
	})
}

func runReport(dir string, stdout, stderr io.Writer) int {
	var snap Snapshot
	if err := readJSON(filepath.Join(dir, snapshotFile), &snap); err != nil {
		fmt.Fprintln(stderr, "snapshot illisible :", err)
		return 1
	}
	var jf JudgementFile
	if err := readJSON(filepath.Join(dir, judgementFile), &jf); err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "jugements illisibles :", err)
		return 1
	}
	labels, err := stopLabels(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	judged := map[string]Judgement{}
	for _, j := range jf.Judgements {
		judged[j.ID] = j
	}
	all := standings(snap, judged)
	sortStandings(all)
	var replayable []*standing
	for _, st := range all {
		if st.c.Replay != nil {
			replayable = append(replayable, st)
		}
	}
	if len(replayable) == 0 {
		fmt.Fprintln(stderr, "aucune épique candidate n'est rejouable")
		return 1
	}
	lead := replayable[0]
	if !lead.judged {
		var missing []string
		for _, q := range lead.qs {
			if _, ok := judged[q.ID]; !ok {
				missing = append(missing, q.ID)
			}
		}
		fmt.Fprintf(stderr, "épique à juger : %s (%d questions sans jugement : %s)\n", lead.c.Epic, len(missing), strings.Join(missing, ", "))
		return 1
	}
	var invalid []string
	for _, q := range lead.kept {
		if !validJudgement(judged[q.ID]) {
			invalid = append(invalid, q.ID)
		}
	}
	if len(invalid) > 0 {
		fmt.Fprintf(stderr, "jugements invalides pour l'épique %s : %s\n", lead.c.Epic, strings.Join(invalid, ", "))
		return 1
	}
	text := renderReport(snap, all, lead, judged, labels, jf.Conclusion)
	if err := os.WriteFile(filepath.Join(dir, reportFile), []byte(text), 0o644); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, "épique retenue :", lead.c.Epic)
	return 0
}

func classOf(j Judgement, labels []string) string {
	if j.Stop == nil {
		return decisionLabel
	}
	return fmt.Sprintf("motif %d, %s", *j.Stop, labels[*j.Stop-1])
}

func questionsLabel(n int) string {
	if n > 1 {
		return fmt.Sprintf("%d questions", n)
	}
	return fmt.Sprintf("%d question", n)
}

func percent(n, total int) int {
	if total == 0 {
		return 0
	}
	return (200*n + total) / (2 * total)
}

func renderReport(snap Snapshot, all []*standing, lead *standing, judged map[string]Judgement, labels []string, conclusion string) string {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	p("# Mesure de départ des questions du Boss")
	p("")
	p("Source : journal action-audit et transcripts de session, lus par `baseline.go extract`. Jugements : `%s`.", judgementFile)
	p("")
	p("## Épiques candidates")
	p("")
	anyPurged := false
	for _, st := range all {
		line := fmt.Sprintf("- %s : %s", st.c.Epic, questionsLabel(st.count))
		if !st.judged {
			line += " détectées, non jugées"
		}
		if st.c.PurgedRuns > 0 {
			line += " (borne inférieure)"
			anyPurged = true
		}
		switch {
		case st == lead:
			line += " — retenue"
		case st.c.Replay == nil:
			line += " — écartée : non rejouable"
		case st.count == lead.count:
			line += fmt.Sprintf(" — écartée : à égalité avec %s, lancement plus ancien", lead.c.Epic)
		default:
			line += " — écartée : moins de questions"
		}
		p("%s", line)
	}
	if len(snap.Unattributed) > 0 {
		p("")
		p("Lancements sans épique, hors de toute candidate :")
		for _, u := range snap.Unattributed {
			p("- session %s, agent %s : %s détectées", u.Session, u.AgentID, questionsLabel(u.Detected))
		}
	}
	p("")
	p("## Épique retenue : %s", lead.c.Epic)
	p("")
	rp := lead.c.Replay
	p("- Rejeu : commit %s sur la branche %s, dépôt %s", rp.Commit, rp.Branch, rp.Repo)
	p("")
	p("## Questions")
	p("")
	kept := append([]Question(nil), lead.kept...)
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].At != kept[j].At {
			return kept[i].At < kept[j].At
		}
		return kept[i].ID < kept[j].ID
	})
	for _, q := range kept {
		j := judged[q.ID]
		story := q.Story
		if story == "" {
			story = j.Story
		}
		if story == "" {
			story = "sans story"
		}
		ch := string(q.Channel)
		if q.Via != "" {
			ch += " via " + string(q.Via)
		}
		answered := "répondue"
		if !q.Answered {
			answered = "sans réponse"
		}
		mode := "ATW"
		if q.Mode != "atw" {
			mode = "hors ATW"
		}
		p("- %s — %s — %s — %s — %s — « %s » — %s — cause : %s — %s", strings.Replace(q.At[:16], "T", " ", 1), story, ch, mode, answered, q.Wording, classOf(j, labels), causeLabel[j.Cause], j.Reason)
	}
	p("")
	p("## Totaux")
	for _, g := range []struct {
		title string
		keep  func(Question) bool
	}{
		{"Toutes origines", func(Question) bool { return true }},
		{"ATW", func(q Question) bool { return q.Mode == "atw" }},
		{"Hors ATW", func(q Question) bool { return q.Mode != "atw" }},
	} {
		var qs []Question
		for _, q := range kept {
			if g.keep(q) {
				qs = append(qs, q)
			}
		}
		p("")
		p("### %s : %s", g.title, questionsLabel(len(qs)))
		p("")
		p("Par canal :")
		for _, ch := range channels {
			n, via := 0, map[Channel]int{}
			for _, q := range qs {
				if q.Channel == ch {
					n++
					via[q.Via]++
				}
			}
			line := fmt.Sprintf("- %s : %d", ch, n)
			if ch == "relay" && n > 0 {
				line += fmt.Sprintf(" (via question-tool : %d, via end-of-turn : %d)", via["question-tool"], via["end-of-turn"])
			}
			p("%s", line)
		}
		p("")
		p("Par classe :")
		stops, decisions := make([]int, 7), 0
		for _, q := range qs {
			if s := judged[q.ID].Stop; s == nil {
				decisions++
			} else {
				stops[*s-1]++
			}
		}
		for i, n := range stops {
			if n > 0 {
				p("- motif %d, %s : %d", i+1, labels[i], n)
			}
		}
		p("- %s : %d sur %d (%d %%)", decisionLabel, decisions, len(qs), percent(decisions, len(qs)))
		p("")
		p("Par cause :")
		for _, c := range causes {
			n := 0
			for _, q := range qs {
				if judged[q.ID].Cause == c {
					n++
				}
			}
			p("- %s : %d", causeLabel[c], n)
		}
	}
	p("")
	if anyPurged {
		p("## Borne inférieure")
		p("")
		p("Des sessions du Boss sont déjà purgées pour les épiques marquées plus haut : leurs décomptes sont des bornes inférieures.")
		p("")
	}
	p("## Conclusion")
	p("")
	p("%s", strings.TrimSpace(conclusion))
	return b.String()
}
