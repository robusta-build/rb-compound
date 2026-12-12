// Package bulker — the bulk round trip: gathers the Open Questions & Gaps of an epic folder into <epic>.bulk.md, copies the filled Answers back into their sources.
//
// Design: features/frontmatter/frontmatter-bulker/frontmatter-bulker.design.md
// Requirements: R-FRONTBULKER-01, R-FRONTBULKER-02, R-FRONTBULKER-03, R-FRONTBULKER-04, R-FRONTBULKER-21, R-FRONTBULKER-22, R-FRONTBULKER-23, R-FRONTBULKER-24, R-FRONTBULKER-41, R-FRONTBULKER-42, R-FRONTBULKER-43, R-FRONTBULKER-44, R-FRONTBULKER-61, R-FRONTBULKER-62, R-FRONTBULKER-63, R-FRONTBULKER-81, R-FRONTBULKER-82, R-FRONTBULKER-83, R-FRONTBULKER-85
//
// Design: features/agent-iteration/boss-update/boss-update.design.md
// Requirements: R-BOSSUPDATE-01, R-BOSSUPDATE-02, R-BOSSUPDATE-03
//
// Design: features/agent-iteration-2/__done/answer-resolve/answer-resolve.design.md
// Requirements: R-ANSWERRESOLVE-01, R-ANSWERRESOLVE-02, R-ANSWERRESOLVE-03, R-ANSWERRESOLVE-04, R-ANSWERRESOLVE-05, R-ANSWERRESOLVE-06, R-ANSWERRESOLVE-07
//
// Design: features/agent-iteration-3/infix-grammar/infix-grammar.design.md
// Requirements: R-INFIXGRAMMAR-21, R-INFIXGRAMMAR-22, R-INFIXGRAMMAR-23, R-INFIXGRAMMAR-24
//
// Design: features/agent-iteration-3/epic-done/epic-done.design.md
// Requirements: R-EPICDONE-82
package bulker

import (
	"os"
	"time"
)

// Options of one run. Cwd anchors the project boundary; Today is the bulk's Last update.
type Options struct {
	Cwd    string
	Today  string // YYYY-MM-DD
	DryRun bool
	// IfExists makes Resolve return at once when no bulk is on disk.
	IfExists bool
}

// Phase of a report: a gathering is "refresh", the copy of the Answers is "resolve".
type Phase string

// BulkOutcome is what the run did to the bulk: "written", "unchanged", "deleted" or "none".
type BulkOutcome struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

// EntryRef names one entry: its key (null when keyless), its head line and its source document.
type EntryRef struct {
	Key    *string `json:"key"`
	Head   string  `json:"head"`
	Source string  `json:"source"`
}

// SkippedEntry is an entry the run left alone, with the reason.
type SkippedEntry struct {
	EntryRef
	Reason string `json:"reason"`
}

// RefusedEntry is an entry the preflight refused, with the label of its reason.
type RefusedEntry struct {
	EntryRef
	Reason string `json:"reason"`
	Label  string `json:"label"`
}

// ParseError is a document or a bulk the grammar refused.
type ParseError struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

// Report is the JSON report, version 2: field order and json names of the TypeScript Report.
type Report struct {
	Version    int            `json:"version"`
	Phase      Phase          `json:"phase"`
	Target     string         `json:"target"`
	ExitCode   int            `json:"exitCode"`
	Bulk       BulkOutcome    `json:"bulk"`
	Applied    []EntryRef     `json:"applied"`
	Pending    []EntryRef     `json:"pending"`
	Skipped    []SkippedEntry `json:"skipped"`
	Refused    []RefusedEntry `json:"refused"`
	Unparsable []ParseError   `json:"unparsable"`
	Warnings   []string       `json:"warnings"`
	FollowUps  []string       `json:"followUps"`
}

func newRunner(opts Options) runner {
	cwd := opts.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	today := opts.Today
	if today == "" {
		today = time.Now().UTC().Format("2006-01-02")
	}
	return runner{env: hostEnv(cwd), today: today, dryRun: opts.DryRun, ifExists: opts.IfExists}
}

// Gather rebuilds <epic>.bulk.md from the sources; it never opens a source for writing.
func Gather(target string, opts Options) Report { return newRunner(opts).refresh(target) }

// Resolve copies the filled Answers of the bulk into their sources, then rebuilds the bulk; IfExists with no bulk on disk reads and writes nothing.
func Resolve(target string, opts Options) Report { return newRunner(opts).resolve(target) }
