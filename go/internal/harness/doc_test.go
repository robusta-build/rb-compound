package harness

import (
	"os/exec"
	"strings"
	"testing"
)

const storyFr = "# Story : S\n\n## Story\n\nx\n\n## Contexte & objectif\n\nLa section `## Boundaries` reste de la prose.\n\n## Acceptance Criteria\n\n- AC-X-1 : a\n- AC-X-2 : b\n\n## Boundaries\n\nb\n"

func docReasons(fs []DocFailure) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Reason)
	}
	return strings.Join(out, "|")
}

func TestCheckDocPassesWholeStoryInBothLanguages(t *testing.T) {
	dir := repoDir(t)
	p := put(t, dir, "x.story.md", storyFr)
	en := put(t, dir, "y.story.md", strings.Replace(storyFr, "Contexte & objectif", "Context & goal", 1))
	for _, path := range []string{p, en} {
		if got, err := CheckDoc(path, nil); err != nil || len(got) != 0 {
			t.Fatalf("%s: %v %v", path, got, err)
		}
	}
}

func TestCheckDocQuotedTitleIsNotATitle(t *testing.T) {
	dir := repoDir(t)
	text := "# Story : S\n\n## Story\n\nx\n\n## Contexte & objectif\n\nLa section `## Acceptance Criteria` et `## Boundaries` reste de la prose.\n"
	got, _ := CheckDoc(put(t, dir, "x.story.md", text), nil)
	if r := docReasons(got); r != "missing section Acceptance Criteria|missing section Boundaries" {
		t.Fatalf("got %q", r)
	}
}

func TestCheckDocIgnoresTitlesInFencedBlock(t *testing.T) {
	dir := repoDir(t)
	text := strings.Replace(storyFr, "## Boundaries\n\nb\n", "```\n## Boundaries\n```\n", 1)
	got, _ := CheckDoc(put(t, dir, "x.story.md", text), nil)
	if docReasons(got) != "missing section Boundaries" {
		t.Fatalf("got %q", docReasons(got))
	}
}

func TestCheckDocDesignSections(t *testing.T) {
	dir := repoDir(t)
	got, _ := CheckDoc(put(t, dir, "x.design.md", "# Design: x\n\n## Goal\n\ng\n"), nil)
	if r := docReasons(got); r != "missing section Boundaries|missing section Requirements|missing section Acceptance Criteria" {
		t.Fatalf("got %q", r)
	}
}

func TestCheckDocLostACAgainstHead(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, "x.story.md", storyFr)
	commitAll(t, dir)
	p := put(t, dir, "x.story.md", strings.Replace(storyFr, "- AC-X-2 : b\n", "", 1))

	got, _ := CheckDoc(p, nil)
	if docReasons(got) != "lost AC-X-2" {
		t.Fatalf("got %q", docReasons(got))
	}
	if got, _ = CheckDoc(p, []string{"AC-X-2"}); len(got) != 0 {
		t.Fatalf("dropped AC still fails: %v", got)
	}
}

func TestCheckDocNewDocumentHasOnlySectionCheck(t *testing.T) {
	dir := repoDir(t)
	put(t, dir, "other.txt", "o")
	commitAll(t, dir)
	if got, _ := CheckDoc(put(t, dir, "x.story.md", storyFr), nil); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestCheckDocRejectsOtherKinds(t *testing.T) {
	dir := repoDir(t)
	if _, err := CheckDoc(put(t, dir, "x.epic.md", "x"), nil); err == nil {
		t.Fatal("epic accepted")
	}
	if _, err := CheckDoc(dir+"/missing.story.md", nil); err == nil {
		t.Fatal("missing file accepted")
	}
}

// Real case: the story truncated by 60359bf, then restored by 07b70d9 with AC-8 and AC-9 merged into AC-6.
func TestCheckDocDropBatchesCase(t *testing.T) {
	const story = "features/agent-iteration/drop-batches/drop-batches.story.md"
	for _, rev := range []string{"60359bf", "60359bf^", "07b70d9"} {
		if exec.Command("git", "cat-file", "-e", rev+":"+story).Run() != nil {
			t.Skip("history not available: " + rev)
		}
	}
	dir := repoDir(t)
	show := func(rev string) string {
		out, err := exec.Command("git", "show", rev+":"+story).Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	put(t, dir, "d.story.md", show("60359bf^"))
	commitAll(t, dir)

	truncated, _ := CheckDoc(put(t, dir, "d.story.md", show("60359bf")), nil)
	if len(truncated) == 0 {
		t.Fatal("truncated story passes")
	}
	restored := put(t, dir, "d.story.md", show("07b70d9"))
	if got, _ := CheckDoc(restored, nil); len(got) == 0 {
		t.Fatal("undeclared loss passes")
	}
	if got, _ := CheckDoc(restored, []string{"AC-DROPBATCHES-8", "AC-DROPBATCHES-9"}); len(got) != 0 {
		t.Fatalf("declared drop fails: %v", got)
	}
}
