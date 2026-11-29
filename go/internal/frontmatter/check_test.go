package frontmatter

import (
	"reflect"
	"testing"
)

type shortFinding struct {
	Line   int
	Sev    Severity
	Reason Reason
	Key    string
}

func shorts(fs []Finding) []shortFinding {
	var out []shortFinding
	for _, f := range fs {
		out = append(out, shortFinding{f.Line, f.Severity, f.Reason, f.Key})
	}
	return out
}

func TestCheckNoBlockIsOneError(t *testing.T) {
	for _, text := range []string{"", "# S\n**Infix :** X\n", "\uFEFF# S"} {
		fs := Check("story", "a.story.md", text)
		want := []Finding{{File: "a.story.md", Line: 1, Severity: "error", Reason: NoFrontmatter}}
		if !reflect.DeepEqual(fs, want) {
			t.Errorf("%q: %v", text, fs)
		}
	}
}

func TestCheckUnreadableBlockKeepsTheParserReason(t *testing.T) {
	fs := Check("story", "a.story.md", "---\nfeature: f\ninfix:\n  - a\n---\n")
	want := []shortFinding{{4 - 1, "error", StructuredValue, ""}}
	if !reflect.DeepEqual(shorts(fs), want) {
		t.Errorf("%v", fs)
	}
	fs = Check("story", "a.story.md", "---\nfeature: f\n")
	if len(fs) != 1 || fs[0].Reason != UnclosedBlock || fs[0].Line != 1 {
		t.Errorf("%v", fs)
	}
}

func TestCheckFindingsInLineOrder(t *testing.T) {
	text := "---\nlastUpdate: 2026-13-01\nfeature: f\nstatus: WIP\nepic: e\n# note\ninfix: X\n---\n# S\n**Infix :** Y\n## A\n**Infix :** Z\n"
	got := shorts(Check("story", "a.story.md", text))
	want := []shortFinding{
		{2, "error", BadValue, "lastUpdate"},
		{4, "error", StatusOutOfSet, "status"},
		{5, "warning", UnknownKey, "epic"},
		{6, "warning", RepairedLine, ""},
		{10, "warning", BoldMarker, "infix"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckMissingKeysAtLineOne(t *testing.T) {
	got := shorts(Check("story", "a.story.md", "---\nfeature: f\n---\n"))
	want := []shortFinding{{1, "error", MissingKey, "lastUpdate"}, {1, "error", MissingKey, "infix"}, {1, "error", MissingKey, "status"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckLegacyStoryAndShortCommitAreValid(t *testing.T) {
	ok := "---\nlastUpdate: '2026-11-28'\nfeature: f\ninfix: X\nstatus: LANDED\nstatusDate: '2026-05-01'\ncommit: 'abc1234'\n---\n"
	if fs := Check("story", "a", ok); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
	done := "---\nlastUpdate: '2026-11-28'\nfeature: f\ninfix: X\nstatus: DONE\nstatusDate: '2026-11-20'\n---\nStatus note: commit abc on main\n"
	if fs := Check("story", "a", done); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
}

func TestCheckCommaInLinkAndUnknownKeyAreWarnings(t *testing.T) {
	text := "---\nlastUpdate: '2026-11-28'\nfeature: f\ninfix: X\nstatus: DRAFT\nsources: '[a, b](./a.md)'\nstatusDate: '2026-01-01'\n---\n"
	got := shorts(Check("design", "a", text))
	want := []shortFinding{{6, "warning", CommaInLink, "sources"}, {7, "warning", UnknownKey, "statusDate"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckEpicCarryingModuleIsAnUnknownKeyWarning(t *testing.T) {
	text := "---\nlastUpdate: '2026-11-28'\nepic: e\ninfix: E\nversion: MVP\nmodule: go\n---\n"
	got := shorts(Check("epic", "e", text))
	want := []shortFinding{{6, "warning", UnknownKey, "module"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckBoldMarkerOnlyInTheHeaderZoneAndNeverFromABom(t *testing.T) {
	text := "\uFEFF---\ninfix: X\nlastUpdate: '2026-11-28'\nfeature: f\nstatus: ACTIVE\n---\n# S\n**Status :** DONE\n"
	got := shorts(Check("story", "a", text))
	want := []shortFinding{{8, "warning", BoldMarker, "status"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	quoted := "---\ninfix: X\nlastUpdate: '2026-11-28'\nfeature: f\nstatus: ACTIVE\n---\n## A\n**Status :** DONE\n"
	if fs := Check("story", "a", quoted); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
}
