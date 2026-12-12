package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/infix"
)

var replayLimits = []string{
	"A key the replay does not reproduce counts as not overturned.",
	"An end-of-turn question ends a headless turn, bounded by hookRelaunches.",
	"One model run is noisy: rerun before acting on a single rise.",
}

// BuildReplayReport reads the replay dir and the transcript; ErrNotReplay without replay.json.
func BuildReplayReport(dir, transcript string, now time.Time) (ReplayReport, error) {
	meta, err := readReplayMeta(dir)
	if err != nil {
		return ReplayReport{}, err
	}
	clone := filepath.Join(dir, replayCloneDir)
	data, err := os.ReadFile(transcript)
	if err != nil {
		return ReplayReport{}, fmt.Errorf("transcript: %w", err)
	}
	refusals, err := replayRefusals(clone)
	if err != nil {
		return ReplayReport{}, err
	}
	stops, complete := readReplayOutcome(clone)
	asked := mergeAsked(stops, readTranscriptQuestions(string(data)), readFileQuestions(clone, meta.RefCommit))
	r := ReplayReport{Version: 1, Epic: replayEpicName(meta.Epic), EpicPath: meta.EpicPath, Ref: meta.Ref, RefCommit: meta.RefCommit,
		BossCommit: meta.BossCommit, Date: now.Format("2006-01-02"), Complete: complete,
		Asked: asked, Refusals: refusals, Limits: append([]string(nil), replayLimits...)}
	r.Measures = ReplayMeasures{Questions: len(asked), OverturnedRulings: overturnedRulings(clone, meta)}
	for _, a := range asked {
		if a.Motive == 0 {
			r.Measures.OutOfList++
		}
	}
	if r.Measures.Questions > 0 {
		r.Measures.OutOfListShare = math.Round(float64(r.Measures.OutOfList)/float64(r.Measures.Questions)*100) / 100
	}
	return r, nil
}

func replayRefusals(clone string) ([]RefusalGroup, error) {
	journal, err := OpenJournal(clone)
	if err != nil {
		return nil, err
	}
	lines, err := journal.Read()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", DeniedFile, err)
	}
	type key struct {
		command string
		source  RefusalSource
	}
	counts := map[key]int{}
	for _, l := range lines {
		counts[key{strings.TrimSpace(l.Command), l.Source}]++
	}
	groups := []RefusalGroup{}
	for k, n := range counts {
		groups = append(groups, RefusalGroup{k.command, k.source, n})
	}
	sort.Slice(groups, func(i, j int) bool {
		a, b := groups[i], groups[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.Command != b.Command {
			return a.Command < b.Command
		}
		return a.Source < b.Source
	})
	return groups, nil
}

type askedText struct {
	Asked
	text string
}

// readReplayOutcome reads the state file raw: a motive outside 1..7 is an out-of-list stop, not an invalid file.
// It returns the run stop and every story stop, one entry each; the replay is complete on a run stop, finished, or a run with stories none of which runs.
func readReplayOutcome(clone string) (stops []askedText, complete bool) {
	data, err := os.ReadFile(filepath.Join(clone, StateFile))
	if err != nil {
		return nil, false
	}
	type rawStop struct {
		Motive json.RawMessage `json:"motive"`
		Detail string          `json:"detail"`
	}
	var raw struct {
		Stop    *rawStop `json:"stop"`
		Stories []struct {
			Story  string   `json:"story"`
			Status string   `json:"status"`
			Stop   *rawStop `json:"stop"`
		} `json:"stories"`
		Finished bool `json:"finished"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return nil, false
	}
	entry := func(at string, stop *rawStop) askedText {
		n, _ := strconv.Atoi(strings.TrimSpace(string(stop.Motive)))
		motive := StopMotive(0)
		if IsValid(StopMotive(n)) {
			motive = StopMotive(n)
		}
		return askedText{Asked{ChannelStop, at, motive, wordingOf(stop.Detail)}, stop.Detail}
	}
	if raw.Stop != nil {
		stops = append(stops, entry("state", raw.Stop))
	}
	running := false
	for _, story := range raw.Stories {
		if story.Stop != nil {
			stops = append(stops, entry("state:"+story.Story, story.Stop))
		}
		running = running || story.Status == string(StoryRunning)
	}
	return stops, raw.Stop != nil || raw.Finished || (len(raw.Stories) > 0 && !running)
}

func wordingOf(text string) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) > 100 {
		runes = runes[:100]
	}
	return string(runes)
}

type streamEvent struct {
	Type      string          `json:"type"`
	Subtype   string          `json:"subtype"`
	HookEvent string          `json:"hook_event"`
	Parent    json.RawMessage `json:"parent_tool_use_id"`
	Message   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type streamBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	Name  string `json:"name"`
	Input struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	} `json:"input"`
}

func (e streamEvent) fromMainAgent() bool {
	p := strings.TrimSpace(string(e.Parent))
	return p == "" || p == "null"
}

func (e streamEvent) endsATurn() bool {
	return e.Type == "result" || (e.Type == "system" && e.Subtype == "hook_started" && e.HookEvent == "Stop")
}

// readTranscriptQuestions reads the main-agent events only; unparsable lines are skipped.
func readTranscriptQuestions(transcript string) []askedText {
	var out []askedText
	sawAssistant, lastText, lastLine := false, "", 0
	for i, raw := range strings.Split(transcript, "\n") {
		var ev streamEvent
		if json.Unmarshal([]byte(raw), &ev) != nil || !ev.fromMainAgent() {
			continue
		}
		at := "transcript:" + strconv.Itoa(i+1)
		switch {
		case ev.Type == "assistant":
			sawAssistant = true
			var blocks []streamBlock
			_ = json.Unmarshal(ev.Message.Content, &blocks)
			for _, b := range blocks {
				switch {
				case b.Type == "text":
					lastText, lastLine = b.Text, i+1
				case b.Type == "tool_use" && b.Name == "AskUserQuestion":
					for _, q := range b.Input.Questions {
						out = append(out, askedText{Asked{ChannelQuestionTool, at, 0, wordingOf(q.Question)}, q.Question})
					}
					lastText = ""
				}
			}
		case ev.endsATurn():
			if sawAssistant && endsWithQuestion(lastText) {
				out = append(out, askedText{Asked{ChannelEndOfTurn, "transcript:" + strconv.Itoa(lastLine), 0, wordingOf(lastNonEmptyLine(lastText))}, lastText})
			}
			sawAssistant, lastText = false, ""
		}
	}
	return out
}

func lastNonEmptyLine(text string) string {
	lines := strings.Split(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return lines[i]
		}
	}
	return ""
}

func endsWithQuestion(text string) bool {
	return strings.Contains(lastNonEmptyLine(text), "?") && !strings.Contains(text, "Stopped: motive")
}

type fileEntry struct{ file, key, head string }

var (
	entryHead = regexp.MustCompile(`^-\s+(?:\*\*)?((?:OQ|Gap)-` + infix.Loose + `-\d+)(?:\*\*)?:(?:\*\*)?\s*(.*)$`)
	entryRloq = regexp.MustCompile(`(?i)^-\s+(?:\*\*)?rloq(?:\*\*)?\s*:\s*(?:\*\*)?\s*true\b`)
)

type parsedEntry struct {
	key, head string
	rloq      bool
}

func parseEntries(text string) []parsedEntry {
	var out []parsedEntry
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, " \r")
		if m := entryHead.FindStringSubmatch(line); m != nil {
			out = append(out, parsedEntry{key: m[1], head: m[2]})
			continue
		}
		if strings.HasPrefix(line, "#") {
			out = append(out, parsedEntry{})
			continue
		}
		if len(out) > 0 && entryRloq.MatchString(line) {
			out[len(out)-1].rloq = true
		}
	}
	var entries []parsedEntry
	for _, e := range out {
		if e.key != "" {
			entries = append(entries, e)
		}
	}
	return entries
}

// readFileQuestions lists the RLOQ entries born in the clone: in a commit past the ref commit or in the working tree, absent at the ref.
func readFileQuestions(clone, refCommit string) []askedText {
	seen := map[string]askedText{}
	atRef := map[string]map[string]bool{}
	known := func(file, key string) bool {
		keys, ok := atRef[file]
		if !ok {
			keys = map[string]bool{}
			if text, err := runGit(clone, "-c", "core.quotepath=false", "show", refCommit+":"+file); err == nil {
				for _, e := range parseEntries(text) {
					keys[e.key] = true
				}
			}
			atRef[file] = keys
		}
		return keys[key]
	}
	collect := func(file, text string) {
		for _, e := range parseEntries(text) {
			id := file + "#" + e.key
			if _, done := seen[id]; done || !e.rloq || known(file, e.key) {
				continue
			}
			seen[id] = askedText{Asked{ChannelFile, id, 0, wordingOf(e.head)}, e.head}
		}
	}
	for _, c := range clonedMarkdown(clone, refCommit) {
		if text, err := runGit(clone, "-c", "core.quotepath=false", "show", c.commit+":"+c.file); err == nil {
			collect(c.file, text)
		}
	}
	_ = filepath.WalkDir(clone, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && d.Name() == ".git":
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(path, ".md"):
			if text, readErr := os.ReadFile(path); readErr == nil {
				rel, _ := filepath.Rel(clone, path)
				collect(filepath.ToSlash(rel), string(text))
			}
		}
		return nil
	})
	out := make([]askedText, 0, len(seen))
	for _, a := range seen {
		out = append(out, a)
	}
	return out
}

type markdownAt struct{ commit, file string }

func clonedMarkdown(clone, refCommit string) []markdownAt {
	out, err := runGit(clone, "-c", "core.quotepath=false", "log", "--all", "^"+refCommit, "--no-merges", "--name-only", "--diff-filter=AM", "--format=@@%H")
	if err != nil {
		return nil
	}
	var files []markdownAt
	commit := ""
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "@@"):
			commit = line[2:]
		case strings.HasSuffix(line, ".md") && commit != "":
			files = append(files, markdownAt{commit, line})
		}
	}
	return files
}

// mergeAsked drops a file question cited by the stop or a transcript question, then sorts by channel and position.
func mergeAsked(stops, transcript, files []askedText) []Asked {
	all := append([]askedText(nil), stops...)
	all = append(all, transcript...)
	cited := func(key string) bool {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(key) + `\b`)
		for _, a := range all {
			if re.MatchString(a.text) {
				return true
			}
		}
		return false
	}
	for _, f := range files {
		if !cited(f.At[strings.LastIndex(f.At, "#")+1:]) {
			all = append(all, f)
		}
	}
	rank := map[ReplayChannel]int{ChannelStop: 0, ChannelQuestionTool: 1, ChannelEndOfTurn: 2, ChannelFile: 3}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i].Asked, all[j].Asked
		if a.Channel != b.Channel {
			return rank[a.Channel] < rank[b.Channel]
		}
		return atLess(a.At, b.At)
	})
	out := make([]Asked, len(all))
	for i, a := range all {
		out[i] = a.Asked
	}
	return out
}

func atLess(a, b string) bool {
	pa, na, oka := strings.Cut(a, ":")
	pb, nb, okb := strings.Cut(b, ":")
	if oka && okb && pa == pb {
		x, ex := strconv.Atoi(na)
		y, ey := strconv.Atoi(nb)
		if ex == nil && ey == nil {
			return x < y
		}
	}
	return a < b
}

// overturnedRulings counts the atw rulings of the clone whose last ruling in the real register is the user's.
func overturnedRulings(clone string, meta replayMeta) int {
	replayed := readRegisterFile(filepath.Join(clone, filepath.FromSlash(filepath.Dir(meta.EpicPath)), registerFile))
	real := readRegisterFile(filepath.Join(filepath.Dir(meta.Epic), registerFile))
	type id struct{ key, file string }
	last := map[id]string{}
	for _, r := range real.Rulings {
		last[id{r.Key, r.File}] = r.Origin
	}
	counted := map[id]bool{}
	for _, r := range replayed.Rulings {
		k := id{r.Key, r.File}
		if r.Origin == "atw" && r.Key != "" && last[k] == "user" {
			counted[k] = true
		}
	}
	return len(counted)
}

func readRegisterFile(path string) Register {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Register{}
	}
	return ReadRegister(string(data))
}
