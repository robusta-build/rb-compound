package frontmatter

import (
	"reflect"
	"strings"
	"testing"
)

func TestKindOfGivesTheFiveKindsByTheirSuffix(t *testing.T) {
	for name, want := range map[string]DocKind{"a.epic.md": "epic", "a.story.md": "story", "a.design.md": "design", "a.brainstorm.md": "brainstorm", "a.fix.md": "fix"} {
		if got, ok := KindOf(name); !ok || got != want {
			t.Errorf("%s: %q %v", name, got, ok)
		}
	}
	for _, name := range []string{"a.bulk.md", "a.prd.md", "README.md", "a.story.txt", "story.md"} {
		if k, ok := KindOf(name); ok {
			t.Errorf("%s: kind %q", name, k)
		}
	}
}

func TestKeyPresencePerKind(t *testing.T) {
	cases := []struct {
		kind        DocKind
		key, status string
		want        Presence
	}{
		{"story", "ticket", "", "optional"},
		{"story", "ticket", "ACTIVE", "optional"},
		{"story", "ticket", "DONE", "optional"},
		{"epic", "ticket", "", "optional"},
		{"design", "ticket", "APPROVED", "unknown"},
		{"brainstorm", "ticket", "", "unknown"},
		{"fix", "ticket", "OPEN", "unknown"},
		{"epic", "version", "", "required"},
		{"epic", "module", "", "unknown"},
		{"epic", "dependsOn", "", "optional"},
		{"epic", "status", "", "optional"},
		{"epic", "status", "cancelled", "optional"},
		{"epic", "statusDate", "cancelled", "unknown"},
		{"epic", "commit", "cancelled", "unknown"},
		{"story", "statusDate", "cancelled", "optional"},
		{"story", "commit", "cancelled", "unknown"},
		{"story", "branch", "cancelled", "unknown"},
		{"epic", "feature", "", "unknown"},
		{"story", "status", "", "required"},
		{"story", "statusDate", "DONE", "optional"},
		{"story", "statusDate", "ACTIVE", "unknown"},
		{"story", "statusDate", "LANDED", "optional"},
		{"story", "commit", "LANDED", "optional"},
		{"story", "statusDate", "READY", "unknown"},
		{"story", "branch", "DONE", "optional"},
		{"story", "branch", "SUBMITTED", "unknown"},
		{"story", "epic", "DONE", "unknown"},
		{"story", "resolved", "", "optional"},
		{"story", "reintegration", "", "optional"},
		{"story", "reintegration", "ACTIVE", "optional"},
		{"story", "reintegration", "DONE", "optional"},
		{"epic", "reintegration", "", "unknown"},
		{"design", "reintegration", "APPROVED", "unknown"},
		{"brainstorm", "reintegration", "", "unknown"},
		{"fix", "reintegration", "OPEN", "unknown"},
		{"design", "statusDate", "APPROVED", "optional"},
		{"design", "statusDate", "DRAFT", "unknown"},
		{"design", "commit", "APPROVED", "unknown"},
		{"design", "commit", "IMPLEMENTED", "optional"},
		{"design", "sources", "DRAFT", "optional"},
		{"brainstorm", "infix", "", "required"},
		{"brainstorm", "feature", "", "optional"},
		{"brainstorm", "status", "", "unknown"},
		{"fix", "grain", "", "unknown"},
		{"story", "dependsOn", "", "optional"},
		{"story", "dependsOn", "DONE", "optional"},
		{"fix", "owner", "", "required"},
		{"fix", "nope", "", "unknown"},
	}
	for _, c := range cases {
		if got := KeyPresence(c.kind, c.key, c.status); got != c.want {
			t.Errorf("%s %s %q: %s, want %s", c.kind, c.key, c.status, got, c.want)
		}
	}
}

func TestStatuses(t *testing.T) {
	w, l := Statuses("story")
	if !reflect.DeepEqual(w, []string{"ACTIVE", "SUBMITTED", "DONE", "cancelled"}) || !reflect.DeepEqual(l, []string{"LANDED", "READY"}) {
		t.Errorf("story %v %v", w, l)
	}
	w, l = Statuses("design")
	if !reflect.DeepEqual(w, []string{"DRAFT", "APPROVED", "IMPLEMENTED"}) || len(l) != 0 {
		t.Errorf("design %v %v", w, l)
	}
	if w, l := Statuses("epic"); !reflect.DeepEqual(w, []string{"cancelled"}) || len(l) != 0 {
		t.Errorf("epic %v %v", w, l)
	}
	if w, l := Statuses("brainstorm"); len(w)+len(l) != 0 {
		t.Errorf("brainstorm %v %v", w, l)
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		kind       DocKind
		key, value string
		ok         bool
		reason     Reason
	}{
		{"story", "resolved", "2026-11-28", true, ""},
		{"story", "resolved", "2026-02-30", false, BadValue},
		{"story", "statusDate", "28/11/2026", false, BadValue},
		{"story", "reintegration", "2026-11-28", true, ""},
		{"story", "reintegration", "2026-02-30", false, BadValue},
		{"story", "reintegration", "yesterday", false, BadValue},
		{"story", "commit", "4ba3c6a", true, ""},
		{"story", "commit", "abc", false, BadValue},
		{"story", "commit", "4BA3C6A", false, BadValue},
		{"story", "status", "LANDED", true, ""},
		{"story", "status", "WIP", false, StatusOutOfSet},
		{"design", "status", "DONE", false, StatusOutOfSet},
		{"story", "status", "cancelled", true, ""},
		{"story", "status", "CANCELLED", false, StatusOutOfSet},
		{"epic", "status", "cancelled", true, ""},
		{"epic", "status", "DONE", false, StatusOutOfSet},
		{"epic", "version", "MVP", true, ""},
		{"epic", "version", "V3", false, BadValue},
		{"fix", "grain", "anything", true, ""},
		{"story", "dependsOn", "a", true, ""},
		{"story", "dependsOn", "a, b", true, ""},
		{"epic", "dependsOn", "a, b", true, ""},
		{"epic", "dependsOn", "epic-a, story-b, epic-c", true, ""},
		{"story", "dependsOn", "a b", false, BadValue},
		{"story", "dependsOn", "a,b", false, BadValue},
		{"story", "dependsOn", "a,  b", false, BadValue},
		{"story", "dependsOn", "", false, BadValue},
		{"design", "sources", "[a](./a.md), [b](./b.md) free text", true, ""},
		{"design", "sources", "[a, b](./a.md)", false, CommaInLink},
		{"design", "sources", "[a](./a,b.md)", false, CommaInLink},
		{"story", "feature", "anything: at all", true, ""},
		{"story", "ticket", "SBLF-73", true, ""},
		{"epic", "ticket", "salf-89", true, ""},
		{"story", "ticket", "#89", true, ""},
		{"story", "ticket", "SBLF 73", false, BadValue},
		{"epic", "ticket", "A,B", false, BadValue},
		{"story", "ticket", "A\tB", false, BadValue},
	}
	for _, c := range cases {
		reason, ok := Validate(c.kind, c.key, c.value)
		if ok != c.ok || reason != c.reason {
			t.Errorf("%s %s %q: %q %v", c.kind, c.key, c.value, reason, ok)
		}
	}
}

func TestSeverityOfReasons(t *testing.T) {
	for _, r := range []Reason{StatusOutOfSet, StructuredValue, NoFrontmatter, MissingKey, BadValue, UnclosedBlock, NotKeyValue, UnsupportedYAML} {
		if r.Severity() != "error" {
			t.Errorf("%s", r)
		}
	}
	for _, r := range []Reason{UnknownKey, CommaInLink, RepairedLine, BoldMarker} {
		if r.Severity() != "warning" {
			t.Errorf("%s", r)
		}
	}
}

func marker(t *testing.T, kind DocKind, line string) (map[string]string, string, bool) {
	t.Helper()
	meta, note, ok := ReadMarker(kind, line)
	return values(meta), note, ok
}

func TestReadMarkerKeysOfBothSeries(t *testing.T) {
	cases := []struct {
		kind DocKind
		line string
		key  string
		val  string
	}{
		{"story", "**Feature :** x  ", "feature", "x"},
		{"epic", "**Epic :** e", "epic", "e"},
		{"story", "**Infix :** FOO", "infix", "FOO"},
		{"epic", "**Version :** MVP", "version", "MVP"},
		{"fix", "**Owner :** me", "owner", "me"},
		{"epic", "**Depends on :** a, b", "dependsOn", "a, b"},
		{"design", "**Sources:** [a](./a.md)", "sources", "[a](./a.md)"},
		{"design", "**Status :** DRAFT", "status", "DRAFT"},
	}
	for _, c := range cases {
		got, note, ok := marker(t, c.kind, c.line)
		if !ok || len(got) != 1 || got[c.key] != c.val || note != "" {
			t.Errorf("%q: %v %q %v", c.line, got, note, ok)
		}
	}
}

func TestReadMarkerRefusesBodyText(t *testing.T) {
	for _, c := range []struct {
		kind DocKind
		line string
	}{
		{"story", "**Date :** 2026-11-28"},
		{"story", "**Participants :** a"},
		{"story", "**Source :** a"},
		{"fix", "**Grain :** BATCH"},
		{"epic", "**Module :** go"},
		{"story", "# Story : x"},
		{"story", "  **Infix :** X"},
		{"story", "**Infix  :** X"},
		{"story", "plain"},
		{"story", ""},
	} {
		if _, _, ok := ReadMarker(c.kind, c.line); ok {
			t.Errorf("%q read", c.line)
		}
	}
}

func TestReadMarkerEmptyValueGivesNoKey(t *testing.T) {
	got, _, ok := marker(t, "story", "**Infix :**   ")
	if !ok || len(got) != 0 {
		t.Errorf("%v %v", got, ok)
	}
}

func TestReadMarkerStatusLine(t *testing.T) {
	cases := []struct {
		kind DocKind
		line string
		want map[string]string
		note string
	}{
		{"story", "**Status :** ACTIVE (reopened: scope changed)", map[string]string{"status": "ACTIVE"}, "reopened: scope changed"},
		{"story", "**Status :** DONE (2026-11-20, commit abc on main)", map[string]string{"status": "DONE", "statusDate": "2026-11-20"}, "commit abc on main"},
		{"story", "**Status :** DONE (2026-11-20, commit 4ba3c6a on main)", map[string]string{"status": "DONE", "statusDate": "2026-11-20", "commit": "4ba3c6a", "branch": "main"}, ""},
		{"story", "**Status :** DONE (2026-11-20, commit 4ba3c6a sur feat/x)", map[string]string{"status": "DONE", "statusDate": "2026-11-20", "commit": "4ba3c6a", "branch": "feat/x"}, ""},
		{"story", "**Status :** SUBMITTED (2026-11-20, commit 4ba3c6a on main)", map[string]string{"status": "SUBMITTED", "statusDate": "2026-11-20", "commit": "4ba3c6a"}, "on main"},
		{"design", "**Status :** APPROVED (2026-08-08 — validated by the human, four arbitrations folded)", map[string]string{"status": "APPROVED", "statusDate": "2026-08-08"}, "validated by the human, four arbitrations folded"},
		{"design", "**Status :** IMPLEMENTED (2026-11-18, commit 4ba3c6a in rb-compound, commit d3c35da in <claude-config>)", map[string]string{"status": "IMPLEMENTED", "statusDate": "2026-11-18", "commit": "4ba3c6a"}, "in rb-compound, commit d3c35da in <claude-config>"},
		{"design", "**Status :** DRAFT", map[string]string{"status": "DRAFT"}, ""},
		{"design", "**Status :** DRAFT (2026-01-01)", map[string]string{"status": "DRAFT"}, "2026-01-01"},
		{"story", "**Status :** LANDED (2026-05-01, commit abc1234)", map[string]string{"status": "LANDED", "statusDate": "2026-05-01", "commit": "abc1234"}, ""},
		{"story", "**Status :** DONE (2026-05-01) and after", map[string]string{"status": "DONE", "statusDate": "2026-05-01"}, "and after"},
	}
	for _, c := range cases {
		got, note, ok := marker(t, c.kind, c.line)
		if !ok || !reflect.DeepEqual(got, c.want) || note != c.note {
			t.Errorf("%q: %v %q %v", c.line, got, note, ok)
		}
	}
}

func TestReadMarkerKeyOrderIsStatusDateCommitBranch(t *testing.T) {
	meta, _, _ := ReadMarker("story", "**Status :** DONE (2026-11-20, commit 4ba3c6a on main)")
	var keys []string
	for _, e := range meta {
		keys = append(keys, e.Key)
	}
	if strings.Join(keys, ",") != "status,statusDate,commit,branch" {
		t.Errorf("%v", keys)
	}
}
