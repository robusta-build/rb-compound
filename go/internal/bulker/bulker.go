// Package bulker — the bulk round trip: gathers the Open Questions & Gaps of an epic folder into the YAML form <epic>.bulk.yaml or the Markdown form <epic>.bulk.md, shows the YAML form without writing it, converts one form into the other, copies the filled Answers back into their sources.
//
// Design: features/frontmatter/__done/frontmatter-bulker/frontmatter-bulker.design.md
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
// Design: features/agent-iteration-3/__done/epic-done/epic-done.design.md
// Requirements: R-EPICDONE-82
//
// Design: features/frontmatter/__done/bulker-yaml/bulker-yaml.design.md
// Requirements: R-BULKERYAML-01, R-BULKERYAML-02, R-BULKERYAML-03, R-BULKERYAML-04, R-BULKERYAML-05, R-BULKERYAML-06, R-BULKERYAML-07, R-BULKERYAML-21, R-BULKERYAML-22, R-BULKERYAML-23, R-BULKERYAML-24, R-BULKERYAML-25, R-BULKERYAML-26, R-BULKERYAML-27, R-BULKERYAML-28, R-BULKERYAML-29, R-BULKERYAML-41, R-BULKERYAML-42, R-BULKERYAML-43, R-BULKERYAML-44, R-BULKERYAML-45, R-BULKERYAML-61, R-BULKERYAML-62, R-BULKERYAML-63, R-BULKERYAML-64, R-BULKERYAML-65, R-BULKERYAML-66, R-BULKERYAML-81, R-BULKERYAML-82, R-BULKERYAML-83, R-BULKERYAML-84, R-BULKERYAML-85, R-BULKERYAML-121, R-BULKERYAML-122
//
// Design: features/frontmatter/bulker-show/bulker-show.design.md
// Requirements: R-BULKER_SHOW-01, R-BULKER_SHOW-02, R-BULKER_SHOW-03, R-BULKER_SHOW-21, R-BULKER_SHOW-22, R-BULKER_SHOW-23, R-BULKER_SHOW-24, R-BULKER_SHOW-41, R-BULKER_SHOW-42, R-BULKER_SHOW-43, R-BULKER_SHOW-61, R-BULKER_SHOW-62, R-BULKER_SHOW-63, R-BULKER_SHOW-81
package bulker

import (
	"os"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/rbcversion"
)

// Form names a form of the bulk: the YAML form <epic>.bulk.yaml or the Markdown form <epic>.bulk.md.
type Form string

const (
	FormYAML     Form = "yaml"
	FormMarkdown Form = "markdown"
)

// Options of one run. Cwd anchors the project boundary; Today is the Markdown Last update; Version is the rbc of the YAML form.
type Options struct {
	Cwd     string
	Today   string // YYYY-MM-DD
	Version string // "" takes rbcversion.Current()
	DryRun  bool
	// IfExists makes Gather and Resolve return at once when no form is on disk, and lets Gather name no form.
	IfExists bool
}

// Phase of a report: a gathering is "refresh", the copy of the Answers is "resolve", a conversion is "convert".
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
	BulkYaml   *BulkOutcome   `json:"bulkYaml,omitempty"`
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
	version := opts.Version
	if version == "" {
		version = rbcversion.Current()
	}
	return runner{env: hostEnv(cwd), today: today, version: version, dryRun: opts.DryRun, ifExists: opts.IfExists}
}

// Gather writes each form of forms from the sources and rewrites each form on disk; it never opens a source for writing. No form is a usage refusal, unless IfExists.
func Gather(target string, forms []Form, opts Options) Report {
	return newRunner(opts).refresh(target, forms)
}

// Resolve copies the filled Answers of the forms on disk into their sources, then rebuilds or deletes each form on disk; IfExists with no form on disk reads and writes nothing.
func Resolve(target string, opts Options) Report { return newRunner(opts).resolve(target) }

// Convert writes the to form of the bulk of bulkFile, from the forms on disk and the epic, and rewrites each form on disk.
func Convert(bulkFile string, to Form, opts Options) Report {
	return newRunner(opts).convert(bulkFile, to)
}
