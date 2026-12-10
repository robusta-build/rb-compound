package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	commitOn(t, dir, "2026-11-29")
}

func commitOn(t *testing.T, dir, date string) {
	t.Helper()
	gitIn(t, dir, "add", "-A")
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "c")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date+"T12:00:00+0000", "GIT_AUTHOR_DATE="+date+"T12:00:00+0000")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("commit: %v %s", err, out)
	}
}

func today() string { return time.Now().Format("2006-01-02") }

func storyText(infix, key, body string) string {
	text := "---\nfeature: x\n"
	if infix != "" {
		text += "infix: '" + infix + "'\n"
	}
	if key != "" {
		text += "resolved: '" + key + "'\n"
	}
	return text + "---\n# S\n" + body
}

func brainstormText(extra string) string {
	return "---\ninfix: B\n---\n# B\n" + extra
}

func reasons(t *testing.T, path string) []ResolvedReason {
	t.Helper()
	failures, err := CheckResolved(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []ResolvedReason
	for _, f := range failures {
		out = append(out, f.Reason)
	}
	return out
}

func wantReasons(t *testing.T, got []ResolvedReason, want ...ResolvedReason) {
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
		if _, err := CheckResolved(path); !errors.Is(err, ErrNotStory) {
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
	story := put(t, dir, "x.story.md", storyText("", "", ""))
	wantReasons(t, reasons(t, story))
}

func TestOutsideAnyRepositoryTheGateReportsNoGitHistoryAfterTheKeyFact(t *testing.T) {
	cases := []struct {
		name, story string
		want        []ResolvedReason
	}{
		{"no key", storyText("", "", ""), []ResolvedReason{NoResolvedKey, NoGitHistory}},
		{"bad key", storyText("", "tomorrow", ""), []ResolvedReason{UnreadableResolvedKey, NoGitHistory}},
		{"unparsable block", "---\nnot a pair\n---\n# S\n", []ResolvedReason{UnreadableResolvedKey, NoGitHistory}},
		{"valid key", storyText("", "2026-12-01", ""), []ResolvedReason{NoGitHistory}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			story := put(t, dir, "x.story.md", c.story)
			put(t, dir, "x.brainstorm.md", brainstormText(""))
			wantReasons(t, reasons(t, story), c.want...)
		})
	}
}

func TestKeyFactInARepositoryDatesTheBrainstormFromItsLastCommit(t *testing.T) {
	cases := []struct {
		name, key string
		want      []ResolvedReason
	}{
		{"no key", "", []ResolvedReason{NoResolvedKey}},
		{"bad key", "tomorrow", []ResolvedReason{UnreadableResolvedKey}},
		{"older", "2026-11-28", []ResolvedReason{ResolvedOlder}},
		{"same day", "2026-11-29", nil},
		{"newer", "2026-12-01", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := repoDir(t)
			story := put(t, dir, "x.story.md", storyText("a", "", ""))
			commitOn(t, dir, "2026-11-01")
			put(t, dir, "x.brainstorm.md", brainstormText(""))
			commitOn(t, dir, "2026-11-29")
			put(t, dir, "x.story.md", storyText("a", c.key, "carried\n"))
			wantReasons(t, reasons(t, story), c.want...)
		})
	}
}

func TestBothKeysReadResolvedFirstAndLegacyAlone(t *testing.T) {
	setup := func(t *testing.T, text string) string {
		dir := repoDir(t)
		story := put(t, dir, "x.story.md", storyText("a", "", ""))
		commitOn(t, dir, "2026-11-01")
		put(t, dir, "x.brainstorm.md", brainstormText(""))
		commitOn(t, dir, "2026-11-29")
		put(t, dir, "x.story.md", text)
		return story
	}
	wantReasons(t, reasons(t, setup(t, "---\nfeature: x\nresolved: '2026-12-01'\nreintegration: '2026-11-01'\n---\n# S\n")))
	wantReasons(t, reasons(t, setup(t, "---\nfeature: x\nreintegration: '2026-12-01'\n---\n# S\n")))
	wantReasons(t, reasons(t, setup(t, "---\nfeature: x\nreintegration: 'pas-une-date'\n---\n# S\n")), UnreadableResolvedKey)
}

func TestBrainstormModifiedOrNeverCommittedIsDatedToday(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "", ""))
	commitOn(t, dir, "2026-11-01")
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	put(t, dir, "x.story.md", storyText("a", "2026-12-01", "carried\n"))
	wantReasons(t, reasons(t, story), ResolvedOlder)
	put(t, dir, "x.story.md", storyText("a", today(), "carried\n"))
	wantReasons(t, reasons(t, story))
	commitOn(t, dir, "2026-11-29")
	put(t, dir, "x.brainstorm.md", brainstormText("edited"))
	put(t, dir, "x.story.md", storyText("a", "2026-12-01", "carried again\n"))
	wantReasons(t, reasons(t, story), ResolvedOlder)
}

func TestFailureNamesStoryAndBrainstorm(t *testing.T) {
	dir := t.TempDir()
	story := put(t, dir, "x.story.md", storyText("", "", ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	failures, _ := CheckResolved(story)
	if len(failures) != 2 || failures[0].Story != story || failures[0].Brainstorm != filepath.Join(dir, "x.brainstorm.md") {
		t.Fatalf("%+v", failures)
	}
}

func TestBareKeyCommittedAfterTheBrainstormIsNotMovement(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "", ""))
	commitOn(t, dir, "2026-11-01")
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	put(t, dir, "x.story.md", storyText("a", "2026-11-29", ""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestLegacyKeyAloneIsNotMovementEither(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "", ""))
	commitOn(t, dir, "2026-11-01")
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	put(t, dir, "x.story.md", "---\nfeature: x\ninfix: 'a'\nreintegration: '2026-11-29'\n---\n# S\n")
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestStoryUntouchedSinceItsBrainstormFailsOnGitOnly(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	put(t, dir, "x.brainstorm.md", brainstormText("more\n"))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestReopenedStoryFailsOnBothFactsKeyFirst(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "2026-11-20", ""))
	commitOn(t, dir, "2026-11-20")
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story), ResolvedOlder, StoryUnchanged)
}

func TestBrainstormChangedInWorkingTreeAfterACleanStory(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", today(), ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
	put(t, dir, "x.brainstorm.md", brainstormText("answer\n"))
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestStoryAndBrainstormInOneCommitAbstains(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "2026-11-29", ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestUntrackedStoryAndBrainstormAbstains(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, "other.txt", "x")
	commitAll(t, dir)
	story := put(t, dir, "x.story.md", storyText("a", today(), ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	wantReasons(t, reasons(t, story))
}

func TestRepositoryWithoutCommitAbstains(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", today(), ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	wantReasons(t, reasons(t, story))
}

func TestIgnoredBrainstormIsDatedTodayAndAbstains(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, ".gitignore", "*.brainstorm.md\n")
	story := put(t, dir, "x.story.md", storyText("a", today(), ""))
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestStoryBornAfterTheBrainstormAbstains(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	story := put(t, dir, "x.story.md", storyText("a", "2026-11-29", ""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestStoryTouchedByAnotherKeyIsMovement(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "", ""))
	commitOn(t, dir, "2026-11-01")
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	put(t, dir, "x.story.md", storyText("b", "2026-11-29", ""))
	commitAll(t, dir)
	wantReasons(t, reasons(t, story))
}

func TestLineEndConversionIsNotMovement(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "", "line\n"))
	commitOn(t, dir, "2026-11-01")
	put(t, dir, "x.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	crlf := strings.ReplaceAll(storyText("a", "2026-11-29", "line\n"), "\n", "\r\n")
	put(t, dir, "x.story.md", crlf)
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestStoryInASubdirectoryOfTheRepository(t *testing.T) {
	dir := repoDir(t)
	sub := filepath.Join(dir, "features", "f")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	story := put(t, sub, "f.story.md", storyText("a", "", ""))
	commitOn(t, dir, "2026-11-01")
	put(t, sub, "f.brainstorm.md", brainstormText(""))
	commitAll(t, dir)
	put(t, sub, "f.story.md", storyText("a", "2026-11-29", ""))
	wantReasons(t, reasons(t, story), StoryUnchanged)
}

func TestTheGateNeverReadsTheBrainstormFrontmatterNorItsMarkers(t *testing.T) {
	dir := repoDir(t)
	story := put(t, dir, "x.story.md", storyText("a", "", ""))
	commitOn(t, dir, "2026-11-01")
	put(t, dir, "x.brainstorm.md", "---\ninfix: B\nlastUpdate: '2030-01-01'\n---\n# B\n**Date :** 2031-01-01\n")
	commitAll(t, dir)
	put(t, dir, "x.story.md", storyText("a", "2026-11-29", "carried\n"))
	wantReasons(t, reasons(t, story))
}
