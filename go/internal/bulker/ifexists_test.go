package bulker_test

import (
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
)

// R-BOSSUPDATE-01 to R-BOSSUPDATE-03: `resolve --if-exists`.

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
	f := newFeature(t, map[string]string{"feat.story.md": "# Story\n\n**Infix:** BULKER\n\n## Open Questions & Gaps\n\n- OQ-BULKER-1: a\n- Answer: x\n- Answer: y\n"})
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

func TestCLIIfExistsOnAGatheringIsAUsageError(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	got := runCLI(f.root, f.dir, "--markdown", "--if-exists")
	if got.code != 1 || got.out != "" || !strings.HasPrefix(got.err, "--if-exists applies to resolve only") {
		t.Fatalf("%+v", got)
	}
	if exists(f.path("feat.bulk.md")) {
		t.Fatal("a bulk was gathered")
	}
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
