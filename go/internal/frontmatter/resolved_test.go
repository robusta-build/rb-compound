package frontmatter

import (
	"reflect"
	"strings"
	"testing"
)

func TestKeysAreTheFourteenInWritingOrder(t *testing.T) {
	want := []string{"rbc", "feature", "epic", "infix", "ticket", "status", "statusDate", "commit", "branch", "resolved", "version", "dependsOn", "owner", "sources"}
	if !reflect.DeepEqual(Keys(), want) {
		t.Errorf("got %v", Keys())
	}
}

func TestAliasesGiveTheLegacyNamesOfResolved(t *testing.T) {
	if got := Aliases("resolved"); !reflect.DeepEqual(got, []string{"resolved", "reintegration"}) {
		t.Errorf("%v", got)
	}
	if got := Aliases("status"); !reflect.DeepEqual(got, []string{"status"}) {
		t.Errorf("%v", got)
	}
}

func TestLookupReadsReintegrationAsResolvedAndResolvedWins(t *testing.T) {
	legacy := Meta{{Key: "reintegration", Value: "2026-11-01"}}
	if v, ok := legacy.Lookup("resolved"); !ok || v != "2026-11-01" {
		t.Errorf("%q %v", v, ok)
	}
	both := Meta{{Key: "reintegration", Value: "2026-11-01"}, {Key: "resolved", Value: "2026-12-01"}}
	if v, _ := both.Lookup("resolved"); v != "2026-12-01" {
		t.Errorf("%q", v)
	}
	if _, ok := (Meta{{Key: "status", Value: "X"}}).Lookup("resolved"); ok {
		t.Error("absent key found")
	}
}

func TestResolvedPresenceAndValidation(t *testing.T) {
	for _, status := range []string{"", "ACTIVE", "SUBMITTED", "DONE"} {
		for _, key := range []string{"resolved", "reintegration"} {
			if got := KeyPresence("story", key, status); got != Optional {
				t.Errorf("story %s %q: %s", key, status, got)
			}
		}
	}
	for _, kind := range []DocKind{"epic", "design", "brainstorm", "fix"} {
		if got := KeyPresence(kind, "resolved", ""); got != Unknown {
			t.Errorf("%s: %s", kind, got)
		}
	}
	if got := KeyPresence("story", "lastUpdate", ""); got != Unknown {
		t.Errorf("lastUpdate: %s", got)
	}
	if _, ok := Validate("story", "resolved", "2026-12-10"); !ok {
		t.Error("valid date refused")
	}
	if r, ok := Validate("story", "resolved", "pas-une-date"); ok || r != BadValue {
		t.Errorf("%s %v", r, ok)
	}
}

func TestStringifyKeepsReintegrationAtTheRankOfResolvedAndLastUpdateAtTheEnd(t *testing.T) {
	doc, _ := mustParse(t, "---\nlastUpdate: 2026-11-28\nreintegration: 2026-11-28\nbranch: main\nstatus: DONE\nthird: 'x'\n---\nb\n")
	got, err := Stringify(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nstatus: DONE\nbranch: 'main'\nreintegration: '2026-11-28'\nlastUpdate: 2026-11-28\nthird: 'x'\n---\nb\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	doc.Meta = doc.Meta.Set("resolved", "2026-12-10")
	got, _ = Stringify(doc)
	if want := "branch: 'main'\nresolved: '2026-12-10'\nreintegration: '2026-11-28'\n"; !strings.Contains(got, want) {
		t.Errorf("%s", got)
	}
}

func TestCheckWarnsOnLastUpdateAndThirdPartyKeysAndNeverRequiresLastUpdate(t *testing.T) {
	text := "---\nlastUpdate: '2026-11-28'\nfeature: f\ninfix: X\nstatus: ACTIVE\ntool: x\nresolved: '2026-12-10'\n---\n"
	got := shorts(Check("story", "a.story.md", text))
	want := []shortFinding{{2, "warning", UnknownKey, "lastUpdate"}, {6, "warning", UnknownKey, "tool"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	for _, kind := range []DocKind{"epic", "design", "brainstorm", "fix"} {
		fs := Check(kind, "a", "---\nresolved: '2026-12-10'\n---\n")
		found := false
		for _, f := range fs {
			if f.Reason == UnknownKey && f.Key == "resolved" {
				found = true
			}
			if f.Key == "lastUpdate" {
				t.Errorf("%s: lastUpdate named: %v", kind, f)
			}
		}
		if !found {
			t.Errorf("%s: no unknown-key resolved: %v", kind, fs)
		}
	}
}

func TestDroppedMarkersMapToNoKeyAndMigrateRemovesTheirLine(t *testing.T) {
	for _, c := range []struct {
		kind DocKind
		line string
	}{
		{"story", "**Dernière mise à jour :** 2026-11-28"},
		{"story", "**Last update:** 2026-11-28"},
		{"brainstorm", "**Date :** 2026-11-28"},
	} {
		meta, note, ok := ReadMarker(c.kind, c.line)
		if !ok || len(meta) != 0 || note != "" {
			t.Errorf("%q: %v %q %v", c.line, meta, note, ok)
		}
	}
	m, err := Migrate("brainstorm", "# B\n\n**Date :** 2026-11-28\n**Infix :** B\n\n## A\n", testVersion)
	if err != nil || !m.Changed || len(m.Conflicts) != 0 {
		t.Fatalf("%v %+v", err, m)
	}
	if want := "---\nrbc: 0.1.0-rc.3\ninfix: B\n---\n# B\n\n\n## A\n"; m.Text != want {
		t.Errorf("%q", m.Text)
	}
}

func TestMigrateKeepsLastUpdateOfAnotherProjectByteForByte(t *testing.T) {
	text := "---\nfeature: f\nlastUpdate:   2026-01-01\ninfix: X\ntool: \"t\"\n---\n# S\n**Last update:** 2026-02-02\n"
	m, err := Migrate("story", text, testVersion)
	if err != nil || len(m.Conflicts) != 0 {
		t.Fatalf("%v %+v", err, m)
	}
	want := "---\nrbc: 0.1.0-rc.3\nfeature: f\ninfix: X\nlastUpdate:   2026-01-01\ntool: \"t\"\n---\n# S\n"
	if m.Text != want {
		t.Errorf("%q", m.Text)
	}
}
