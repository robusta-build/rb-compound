package frontmattercmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

const legacyStory = "# Story : a\n\n**Last update :** 2026-11-28\n**Feature :** a\n**Infix :** A\n**Status :** ACTIVE\n\n## Goal\n\ntext\n"

const migratedStory = "---\nlastUpdate: '2026-11-28'\nfeature: a\ninfix: A\nstatus: ACTIVE\n---\n# Story : a\n\n\n## Goal\n\ntext\n"

// project writes files under a fresh Claude project and returns its root, symlinks evaluated.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files["CLAUDE.md"] = "# project\n"
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func run(t *testing.T, dir string, args ...string) (code int, out, errOut string) {
	t.Helper()
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = Command{Dir: dir}.Run(args, cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNameIsFrontmatter(t *testing.T) {
	if (Command{}).Name() != "frontmatter" {
		t.Error("name")
	}
}

func TestUsageErrorsExit1WithNothingOnStdout(t *testing.T) {
	root := project(t, map[string]string{"features/a.story.md": legacyStory, "file.txt": "x"})
	for _, args := range [][]string{
		nil,
		{"frobnicate", "features"},
		{"migrate"},
		{"migrate", "features", "features"},
		{"migrate", "features", "--nope"},
		{"check", "features", "--dry-run"},
		{"migrate", "missing"},
		{"migrate", "file.txt"},
		{"check", "features/a.story.md"},
	} {
		code, out, errOut := run(t, root, args...)
		if code != 1 || out != "" || errOut == "" {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if got := read(t, root, "features/a.story.md"); got != legacyStory {
		t.Error("a file changed")
	}
}

func TestTargetOutsideTheProjectExits2BeforeReading(t *testing.T) {
	root := project(t, map[string]string{"features/a.story.md": legacyStory})
	outside := project(t, map[string]string{"x.story.md": legacyStory})
	nested := filepath.Join(root, "sub")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ dir, target string }{
		{root, outside},
		{nested, ".."},
		{nested, "../.."},
	} {
		code, out, errOut := run(t, c.dir, "migrate", c.target)
		if c.target == ".." {
			if code != 0 {
				t.Errorf("%v: climbing inside the root is allowed: %d %s", c, code, errOut)
			}
			continue
		}
		if code != 2 || out != "" || errOut == "" {
			t.Errorf("%v: %d %q %q", c, code, out, errOut)
		}
	}
	if read(t, outside, "x.story.md") != legacyStory {
		t.Error("outside file was written")
	}
}

func TestNoClaudeProjectExits2(t *testing.T) {
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	code, out, _ := run(t, dir, "check", ".")
	if code != 2 || out != "" {
		t.Errorf("%d %q", code, out)
	}
}

func TestSymlinkedTargetLeavingTheProjectExits2(t *testing.T) {
	root := project(t, map[string]string{})
	outside := project(t, map[string]string{"x.story.md": legacyStory})
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	if code, _, _ := run(t, root, "migrate", "link"); code != 2 {
		t.Errorf("%d", code)
	}
}

func TestMigrateWalksTheTreeAndSkipsTheRest(t *testing.T) {
	files := map[string]string{
		"features/a/a.story.md":            legacyStory,
		"features/a/__done/d.story.md":     legacyStory,
		"features/a/__future/f.story.md":   legacyStory,
		"features/a/_done/x.story.md":      legacyStory,
		"features/__chore/c.story.md":      legacyStory,
		"features/node_modules/n.story.md": legacyStory,
		"features/dist/n.story.md":         legacyStory,
		"features/.hidden/h.story.md":      legacyStory,
		"features/a/.dot.story.md":         legacyStory,
		"features/a/a.bulk.md":             legacyStory,
		"features/a/a.prd.md":              legacyStory,
		"features/a/a.epic.md":             "# E\n**Epic :** a\n**Infix :** A\n**Version :** MVP\n**Last update :** 2026-11-28\n",
		"features/a/a.brainstorm.md":       "# B\n**Date :** 2026-11-28\n**Infix :** A\n",
		"features/a/a.fix.md":              "# F\n**Owner :** me\n**Grain :** BATCH\n**Infix :** A\n**Status :** OPEN\n**Dernière mise à jour :** 2026-11-28\n",
		"features/a/a.design.md":           "# D\n**Last update :** 2026-11-28\n**Feature :** a\n**Infix :** A\n**Status :** APPROVED (2026-08-08 — validated by the human)\n\n## G\n",
	}
	root := project(t, files)
	code, out, errOut := run(t, root, "migrate", "features")
	if code != 0 || errOut != "" {
		t.Fatalf("%d %s", code, errOut)
	}
	for _, name := range []string{"features/a/a.story.md", "features/a/__done/d.story.md", "features/a/__future/f.story.md"} {
		if got := read(t, root, name); got != migratedStory {
			t.Errorf("%s: %q", name, got)
		}
		if !strings.Contains(out, "written "+name+"\n") {
			t.Errorf("report misses %s:\n%s", name, out)
		}
	}
	for _, name := range []string{"features/a/_done/x.story.md", "features/__chore/c.story.md", "features/node_modules/n.story.md", "features/dist/n.story.md", "features/.hidden/h.story.md", "features/a/.dot.story.md", "features/a/a.bulk.md", "features/a/a.prd.md"} {
		if read(t, root, name) != legacyStory {
			t.Errorf("%s was touched", name)
		}
	}
	if got := read(t, root, "features/a/a.design.md"); !strings.HasPrefix(got, "---\nlastUpdate: '2026-11-28'\nfeature: a\ninfix: A\nstatus: APPROVED\nstatusDate: '2026-08-08'\n---\n# D\nStatus note: validated by the human\n") {
		t.Errorf("%q", got)
	}
	if !strings.Contains(out, "7 written, 0 conflict, 0 unchanged\n") {
		t.Errorf("summary:\n%s", out)
	}
	if code, out, _ := run(t, root, "migrate", "features"); code != 0 || strings.Contains(out, "written features") || !strings.Contains(out, "0 written, 0 conflict, 7 unchanged") {
		t.Errorf("second run: %d\n%s", code, out)
	}
	if code, out, _ := run(t, root, "check", "features"); code != 0 || out != "" {
		t.Errorf("check: %d\n%s", code, out)
	}
}

func TestMigrateTargetCanBeASubdirectoryGivenFromTheCurrentDirectory(t *testing.T) {
	root := project(t, map[string]string{"features/a/a.story.md": legacyStory, "features/b/b.story.md": legacyStory})
	if code, _, _ := run(t, filepath.Join(root, "features"), "migrate", "a"); code != 0 {
		t.Fatal(code)
	}
	if read(t, root, "features/a/a.story.md") != migratedStory || read(t, root, "features/b/b.story.md") != legacyStory {
		t.Error("wrong files written")
	}
}

func TestFlagsStandBeforeOrAfterTheTarget(t *testing.T) {
	root := project(t, map[string]string{"features/a.story.md": legacyStory})
	if code, out, _ := run(t, root, "migrate", "--dry-run", "features"); code != 0 || !strings.Contains(out, "would write features/a.story.md") {
		t.Errorf("%d %s", code, out)
	}
}

func TestConflictLeavesTheFileAndWritesTheOthers(t *testing.T) {
	conflicting := "---\nlastUpdate: '2026-11-28'\nfeature: b\ninfix: B\nstatus: SUBMITTED\n---\n# S\n**Status :** DONE (2026-11-20)\n"
	root := project(t, map[string]string{"f/a.story.md": legacyStory, "f/b.story.md": conflicting})
	code, out, _ := run(t, root, "migrate", "f")
	if code != 3 {
		t.Errorf("%d", code)
	}
	if read(t, root, "f/b.story.md") != conflicting || read(t, root, "f/a.story.md") != migratedStory {
		t.Error("files")
	}
	if !strings.Contains(out, "conflict f/b.story.md:8: status: frontmatter SUBMITTED, marker DONE\n") || !strings.Contains(out, "1 written, 1 conflict, 0 unchanged\n") {
		t.Errorf("\n%s", out)
	}
}

func TestDryRunWritesNothingAndExitsLikeTheRealRun(t *testing.T) {
	conflicting := "---\ninfix: B\n---\n**Infix :** X\n"
	root := project(t, map[string]string{"f/a.story.md": legacyStory, "f/__done/c.story.md": legacyStory, "f/b.story.md": conflicting})
	code, out, _ := run(t, root, "migrate", "f", "--dry-run")
	if code != 3 || !strings.Contains(out, "would write f/__done/c.story.md\n") || !strings.Contains(out, "would write f/a.story.md\n") {
		t.Errorf("%d\n%s", code, out)
	}
	if read(t, root, "f/a.story.md") != legacyStory || read(t, root, "f/__done/c.story.md") != legacyStory {
		t.Error("dry run wrote")
	}
	clean := project(t, map[string]string{"f/a.story.md": legacyStory})
	if code, _, _ := run(t, clean, "migrate", "f", "--dry-run"); code != 0 {
		t.Errorf("%d", code)
	}
}

func TestUnreadableDocumentExits3BeforeAnyWrite(t *testing.T) {
	structured := "---\ninfix: X\nfeature:\n  - a\n---\n"
	root := project(t, map[string]string{"f/a.story.md": legacyStory, "f/z.story.md": structured})
	for _, args := range [][]string{{"migrate", "f"}, {"migrate", "f", "--dry-run"}} {
		code, out, _ := run(t, root, args...)
		if code != 3 || !strings.Contains(out, "unreadable f/z.story.md:3: structured-value\n") || strings.Contains(out, "written f/") {
			t.Errorf("%v: %d\n%s", args, code, out)
		}
		if read(t, root, "f/a.story.md") != legacyStory {
			t.Error("a file was written")
		}
	}
}

func TestMigrateKeepsBOMAndEndings(t *testing.T) {
	root := project(t, map[string]string{
		"f/a.story.md": "\uFEFF# S\r\n**Infix :** A\r\n**Feature :** a\r\n",
		"f/b.story.md": "# S\n**Infix :** A\r\n**Feature :** a\r\n",
	})
	if code, _, _ := run(t, root, "migrate", "f"); code != 0 {
		t.Fatal(code)
	}
	if got := read(t, root, "f/a.story.md"); got != "\uFEFF---\r\nfeature: a\r\ninfix: A\r\n---\r\n# S\r\n" {
		t.Errorf("%q", got)
	}
	if got := read(t, root, "f/b.story.md"); got != "---\nfeature: a\ninfix: A\n---\n# S\n" {
		t.Errorf("%q", got)
	}
}

func TestMigrateKeepsThePermissionBitsAndLeavesNoTemporaryFile(t *testing.T) {
	root := project(t, map[string]string{"f/a.story.md": legacyStory})
	path := filepath.Join(root, "f", "a.story.md")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, root, "migrate", "f")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", info, err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("%v", entries)
	}
}

func TestWriteFailureExits4NamesTheFailedAndTheReplacedAndASecondRunFinishes(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := project(t, map[string]string{"f/a/a.story.md": legacyStory, "f/b/b.story.md": legacyStory})
	locked := filepath.Join(root, "f", "b")
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0o755)
	code, out, _ := run(t, root, "migrate", "f")
	if code != 4 || !strings.Contains(out, "written f/a/a.story.md\n") || !strings.Contains(out, "failed f/b/b.story.md: ") {
		t.Errorf("%d\n%s", code, out)
	}
	if read(t, root, "f/a/a.story.md") != migratedStory || read(t, root, "f/b/b.story.md") != legacyStory {
		t.Error("files")
	}
	if err := os.Chmod(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(t, root, "migrate", "f"); code != 0 || read(t, root, "f/b/b.story.md") != migratedStory {
		t.Errorf("second run %d", code)
	}
}

func TestMigrateJSONIsOneObject(t *testing.T) {
	root := project(t, map[string]string{
		"f/a.story.md": legacyStory,
		"f/b.story.md": "---\ninfix: B\n---\n**Infix :** X\n",
		"f/c.story.md": "# S\n**Infix :** A\n**Infix :** B\n---\n",
		"f/d.story.md": "---\n# c\ninfix: D\n---\n**Feature :** d\n",
	})
	code, out, _ := run(t, root, "migrate", "f", "--json", "--dry-run")
	if code != 3 {
		t.Errorf("%d", code)
	}
	var report struct {
		Version   int
		DryRun    bool
		Written   []string
		Conflicts []struct {
			File, Key, Frontmatter, Marker string
			Line                           int
		}
		Repeated []struct {
			File, Key string
			Line      int
		}
		Repaired []struct {
			File, Kind string
			Line       int
		}
		Unreadable []any
		Failed     any
	}
	dec := json.NewDecoder(strings.NewReader(out))
	if err := dec.Decode(&report); err != nil || dec.More() {
		t.Fatalf("%v\n%s", err, out)
	}
	if report.Version != 1 || !report.DryRun || len(report.Written) != 3 || report.Written[0] != "f/a.story.md" {
		t.Errorf("%+v", report)
	}
	if len(report.Conflicts) != 1 || report.Conflicts[0].File != "f/b.story.md" || report.Conflicts[0].Key != "infix" || report.Conflicts[0].Line != 4 {
		t.Errorf("%+v", report.Conflicts)
	}
	if len(report.Repeated) != 1 || report.Repeated[0].File != "f/c.story.md" || report.Repeated[0].Line != 3 {
		t.Errorf("%+v", report.Repeated)
	}
	if len(report.Repaired) != 1 || report.Repaired[0].Kind != "comment" || report.Repaired[0].Line != 2 {
		t.Errorf("%+v", report.Repaired)
	}
	if report.Failed != nil || report.Unreadable == nil || !strings.Contains(out, `"unreadable":[]`) {
		t.Errorf("%s", out)
	}
}

func TestCheckReportsFindingsAndNeverWrites(t *testing.T) {
	good := "---\nlastUpdate: '2026-11-28'\nfeature: g\ninfix: G\nstatus: ACTIVE\n---\n# S\n"
	root := project(t, map[string]string{
		"f/__done/e.story.md": "",
		"f/m.story.md":        "---\nlastUpdate: '2026-11-28'\nfeature: m\nstatus: WIP\nepic: x\n---\n# S\n**Infix :** M\n",
		"f/ok.story.md":       good,
		"f/s.story.md":        "---\ninfix: S\nfeature:\n  - a\n---\n",
	})
	code, out, _ := run(t, root, "check", "f")
	want := "f/__done/e.story.md:1: error: no-frontmatter\n" +
		"f/m.story.md:1: error: missing-key infix\n" +
		"f/m.story.md:4: error: status-out-of-set status\n" +
		"f/m.story.md:5: warning: unknown-key epic\n" +
		"f/m.story.md:8: warning: bold-marker infix\n" +
		"f/s.story.md:3: error: structured-value\n"
	if code != 3 || out != want {
		t.Errorf("%d\n%s", code, out)
	}
	if read(t, root, "f/ok.story.md") != good {
		t.Error("written")
	}
}

func TestCheckExits0OnWarningsOnly(t *testing.T) {
	root := project(t, map[string]string{"f/a.story.md": "---\nlastUpdate: '2026-11-28'\nfeature: g\ninfix: G\nstatus: ACTIVE\nepic: x\n---\n"})
	code, out, _ := run(t, root, "check", "f")
	if code != 0 || out != "f/a.story.md:6: warning: unknown-key epic\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestCheckJSON(t *testing.T) {
	root := project(t, map[string]string{"f/a.story.md": "# S\n"})
	code, out, _ := run(t, root, "check", "f", "--json")
	var report struct {
		Version  int
		Findings []map[string]any
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil || code != 3 {
		t.Fatalf("%d %v\n%s", code, err, out)
	}
	f := report.Findings[0]
	if report.Version != 1 || len(report.Findings) != 1 || f["file"] != "f/a.story.md" || f["line"] != float64(1) || f["severity"] != "error" || f["reason"] != "no-frontmatter" {
		t.Errorf("%s", out)
	}
	if _, has := f["key"]; has {
		t.Errorf("key present: %s", out)
	}
}

func TestCheckNamesAnUnreadableFileOnStderrAndExits3(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	root := project(t, map[string]string{"f/a.story.md": legacyStory})
	path := filepath.Join(root, "f", "a.story.md")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(path, 0o644)
	code, _, errOut := run(t, root, "check", "f")
	if code != 3 || !strings.Contains(errOut, "f/a.story.md") {
		t.Errorf("%d %q", code, errOut)
	}
}

func TestSymlinkedFilesAreSkipped(t *testing.T) {
	root := project(t, map[string]string{"real/a.story.md": legacyStory, "f/.keep": ""})
	if err := os.Symlink(filepath.Join(root, "real", "a.story.md"), filepath.Join(root, "f", "link.story.md")); err != nil {
		t.Skip(err)
	}
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "f", "dir")); err != nil {
		t.Skip(err)
	}
	if code, out, _ := run(t, root, "migrate", "f"); code != 0 || strings.Contains(out, "written f/") {
		t.Errorf("%d %s", code, out)
	}
	if info, err := os.Lstat(filepath.Join(root, "f", "link.story.md")); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("link replaced")
	}
}
