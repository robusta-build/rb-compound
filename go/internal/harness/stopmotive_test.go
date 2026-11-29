package harness

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	motiveLine     = regexp.MustCompile(`(?m)^(\d+)\. (.+?) — (.+)$`)
	numberedPrefix = regexp.MustCompile(`(?m)^\d+\..*$`)
)

type motiveEntry struct {
	number int
	label  string
}

func extractMotives(text string) ([]motiveEntry, []string) {
	var failures []string
	for _, line := range numberedPrefix.FindAllString(text, -1) {
		if !motiveLine.MatchString(line) {
			failures = append(failures, fmt.Sprintf("numbered line is not a motive: %q", line))
		}
	}
	var entries []motiveEntry
	for _, m := range motiveLine.FindAllStringSubmatch(text, -1) {
		n, _ := strconv.Atoi(m[1])
		entries = append(entries, motiveEntry{n, m[2]})
	}
	return entries, failures
}

func compareToConstants(text string) []string {
	entries, failures := extractMotives(text)
	inFile := map[int]int{}
	for _, e := range entries {
		inFile[e.number]++
	}
	for n := -1; n <= 100; n++ {
		count, valid := inFile[n], IsValid(StopMotive(n))
		if valid && count == 0 {
			failures = append(failures, fmt.Sprintf("motive %d: accepted by IsValid, absent from the file", n))
		}
		if !valid && count > 0 {
			failures = append(failures, fmt.Sprintf("motive %d: in the file, refused by IsValid", n))
		}
		if count > 1 {
			failures = append(failures, fmt.Sprintf("motive %d: appears %d times in the file", n, count))
		}
	}
	return failures
}

func mustContain(t *testing.T, failures []string, want string) {
	t.Helper()
	for _, f := range failures {
		if strings.Contains(f, want) {
			return
		}
	}
	t.Fatalf("no failure mentions %q, got %q", want, failures)
}

func seven(t *testing.T, skip int, extra string) string {
	t.Helper()
	var b strings.Builder
	for n := 1; n <= 7; n++ {
		if n != skip {
			fmt.Fprintf(&b, "%d. Label %d — example %d\n", n, n, n)
		}
	}
	return b.String() + extra
}

func TestStopListFileMatchesConstants(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	list, err := os.ReadFile(filepath.Join(root, "skills", "boss-method", "references", "stop-list.md"))
	if err != nil {
		t.Fatal(err)
	}
	if failures := compareToConstants(string(list)); len(failures) > 0 {
		t.Fatal(strings.Join(failures, "\n"))
	}
	skill, err := os.ReadFile(filepath.Join(root, "skills", "boss-method", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	lowerSkill := strings.ToLower(string(skill))
	if !strings.Contains(lowerSkill, "references/stop-list.md") {
		t.Error("SKILL.md does not cite references/stop-list.md")
	}
	entries, _ := extractMotives(string(list))
	for _, e := range entries {
		if strings.Contains(lowerSkill, strings.ToLower(e.label)) {
			t.Errorf("SKILL.md carries the label of motive %d: %q", e.number, e.label)
		}
	}
}

func TestCompareAcceptsSevenMotives(t *testing.T) {
	if failures := compareToConstants(seven(t, 0, "")); len(failures) > 0 {
		t.Fatal(failures)
	}
}

func TestCompareFailsOnRemovedMotive(t *testing.T) {
	mustContain(t, compareToConstants(seven(t, 3, "")), "motive 3")
}

func TestCompareFailsOnAddedMotive(t *testing.T) {
	mustContain(t, compareToConstants(seven(t, 0, "8. Extra — example\n")), "motive 8")
}

func TestCompareFailsOnRenumberedMotive(t *testing.T) {
	text := strings.Replace(seven(t, 0, ""), "7. Label 7", "8. Label 7", 1)
	failures := compareToConstants(text)
	mustContain(t, failures, "motive 7")
	mustContain(t, failures, "motive 8")
}

func TestCompareFailsOnDuplicatedNumber(t *testing.T) {
	mustContain(t, compareToConstants(seven(t, 0, "4. Again — example\n")), "motive 4")
}

func TestCompareFailsOnLineWithoutExample(t *testing.T) {
	mustContain(t, compareToConstants(seven(t, 0, "5. No example here\n")), "No example here")
}

func TestSkillLabelMatchIsCaseInsensitive(t *testing.T) {
	entries, _ := extractMotives(seven(t, 0, ""))
	skill := strings.ToLower("see LABEL 2 here")
	found := false
	for _, e := range entries {
		found = found || strings.Contains(skill, strings.ToLower(e.label))
	}
	if !found {
		t.Fatal("case-insensitive label not found")
	}
}

func TestIsValid(t *testing.T) {
	for n := -1; n <= 100; n++ {
		want := n >= 1 && n <= 7
		if got := IsValid(StopMotive(n)); got != want {
			t.Errorf("IsValid(%d) = %v, want %v", n, got, want)
		}
	}
}

func TestParseAcceptsOneDigitFromOneToSeven(t *testing.T) {
	for n := 1; n <= 7; n++ {
		got, err := Parse(strconv.Itoa(n))
		if err != nil || got != StopMotive(n) {
			t.Errorf("Parse(%d) = %v, %v", n, got, err)
		}
	}
}

func TestParseRefusesEverythingElse(t *testing.T) {
	for _, text := range []string{"", "0", "8", "12", "+3", "-3", " 3", "3 ", "3\n", "three", "٣", "3.0", "03"} {
		got, err := Parse(text)
		if !errors.Is(err, ErrInvalidMotive) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidMotive", text, err)
			continue
		}
		if got != 0 {
			t.Errorf("Parse(%q) = %v on refusal", text, got)
		}
		if !strings.Contains(err.Error(), strconv.Quote(text)) {
			t.Errorf("Parse(%q) error %q does not quote the text", text, err)
		}
	}
}
