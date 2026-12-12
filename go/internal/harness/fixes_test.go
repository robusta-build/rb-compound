package harness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Scenario of reference: features/x holds x.epic.md and x.fix.md; stories billing and invoices sit below it.
// billing is SUBMITTED with a Decisions line naming FIX-X-1, whose entry is open.

func fixEntry(n int, fixed string) string {
	return "## FIX-X-" + itoa(n) + " — a defect (P2)\n\n### Problem\n\nbroken\n\n- Fixed:" + fixed + "\n\n"
}

func storyWithDecisions(status, decisions string) string {
	return "---\nlastUpdate: '2026-12-01'\nstatus: " + status + "\n---\n# S\n\n## Decisions\n\n" + decisions + "\n## Next\n\n"
}

func withFixLine(key string) string {
	return "- 2026-12-01 — submitted with fix " + key + ". Why: a bug.\n"
}

func fixScene(t *testing.T) string {
	t.Helper()
	dir := repoDir(t)
	mkdirPut(t, dir, "features/x/x.epic.md", epicText(""))
	mkdirPut(t, dir, "features/x/x.fix.md", "---\ninfix: X\n---\n# Fix\n\n"+fixEntry(1, "")+fixEntry(2, " 2026-12-01 — done"))
	mkdirPut(t, dir, "features/x/billing/billing.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-X-1")))
	return dir
}

func lines(found []SubmittedWithFix) []string {
	var out []string
	for _, f := range found {
		line := f.Story + ": " + f.Key
		if f.NoEntry {
			line += " (no entry)"
		}
		out = append(out, line)
	}
	return out
}

func TestReadFixDocumentOpenWhenFixedIsEmptyAfterTrim(t *testing.T) {
	got := ReadFixDocument("# Fix\n\n" + fixEntry(1, "") + fixEntry(2, "   ") + fixEntry(3, " 2026-12-01 — ok"))
	want := []FixEntry{{"FIX-X-1", true, 3}, {"FIX-X-2", true, 13}, {"FIX-X-3", false, 23}}
	if len(got) != 3 || got[0].Key != "FIX-X-1" || !got[0].Open || !got[1].Open || got[2].Open || got[0].Line != want[0].Line {
		t.Fatalf("%+v", got)
	}
}

func TestReadFixDocumentEntryWithoutTerminatorReadsOpen(t *testing.T) {
	got := ReadFixDocument("## FIX-X-1 — a (P1)\n\n### Problem\n\nx\n")
	if len(got) != 1 || !got[0].Open {
		t.Fatalf("%+v", got)
	}
}

func TestCheckFixesNamesTheOpenKeyOfASubmittedStory(t *testing.T) {
	dir := fixScene(t)
	found, err := CheckFixes(filepath.Join(dir, "features/x/x.epic.md"))
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, lines(found), "billing: FIX-X-1")
}

func TestCheckFixesAcceptsEpicDirectoryAndStory(t *testing.T) {
	dir := fixScene(t)
	for _, p := range []string{"features/x", "features/x/billing/billing.story.md"} {
		found, err := CheckFixes(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		wantLines(t, lines(found), "billing: FIX-X-1")
	}
}

func TestCheckFixesClosedEntryPasses(t *testing.T) {
	dir := fixScene(t)
	mkdirPut(t, dir, "features/x/billing/billing.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-X-2")))
	found, err := CheckFixes(filepath.Join(dir, "features/x"))
	if err != nil || len(found) != 0 {
		t.Fatalf("%v %v", found, err)
	}
}

func TestCheckFixesKeyWithoutEntryReadsOpen(t *testing.T) {
	dir := fixScene(t)
	mkdirPut(t, dir, "features/x/billing/billing.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-X-9")))
	found, _ := CheckFixes(filepath.Join(dir, "features/x"))
	wantLines(t, lines(found), "billing: FIX-X-9 (no entry)")
}

func TestCheckFixesNoFixDocumentReadsNoEntry(t *testing.T) {
	dir := fixScene(t)
	if err := os.Remove(filepath.Join(dir, "features/x/x.fix.md")); err != nil {
		t.Fatal(err)
	}
	found, _ := CheckFixes(filepath.Join(dir, "features/x"))
	wantLines(t, lines(found), "billing: FIX-X-1 (no entry)")
}

func TestCheckFixesReadsOnlySubmittedAndLandedStories(t *testing.T) {
	dir := fixScene(t)
	for status, slug := range map[string]string{"DONE": "d", "ACTIVE": "a", "LANDED": "l"} {
		mkdirPut(t, dir, "features/x/"+slug+"/"+slug+".story.md", storyWithDecisions(status, withFixLine("FIX-X-1")))
	}
	for _, skipped := range []string{"__done", "__cancelled", "__future", "__chore"} {
		mkdirPut(t, dir, "features/x/"+skipped+"/s/s.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-X-1")))
	}
	found, _ := CheckFixes(filepath.Join(dir, "features/x"))
	wantLines(t, lines(found), "billing: FIX-X-1", "l: FIX-X-1")
}

func TestCheckFixesReadsTheLegacyMarkerAndFrenchHeader(t *testing.T) {
	dir := fixScene(t)
	legacy := "# S\n\n**Status:** SUBMITTED (2026-12-01)\n\n## Décisions\n\n" + withFixLine("FIX-X-1") + "\n## Suite\n"
	mkdirPut(t, dir, "features/x/billing/billing.story.md", legacy)
	found, _ := CheckFixes(filepath.Join(dir, "features/x"))
	wantLines(t, lines(found), "billing: FIX-X-1")
}

func TestCheckFixesIgnoresALineOutsideTheDecisionsSection(t *testing.T) {
	dir := fixScene(t)
	text := "---\nstatus: SUBMITTED\n---\n# S\n\n## Decisions\n\n- none\n\n## Notes\n\n" + withFixLine("FIX-X-1")
	mkdirPut(t, dir, "features/x/billing/billing.story.md", text)
	found, _ := CheckFixes(filepath.Join(dir, "features/x"))
	if len(found) != 0 {
		t.Fatalf("%v", found)
	}
}

func TestCheckFixesOrdersByStoryThenKey(t *testing.T) {
	dir := fixScene(t)
	mkdirPut(t, dir, "features/x/billing/billing.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-X-9")+withFixLine("FIX-X-1")))
	mkdirPut(t, dir, "features/x/api/api.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-X-1")))
	found, _ := CheckFixes(filepath.Join(dir, "features/x"))
	wantLines(t, lines(found), "api: FIX-X-1", "billing: FIX-X-1", "billing: FIX-X-9 (no entry)")
}

func TestCheckFixesStoryOfAFeatureReadsTheFeatureFixDocument(t *testing.T) {
	dir := repoDir(t)
	mkdirPut(t, dir, "features/solo/solo.story.md", storyWithDecisions("SUBMITTED", withFixLine("FIX-SOLO-1")))
	mkdirPut(t, dir, "features/solo/solo.fix.md", "---\ninfix: SOLO\n---\n"+strings.ReplaceAll(fixEntry(1, ""), "X-1", "SOLO-1"))
	found, err := CheckFixes(filepath.Join(dir, "features/solo/solo.story.md"))
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, lines(found), "solo: FIX-SOLO-1")
}

func TestCheckFixesInvalidUse(t *testing.T) {
	dir := fixScene(t)
	for _, p := range []string{"", filepath.Join(dir, "absent.epic.md"), filepath.Join(dir, "features/x/x.fix.md"), dir} {
		if _, err := CheckFixes(p); !errors.Is(err, ErrInvalidFixPath) {
			t.Fatalf("%q: %v", p, err)
		}
	}
}

func TestCheckFixesWritesNothing(t *testing.T) {
	dir := fixScene(t)
	_, _ = CheckFixes(filepath.Join(dir, "features/x"))
	if _, err := os.Stat(filepath.Join(dir, ".harness-state.json")); !os.IsNotExist(err) {
		t.Fatalf("state file: %v", err)
	}
}

func TestGateWritesOneFixLineWithEveryOpenKey(t *testing.T) {
	g := newGateScene(t, noMode())
	put(t, filepath.Join(g.dir, "features/x"), "x.fix.md", "# Fix\n\n"+fixEntry(1, "")+fixEntry(2, " 2026-12-01")+fixEntry(3, ""))
	result, lines := g.strings(t)
	if result != GateFail || strings.Join(lines, "|") != "fix: open FIX-X-1; FIX-X-3" {
		t.Fatalf("%s %q", result, lines)
	}
}

func TestGateFixDocumentAllClosedOrAbsentPasses(t *testing.T) {
	g := newGateScene(t, noMode())
	put(t, filepath.Join(g.dir, "features/x"), "x.fix.md", "# Fix\n\n"+fixEntry(2, " 2026-12-01"))
	if result, lines := g.strings(t); result != GatePass || len(lines) != 0 {
		t.Fatalf("%s %q", result, lines)
	}
}

func TestGateFixComesAfterRegistryAndMakesPendingCIFail(t *testing.T) {
	g := newGateScene(t, noMode())
	put(t, filepath.Join(g.dir, "features/x"), "x.fix.md", fixEntry(1, ""))
	g.register(t, atwLine(4, "K1", "f.md", "touches-outside"))
	g.ci.readings = []CIReading{{Head: headOf(t, g.dir), Jobs: []CIJob{{"ci", CIPending}}}}
	result, lines := g.strings(t)
	if result != GateFail || len(lines) != 3 || lines[0] != "ci: pending" || !strings.HasPrefix(lines[1], "registry:") || lines[2] != "fix: open FIX-X-1" {
		t.Fatalf("%s %q", result, lines)
	}
}

func TestGateWaitsOnPendingCIDespiteAFixLine(t *testing.T) {
	g := newGateScene(t, noMode())
	put(t, filepath.Join(g.dir, "features/x"), "x.fix.md", fixEntry(1, ""))
	head := headOf(t, g.dir)
	g.ci.readings = []CIReading{{Head: head, Jobs: []CIJob{{"ci", CIPending}}}, green(head)}
	var slept int
	gateSleep = func(time.Duration) { slept++ }
	t.Cleanup(func() { gateSleep = time.Sleep })
	gate, err := CheckGate(GateInput{Dir: g.dir, Epic: g.epic, CI: g.ci, Wait: time.Minute})
	if err != nil || slept != 1 || gate.Result != GateFail || len(gate.Lines) != 1 || gate.Lines[0].Check != GateFix {
		t.Fatalf("%v slept %d %+v", err, slept, gate)
	}
}
