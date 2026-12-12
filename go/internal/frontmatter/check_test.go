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
	text := "---\nresolved: 2026-13-01\nfeature: f\nstatus: WIP\nepic: e\n# note\ninfix: X\n---\n# S\n**Infix :** Y\n## A\n**Infix :** Z\n"
	got := shorts(Check("story", "a.story.md", text))
	want := []shortFinding{
		{2, "error", BadValue, "resolved"},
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
	want := []shortFinding{{1, "error", MissingKey, "infix"}, {1, "error", MissingKey, "status"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckLegacyStoryAndShortCommitAreValid(t *testing.T) {
	ok := "---\nfeature: f\ninfix: X\nstatus: LANDED\nstatusDate: '2026-05-01'\ncommit: 'abc1234'\n---\n"
	if fs := Check("story", "a", ok); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
	done := "---\nfeature: f\ninfix: X\nstatus: DONE\nstatusDate: '2026-11-20'\n---\nStatus note: commit abc on main\n"
	if fs := Check("story", "a", done); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
}

func TestCheckCommaInLinkAndUnknownKeyAreWarnings(t *testing.T) {
	text := "---\nfeature: f\ninfix: X\nstatus: DRAFT\nsources: '[a, b](./a.md)'\nstatusDate: '2026-01-01'\n---\n"
	got := shorts(Check("design", "a", text))
	want := []shortFinding{{5, "warning", CommaInLink, "sources"}, {6, "warning", UnknownKey, "statusDate"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckEpicCarryingModuleIsAnUnknownKeyWarning(t *testing.T) {
	text := "---\nepic: e\ninfix: E\nversion: MVP\nmodule: go\n---\n"
	got := shorts(Check("epic", "e", text))
	want := []shortFinding{{5, "warning", UnknownKey, "module"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckBoldMarkerOnlyInTheHeaderZoneAndNeverFromABom(t *testing.T) {
	text := "\uFEFF---\ninfix: X\nfeature: f\nstatus: ACTIVE\n---\n# S\n**Status :** DONE\n"
	got := shorts(Check("story", "a", text))
	want := []shortFinding{{7, "warning", BoldMarker, "status"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	quoted := "---\ninfix: X\nfeature: f\nstatus: ACTIVE\n---\n## A\n**Status :** DONE\n"
	if fs := Check("story", "a", quoted); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
}

func TestCheckTicketKey(t *testing.T) {
	story := "---\nfeature: f\ninfix: X\nticket: SBLF-73\nstatus: ACTIVE\n---\n"
	if fs := Check("story", "a.story.md", story); len(fs) != 0 {
		t.Fatalf("story: %v", fs)
	}
	epic := "---\nepic: e\ninfix: E\nticket: salf-89\nversion: MVP\n---\n"
	if fs := Check("epic", "a.epic.md", epic); len(fs) != 0 {
		t.Fatalf("epic: %v", fs)
	}
	bad := "---\nfeature: f\ninfix: X\nticket: SBLF 73\nstatus: ACTIVE\n---\n"
	fs := Check("story", "a.story.md", bad)
	if len(fs) != 1 || fs[0].Reason != BadValue || fs[0].Key != "ticket" || fs[0].Severity != SeverityError {
		t.Fatalf("bad: %+v", fs)
	}
	design := "---\nfeature: f\ninfix: X\nticket: A\nstatus: DRAFT\n---\n"
	fs = Check("design", "a.design.md", design)
	if len(fs) != 1 || fs[0].Reason != UnknownKey || fs[0].Key != "ticket" {
		t.Fatalf("design: %+v", fs)
	}
	empty := "---\nfeature: f\ninfix: X\nticket:\nstatus: ACTIVE\n---\n"
	for _, f := range Check("story", "a.story.md", empty) {
		if f.Severity == SeverityError {
			t.Fatalf("empty ticket: %+v", f)
		}
	}
}

func TestCheckCancelledEpicIsValidAndOtherEpicStatusIsAnError(t *testing.T) {
	ok := "---\nepic: e\ninfix: E\nversion: MVP\nstatus: cancelled\n---\n"
	if fs := Check("epic", "e", ok); len(fs) != 0 {
		t.Errorf("%v", fs)
	}
	got := shorts(Check("epic", "e", "---\nepic: e\ninfix: E\nversion: MVP\nstatus: DONE\n---\n"))
	if want := []shortFinding{{5, "error", StatusOutOfSet, "status"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}

func TestCheckCancelledStoryCarriesStatusDateOnly(t *testing.T) {
	text := "---\nfeature: f\ninfix: X\nstatus: cancelled\nstatusDate: '2026-12-12'\ncommit: 'abc1234'\n---\n"
	got := shorts(Check("story", "s", text))
	if want := []shortFinding{{6, "warning", UnknownKey, "commit"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
}
