package harness

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const keyed = "- D3 — atw Gap-X-1 — x.story.md — decided: use a map. Why: simple. Cost-if-wrong: reversible-in-story. Confidence: high."

func line(n, origin, file, decided, why, cost, conf string) string {
	return "- D" + n + " — " + origin + " — " + file + " — decided: " + decided + ". Why: " + why +
		". Cost-if-wrong: " + cost + ". Confidence: " + conf + "."
}

func problems(t *testing.T, text string) []Problem {
	t.Helper()
	return ReadRegister(text).Problems
}

func TestReadsKeyedLine(t *testing.T) {
	reg := ReadRegister("# Register\n\n" + keyed + "\n")
	if len(reg.Problems) != 0 || len(reg.Rulings) != 1 {
		t.Fatalf("got %+v", reg)
	}
	r := reg.Rulings[0]
	want := Ruling{Line: 3, Number: 3, Origin: "atw", Key: "Gap-X-1", File: "x.story.md",
		Decided: "use a map", Why: "simple", Cost: ReversibleInStory, Confidence: High}
	if r != want {
		t.Fatalf("got %+v want %+v", r, want)
	}
}

func TestReadsKeylessAndUserLines(t *testing.T) {
	text := line("1", "atw", "e.epic.md", "branch", "x", "reversible-in-epic", "low") + "\n" +
		line("2", "user OQ-A-1", "a.md", "other", "y", "reversible-in-story", "medium") + "\n"
	reg := ReadRegister(text)
	if len(reg.Problems) != 0 || len(reg.Rulings) != 2 {
		t.Fatalf("got %+v", reg)
	}
	if reg.Rulings[0].Key != "" || reg.Rulings[0].Origin != "atw" || reg.Rulings[0].Cost != ReversibleInEpic || reg.Rulings[0].Confidence != Low {
		t.Fatalf("got %+v", reg.Rulings[0])
	}
	if reg.Rulings[1].Origin != "user" || reg.Rulings[1].Key != "OQ-A-1" {
		t.Fatalf("got %+v", reg.Rulings[1])
	}
}

func TestWhyHoldingSeparatorsReadsUnshifted(t *testing.T) {
	why := "a — b. Cost-if-wrong: reversible-in-story and Confidence: low stay text"
	reg := ReadRegister(line("1", "atw K-1", "f.md", "x", why, "touches-outside", "high"))
	if len(reg.Problems) != 0 || len(reg.Rulings) != 1 {
		t.Fatalf("got %+v", reg)
	}
	if reg.Rulings[0].Why != why || reg.Rulings[0].Cost != TouchesOutside || reg.Rulings[0].Confidence != High {
		t.Fatalf("got %+v", reg.Rulings[0])
	}
}

func TestDecidedHoldingDashAndPeriodsReadsUnshifted(t *testing.T) {
	decided := "keep v1.2 — not v2. see a.b"
	reg := ReadRegister(line("1", "atw", "f.md", decided, "r", "reversible-in-story", "high"))
	if len(reg.Rulings) != 1 || reg.Rulings[0].Decided != decided || reg.Rulings[0].Why != "r" {
		t.Fatalf("got %+v", reg)
	}
}

func TestMalformedLines(t *testing.T) {
	cases := map[string]string{
		"empty why":          line("1", "atw", "f.md", "x", " ", "reversible-in-story", "high"),
		"empty decided":      line("1", "atw", "f.md", " ", "y", "reversible-in-story", "high"),
		"free-text cost":     line("1", "atw", "f.md", "x", "y", "cheap", "high"),
		"unknown confidence": line("1", "atw", "f.md", "x", "y", "reversible-in-story", "certain"),
		"missing confidence": "- D1 — atw — f.md — decided: x. Why: y. Cost-if-wrong: reversible-in-story.",
		"bad origin":         line("1", "boss", "f.md", "x", "y", "reversible-in-story", "high"),
		"trailing text":      line("1", "atw", "f.md", "x", "y", "reversible-in-story", "high") + " more",
	}
	for name, text := range cases {
		reg := ReadRegister("intro\n" + text)
		if len(reg.Rulings) != 0 || len(reg.Problems) != 1 || reg.Problems[0] != (Problem{Line: 2, Reason: Malformed}) {
			t.Errorf("%s: got %+v", name, reg)
		}
	}
}

func TestTouchesOutsideIsARulingWithoutProblem(t *testing.T) {
	reg := ReadRegister(line("1", "atw", "f.md", "x", "y", "touches-outside", "high"))
	if len(reg.Problems) != 0 || len(reg.Rulings) != 1 || reg.Rulings[0].Cost != TouchesOutside {
		t.Fatalf("got %+v", reg)
	}
}

func TestLegacyRegisterYieldsNothing(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("testdata", "legacy-register.md"))
	if err != nil {
		t.Fatal(err)
	}
	reg := ReadRegister(string(text))
	if len(reg.Rulings) != 0 || len(reg.Problems) != 0 {
		t.Fatalf("got %+v", reg)
	}
}

func TestEmptyTextYieldsEmptyRegister(t *testing.T) {
	reg := ReadRegister("")
	if len(reg.Rulings) != 0 || len(reg.Problems) != 0 {
		t.Fatalf("got %+v", reg)
	}
}

func TestNewLineReusingLegacyNumberIsDuplicate(t *testing.T) {
	text := "- D2 — legacy. Cost if wrong: none.\n" + line("2", "atw", "f.md", "x", "y", "reversible-in-story", "high")
	got := problems(t, text)
	if len(got) != 1 || got[0] != (Problem{Line: 2, Reason: DuplicateNumber, Other: 1}) {
		t.Fatalf("got %+v", got)
	}
}

func TestTwoLegacyLinesOfSameNumberAreNotReported(t *testing.T) {
	if got := problems(t, "- D2 — a. Cost if wrong: x.\n- D2 — b. Cost if wrong: y.\n"); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestGapInNumberingIsNotAProblem(t *testing.T) {
	text := line("1", "atw", "f.md", "a", "b", "reversible-in-story", "high") + "\n" +
		line("2", "atw", "f.md", "a", "b", "reversible-in-story", "high") + "\n" +
		line("4", "atw", "f.md", "a", "b", "reversible-in-story", "high") + "\n"
	reg := ReadRegister(text)
	if len(reg.Problems) != 0 || len(reg.Rulings) != 3 {
		t.Fatalf("got %+v", reg)
	}
}

func TestDuplicateKeyForAtwLinesOfSameKeyAndFile(t *testing.T) {
	a := line("1", "atw K-1", "f.md", "a", "b", "reversible-in-story", "high")
	b := line("2", "atw K-1", "f.md", "c", "d", "reversible-in-story", "high")
	got := problems(t, a+"\n"+b+"\n")
	if len(got) != 1 || got[0] != (Problem{Line: 2, Reason: DuplicateKey, Other: 1}) {
		t.Fatalf("got %+v", got)
	}
}

func TestUserKeylessAndOtherFileNeverDuplicateKey(t *testing.T) {
	text := line("1", "atw K-1", "f.md", "a", "b", "reversible-in-story", "high") + "\n" +
		line("2", "user K-1", "f.md", "a", "b", "reversible-in-story", "high") + "\n" +
		line("3", "atw K-1", "g.md", "a", "b", "reversible-in-story", "high") + "\n" +
		line("4", "atw", "f.md", "a", "b", "reversible-in-story", "high") + "\n" +
		line("5", "atw", "f.md", "a", "b", "reversible-in-story", "high") + "\n"
	if got := problems(t, text); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestCarriageReturnsAndTrailingSpacesAreStripped(t *testing.T) {
	reg := ReadRegister(keyed + "  \r\n" + strings.Replace(strings.Replace(keyed, "D3", "D4", 1), "Gap-X-1", "Gap-X-2", 1) + "\r\n")
	if len(reg.Problems) != 0 {
		t.Fatalf("got %+v", reg.Problems)
	}
	if len(reg.Rulings) != 2 {
		t.Fatalf("got %+v", reg.Rulings)
	}
}

func TestRulingsKeepFileOrderAndLineNumbers(t *testing.T) {
	text := "x\n" + line("9", "atw", "f.md", "a", "b", "reversible-in-story", "high") + "\nx\n" +
		line("5", "atw", "f.md", "a", "b", "reversible-in-epic", "high")
	reg := ReadRegister(text)
	if len(reg.Rulings) != 2 || reg.Rulings[0].Line != 2 || reg.Rulings[1].Line != 4 || reg.Rulings[1].Number != 5 {
		t.Fatalf("got %+v", reg.Rulings)
	}
}

var (
	templateLine = regexp.MustCompile(`(?m)^- D<n> — .*$`)
	levelLine    = regexp.MustCompile("(?m)^- `([a-z-]+)` — ")
)

func readBossSection(t *testing.T, title string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "..", "..", "agents", "boss.md"))
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(text), "\n## "+title+"\n")
	if start < 0 {
		t.Fatalf("agents/boss.md has no section %q", title)
	}
	rest := string(text)[start+1:]
	if end := strings.Index(rest[3:], "\n## "); end >= 0 {
		rest = rest[:end+3]
	}
	return rest
}

// TestReferenceTemplateReadsAsRulings fills the template line of the section once keyed and once keyless.
func TestReferenceTemplateReadsAsRulings(t *testing.T) {
	ref := readBossSection(t, "Decision register")
	template := templateLine.FindString(ref)
	if template == "" {
		t.Fatal("no template line in the reference")
	}
	fill := func(n, origin string) string {
		return strings.NewReplacer("<n>", n, "<origin>", origin, "<file>", "demo.story.md", "<text>", "x",
			"<cost>", string(ReversibleInStory), "<confidence>", string(High)).Replace(template)
	}
	reg := ReadRegister(fill("1", "atw OQ-DEMO-1") + "\n" + fill("2", "atw") + "\n")
	if len(reg.Problems) != 0 {
		t.Fatalf("problems: %+v", reg.Problems)
	}
	if len(reg.Rulings) != 2 || reg.Rulings[0].Key == "" || reg.Rulings[1].Key != "" {
		t.Fatalf("want one keyed and one keyless ruling, got %+v", reg.Rulings)
	}
}

func TestReferenceLevelsMatchCostConstants(t *testing.T) {
	ref := readBossSection(t, "Decision register")
	got := map[string]bool{}
	for _, m := range levelLine.FindAllStringSubmatch(ref, -1) {
		got[m[1]] = true
	}
	want := map[string]bool{string(ReversibleInStory): true, string(ReversibleInEpic): true, string(TouchesOutside): true}
	if len(got) != len(want) {
		t.Fatalf("levels in the reference %v, constants %v", got, want)
	}
	for level := range want {
		if !got[level] {
			t.Errorf("level %q absent from the reference", level)
		}
	}
	for _, c := range []Confidence{High, Medium, Low} {
		if !strings.Contains(ref, "`"+string(c)+"`") {
			t.Errorf("confidence %q absent from the reference", c)
		}
	}
}
