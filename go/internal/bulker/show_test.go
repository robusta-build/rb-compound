package bulker_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
	"github.com/robusta-build/rb-compound/go/internal/cli"
)

// tree maps every path under dir, folders included, to its mode, its last write and its bytes; what does not open is kept by its cause.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	paths := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			paths[path] = err.Error()
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		content := ""
		if !d.IsDir() {
			if data, err := os.ReadFile(path); err != nil {
				content = err.Error()
			} else {
				content = string(data)
			}
		}
		paths[path] = info.Mode().String() + " " + info.ModTime().String() + "\n" + content
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func sameTree(t *testing.T, before, after map[string]string) {
	t.Helper()
	if strings.Join(names(after), "\n") != strings.Join(names(before), "\n") {
		t.Fatalf("paths\n%s\nwant\n%s", strings.Join(names(after), "\n"), strings.Join(names(before), "\n"))
	}
	for path, state := range before {
		if after[path] != state {
			t.Errorf("%s was touched", path)
		}
	}
}

// show runs `bulker show target` from the project root and holds what every call guarantees: the project is left as it was.
func (f fixture) show(target string) result {
	f.t.Helper()
	before := tree(f.t, f.root)
	got := runCLI(f.root, "show", target)
	sameTree(f.t, before, tree(f.t, f.root))
	return got
}

func decodeReport(t *testing.T, text string) bulker.Report {
	t.Helper()
	var report bulker.Report
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&report); err != nil {
		t.Fatalf("not the report alone: %v\n%s", err, text)
	}
	if dec.More() {
		t.Fatalf("something follows the report\n%s", text)
	}
	return report
}

// shown is the report of a `show` that exited 0, its frozen fields checked.
func (f fixture) shown(got result) bulker.Report {
	f.t.Helper()
	if got.code != 0 {
		f.t.Fatalf("exit %d\nstdout %s\nstderr %s", got.code, got.out, got.err)
	}
	r := decodeReport(f.t, got.err)
	if r.Version != 2 || r.Phase != "refresh" || r.ExitCode != 0 || r.Bulk.Action != "none" || r.BulkYaml == nil || r.BulkYaml.Action != "none" {
		f.t.Errorf("report %s", got.err)
	}
	for _, key := range []string{"applied", "skipped", "refused", "followUps"} {
		if !strings.Contains(got.err, `"`+key+`": []`) {
			f.t.Errorf("%s is not an empty list\n%s", key, got.err)
		}
	}
	return r
}

func asJSON(t *testing.T, value any) string {
	t.Helper()
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// lock takes every permission from path until the end of the test.
func lock(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the permissions do not lock here")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, info.Mode().Perm()) })
}

func crlf(text string) string { return strings.ReplaceAll(text, "\n", "\r\n") }

const emptyBulk = "rbc: 0.0.0-dev\nquestions: []\n"

const malformedSection = "\n## Open Questions & Gaps\n\n- OQ-CRANE_WATCH-1: Which crane first?\n- Verdict: red\n- Answer:\n"

const keylessQuestion = "- Gap 2: keyless\n- Answer:\n"

const notUTF8Question = "- OQ-CRANE_FEED-4: bad \xff byte\n- Answer:\n"

// Scenario: each project holds no form on disk; `show` runs first, then a dry gathering gives the report to compare, then a gathering
// writes the file whose bytes stdout must hold. The corpus of real Compound documents joins the small projects.
func TestShowPrintsTheBytesOfTheFileAYamlGatheringWrites(t *testing.T) {
	multiline := strings.Replace(craneStory, "- Proposition: The newest.", "- Proposition: The newest,\n  then the closest,\n  then none.", 1)
	projects := map[string]map[string]string{
		"an epic and its story":        {"feat.epic.md": craneEpic, "feat.story.md": craneStory},
		"a feature without an epic":    {"feat.story.md": craneStory},
		"texts on several lines":       {"feat.epic.md": craneEpic, "feat.story.md": multiline},
		"CRLF sources":                 {"feat.epic.md": crlf(craneEpic), "feat.story.md": crlf(multiline)},
		"a question in two documents":  {"feat.epic.md": craneEpic, "feat.story.md": craneStory, "feat.brainstorm.md": craneStory},
		"a question answered":          {"feat.epic.md": strings.Replace(craneEpic, "- Answer:", "- Answer: the red one", 1), "feat.story.md": craneStory},
		"a keyless question":           {"feat.epic.md": craneEpic, "feat.story.md": craneStory + "\n" + keylessQuestion},
		"a question that is not UTF-8": {"feat.epic.md": craneEpic, "feat.story.md": craneStory + "\n" + notUTF8Question},
		"an unparsable document":       {"feat.epic.md": craneEpic, "feat.story.md": craneStory, "crane-dock/crane-dock.story.md": "# S\n" + malformedSection},
		"a malformed epic section":     {"feat.epic.md": strings.Split(craneEpic, "\n## Open")[0] + malformedSection, "feat.story.md": craneStory},
	}
	for src := range gatherFeatures(t) {
		projects[filepath.Base(src)] = snapshot(t, src)
	}
	for name, files := range projects {
		t.Run(name, func(t *testing.T) {
			f := newFeature(t, files)

			got := f.show(f.dir)

			report := f.shown(got)
			gathering := decodeReport(t, runCLI(f.root, f.dir, "--yaml", "--json", "--dry-run").out)
			eq(t, "pending", asJSON(t, report.Pending), asJSON(t, gathering.Pending))
			eq(t, "warnings", asJSON(t, report.Warnings), asJSON(t, gathering.Warnings))
			eq(t, "unparsable", asJSON(t, report.Unparsable), asJSON(t, gathering.Unparsable))
			if report.Target != gathering.Target || report.Bulk.Path != gathering.Bulk.Path || report.BulkYaml.Path != gathering.BulkYaml.Path {
				t.Errorf("paths %s", got.err)
			}
			if strings.Contains(got.out, "\r") {
				t.Errorf("stdout holds a CR: %q", got.out)
			}
			if written := runCLI(f.root, f.dir, "--yaml"); written.code != 0 {
				t.Fatalf("%+v", written)
			}
			if gathering.BulkYaml.Action == "none" {
				if !strings.HasSuffix(got.out, "\nquestions: []\n") {
					t.Errorf("stdout %s", got.out)
				}
				return
			}
			eq(t, "bulk", got.out, read(t, gathering.BulkYaml.Path))
		})
	}
}

func TestShowTakesTheTargetsOfAGathering(t *testing.T) {
	f := cranes(t)
	want := strings.Replace(craneYAML, "0.1.0-rc.4", "0.0.0-dev", 1)
	for _, target := range []string{f.dir, "features/feat", "./features/feat/", "features/feat/feat.epic.md", f.path("feat.epic.md"), `features\feat`} {
		got := f.show(target)
		f.shown(got)
		eq(t, target, got.out, want)
	}
}

func TestShowStampsTheVersionOfTheCommand(t *testing.T) {
	f := cranes(t)
	var out, errOut strings.Builder
	code := bulker.Command{Cwd: f.root, Version: "0.1.0-rc.4"}.Run([]string{"show", f.dir}, cli.Stdio{Out: &out, Err: &errOut})
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, errOut.String())
	}
	eq(t, "bulk", out.String(), craneYAML)
}

func TestShowWithoutAQuestionToGiveIsAHeaderAndAnEmptySequence(t *testing.T) {
	header := "rbc: 0.0.0-dev\nepic: \"crane-watch\"\ninfix: \"CRANE_WATCH\"\ntitle: \"Watch the cranes\"\nfeatureStatement: \"As a dispatcher, I want…\"\n" +
		"context: |-\n  First paragraph.\n\n  Second paragraph.\nquestions: []\n"
	cases := map[string]struct {
		files   map[string]string
		want    string
		pending int
	}{
		"every question answered": {map[string]string{"feat.epic.md": strings.Replace(craneEpic, "- Answer:", "- Answer: the red one", 1)}, header, 0},
		"keyless questions only":  {map[string]string{"feat.epic.md": strings.Replace(craneEpic, "- OQ-CRANE_WATCH-1:", "- Gap 1:", 1), "feat.story.md": "# S\n\n## Open Questions & Gaps\n\n" + keylessQuestion}, header, 2},
		"no epic":                 {map[string]string{"feat.story.md": story("**Infix:** BULKER", "")}, "rbc: 0.0.0-dev\ninfix: \"BULKER\"\nquestions: []\n", 0},
		"no Compound document":    {map[string]string{"notes.md": "# Notes\n"}, emptyBulk, 0},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFeature(t, c.files)
			got := f.show(f.dir)
			report := f.shown(got)
			eq(t, "bulk", got.out, c.want)
			if len(report.Pending) != c.pending || len(report.Warnings) != c.pending {
				t.Errorf("report %s", got.err)
			}
			if c.pending == 0 && !strings.Contains(got.err, `"pending": []`) {
				t.Errorf("pending is not an empty list\n%s", got.err)
			}
		})
	}
}

func TestShowKeepsInPendingTheQuestionsLeftOutOfTheBulk(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": craneStory + "\n" + keylessQuestion + "\n" + notUTF8Question})

	got := f.show(f.dir)

	report := f.shown(got)
	if keys := entriesOf(t, got.out); len(keys) != 1 || keys[0]["key"] != "OQ-CRANE_FEED-3" {
		t.Errorf("bulk %s", got.out)
	}
	if len(report.Pending) != 3 || report.Pending[1].Key != nil || !strings.Contains(got.err, `"key": null`) || *report.Pending[2].Key != "OQ-CRANE_FEED-4" {
		t.Errorf("pending %s", asJSON(t, report.Pending))
	}
	if len(report.Warnings) != 2 || !strings.Contains(report.Warnings[0], "keyless entry carried on its legacy identity: `Gap 2: keyless`") ||
		!strings.Contains(report.Warnings[1], "holds a text that is not UTF-8 — left out of the YAML form") {
		t.Errorf("warnings %q", report.Warnings)
	}
}

// Scenario: the same sources beside no form, then beside a filled YAML form with the client's keys, two forms in conflict, a form that
// is not YAML, a 0.1 form and an unreadable Markdown form. Each form on disk is also given as the target.
func TestShowIgnoresTheFormsOnDisk(t *testing.T) {
	f := cranes(t)
	want := f.show(f.dir)
	f.shown(want)
	runCLI(f.root, f.dir, "--yaml", "--markdown")
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"the oldest"`)
	f.answer("feat.bulk.md", "OQ-CRANE_FEED-3", "the newest")
	filled := "project: harbor\nmodule: cranes\nlabel: red\n" + f.read("feat.bulk.yaml")
	conflicting := f.read("feat.bulk.md")

	cases := map[string]map[string]string{
		"a filled YAML form with the client's keys": {"feat.bulk.yaml": filled},
		"two forms in conflict":                     {"feat.bulk.yaml": filled, "feat.bulk.md": conflicting},
		"a form that is not YAML":                   {"feat.bulk.yaml": "questions: [\n"},
		"a 0.1 form":                                {"feat.bulk.yaml": "bulkFormat: \"0.1\"\nentries: []\n"},
		"an unreadable Markdown form":               {"feat.bulk.md": "# Epic X\n\n- Answer: lost\n"},
	}
	for name, forms := range cases {
		t.Run(name, func(t *testing.T) {
			g := cranes(t)
			targets := []string{g.dir}
			for form, content := range forms {
				write(t, g.path(form), content)
				targets = append(targets, g.path(form))
			}
			for _, target := range targets {
				got := g.show(target)
				g.shown(got)
				eq(t, "bulk", got.out, want.out)
				eq(t, "report", scrub(g.root, got.err), scrub(f.root, want.err))
			}
		})
	}
}

// Scenario: an epic whose subfolders crane/yard and crane-dock do not open, met in that order by the scan and named in the other, beside
// two skipped folders that do not open either and an unparsable document. `show` names the document, then the two folders; a gathering and
// a resolve say nothing of the folders.
func TestShowAloneNamesTheFoldersThatDoNotOpen(t *testing.T) {
	f := newFeature(t, map[string]string{
		"feat.epic.md":                   craneEpic,
		"feat.story.md":                  craneStory,
		"crane-dock/crane-dock.story.md": craneStory,
		"crane-dock/deep/deep.story.md":  craneStory,
		"crane/yard/yard.story.md":       craneStory,
		"__done/old/old.story.md":        craneStory,
		".hidden/hidden.story.md":        craneStory,
		"tower/tower.story.md":           "# S\n" + malformedSection,
	})
	want := f.show(f.dir)
	for _, folder := range []string{"crane-dock", "crane/yard", "__done", ".hidden"} {
		lock(t, f.path(folder))
	}

	got := f.show(f.dir)

	report := f.shown(got)
	tower := f.path("tower/tower.story.md")
	if len(report.Unparsable) != 3 || report.Unparsable[0].Path != tower {
		t.Fatalf("unparsable %s", asJSON(t, report.Unparsable))
	}
	for i, folder := range []string{"crane-dock", "crane/yard"} {
		path := f.path(folder)
		if named := report.Unparsable[i+1]; named != (bulker.ParseError{Path: path, Line: 1, Reason: "cannot open the folder: open " + path + ": permission denied"}) {
			t.Errorf("folder %d: %+v", i, named)
		}
	}
	if keys := entriesOf(t, got.out); len(keys) != 2 || keys[0]["key"] != "OQ-CRANE_WATCH-1" || keys[1]["key"] != "OQ-CRANE_FEED-3" {
		t.Errorf("bulk %s\nwas %s", got.out, want.out)
	}

	os.RemoveAll(f.path("tower"))
	gathering := runCLI(f.root, f.dir, "--yaml", "--json")
	if gathering.code != 0 || !strings.Contains(gathering.out, `"unparsable": []`) {
		t.Errorf("the gathering names a folder\n%s", gathering.out)
	}
	eq(t, "bulk", got.out, f.read("feat.bulk.yaml"))
	if resolved := runCLI(f.root, "resolve", f.dir, "--json"); resolved.code != 0 || !strings.Contains(resolved.out, `"unparsable": []`) {
		t.Errorf("resolve: exit %d\n%s", resolved.code, resolved.out)
	}
}

func TestShowOfAnEpicFolderThatDoesNotOpenNamesIt(t *testing.T) {
	f := cranes(t)
	lock(t, f.dir)

	got := f.show(f.dir)

	report := f.shown(got)
	eq(t, "bulk", got.out, emptyBulk)
	if len(report.Unparsable) != 1 || report.Unparsable[0].Path != f.dir || report.Unparsable[0].Line != 1 || !strings.HasPrefix(report.Unparsable[0].Reason, "cannot open the folder: ") {
		t.Errorf("unparsable %s", asJSON(t, report.Unparsable))
	}
}

func TestShowOfAnEpicDocumentThatCannotBeRead(t *testing.T) {
	question := craneYAML[strings.Index(craneYAML, "  - source: \"feat.story.md\""):]
	header := strings.Replace(craneYAML[:strings.Index(craneYAML, "questions:")], "0.1.0-rc.4", "0.0.0-dev", 1)
	malformed := strings.Split(craneEpic, "\n## Open")[0] + malformedSection
	marker := strings.Replace(strings.Replace(malformed, "infix: CRANE_WATCH\n", "", 1), "\n## Feature", "\n**Infix:** CRANE_WATCH\n\n## Feature", 1)

	cases := []struct {
		name, epic, want, reason string
		locked                   bool
	}{
		{"a malformed section keeps the header", malformed, header + "questions:\n" + question, "", false},
		{"the infix comes from the bold marker", marker, header + "questions:\n" + question, "", false},
		{"a document that does not open gives rbc alone", craneEpic, "rbc: 0.0.0-dev\nquestions:\n" + question, "cannot read the file: ", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFeature(t, map[string]string{"feat.epic.md": c.epic, "feat.story.md": craneStory})
			if c.locked {
				lock(t, f.path("feat.epic.md"))
			}
			got := f.show(f.dir)
			report := f.shown(got)
			eq(t, "bulk", got.out, c.want)
			if len(report.Unparsable) != 1 || report.Unparsable[0].Path != f.path("feat.epic.md") || report.Unparsable[0].Line < 1 || report.Unparsable[0].Reason == "" || !strings.HasPrefix(report.Unparsable[0].Reason, c.reason) {
				t.Errorf("unparsable %s", asJSON(t, report.Unparsable))
			}
		})
	}
}

func refusedShow(t *testing.T, f fixture, code int, cause string, args ...string) {
	t.Helper()
	before := tree(t, f.root)
	got := runCLI(f.root, args...)
	if got.code != code || got.out != "" || !strings.HasPrefix(got.err, cause) {
		t.Errorf("%q: exit %d, stdout %q, stderr %q", args, got.code, got.out, got.err)
	}
	sameTree(t, before, tree(t, f.root))
}

func TestShowRefusesEveryOptionBeforeAndAfterItsName(t *testing.T) {
	f := cranes(t)
	options := [][]string{{"--json"}, {"--yaml"}, {"--markdown"}, {"--if-exists"}, {"--dry-run"}, {"--to", "yaml"}, {"--to=md"}, {"--help"}, {"-h"}, {"--version"}, {"-V"}, {"--stdout"}, {"-x"}, {"-"}}
	for _, option := range options {
		cause := "show takes no option, got " + option[0] + "\n\nbulker — "
		refusedShow(t, f, 1, cause, append(append([]string{}, option...), "show", f.dir)...)
		refusedShow(t, f, 1, cause, append([]string{"show", f.dir}, option...)...)
		refusedShow(t, f, 1, cause, append([]string{"show"}, option...)...)
	}
	refusedShow(t, f, 1, "show takes no option, got --to\n", "show", f.dir, "--to")
	refusedShow(t, f, 1, "show takes no option, got --nope\n", "show", "--nope", f.dir, "--help")
}

func TestShowRefusesATargetWithTheMessageAndTheCodeOfAGathering(t *testing.T) {
	f := cranes(t)
	outside := newProject(t)
	write(t, f.path("notes.md"), "# Notes\n")
	for target, code := range map[string]int{
		"features/nope":                1,
		"features/feat/feat.bulk.yaml": 1,
		"features/feat/feat.bulk.md":   1,
		"features/feat/notes.md":       1,
		"":                             1,
		outside:                        2,
	} {
		cause := runCLI(f.root, target, "--yaml").err
		if cause == "" {
			t.Fatalf("the gathering of %q gives no cause", target)
		}
		refusedShow(t, f, code, cause, "show", target)
		if got := runCLI(f.root, "show", target); got.err != cause {
			t.Errorf("%q: stderr %q, want %q", target, got.err, cause)
		}
	}
}

func TestShowOutsideAnyProjectExits2(t *testing.T) {
	bare, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got := runCLI(bare, "show", bare)
	if got.code != 2 || got.out != "" || !strings.HasPrefix(got.err, "no Claude project found from ") {
		t.Errorf("%+v", got)
	}
}

func TestAFolderNamedShowIsShownByShowShowAndGatheredByItsPath(t *testing.T) {
	root := newProject(t)
	f := fixture{t, root, filepath.Join(root, "show")}
	write(t, f.path("show.epic.md"), craneEpic)

	refusedShow(t, f, 1, "show takes no option, got --yaml\n", "show", "--yaml")
	got := f.show("show")
	f.shown(got)

	if gathered := runCLI(root, "./show", "--yaml"); gathered.code != 0 {
		t.Fatalf("%+v", gathered)
	}
	eq(t, "bulk", got.out, f.read("show.bulk.yaml"))
	if again := runCLI(root, "refresh", "show", "--yaml", "--json"); again.code != 0 || !strings.Contains(again.out, `"action": "unchanged"`) {
		t.Errorf("a target named show of another command: %+v", again)
	}
}

func TestAFolderNamedAsAnotherCommandIsATargetOfShow(t *testing.T) {
	for _, name := range []string{"resolve", "convert", "refresh"} {
		root := newProject(t)
		f := fixture{t, root, filepath.Join(root, name)}
		write(t, f.path(name+".epic.md"), craneEpic)
		got := f.show(name)
		f.shown(got)
		if len(entriesOf(t, got.out)) != 1 {
			t.Errorf("%s: %s", name, got.out)
		}
	}
}

// recorder notes the writes of two streams in one list, each failing when its cause is set.
type recorder struct {
	name  string
	log   *[]string
	cause error
}

func (r recorder) Write(p []byte) (int, error) {
	if r.cause != nil {
		return 0, r.cause
	}
	*r.log = append(*r.log, r.name+" "+string(p))
	return len(p), nil
}

func TestShowWritesTheBulkWholeThenTheReport(t *testing.T) {
	f := cranes(t)
	want := f.show(f.dir)
	f.shown(want)
	var log []string
	code := bulker.Command{Cwd: f.root}.Run([]string{"show", f.dir}, cli.Stdio{Out: recorder{"out", &log, nil}, Err: recorder{"err", &log, nil}})
	if code != 0 || len(log) != 2 || log[0] != "out "+want.out || log[1] != "err "+want.err {
		t.Errorf("exit %d, writes %q", code, log)
	}
}

func TestShowOnAFailingStdoutExits4WithTheCauseAndNoReport(t *testing.T) {
	f := cranes(t)
	var log []string
	full := errors.New("no space left on device")
	code := bulker.Command{Cwd: f.root}.Run([]string{"show", f.dir}, cli.Stdio{Out: recorder{"out", &log, full}, Err: recorder{"err", &log, nil}})
	if code != 4 || strings.Join(log, "") != "err cannot write the bulk to stdout: no space left on device\n" {
		t.Errorf("exit %d, writes %q", code, log)
	}
}

func TestAFailingStderrChangesNothingToTheCodeOfShow(t *testing.T) {
	f := cranes(t)
	closed := errors.New("closed")
	for target, want := range map[string]int{f.dir: 0, "features/nope": 1} {
		var log []string
		code := bulker.Command{Cwd: f.root}.Run([]string{"show", target}, cli.Stdio{Out: recorder{"out", &log, nil}, Err: recorder{"err", &log, closed}})
		if code != want || len(log) != 1-want {
			t.Errorf("%s: exit %d, writes %q", target, code, log)
		}
	}
}
