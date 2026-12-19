package bulker

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ioSection = "# S\n\n**Infix:** BULKER\n\n## Open Questions & Gaps\n\n- OQ-BULKER-1: q ?\n- Answer:\n\n- OQ-BULKER-2: r ?\n- Answer:\n"

func ioProject(t *testing.T) (root, dir string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(root, "features", "feat")
	for path, content := range map[string]string{filepath.Join(root, "CLAUDE.md"): "x\n", filepath.Join(dir, "feat.story.md"): ioSection} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, dir
}

func failRenameOnto(t *testing.T, suffix string) {
	t.Helper()
	real := renameFile
	renameFile = func(from, to string) error {
		if strings.HasSuffix(to, suffix) {
			return errors.New("EACCES rename " + to)
		}
		return real(from, to)
	}
	t.Cleanup(func() { renameFile = real })
}

func leftovers(t *testing.T, dir string) []string {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			out = append(out, e.Name())
		}
	}
	return out
}

func TestAWriteFailureIsExit4AndLeavesTheTargetAsItWas(t *testing.T) {
	root, dir := ioProject(t)
	failRenameOnto(t, "feat.bulk.md")

	report := Gather(dir, []Form{FormMarkdown}, Options{Cwd: root, Today: "2026-08-08"})

	if report.ExitCode != 4 || report.Bulk.Action != "written" {
		t.Fatalf("%+v", report)
	}
	want := "write failed on " + filepath.Join(dir, "feat.bulk.md") + ": EACCES rename " + filepath.Join(dir, "feat.bulk.md")
	if len(report.Warnings) != 1 || report.Warnings[0] != want {
		t.Errorf("warnings %q", report.Warnings)
	}
	if _, err := os.Stat(filepath.Join(dir, "feat.bulk.md")); err == nil {
		t.Error("the bulk must not exist")
	}
	if len(leftovers(t, dir)) != 0 {
		t.Errorf("temporary files left: %v", leftovers(t, dir))
	}
}

func TestAFailureOnTheBulkNamesTheSourcesAlreadyReplaced(t *testing.T) {
	root, dir := ioProject(t)
	opts := Options{Cwd: root, Today: "2026-08-08"}
	Gather(dir, []Form{FormMarkdown}, opts)
	bulk := filepath.Join(dir, "feat.bulk.md")
	data, _ := os.ReadFile(bulk)
	answered := strings.Replace(string(data), "- Answer:", "- Answer: oui", 1)
	os.WriteFile(bulk, []byte(answered), 0o644)
	failRenameOnto(t, "feat.bulk.md")

	report := Resolve(dir, opts)

	source := filepath.Join(dir, "feat.story.md")
	if report.ExitCode != 4 {
		t.Fatalf("%+v", report)
	}
	last := report.Warnings[len(report.Warnings)-1]
	if last != "already replaced: "+source {
		t.Errorf("warnings %q", report.Warnings)
	}
	if got, _ := os.ReadFile(source); !strings.Contains(string(got), "- Answer: oui\n") {
		t.Errorf("the source is written before the bulk:\n%s", got)
	}
	if got, _ := os.ReadFile(bulk); string(got) != answered {
		t.Error("the bulk stays as it was")
	}
	renameFile = os.Rename
	if again := Resolve(dir, opts); again.ExitCode != 0 {
		t.Errorf("a second resolve repairs the state: %+v", again)
	}
}

func TestTemporarySiblingIsNamedAfterTheTargetTheProcessAndTheIndex(t *testing.T) {
	if got := tempName("feat.bulk.md", 2); !strings.HasPrefix(got, ".feat.bulk.md.bulker-") || !strings.HasSuffix(got, "-2.tmp") {
		t.Errorf("%q", got)
	}
}

func TestACleanRunLeavesNoTemporaryFile(t *testing.T) {
	root, dir := ioProject(t)
	Gather(dir, []Form{FormMarkdown}, Options{Cwd: root, Today: "2026-08-08"})
	if len(leftovers(t, dir)) != 0 {
		t.Errorf("%v", leftovers(t, dir))
	}
}
