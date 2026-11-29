package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

type ReviewReason string

const (
	EmptyReview       ReviewReason = "empty review"
	ReportMissing     ReviewReason = "missing"
	ReportInvalid     ReviewReason = "invalid"
	ReportedUnchanged ReviewReason = "changed by no commit of the branch"
	Unreported        ReviewReason = "in no report"
	StoryNoInfix      ReviewReason = "no infix"
	StoryNoAC         ReviewReason = "no AC"
	ACNotCited        ReviewReason = "cited by no test and no report"
	BoundariesFailed  ReviewReason = "boundaries"
)

// reviewOrder is the order of the groups of lines printed by `check report`.
var reviewOrder = []ReviewReason{
	EmptyReview, ReportMissing, ReportInvalid, ReportedUnchanged, Unreported,
	StoryNoInfix, StoryNoAC, ACNotCited, BoundariesFailed,
}

type ReviewFailure struct {
	Subject string // agent id, file, story path, AC id, or "" for EmptyReview
	Reason  ReviewReason
	Value   string // file, field rule, story path or boundaries line, per reason
}

type ReviewInput struct {
	Dir  string // any directory of the worktree
	Epic string // epic file path; empty: the epic of the branch
}

// Line is the stdout line of `check report` for one failure.
func (f ReviewFailure) Line() string {
	switch f.Reason {
	case EmptyReview:
		return "empty review: no committed change since " + f.Value
	case ReportMissing:
		return "report " + f.Subject + ": missing"
	case ReportInvalid:
		return "report " + f.Subject + ": invalid " + f.Value
	case ReportedUnchanged:
		return "report " + f.Subject + ": " + f.Value + " changed by no commit of the branch"
	case Unreported:
		return "diff: " + f.Subject + " in no report"
	case StoryNoInfix, StoryNoAC:
		return "story " + f.Subject + ": " + string(f.Reason)
	case ACNotCited:
		return "AC " + f.Subject + " (" + f.Value + "): cited by no test and no report"
	}
	return "boundaries: " + f.Value
}

// exemptFromReports are the path prefixes of the files no run report lists.
var exemptFromReports = []string{"go/bin/", StateFile, ReportsDir + "/", VerdictFile}

type currentReport struct {
	id    string
	files []string
	raw   string
}

// CheckReport compares the current run reports with the committed net diff and the ACs of the epic; empty means pass.
func CheckReport(in ReviewInput) ([]ReviewFailure, error) {
	top, err := runGit(in.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, in.Dir)
	}
	epicFile, epicName, err := resolveEpic(BoundariesInput{Dir: in.Dir, Epic: in.Epic}, top)
	if err != nil {
		return nil, err
	}
	base, err := mergeBase(top, "")
	if err != nil {
		return nil, err
	}
	netDiff, err := gitList(top, "diff", "--name-only", "--no-renames", "-z", base, "HEAD")
	if err != nil {
		return nil, err
	}
	if len(netDiff) == 0 {
		short, _ := runGit(top, "rev-parse", "--short", base)
		return []ReviewFailure{{Reason: EmptyReview, Value: short}}, nil
	}
	touched, err := gitList(top, "log", "--name-only", "--no-renames", "-z", "--format=", base+"..HEAD")
	if err != nil {
		return nil, err
	}
	reports, failures := readCurrentReports(top)
	failures = append(failures, unchangedFacts(top, reports, touched)...)
	failures = append(failures, unreportedFacts(top, netDiff, reports, path.Dir(epicName))...)
	storyFailures, err := storyFacts(top, epicFile, netDiff, reports)
	if err != nil {
		return nil, err
	}
	failures = append(failures, storyFailures...)
	boundaryFailures, err := boundariesFacts(in, epicFile)
	if err != nil {
		return nil, err
	}
	failures = append(failures, boundaryFailures...)
	sortReview(failures)
	return failures, nil
}

func sortReview(failures []ReviewFailure) {
	rank := map[ReviewReason]int{}
	for i, reason := range reviewOrder {
		rank[reason] = i
	}
	sort.SliceStable(failures, func(i, j int) bool {
		a, b := failures[i], failures[j]
		if rank[a.Reason] != rank[b.Reason] {
			return rank[a.Reason] < rank[b.Reason]
		}
		return a.Line() < b.Line()
	})
}

// readCurrentReports reads the report of each run record of `.harness-reports/.runs`.
func readCurrentReports(top string) ([]currentReport, []ReviewFailure) {
	records, _ := os.ReadDir(filepath.Join(top, ReportsDir, runsDir))
	var reports []currentReport
	var failures []ReviewFailure
	for _, record := range records {
		id, isJSON := strings.CutSuffix(record.Name(), ".json")
		if record.IsDir() || !isJSON {
			continue
		}
		data, err := os.ReadFile(filepath.Join(top, ReportsDir, id+".json"))
		if err != nil || isStub(data) {
			failures = append(failures, ReviewFailure{Subject: id, Reason: ReportMissing})
			continue
		}
		report := currentReport{id: id, raw: string(data)}
		rep, err := decodeReport(data)
		if err != nil {
			failures = append(failures, ReviewFailure{Subject: id, Reason: ReportInvalid, Value: err.Error()})
		} else {
			report.files = rep.Files
		}
		reports = append(reports, report)
	}
	return reports, failures
}

func isStub(data []byte) bool {
	var stub struct {
		Missing bool `json:"missing"`
	}
	return json.Unmarshal(data, &stub) == nil && stub.Missing
}

// normalizeReported is the repository-relative path with `/`; false when it lies outside the worktree.
func normalizeReported(top, file string) (string, bool) {
	p := strings.ReplaceAll(file, "\\", "/")
	if strings.HasPrefix(p, "/") || (len(p) > 1 && p[1] == ':') {
		rel, err := filepath.Rel(filepath.ToSlash(top), p)
		if err != nil || strings.HasPrefix(filepath.ToSlash(rel), "../") {
			return p, false
		}
		p = filepath.ToSlash(rel)
	}
	p = path.Clean(p)
	return p, p != ".." && !strings.HasPrefix(p, "../")
}

func unchangedFacts(top string, reports []currentReport, touched []string) []ReviewFailure {
	touchedSet := map[string]bool{}
	for _, file := range touched {
		touchedSet[strings.Trim(file, "\n")] = true
	}
	var failures []ReviewFailure
	for _, report := range reports {
		for _, file := range report.files {
			if p, inside := normalizeReported(top, file); !inside || !touchedSet[p] {
				failures = append(failures, ReviewFailure{Subject: report.id, Reason: ReportedUnchanged, Value: p})
			}
		}
	}
	return failures
}

func unreportedFacts(top string, netDiff []string, reports []currentReport, epicDir string) []ReviewFailure {
	reported := map[string]bool{}
	for _, report := range reports {
		for _, file := range report.files {
			p, _ := normalizeReported(top, file)
			reported[p] = true
		}
	}
	var failures []ReviewFailure
	for _, file := range netDiff {
		if !reported[file] && !exemptFromReport(file, epicDir) {
			failures = append(failures, ReviewFailure{Subject: file, Reason: Unreported})
		}
	}
	return failures
}

func exemptFromReport(file, epicDir string) bool {
	if file == path.Join(epicDir, "decisions-and-questions.md") {
		return true
	}
	for _, prefix := range exemptFromReports {
		if strings.HasPrefix(file, prefix) {
			return true
		}
	}
	return false
}

func storyFacts(top, epicFile string, netDiff []string, reports []currentReport) ([]ReviewFailure, error) {
	var stories []string
	_ = filepath.WalkDir(filepath.Dir(epicFile), func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && d.Name() == "__done":
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(d.Name(), ".story.md"):
			stories = append(stories, p)
		}
		return nil
	})
	evidence := citationText(top, netDiff, reports)
	var failures []ReviewFailure
	for _, story := range stories {
		name := relativeTo(top, story)
		content, err := os.ReadFile(story)
		if err != nil {
			return nil, err
		}
		infix := storyInfix(string(content))
		if infix == "" {
			failures = append(failures, ReviewFailure{Subject: name, Reason: StoryNoInfix})
			continue
		}
		acs := storyACs(string(content), infix)
		if len(acs) == 0 {
			failures = append(failures, ReviewFailure{Subject: name, Reason: StoryNoAC})
		}
		for _, ac := range acs {
			if !cites(evidence, ac) {
				failures = append(failures, ReviewFailure{Subject: ac, Reason: ACNotCited, Value: name})
			}
		}
	}
	return failures, nil
}

func storyInfix(text string) string {
	doc, _, err := frontmatter.Parse(text)
	if err != nil {
		return ""
	}
	infix, _ := doc.Meta.Get("infix")
	return strings.TrimSpace(infix)
}

func storyACs(text, infix string) []string {
	found := map[string]bool{}
	for _, match := range regexp.MustCompile(`AC-`+regexp.QuoteMeta(infix)+`-\d+`).FindAllString(text, -1) {
		found[match] = true
	}
	var acs []string
	for ac := range found {
		acs = append(acs, ac)
	}
	sort.Strings(acs)
	return acs
}

// citationText is the test files of the net diff read at HEAD, then the raw text of the current reports.
func citationText(top string, netDiff []string, reports []currentReport) string {
	var text strings.Builder
	for _, file := range netDiff {
		if !isTestFile(file) {
			continue
		}
		if content, err := rawGit(top, "show", "HEAD:"+file); err == nil {
			text.WriteString(content)
			text.WriteString("\n")
		}
	}
	for _, report := range reports {
		text.WriteString(report.raw)
		text.WriteString("\n")
	}
	return text.String()
}

func cites(text, ac string) bool {
	return regexp.MustCompile(regexp.QuoteMeta(ac) + `(?:[^0-9]|$)`).MatchString(text)
}

var testNames = []string{"*_test.*", "*.test.*", "*.spec.*", "test_*", "*Test.*", "*Tests.*", "*IT.*"}

func isTestFile(file string) bool {
	segments := strings.Split(file, "/")
	for _, segment := range segments[:len(segments)-1] {
		switch segment {
		case "test", "tests", "__tests__", "spec", "testdata":
			return true
		}
	}
	for _, pattern := range testNames {
		if ok, _ := path.Match(pattern, segments[len(segments)-1]); ok {
			return true
		}
	}
	return false
}

func boundariesFacts(in ReviewInput, epicFile string) ([]ReviewFailure, error) {
	text, err := os.ReadFile(epicFile)
	if err != nil {
		return nil, err
	}
	carriesMode := false
	for _, block := range ReadEpicBoundaries(string(text)) {
		carriesMode = carriesMode || len(block.Modes) > 0
	}
	if !carriesMode {
		return nil, nil
	}
	failures, err := CheckBoundaries(BoundariesInput{Dir: in.Dir, Epic: in.Epic})
	if err != nil && !errors.Is(err, ErrNotRepository) {
		return nil, err
	}
	var out []ReviewFailure
	for _, failure := range failures {
		out = append(out, ReviewFailure{Reason: BoundariesFailed, Value: failure.Line()})
	}
	return out, err
}
