package infix_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/infix"
)

func TestValidAcceptsTheRuleOnly(t *testing.T) {
	cases := map[string]bool{
		"REGPROVISION":         true,
		"ABCDE":                true,
		"AGENT_LEVELS":         true,
		"A_B_C_D_EFGHI":        true,
		"ABCDEFGHIJKLMNOPQ":    true,
		"ABCDEFGH_IJKLMNOP":    true,
		"ABCDEFGHIJKLMNOPQR":   true,
		"ABCDEFGHIJKLMNOPQRS":  false,
		"ABCDEFGHIJKLM_NOPQRS": false,
		"ABCD":                 false,
		"A_B_C_D":              false,
		"A_B_C":                false,
		"_AGENTLEVELS":         false,
		"AGENTLEVELS_":         false,
		"AGENT__LEVELS":        false,
		"agent_levels":         false,
		"AGENT-LEVELS":         false,
		"AGENT1LEVELS":         false,
		"":                     false,
	}
	for in, want := range cases {
		if got := infix.Valid(in); got != want {
			t.Errorf("Valid(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestEighteenCharactersCountUnderscores(t *testing.T) {
	for _, in := range []string{"ABCDEFGHIJKLMNOP", "ABCDEFGH_IJKLMNOP", "ABCDEFGHIJKLMNOPQ", "ABCDEFGH_IJKLMNOPQ"} {
		want := len(in) <= 18
		if got := infix.Valid(in); got != want {
			t.Errorf("Valid(%q) = %v", in, got)
		}
	}
	if !infix.Valid("ABCDEFGH_I_JKLMNOP") || infix.Valid("ABCDEFGH_I_JKLMNOPQ") {
		t.Error("18-character ceiling")
	}
}

func TestValidSlugIsTheLowercaseSideWithoutDigit(t *testing.T) {
	cases := map[string]bool{
		"skyscraper-watch":       true,
		"abcde":                  true,
		"agent-iteration-2":      false,
		"a-b-c":                  false,
		"abcdefghijklmnopqrs":    false,
		"abcdefghijklmnopqr":     true,
		"-agent-levels":          false,
		"agent-levels-":          false,
		"agent--levels":          false,
		"Agent-levels":           false,
		"agent_levels":           false,
		"remove-boundaries-gate": false,
	}
	for in, want := range cases {
		if got := infix.ValidSlug(in); got != want {
			t.Errorf("ValidSlug(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestSlugAndInfixDeriveEachOtherBothWays(t *testing.T) {
	if got, ok := infix.FromSlug("skyscraper-watch"); !ok || got != "SKYSCRAPER_WATCH" {
		t.Errorf("FromSlug = %q %v", got, ok)
	}
	if got, ok := infix.ToSlug("SKYSCRAPER_WATCH"); !ok || got != "skyscraper-watch" {
		t.Errorf("ToSlug = %q %v", got, ok)
	}
	for _, slug := range []string{"abcde", "agent-levels", "a-b-c-d-efghi", "abcdefgh-ijklmnop"} {
		i, ok := infix.FromSlug(slug)
		back, ok2 := infix.ToSlug(i)
		if !ok || !ok2 || back != slug {
			t.Errorf("round trip %q -> %q -> %q", slug, i, back)
		}
	}
	for _, slug := range []string{"agent-iteration-2", "a-b-c", "abcdefghijklmnopqrs", "Agent-levels"} {
		if got, ok := infix.FromSlug(slug); ok || got != "" {
			t.Errorf("FromSlug(%q) = %q %v", slug, got, ok)
		}
	}
	for _, in := range []string{"ABCD", "A_B_C", "agent_levels", "ABCDEFGHIJKLMNOPQRS"} {
		if got, ok := infix.ToSlug(in); ok || got != "" {
			t.Errorf("ToSlug(%q) = %q %v", in, got, ok)
		}
	}
}

func TestEveryLegacyInfixIsValid(t *testing.T) {
	for n := 5; n <= 15; n++ {
		if s := strings.Repeat("A", n); !infix.Valid(s) {
			t.Errorf("legacy %q", s)
		}
	}
}

func TestShapeIsStructureWithoutCountsAndLooseContainsIt(t *testing.T) {
	shape := regexp.MustCompile(`^` + infix.Shape + `$`)
	loose := regexp.MustCompile(`^` + infix.Loose + `$`)
	for _, s := range []string{"ABCD", "A_B", "AGENT_LEVELS", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"} {
		if !shape.MatchString(s) || !loose.MatchString(s) {
			t.Errorf("%q", s)
		}
	}
	for _, s := range []string{"_A", "A_", "A__B", "a_b", "A1"} {
		if shape.MatchString(s) {
			t.Errorf("shape accepts %q", s)
		}
	}
	for _, s := range []string{"AGENT1", "agent_Levels2", "ABCD9_X"} {
		if !loose.MatchString(s) {
			t.Errorf("loose refuses %q", s)
		}
	}
	for _, s := range []string{"A-B", "_A", "A__B"} {
		if loose.MatchString(s) {
			t.Errorf("loose accepts %q", s)
		}
	}
}

func TestRuleStatesTheCountsWithoutFifteen(t *testing.T) {
	want := "at least 5 letters, at most 18 characters, uppercase letters, an underscore only between two words"
	if infix.Rule != want || strings.Contains(infix.Rule, "15") {
		t.Errorf("%q", infix.Rule)
	}
}
