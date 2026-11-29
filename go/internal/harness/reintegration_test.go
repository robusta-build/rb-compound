package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func repoDir(t *testing.T) string {
	t.Helper()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	gitIn(t, dir, "init", "-q")
	return dir
}

func put(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func commitAll(t *testing.T, dir string) {
	t.Helper()
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "c")
}

func storyText(updated, key, body string) string {
	text := "---\nlastUpdate: '" + updated + "'\n"
	if key != "" {
		text += "reintegration: '" + key + "'\n"
	}
	return text + "---\n# S\n" + body
}

func brainstormText(updated string) string {
	return "---\nlastUpdate: '" + updated + "'\n---\n# B\n"
}

func reasons(t *testing.T, path string) []ReintegrationReason {
	t.Helper()
	failures, err := CheckReintegration(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []ReintegrationReason
	for _, f := range failures {
		out = append(out, f.Reason)
	}
	return out
}

func wantReasons(t *testing.T, got []ReintegrationReason, want ...ReintegrationReason) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestNotStoryPaths(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "x.md", "text")
	for _, path := range []string{filepath.Join(dir, "absent.story.md"), dir, filepath.Join(dir, "x.md")} {
		if _, err := CheckReintegration(path); !errors.Is(err, ErrNotStory) {
			t.Fatalf("%s: %v", path, err)
		}
	}
}

func TestBrainstormPathIsDerivedFromTheStory(t *testing.T) {
	if got := BrainstormPath(filepath.Join("a", "b", "x.story.md")); got != filepath.Join("a", "b", "x.brainstorm.md") {
		t.Fatal(got)
	}
	if got := BrainstormPath("x.story.md"); got != "x.brainstorm.md" {
		t.Fatal(got)
	}
}

func TestAbsentBrainstormRequiresNothing(t *testing.T) {
	dir := t.TempDir()
	story := put(t, dir, "x.story.md", storyText("2026-11-28", "", ""))
	wantReasons(t, reasons(t, story))
}

func TestKeyFactOutsideAnyRepository(t *testing.T) {
	cases := []struct {
		name, story, brainstorm string
		want                    []ReintegrationReason
	}{
		{"no key", storyText("2026-11-28", "", ""), brainstormText("2026-11-29"), []ReintegrationReason{NoReintegrationKey}},
		{"bad key", storyText("2026-11-28", "tomorrow", ""), brainstormText("2026-11-29"), []ReintegrationReason{UnreadableReintegrationKey}},
		{"unparsable block", "---\nnot a pair\n---\n# S\n", brainstormText("2026-11-29"), []ReintegrationReason{UnreadableReintegrationKey}},
		{"older", storyText("2026-11-28", "2026-11-28", ""), brainstormText("2026-11-29"), []ReintegrationReason{ReintegrationOlder}},
		{"same day", storyText("2026-11-28", "2026-11-29", ""), brainstormText("2026-11-29"), nil},
		{"newer", storyText("2026-11-28", "2026-12-01", ""), brainstormText("2026-11-29"), nil},
		{"date marker only", storyText("2026-11-28", "2026-11-28", ""), "# B\n\n**Date :** 2026-11-29\n\n## Q\n", []ReintegrationReason{ReintegrationOlder}},
		{"last update marker", storyText("2026-11-28", "2026-11-29", ""), "# B\n\n**Last update:** 2026-11-29\n", nil},
		{"marker after first section ignored", storyText("2026-11-28", "2026-11-28", ""), "# B\n\n## Q\n**Date :** 2026-12-30\n", nil},
		{"unreadable date, key present", storyText("2026-11-28", "2020-01-01", ""), "# B\n\nno date\n", nil},
		{"invalid frontmatter date falls back to marker", storyText("2026-11-28", "2026-11-28", ""), "---\nlastUpdate: 'soon'\n---\n# B\n**Date :** 2026-11-29\n", []ReintegrationReason{ReintegrationOlder}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			story := put(t, dir, "x.story.md", c.story)
			put(t, dir, "x.brainstorm.md", c.brainstorm)
			wantReasons(t, reasons(t, story), c.want...)
		})
	}
}

func TestFailureNamesStoryAndBrainstorm(t *testing.T) {
	dir := t.TempDir()
	story := put(t, dir, "x.story.md", storyText("2026-11-28", "", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	failures, _ := CheckReintegration(story)
	if len(failures) != 1 || failures[0].Story != story || failures[0].Brainstorm != filepath.Join(dir, "x.brainstorm.md") {
		t.Fatalf("%+v", failures)
	}
}

func TestBareKeyCommittedAfterTheBrainstormIsNotMovement(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-28", "", ""))
	commitAll(t, dir)
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	put(t, dir, "x.story.md", storyText("2026-11-28", "2026-11-29", ""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestStoryUntouchedSinceItsBrainstormFailsOnGitOnly(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29")+"more\n")
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestReopenedStoryFailsOnBothFactsKeyFirst(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-20", "2026-11-20", ""))
	commitAll(t, dir)
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), ReintegrationOlder, StoryUnchanged)
}

func TestBrainstormChangedInWorkingTreeAfterACleanStory(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29")+"answer\n")
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestStoryAndBrainstormInOneCommitAbstains(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestUntrackedStoryAndBrainstormAbstains(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, "other.txt", "x")
	commitAll(t, dir)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	wantReasons(t, reasons(t, story))
}

func TestRepositoryWithoutCommitAbstains(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	wantReasons(t, reasons(t, story))
}

func TestIgnoredBrainstormAbstains(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, ".gitignore", "*.brainstorm.md\n")
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestStoryBornAfterTheBrainstormAbstains(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestStoryTouchedByLastUpdateOnlyIsMovement(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-28", "", ""))
	commitAll(t, dir)
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	put(t, dir, "x.story.md", storyText("2026-11-29", "2026-11-29", ""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestLineEndConversionIsNotMovement(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("2026-11-29", "", "line\n"))
	commitAll(t, dir)
	put(t, dir, "x.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	crlf := strings.ReplaceAll(storyText("2026-11-29", "2026-11-29", "line\n"), "\n", "\r\n")
	put(t, dir, "x.story.md", crlf)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestStoryInASubdirectoryOfTheRepository(t *testing.T) {
	dir := repoDir(t)
	sub := filepath.Join(dir, "features", "f")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	story := put(t, sub, "f.story.md", storyText("2026-11-28", "", ""))
	commitAll(t, dir)
	put(t, sub, "f.brainstorm.md", brainstormText("2026-11-29"))
	commitAll(t, dir)
	put(t, sub, "f.story.md", storyText("2026-11-28", "2026-11-29", ""))
	wantReasons(t, reasons(t, story), StoryUnchanged)
}
