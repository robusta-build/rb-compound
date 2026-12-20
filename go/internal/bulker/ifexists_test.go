package bulker_test

import (
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
)

// `--if-exists` on `resolve` and on a gathering.

const unparsableStory = "# Story\n\n**Infix:** BULKER\n\n## Open Questions & Gaps\n\n- OQ-BULKER-1: a\n- Surprise: x\n- Answer:\n"

func ifExists(f fixture) bulker.Options {
	o := f.opts()
	o.IfExists = true
	return o
}

func TestIfExistsWithNoBulkReadsAndWritesNothing(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	before := snapshot(t, f.root)
	report := bulker.Resolve(f.dir, ifExists(f))
	if report.ExitCode != 0 || report.Phase != "resolve" || report.Bulk.Action != "none" || report.Bulk.Path != f.path("feat.bulk.md") {
		t.Fatalf("%+v", report)
	}
	if len(report.Applied)+len(report.Pending)+len(report.Skipped)+len(report.Refused)+len(report.Unparsable) != 0 {
		t.Fatalf("lists not empty: %+v", report)
	}
	if exists(f.path("feat.bulk.md")) || strings.Join(names(snapshot(t, f.root)), "|") != strings.Join(names(before), "|") {
		t.Fatal("something was created")
	}
}

func TestIfExistsWithNoBulkDoesNotReadAnUnparsableSource(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": unparsableStory})
	if report := bulker.Resolve(f.dir, ifExists(f)); report.ExitCode != 0 || len(report.Unparsable) != 0 || len(report.Warnings) != 0 {
		t.Fatalf("%+v", report)
	}
}

func TestIfExistsWithABulkResolvesAsToday(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-BULKER-1", "oui")
	report := bulker.Resolve(f.dir, ifExists(f))
	if report.ExitCode != 0 || len(report.Applied) != 1 || !strings.Contains(f.read("feat.story.md"), "- Answer: oui") {
		t.Fatalf("%+v", report)
	}
}

func TestIfExistsWithAnUnreadableBulkKeepsExit3(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	text := f.read("feat.bulk.md")
	write(t, f.path("feat.bulk.md"), strings.Replace(text, "- Answer:", "- Surprise: x\n- Answer:", 1))
	if report := bulker.Resolve(f.dir, ifExists(f)); report.ExitCode != 3 {
		t.Fatalf("exit %d", report.ExitCode)
	}
}

func TestIfExistsOnAnUnknownTargetKeepsExit1(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	if report := bulker.Resolve(f.dir+"/nope", ifExists(f)); report.ExitCode != 1 {
		t.Fatalf("exit %d", report.ExitCode)
	}
}

func TestCLIAGatheringIfExistsWithNoFormOnDiskExits0AndWritesNothing(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	before := snapshot(t, f.root)
	for _, args := range [][]string{
		{f.dir, "--if-exists"}, {f.dir, "--yaml", "--if-exists"}, {f.dir, "--markdown", "--if-exists"}, {"refresh", f.dir, "--if-exists", "--json"},
	} {
		if got := runCLI(f.root, args...); got.code != 0 || got.err != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
	unchanged(t, before, f.root)
}

func TestCLIAGatheringIfExistsRebuildsTheMarkdownFormOnDisk(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	write(t, f.path("feat.story.md"), story("**Infix:** BULKER", section+"\n- OQ-BULKER-2: et après ?\n- Answer:\n"))

	got := runCLI(f.root, f.dir, "--if-exists", "--json")

	if got.code != 0 || !strings.Contains(got.out, `"phase": "refresh"`) || strings.Contains(got.out, "bulkYaml") {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(f.read("feat.bulk.md"), "OQ-BULKER-2") || exists(f.path("feat.bulk.yaml")) {
		t.Errorf("%s", f.read("feat.bulk.md"))
	}
}

func TestAGatheringIfExistsWithNoFormOnDiskReadsNoSource(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": unparsableStory})
	before := snapshot(t, f.root)

	alone := bulker.Gather(f.dir, nil, ifExists(f))
	asked := bulker.Gather(f.dir, yamlOnly, ifExists(f))

	none := bulker.BulkOutcome{Path: f.path("feat.bulk.md"), Action: "none"}
	if alone.ExitCode != 0 || alone.Phase != "refresh" || alone.Bulk != none || alone.BulkYaml != nil {
		t.Errorf("alone: %+v", alone)
	}
	if asked.ExitCode != 0 || asked.Bulk != none || asked.BulkYaml == nil || *asked.BulkYaml != (bulker.BulkOutcome{Path: f.path("feat.bulk.yaml"), Action: "none"}) {
		t.Errorf("--yaml: %+v", asked)
	}
	for _, r := range []bulker.Report{alone, asked} {
		if len(r.Pending)+len(r.Skipped)+len(r.Unparsable)+len(r.Warnings) != 0 {
			t.Errorf("a source was read: %+v", r)
		}
	}
	unchanged(t, before, f.root)
}

func TestAGatheringIfExistsRebuildsAYamlOnlyBulkAndCreatesNoMarkdown(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())
	write(t, f.path("feat.story.md"), craneStory+"\n- OQ-CRANE_FEED-4: Which feed first?\n- Answer:\n")

	report := bulker.Gather(f.dir, nil, ifExists(f))

	if report.ExitCode != 0 || report.Bulk.Action != "none" || report.BulkYaml == nil || report.BulkYaml.Action != "written" {
		t.Fatalf("%+v", report)
	}
	if exists(f.path("feat.bulk.md")) || !strings.Contains(f.read("feat.bulk.yaml"), "OQ-CRANE_FEED-4") {
		t.Errorf("%s", f.read("feat.bulk.yaml"))
	}
}

func TestAGatheringIfExistsDeletesEachFormWhenEverySourceIsAnswered(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, twoForms, f.opts())
	write(t, f.path("feat.epic.md"), strings.Replace(craneEpic, "- Answer:\n", "- Answer: the red one\n", 1))
	write(t, f.path("feat.story.md"), strings.Replace(craneStory, "- Answer:\n", "- Answer: yes\n", 1))

	report := bulker.Gather(f.dir, nil, ifExists(f))

	if report.ExitCode != 0 || report.Bulk.Action != "deleted" || report.BulkYaml == nil || report.BulkYaml.Action != "deleted" {
		t.Fatalf("%+v", report)
	}
	if exists(f.path("feat.bulk.md")) || exists(f.path("feat.bulk.yaml")) {
		t.Error("a form survived")
	}
}

func TestAGatheringIfExistsWithAFormOnDiskWritesTheFormsAskedAsWithoutIt(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())

	report := bulker.Gather(f.dir, markdown, ifExists(f))

	if report.ExitCode != 0 || report.Bulk.Action != "written" || report.BulkYaml == nil || report.BulkYaml.Action != "unchanged" {
		t.Fatalf("%+v", report)
	}
	eq(t, "markdown form", f.read("feat.bulk.md"), craneMarkdown)
}

func TestAGatheringIfExistsOverAnUnreadableFormIsRefusedWithExit1(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	write(t, f.path("feat.bulk.md"), strings.Replace(f.read("feat.bulk.md"), "- Answer:", "- Surprise: x\n- Answer:", 1))
	before := snapshot(t, f.root)

	if report := bulker.Gather(f.dir, nil, ifExists(f)); report.ExitCode != 1 || len(report.Unparsable) != 1 {
		t.Fatalf("%+v", report)
	}
	unchanged(t, before, f.root)
}

func TestCLIIfExistsCombinesWithJSONAndDryRun(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	got := runCLI(f.root, "resolve", f.dir, "--if-exists", "--json", "--dry-run")
	if got.code != 0 || !strings.Contains(got.out, `"action": "none"`) {
		t.Fatalf("%+v", got)
	}
	prose := runCLI(f.root, "resolve", f.dir, "--if-exists")
	if prose.code != 0 || !strings.Contains(prose.out, "bulk: none ("+f.path("feat.bulk.md")+")") {
		t.Fatalf("%+v", prose)
	}
}

func TestCLIResolveWithoutTheFlagStillGathers(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	if got := runCLI(f.root, "resolve", f.dir); got.code != 0 || !exists(f.path("feat.bulk.md")) {
		t.Fatalf("%+v", got)
	}
}
