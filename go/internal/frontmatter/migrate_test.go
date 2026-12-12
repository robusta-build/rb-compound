package frontmatter

import (
	"reflect"
	"strings"
	"testing"
)

func migrate(t *testing.T, kind DocKind, text string) Migration {
	t.Helper()
	m, err := Migrate(kind, text, testVersion)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return m
}

func TestMigrateMovesTheHeaderZoneIntoANewBlock(t *testing.T) {
	text := "# Story : x\n\n**Feature :** x\n**Infix :** X\n**Status :** DONE (2026-11-20, commit 4ba3c6a on main)\n\n## Goal\n\n**Infix :** Y\n"
	m := migrate(t, "story", text)
	want := "---\nrbc: 0.1.0-rc.3\nfeature: x\ninfix: X\nstatus: DONE\nstatusDate: '2026-11-20'\ncommit: '4ba3c6a'\nbranch: 'main'\n---\n# Story : x\n\n\n## Goal\n\n**Infix :** Y\n"
	if !m.Changed || m.Text != want {
		t.Errorf("changed %v\n%q", m.Changed, m.Text)
	}
	if len(m.Repeated) != 0 || len(m.Conflicts) != 0 {
		t.Errorf("%v %v", m.Repeated, m.Conflicts)
	}
}

func TestMigrateStatusNoteReplacesTheStatusLine(t *testing.T) {
	m := migrate(t, "story", "# S\n**Infix :** X\n**Status :** ACTIVE (reopened: scope changed)\n## A\n")
	want := "---\nrbc: 0.1.0-rc.3\ninfix: X\nstatus: ACTIVE\n---\n# S\nStatus note: reopened: scope changed\n## A\n"
	if m.Text != want {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateRepeatedMarkerStaysInTheBody(t *testing.T) {
	m := migrate(t, "story", "# S\n**Infix :** A\n**Infix :** B\n## A\n")
	if m.Text != "---\nrbc: 0.1.0-rc.3\ninfix: A\n---\n# S\n**Infix :** B\n## A\n" {
		t.Errorf("%q", m.Text)
	}
	if !reflect.DeepEqual(m.Repeated, []MarkerLine{{Line: 3, Key: "infix"}}) {
		t.Errorf("%v", m.Repeated)
	}
}

func TestMigrateDateMarkerOfAStoryStaysInTheBody(t *testing.T) {
	text := "# S\n**Date :** 2026-01-01\n## A\n"
	m := migrate(t, "story", text)
	if m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
}

func TestMigrateWithoutMarkerReturnsTheTextWhateverItsBlock(t *testing.T) {
	for _, text := range []string{"", "# S\n## A\n", "---\n# c\ninfix: X\n---\n# S\n", "\uFEFF---\ninfix:X\n---\n"} {
		m := migrate(t, "story", text)
		if m.Changed || m.Text != text {
			t.Errorf("%q: %v %q", text, m.Changed, m.Text)
		}
	}
}

func TestMigrateExistingBlockWins(t *testing.T) {
	m := migrate(t, "story", "---\ninfix: X\n---\n# S\n**Infix :** X\n**Feature :** f\n## A\n")
	if !m.Changed || m.Text != "---\nrbc: 0.1.0-rc.3\nfeature: f\ninfix: X\n---\n# S\n## A\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateConflictLeavesTheTextAndListsEveryConflict(t *testing.T) {
	text := "---\nstatus: SUBMITTED\ninfix: X\n---\n# S\n**Infix :** Y\n**Status :** DONE (2026-11-20)\n**Feature :** f\n"
	m := migrate(t, "story", text)
	if m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
	want := []Conflict{{Line: 6, Key: "infix", Frontmatter: "X", Marker: "Y"}, {Line: 7, Key: "status", Frontmatter: "SUBMITTED", Marker: "DONE"}}
	if !reflect.DeepEqual(m.Conflicts, want) {
		t.Errorf("%v", m.Conflicts)
	}
}

func TestMigrateKeepsBOMAndTheEndingOfTheFirstLine(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"crlf", "# S\r\n**Infix :** X\n## A\n", "---\r\nrbc: 0.1.0-rc.3\r\ninfix: X\r\n---\r\n# S\r\n## A\n"},
		{"lf then crlf", "# S\n**Infix :** X\r\n## A\r\n", "---\nrbc: 0.1.0-rc.3\ninfix: X\n---\n# S\n## A\r\n"},
		{"bom", "\uFEFF# S\r\n**Infix :** X\r\n", "\uFEFF---\r\nrbc: 0.1.0-rc.3\r\ninfix: X\r\n---\r\n# S\r\n"},
		{"no ending", "**Infix :** X", "---\nrbc: 0.1.0-rc.3\ninfix: X\n---\n"},
		{"existing block crlf", "---\r\nfeature: f\r\n---\r\n# S\r\n**Infix :** X\r\n", "---\r\nrbc: 0.1.0-rc.3\r\nfeature: f\r\ninfix: X\r\n---\r\n# S\r\n"},
		{"existing block with bom", "\uFEFF---\nfeature: f\n---\n**Infix :** X\n", "\uFEFF---\nrbc: 0.1.0-rc.3\nfeature: f\ninfix: X\n---\n"},
	}
	for _, c := range cases {
		if m := migrate(t, "story", c.in); m.Text != c.want {
			t.Errorf("%s: %q, want %q", c.name, m.Text, c.want)
		}
	}
}

func TestMigrateAppliesAndListsTheRepairsOfTheBlock(t *testing.T) {
	m := migrate(t, "story", "---\n# a comment\ninfix: X\n---\n**Feature :** f\n")
	if m.Text != "---\nrbc: 0.1.0-rc.3\nfeature: f\ninfix: X\n---\n" || len(m.Repairs) != 1 || m.Repairs[0].Kind != Comment {
		t.Errorf("%q %v", m.Text, m.Repairs)
	}
}

func TestMigrateDoesNotInventMissingKeysAndWritesLegacyStatusAsRead(t *testing.T) {
	m := migrate(t, "story", "# S\n**Status :** LANDED (2026-05-01, commit abc1234)\n")
	if m.Text != "---\nrbc: 0.1.0-rc.3\nstatus: LANDED\nstatusDate: '2026-05-01'\ncommit: 'abc1234'\n---\n# S\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateEmptyMarkerValueMigratesTheLineWithoutKey(t *testing.T) {
	m := migrate(t, "story", "# S\n**Infix :**\n**Feature :** f\n")
	if !m.Changed || m.Text != "---\nrbc: 0.1.0-rc.3\nfeature: f\n---\n# S\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateFailsOnAnUnreadableBlock(t *testing.T) {
	m, err := Migrate("story", "---\ninfix:\n  - a\n---\n**Feature :** f\n", testVersion)
	le, ok := err.(*LineError)
	if !ok || le.Reason != StructuredValue || le.Line != 2 || m.Changed {
		t.Errorf("%v %v", err, m)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	first := migrate(t, "design", "# D\n**Last update :** 2026-11-28\n**Feature :** f\n**Infix :** F\n**Status :** APPROVED (2026-08-08 — ok)\n\n## G\n")
	second := migrate(t, "design", first.Text)
	if second.Changed || second.Text != first.Text {
		t.Errorf("%q", second.Text)
	}
	for _, f := range Check("design", "d.design.md", first.Text) {
		if f.Reason == BoldMarker || f.Reason == RepairedLine {
			t.Errorf("%v", f)
		}
	}
}

func TestMigrateKeepsEveryOtherBodyByte(t *testing.T) {
	body := "\xff\r\n\r\n\n## A\n\n**Status :** quoted\n"
	m := migrate(t, "story", "**Infix :** X\n"+body)
	if !strings.HasSuffix(m.Text, "---\n"+body) {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateLeavesAModuleMarkerAsBodyText(t *testing.T) {
	m, err := Migrate("epic", "# E\n\n**Module :** go\n", testVersion)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m.Text, "module:") || !strings.Contains(m.Text, "**Module :** go") {
		t.Errorf("%q", m.Text)
	}
}

const testVersion = "0.1.0-rc.3"

func TestMigrateWritesRbcFirstOnAChangedDocument(t *testing.T) {
	m := migrate(t, "story", "# S\n\n**Feature :** x\n\n## G\n")
	if !strings.HasPrefix(m.Text, "---\nrbc: 0.1.0-rc.3\nfeature: x\n---\n") {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateReplacesAnyPreviousRbcValueAndKeepsItFirstOnce(t *testing.T) {
	for _, old := range []string{"banana", "0.2.0"} {
		text := "---\ninfix: X\nfoo: bar\nrbc: " + old + "\n---\n# S\n\n**Feature :** x\n"
		m := migrate(t, "story", text)
		want := "---\nrbc: 0.1.0-rc.3\nfeature: x\ninfix: X\nfoo: bar\n---\n# S\n\n"
		if m.Text != want {
			t.Errorf("%s: %q", old, m.Text)
		}
	}
}

func TestMigrateLeavesAnUnchangedDocumentByteForByteRbcIncluded(t *testing.T) {
	text := "---\nfeature: x\nrbc: 0.0.1\n---\n# S\n"
	m := migrate(t, "story", text)
	if m.Changed || m.Text != text {
		t.Errorf("%v %q", m.Changed, m.Text)
	}
}

func TestMigrateKeepsThirdPartyKeysBesideRbc(t *testing.T) {
	m := migrate(t, "story", "---\nproject: p\nmodule: m\n---\n**Feature :** x\n")
	if m.Text != "---\nrbc: 0.1.0-rc.3\nfeature: x\nproject: p\nmodule: m\n---\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateRepeatedRbcLineKeepsTheFirstValueRepairedAndWritesOne(t *testing.T) {
	m := migrate(t, "story", "---\nrbc: 1\nrbc: 2\n---\n**Feature :** x\n")
	if strings.Count(m.Text, "rbc:") != 1 || !strings.Contains(m.Text, "rbc: 0.1.0-rc.3\n") {
		t.Errorf("%q", m.Text)
	}
	if len(m.Repairs) != 1 || m.Repairs[0].Kind != RepeatedKey || m.Repairs[0].Text != "rbc: 2" {
		t.Errorf("%v", m.Repairs)
	}
}

func TestRbcIsOptionalForEveryKindAndAnyValueIsValid(t *testing.T) {
	for _, kind := range []DocKind{"epic", "story", "design", "brainstorm", "fix"} {
		for _, status := range []string{"", "DONE", "DRAFT"} {
			if KeyPresence(kind, "rbc", status) != Optional {
				t.Errorf("%s %s", kind, status)
			}
		}
		if _, ok := Validate(kind, "rbc", "banana"); !ok {
			t.Errorf("%s: banana", kind)
		}
		for _, f := range Check(kind, "f", "---\nrbc: banana\n---\n") {
			if f.Key == "rbc" {
				t.Errorf("%s: %v", kind, f)
			}
		}
	}
}

func TestMigrateCancelledStoryMarkerReadsStatusAndStatusDate(t *testing.T) {
	m := migrate(t, "story", "# S\n**Status :** cancelled (2026-12-12)\n")
	if m.Text != "---\nrbc: 0.1.0-rc.3\nstatus: cancelled\nstatusDate: '2026-12-12'\n---\n# S\n" {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateLegacyEpicStatusBecomesAnOutOfSetError(t *testing.T) {
	m := migrate(t, "epic", "# E\n**Epic :** e\n**Infix :** E\n**Version :** MVP\n**Status :** DONE\n")
	got := shorts(Check("epic", "e", m.Text))
	if len(got) != 1 || got[0].Reason != StatusOutOfSet {
		t.Errorf("%q %v", m.Text, got)
	}
}
