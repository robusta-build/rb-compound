package bulker_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
)

// Guarantees of bulker/README.md §What you can rely on and the exit codes 0 to 4, replayed on small projects.

const section = "\n## Open Questions & Gaps\n\n- OQ-BULKER-1: faut-il publier ?\n- Proposition : oui\n- Rationale : parce que\n- Answer:\n"

func story(infixLine, sect string) string { return "# Story\n\n" + infixLine + "\n" + sect }

type fixture struct {
	t    *testing.T
	root string
	dir  string
}

func newFeature(t *testing.T, files map[string]string) fixture {
	root := newProject(t)
	dir := filepath.Join(root, "features", "feat")
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	return fixture{t, root, dir}
}

func (f fixture) path(name string) string { return filepath.Join(f.dir, name) }
func (f fixture) read(name string) string { return read(f.t, f.path(name)) }
func (f fixture) opts() bulker.Options    { return bulker.Options{Cwd: f.root, Today: today} }
func (f fixture) answer(bulk, key, value string) {
	text := f.read(bulk)
	at := strings.Index(text, "- "+key)
	end := strings.Index(text[at:], "- Answer:") + at
	write(f.t, f.path(bulk), text[:end]+"- Answer: "+value+text[end+len("- Answer:"):])
}

func TestGatheringIsIdempotentAndKeepsStampAndMtime(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	first := bulker.Gather(f.dir, markdown, f.opts())
	if first.ExitCode != 0 || first.Bulk.Action != "written" {
		t.Fatalf("first %+v", first)
	}
	old := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	if err := os.Chtimes(f.path("feat.bulk.md"), old, old); err != nil {
		t.Fatal(err)
	}
	before := f.read("feat.bulk.md")

	later := f.opts()
	later.Today = "2027-01-01"
	second := bulker.Gather(f.dir, markdown, later)

	if second.Bulk.Action != "unchanged" {
		t.Errorf("action %q", second.Bulk.Action)
	}
	eq(t, "bulk", f.read("feat.bulk.md"), before)
	if !mtime(t, f.path("feat.bulk.md")).Equal(old) {
		t.Error("the mtime moved")
	}
	if !strings.Contains(before, "**Last update:** 2026-08-08") {
		t.Errorf("stamp: %s", before)
	}
}

func TestGatheringKeepsAFilledBulkAnswerWhileTheSourceIsEmpty(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")

	report := bulker.Gather(f.dir, markdown, f.opts())

	if !strings.Contains(f.read("feat.bulk.md"), "- Answer: oui\n") {
		t.Errorf("answer lost:\n%s", f.read("feat.bulk.md"))
	}
	if len(report.Pending) != 0 || report.Bulk.Action != "written" {
		t.Errorf("pending %v, action %s", report.Pending, report.Bulk.Action)
	}
	if !strings.Contains(f.read("feat.bulk.md"), "1 filled Answer ready for `bulker resolve`, 0 pending.") {
		t.Errorf("the worklist counts the answer:\n%s", f.read("feat.bulk.md"))
	}
	if again := bulker.Gather(f.dir, markdown, f.opts()); again.Bulk.Action != "unchanged" {
		t.Errorf("a rerun is unchanged: %s", again.Bulk.Action)
	}
}

func TestTheSourceWinsAndTheDroppedAnswerIsNamedOnce(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")
	src := f.read("feat.story.md")
	write(t, f.path("feat.story.md"), strings.Replace(src, "- Answer:", "- Answer: non", 1))

	report := bulker.Gather(f.dir, markdown, f.opts())

	if len(report.Skipped) != 1 || report.Skipped[0].Reason != "answered-in-source" {
		t.Fatalf("skipped %+v", report.Skipped)
	}
	if report.Bulk.Action != "deleted" || exists(f.path("feat.bulk.md")) {
		t.Errorf("an empty bulk is deleted: %s", report.Bulk.Action)
	}
	eq(t, "source", f.read("feat.story.md"), strings.Replace(src, "- Answer:", "- Answer: non", 1))
}

func TestResolveRefusesAKeylessEntryAndWritesNothing(t *testing.T) {
	legacy := "# S\n\n## Open Questions & Gaps\n\n- Open Question 1 : quoi ?\n- Answer:\n"
	f := newFeature(t, map[string]string{"feat.story.md": legacy})
	gathered := bulker.Gather(f.dir, markdown, f.opts())
	if len(gathered.Warnings) != 1 || !strings.Contains(gathered.Warnings[0], "keyless entry carried on its legacy identity: `Open Question 1 : quoi ?` in feat.story.md") {
		t.Errorf("warnings %v", gathered.Warnings)
	}
	text := f.read("feat.bulk.md")
	write(t, f.path("feat.bulk.md"), strings.Replace(text, "- Answer:", "- Answer: oui", 1))
	before := snapshot(t, f.dir)

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 3 || len(report.Refused) != 1 || report.Refused[0].Reason != "no-key" {
		t.Fatalf("%+v", report)
	}
	eq(t, "label", report.Refused[0].Label, "no key — key it in its source by hand, resolve never guesses")
	if report.Refused[0].Key != nil {
		t.Error("a keyless entry has a null key")
	}
	for name, content := range snapshot(t, f.dir) {
		eq(t, name, content, before[name])
	}
}

func TestResolveRefusesADriftedQuestion(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")
	write(t, f.path("feat.story.md"), strings.Replace(f.read("feat.story.md"), "faut-il publier ?", "faut-il vraiment publier ?", 1))
	before := snapshot(t, f.dir)

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 3 || len(report.Refused) != 1 || report.Refused[0].Reason != "drift" {
		t.Fatalf("%+v", report)
	}
	eq(t, "label", report.Refused[0].Label, "question no longer matches its source — run `bulker <target>`, then re-read the question")
	if len(report.Warnings) == 0 || report.Warnings[len(report.Warnings)-1] != "preflight failed — nothing was written" {
		t.Errorf("warnings %v", report.Warnings)
	}
	for name, content := range snapshot(t, f.dir) {
		eq(t, name, content, before[name])
	}
}

func TestResolveGivesAnEntryWithoutAnswerLineOneAsItsLastField(t *testing.T) {
	src := story("**Infix:** BULKER", "\n## Open Questions & Gaps\n\n- OQ-BULKER-1: sans ligne ?\n- Proposition: oui\n\nSuite de la page.\n")
	f := newFeature(t, map[string]string{"feat.story.md": src})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "lgtm")

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || len(report.Applied) != 1 {
		t.Fatalf("%+v", report)
	}
	eq(t, "source", f.read("feat.story.md"), strings.Replace(src, "- Proposition: oui\n", "- Proposition: oui\n- Answer: lgtm\n", 1))
	if len(report.FollowUps) != 1 || report.FollowUps[0] != "storyman resolve feat — 1 entry answered in feat.story.md" {
		t.Errorf("follow-ups %v", report.FollowUps)
	}
}

func TestResolveWithoutABulkGathersAndSaysSo(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	report := bulker.Resolve(f.dir, f.opts())
	if report.Phase != "resolve" || report.ExitCode != 0 || report.Bulk.Action != "written" {
		t.Fatalf("%+v", report)
	}
	want := "no bulk at " + f.path("feat.bulk.md") + " — nothing to resolve, gathered from the sources"
	if len(report.Warnings) != 1 || report.Warnings[0] != want {
		t.Errorf("warnings %v", report.Warnings)
	}
}

func TestAnUnreadableBulkIsNeverRebuilt(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	broken := strings.Replace(f.read("feat.bulk.md"), "- Proposition", "- Surprise: x\n- Proposition", 1)
	write(t, f.path("feat.bulk.md"), broken)

	gathered := bulker.Gather(f.dir, markdown, f.opts())
	if gathered.ExitCode != 1 || gathered.Bulk.Action != "none" || len(gathered.Unparsable) != 1 {
		t.Fatalf("%+v", gathered)
	}
	reason := "unrecognised field line `- Surprise:` inside an entry block"
	if gathered.Unparsable[0].Reason != reason {
		t.Errorf("reason %q", gathered.Unparsable[0].Reason)
	}
	if len(gathered.Warnings) != 1 || !strings.HasPrefix(gathered.Warnings[0], "refusing to rebuild an unreadable bulk: "+f.path("feat.bulk.md")+":") {
		t.Errorf("warnings %v", gathered.Warnings)
	}
	eq(t, "bulk", f.read("feat.bulk.md"), broken)

	resolved := bulker.Resolve(f.dir, f.opts())
	if resolved.ExitCode != 3 {
		t.Errorf("resolve exit %d", resolved.ExitCode)
	}
}

func TestAnUnparsableSourceIsSkippedByAGatheringAndAbortsAResolve(t *testing.T) {
	f := newFeature(t, map[string]string{
		"feat.story.md":  story("**Infix:** BULKER", section),
		"other.story.md": "# S\n\n## Open Questions & Gaps\n\n- Answer: before any head\n",
	})
	gathered := bulker.Gather(f.dir, markdown, f.opts())
	if gathered.ExitCode != 0 || len(gathered.Unparsable) != 1 || len(gathered.Pending) != 1 {
		t.Fatalf("%+v", gathered)
	}
	if gathered.Unparsable[0].Line != 5 || !strings.Contains(gathered.Unparsable[0].Reason, "before any entry head") {
		t.Errorf("%+v", gathered.Unparsable[0])
	}
	if got := bulker.Resolve(f.dir, f.opts()); got.ExitCode != 3 || got.Bulk.Action != "unchanged" {
		t.Errorf("%+v", got)
	}
}

func TestTargetsAreAFolderAnEpicFileOrABulkFileWithEitherSeparator(t *testing.T) {
	f := newFeature(t, map[string]string{
		"feat.epic.md":  story("**Infix:** BULKER", section),
		"feat.story.md": "# S\n",
	})
	for _, target := range []string{
		f.dir, f.dir + "/", f.path("feat.epic.md"), f.path("feat.bulk.md"),
		filepath.Join("features", "feat"), "features\\feat", "features\\feat\\feat.epic.md",
	} {
		report := bulker.Gather(target, markdown, f.opts())
		if report.ExitCode != 0 || report.Bulk.Path != f.path("feat.bulk.md") {
			t.Errorf("%q: %+v", target, report)
		}
	}
	if got := bulker.Gather("features/feat/feat.story.md", markdown, f.opts()); got.ExitCode != 1 {
		t.Errorf("a story is no target: %+v", got)
	}
	if got := bulker.Gather("  ", markdown, f.opts()); got.ExitCode != 1 {
		t.Errorf("a blank target: %+v", got)
	}
}

func TestATargetOutsideTheProjectIsRefusedWithExit2EvenThroughASymlink(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	outside := filepath.Join(t.TempDir(), "elsewhere")
	write(t, filepath.Join(outside, "x.story.md"), story("**Infix:** BULKER", section))
	if err := os.Symlink(outside, filepath.Join(f.root, "features", "link")); err != nil {
		t.Skip("no symlink:", err)
	}
	for _, target := range []string{filepath.Join(f.root, "features", "link"), "features/link", outside, "../../.."} {
		report := bulker.Gather(target, markdown, f.opts())
		if report.ExitCode != 2 || report.Target != target || report.Bulk.Action != "none" {
			t.Errorf("%q: %+v", target, report)
		}
		if len(report.Warnings) != 1 || !strings.Contains(report.Warnings[0], "outside the current Claude project") {
			t.Errorf("%q: %v", target, report.Warnings)
		}
	}
	if len(snapshot(t, outside)) != 1 {
		t.Errorf("something was written outside: %v", names(snapshot(t, outside)))
	}
	nowhere := bulker.Gather("x", markdown, bulker.Options{Cwd: t.TempDir(), Today: today})
	if nowhere.ExitCode != 2 || !strings.Contains(nowhere.Warnings[0], "no Claude project found from") {
		t.Errorf("%+v", nowhere)
	}
}

func TestDryRunWritesNothingAndReturnsTheRealReport(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	opts := f.opts()
	opts.DryRun = true
	report := bulker.Gather(f.dir, markdown, opts)
	if report.Bulk.Action != "written" || report.ExitCode != 0 || exists(f.path("feat.bulk.md")) {
		t.Errorf("%+v", report)
	}
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")
	before := snapshot(t, f.dir)
	resolved := bulker.Resolve(f.dir, opts)
	if len(resolved.Applied) != 1 {
		t.Errorf("%+v", resolved)
	}
	for name, content := range snapshot(t, f.dir) {
		eq(t, name, content, before[name])
	}
}

func TestSkippedFoldersAndFixDocumentsAreNotScanned(t *testing.T) {
	q := story("**Infix:** BULKER", section)
	f := newFeature(t, map[string]string{
		"feat.story.md":           q,
		"__done/x.story.md":       q,
		"__cancelled/x.story.md":  q,
		"_done/x.story.md":        q,
		"__future/x.story.md":     q,
		"__chore/x.story.md":      q,
		"node_modules/x.story.md": q,
		"dist/x.story.md":         q,
		".hidden/x.story.md":      q,
		".dot.story.md":           q,
		"feat.fix.md":             q,
		"notes.md":                q,
	})
	report := bulker.Gather(f.dir, markdown, f.opts())
	if len(report.Pending) != 1 || report.Pending[0].Source != "feat.story.md" {
		t.Errorf("%+v", report.Pending)
	}
}

func TestAFailedGatheringReportEncodesEmptyListsAsArrays(t *testing.T) {
	f := newFeature(t, map[string]string{})
	b, err := json.Marshal(bulker.Gather(f.dir, markdown, f.opts()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"warnings":["`) {
		t.Errorf("warnings: %s", b)
	}
	for _, field := range []string{"applied", "pending", "skipped", "refused", "unparsable", "followUps"} {
		if !strings.Contains(string(b), `"`+field+`":[]`) {
			t.Errorf("%s is not [] in %s", field, b)
		}
	}
}

func TestResultIsDeterministicWhateverTheCreationOrder(t *testing.T) {
	files := map[string]string{
		"b.story.md":  story("**Infix:** BBBBBBB", strings.ReplaceAll(section, "BULKER", "BBBBBBB")),
		"a.story.md":  story("**Infix:** AAAAAAA", strings.ReplaceAll(section, "BULKER", "AAAAAAA")),
		"c.design.md": story("**Infix:** CCCCCCC", strings.ReplaceAll(section, "BULKER", "CCCCCCC")),
	}
	f := newFeature(t, files)
	g := newFeature(t, map[string]string{"c.design.md": files["c.design.md"], "a.story.md": files["a.story.md"], "b.story.md": files["b.story.md"]})
	bulker.Gather(f.dir, markdown, f.opts())
	bulker.Gather(g.dir, markdown, g.opts())
	eq(t, "bulk", f.read("feat.bulk.md"), g.read("feat.bulk.md"))
}

func TestALegacyLineOfTheOldFormatIsUnparsableAndNeverReadAsAnAnswer(t *testing.T) {
	legacy := read(t, filepath.Join("testdata", "legacy", "feat.story.md"))
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section), "old.story.md": legacy})

	gathered := bulker.Gather(f.dir, markdown, f.opts())
	if gathered.ExitCode != 0 || len(gathered.Unparsable) != 1 || gathered.Unparsable[0].Line != 9 {
		t.Fatalf("%+v", gathered)
	}
	if !strings.Contains(gathered.Unparsable[0].Reason, "unrecognised field line") {
		t.Errorf("reason %q", gathered.Unparsable[0].Reason)
	}
	if got := bulker.Resolve(f.dir, f.opts()); got.ExitCode != 3 {
		t.Errorf("resolve exit %d", got.ExitCode)
	}
	eq(t, "source", f.read("old.story.md"), legacy)
}
