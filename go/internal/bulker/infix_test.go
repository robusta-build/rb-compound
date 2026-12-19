package bulker_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
	"github.com/robusta-build/rb-compound/go/internal/infix"
)

// Variants of the frozen corpus are built by the test with frontmatter.Stringify, never stored: the same
// documents with a frontmatter `infix` added, with the bold markers removed, or with a frontmatter infix
// that differs from the marker and from the keys.

var marker = regexp.MustCompile(`(?m)^\*\*Infix\s*:\*\*\s*([A-Z]{5,15})\s*$\n?`)

func withInfix(t *testing.T, text, infix string) string {
	t.Helper()
	out, err := frontmatter.Stringify(frontmatter.Document{Meta: frontmatter.Meta{{Key: "infix", Value: infix}}, Body: text})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func migrate(t *testing.T, keepMarker bool) func(name, text string) string {
	return func(_, text string) string {
		m := marker.FindStringSubmatch(text)
		if m == nil {
			return text
		}
		if !keepMarker {
			text = marker.ReplaceAllString(text, "")
		}
		return withInfix(t, text, m[1])
	}
}

// lineless blanks the line numbers of a report: adding a frontmatter moves the line an unparsable document fails on.
func lineless(report string) string { return linesRe.ReplaceAllString(report, `"line": 0`) }

var linesRe = regexp.MustCompile(`"line": \d+`)

func transformTree(t *testing.T, from, to string, change func(name, text string) string) {
	t.Helper()
	for name, content := range snapshot(t, from) {
		write(t, filepath.Join(to, name), change(name, content))
	}
}

func gatherVariant(t *testing.T, src string, change func(name, text string) string) (root, dir string, out result) {
	t.Helper()
	root = newProject(t)
	dir = filepath.Join(root, "features", filepath.Base(src))
	transformTree(t, src, dir, change)
	return root, dir, runCLI(root, dir, "--markdown", "--json")
}

func TestMigratedDocumentsGiveTheBulkOfTheBoldMarkers(t *testing.T) {
	cases := []struct{ name, src, bulk, report string }{
		{"corpus epic", "testdata/corpus/design-pipeline-epic", "testdata/golden/design-pipeline-epic/design-pipeline.bulk.md", "testdata/golden/design-pipeline-epic/report.json"},
		{"synthetic", "testdata/synthetic/in/multi", "testdata/synthetic/golden/multi.bulk.md", "testdata/synthetic/golden/report.json"},
	}
	variants := map[string]bool{"frontmatter and marker": true, "frontmatter only": false}
	for _, c := range cases {
		for label, keep := range variants {
			t.Run(c.name+", "+label, func(t *testing.T) {
				root, dir, got := gatherVariant(t, c.src, migrate(t, keep))
				if got.code != 0 {
					t.Fatalf("exit %d: %s", got.code, got.err)
				}
				eq(t, "report", lineless(scrub(root, got.out)), lineless(read(t, c.report)))
				bulks, _ := filepath.Glob(dir + "/*.bulk.md")
				if len(bulks) != 1 {
					t.Fatalf("bulks %v", bulks)
				}
				eq(t, "bulk", read(t, bulks[0]), read(t, c.bulk))
			})
		}
	}
}

func TestTheFrontmatterInfixWinsOverTheMarkerAndTheKeysWhichStayAsWritten(t *testing.T) {
	change := func(name, text string) string {
		switch name {
		case "multi.epic.md":
			return withInfix(t, text, "EPICDIFFER")
		case "a-b.story.md":
			return withInfix(t, text, "DIFFERENT")
		}
		return text
	}
	root, dir, got := gatherVariant(t, "testdata/synthetic/in/multi", change)
	if got.code != 0 || strings.Contains(got.out, "frontmatter") {
		t.Fatalf("exit %d, report %s", got.code, got.out)
	}
	want := read(t, "testdata/synthetic/golden/multi.bulk.md")
	want = strings.Replace(want, "# Epic MULTIEPIC", "# Epic EPICDIFFER", 1)
	want = strings.Replace(want, "## Story ALPHABETA", "## Story DIFFERENT", 1)
	eq(t, "bulk", read(t, filepath.Join(dir, "multi.bulk.md")), want)
	if !strings.Contains(want, "OQ-ALPHABETA-2") || !strings.Contains(want, "Gap-MULTIEPIC-1") {
		t.Error("the keys stay as written")
	}
	_ = root
}

func TestAFrontmatterThatParseRefusesDoesNotFailTheDocument(t *testing.T) {
	cases := map[string]string{
		"unclosed block":   "---\ninfix: ZZZZZZZ\n",
		"structured value": "---\ninfix: [ZZZZZZZ]\n---\n",
		"not a key value":  "---\njust some text\n---\n",
	}
	for name, head := range cases {
		t.Run(name, func(t *testing.T) {
			text := head + story("**Infix:** BULKER", section)
			f := newFeature(t, map[string]string{"feat.story.md": text})
			_, _, perr := frontmatter.Parse(text)
			le, ok := perr.(*frontmatter.LineError)
			if !ok {
				t.Fatalf("the fixture must be refused by Parse, got %v", perr)
			}

			report := bulker.Gather(f.dir, markdown, f.opts())

			want := fmt.Sprintf("%s: frontmatter unreadable, line %d: %s — infix read from the body", f.path("feat.story.md"), le.Line, le.Reason)
			if report.ExitCode != 0 || len(report.Unparsable) != 0 || len(report.Pending) != 1 {
				t.Errorf("the document is read as usual: %+v", report)
			}
			if len(report.Warnings) != 1 || report.Warnings[0] != want {
				t.Errorf("warnings %q, want %q", report.Warnings, want)
			}
			if !strings.Contains(f.read("feat.bulk.md"), "## Story BULKER\n") {
				t.Errorf("infix from the body:\n%s", f.read("feat.bulk.md"))
			}
		})
	}
	t.Run("the unclosed block names line 1", func(t *testing.T) {
		f := newFeature(t, map[string]string{"feat.story.md": cases["unclosed block"] + story("**Infix:** BULKER", section)})
		got := bulker.Gather(f.dir, markdown, f.opts())
		want := f.path("feat.story.md") + ": frontmatter unreadable, line 1: unclosed-block — infix read from the body"
		if len(got.Warnings) != 1 || got.Warnings[0] != want {
			t.Errorf("%q", got.Warnings)
		}
	})
}

func TestAFrontmatterInfixOutsideTheGrammarWarnsAndFallsBackToTheBody(t *testing.T) {
	for _, value := range []string{"lowercase", "ABCD", "ABCDEFGHIJKLMNOPQRS", "ÉCOLEXX", "AB-CDE", "_AGENTLEVELS", "AGENTLEVELS_", "AGENT__LEVELS", "agent_levels", "A_B_C_D", "A_B_C", "ABCDEFGHIJKLM_NOPQR"} {
		t.Run(value, func(t *testing.T) {
			f := newFeature(t, map[string]string{"feat.story.md": withInfix(t, story("**Infix:** BULKER", section), value)})

			report := bulker.Gather(f.dir, markdown, f.opts())

			want := fmt.Sprintf("%s: frontmatter infix %q breaks the infix rule: "+infix.Rule+" — infix read from the body", f.path("feat.story.md"), value)
			if report.ExitCode != 0 || len(report.Warnings) != 1 || report.Warnings[0] != want {
				t.Errorf("%+v, want %q", report, want)
			}
			if !strings.Contains(f.read("feat.bulk.md"), "## Story BULKER\n") {
				t.Errorf("infix from the body:\n%s", f.read("feat.bulk.md"))
			}
		})
	}
}

func TestAFrontmatterInfixInsideTheRuleIsRead(t *testing.T) {
	for _, value := range []string{"REGPROVISION", "AGENT_LEVELS", "A_B_C_D_EFGHI", "ABCDEFGH_I_JKLMNOP", "ABCDEFGH_IJKLMNOPQ", "ABCDE"} {
		t.Run(value, func(t *testing.T) {
			f := newFeature(t, map[string]string{"feat.story.md": withInfix(t, story("**Infix:** BULKER", section), value)})

			report := bulker.Gather(f.dir, markdown, f.opts())

			if len(report.Warnings) != 0 || !strings.Contains(f.read("feat.bulk.md"), "## Story "+value+"\n") {
				t.Errorf("%+v\n%s", report.Warnings, f.read("feat.bulk.md"))
			}
		})
	}
}

func TestTheInfixFallsBackFromTheFrontmatterToTheMarkerThenTheFirstKey(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"frontmatter", withInfix(t, story("**Infix:** MARKERXX", section), "FRONTXXX"), "## Story FRONTXXX\n"},
		{"marker, frontmatter without infix", "---\nfeature: feat\n---\n" + story("**Infix:** MARKERXX", section), "## Story MARKERXX\n"},
		{"marker with the French spacing", story("**Infix :** MARKERXX", section), "## Story MARKERXX\n"},
		{"first key", story("", section), "## Story BULKER\n"},
		{"marker with underscores", story("**Infix:** AGENT_LEVELS", section), "## Story AGENT_LEVELS\n"},
		{"marker of 4 letters is no marker", story("**Infix:** ABCD", section), "## Story BULKER\n"},
		{"nothing", "# S\n\n## Open Questions & Gaps\n\n- Open Question 1 : q ?\n", "## Story FEAT\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFeature(t, map[string]string{"feat.story.md": c.text})
			report := bulker.Gather(f.dir, markdown, f.opts())
			if len(report.Warnings) > 1 || (len(report.Warnings) == 1 && !strings.Contains(report.Warnings[0], "keyless")) {
				t.Errorf("no frontmatter warning expected: %v", report.Warnings)
			}
			if got := f.read("feat.bulk.md"); !strings.Contains(got, c.want) {
				t.Errorf("want %q in\n%s", c.want, got)
			}
		})
	}
}

func TestResolveEditsASourceWhoseFrontmatterParseRefusesAndLeavesItsBytes(t *testing.T) {
	head := "---\ninfix: [ZZZZZZZ]\n---\n"
	src := head + story("**Infix:** BULKER", section)
	f := newFeature(t, map[string]string{"feat.story.md": src})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || len(report.Applied) != 1 {
		t.Fatalf("%+v", report)
	}
	if len(report.Warnings) != 1 || !strings.Contains(report.Warnings[0], "frontmatter unreadable") {
		t.Errorf("one warning, from the first read only: %v", report.Warnings)
	}
	eq(t, "source", f.read("feat.story.md"), strings.Replace(src, "- Answer:\n", "- Answer: oui\n", 1))
}

func TestACrlfSourceWithABomAndAFrontmatterChangesOnlyItsAnswerLine(t *testing.T) {
	lf := withInfix(t, story("**Infix:** BULKER", section), "BULKER")
	src := "\xEF\xBB\xBF" + strings.ReplaceAll(lf, "\n", "\r\n")
	f := newFeature(t, map[string]string{"feat.story.md": src})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui,\nsur deux lignes")

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || len(report.Applied) != 1 {
		t.Fatalf("%+v", report)
	}
	want := strings.Replace(src, "- Answer:\r\n", "- Answer: oui,\r\nsur deux lignes\r\n", 1)
	eq(t, "source", f.read("feat.story.md"), want)
	if strings.Contains(strings.ReplaceAll(f.read("feat.story.md"), "\r\n", ""), "\n") {
		t.Error("a bare LF entered a CRLF file")
	}
}

func TestACrlfSourceReceivesAnAnswerLineWhereNoneExisted(t *testing.T) {
	src := strings.ReplaceAll(story("**Infix:** BULKER", "\n## Open Questions & Gaps\n\n- OQ-BULKER-1: q ?\n- Proposition: oui"), "\n", "\r\n")
	f := newFeature(t, map[string]string{"feat.story.md": src})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "lgtm")
	bulker.Resolve(f.dir, f.opts())
	eq(t, "source", f.read("feat.story.md"), src+"\r\n- Answer: lgtm")
}

func TestABomAloneSurvivesAndHidesNeitherTheMarkerNorTheHeading(t *testing.T) {
	src := "\xEF\xBB\xBF# Story\n\n**Infix:** BULKER\n" + section
	f := newFeature(t, map[string]string{"feat.story.md": src})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")
	bulker.Resolve(f.dir, f.opts())
	eq(t, "source", f.read("feat.story.md"), strings.Replace(src, "- Answer:\n", "- Answer: oui\n", 1))
	if _, err := os.Stat(f.path("feat.bulk.md")); err == nil {
		t.Error("the answered entry leaves the bulk")
	}
}

func TestParseRepairsAreIgnoredAndNoFrontmatterIsEverWritten(t *testing.T) {
	src := "---\ninfix: BULKER\n# a comment the parser would drop\nfeature: feat\n---\n" + story("", section)
	f := newFeature(t, map[string]string{"feat.story.md": src})
	report := bulker.Gather(f.dir, markdown, f.opts())
	if report.ExitCode != 0 || len(report.Warnings) != 0 {
		t.Errorf("%+v", report)
	}
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")
	bulker.Resolve(f.dir, f.opts())
	eq(t, "source", f.read("feat.story.md"), strings.Replace(src, "- Answer:\n", "- Answer: oui\n", 1))
}
