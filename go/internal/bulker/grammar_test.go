package bulker

import "testing"

func TestHeadLineKeepsTheSeparatorAndTheTextVerbatim(t *testing.T) {
	cases := []struct{ line, label, sep, text string }{
		{"- Gap-ABCDE-1: x", "Gap-ABCDE-1", ":", " x"},
		{"- OQ-ABCDEFGHIJKLMNO-12 : y ", "OQ-ABCDEFGHIJKLMNO-12", " :", " y "},
		{"- Open Question 3 : z", "Open Question 3", " :", " z"},
		{"- Gap 10:", "Gap 10", ":", ""},
		{"- OQ-AGENT_LEVELS-2: x", "OQ-AGENT_LEVELS-2", ":", " x"},
		{"- Gap-ABCDEFGHI_JKLMNOPQ-3: x", "Gap-ABCDEFGHI_JKLMNOPQ-3", ":", " x"},
	}
	for _, c := range cases {
		got := parseHeadLine(c.line)
		if got == nil || got.label != c.label || got.sep != c.sep || got.text != c.text {
			t.Errorf("%q: %+v", c.line, got)
		}
	}
	for _, line := range []string{
		"- OQ-abcde-1: x", "- Gap-ABCD-1: x", "- Gap-ABCDEFGHIJKLMNOPQRS-1: x", "- OQ-A_B_C-1: x", "- OQ-AGENT__LEVELS-1: x", "- OQ-_AGENTLEVELS-1: x", "- OQ-AGENTLEVELS_-1: x", "Gap-ABCDE-1: x", "- Gap-ABCDE-0: x",
		"- Gap-ABCDE-1 x", "-  Gap-ABCDE-1: x", "- Open Question: x", "- Gap-ABCDE-1: x\xE2\x80\xA8y", "",
	} {
		if got := parseHeadLine(line); got != nil {
			t.Errorf("%q is no head: %+v", line, got)
		}
	}
}

func TestFieldLineReadsTheSixLabelsOnly(t *testing.T) {
	for _, label := range []string{"Proposition", "Rationale", "Answer", "Route", "Rloq", "Note"} {
		for _, sep := range []string{":", " :"} {
			got := parseFieldLine("- " + label + sep + " v")
			if got == nil || got.label != label || got.sep != sep || got.text != " v" {
				t.Errorf("%s%s: %+v", label, sep, got)
			}
		}
	}
	for _, line := range []string{"- Answers: x", "- answer: x", "- Proposition x", "Answer:", "- Surprise: x"} {
		if got := parseFieldLine(line); got != nil {
			t.Errorf("%q is no field: %+v", line, got)
		}
	}
}

func TestUnknownFieldLineCatchesTheShapesTheGrammarDoesNotModel(t *testing.T) {
	cases := []struct{ line, label, sep string }{
		{"- Surprise: x", "Surprise", ":"},
		{"- Foo bar : z", "Foo bar", " :"},
		{"- Foo  : z", "Foo ", " :"},
		{"- A1: z", "A1", ":"},
	}
	for _, c := range cases {
		got := parseUnknownFieldLine(c.line)
		if got == nil || got.label != c.label || got.sep != c.sep {
			t.Errorf("%q: %+v", c.line, got)
		}
	}
	long := "- Aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa: x"
	for _, line := range []string{long, "- 1abc: x", "- Gap-ABCDE-x: x", "plain text: x", "- no colon here"} {
		if got := parseUnknownFieldLine(line); got != nil {
			t.Errorf("%q: %+v", line, got)
		}
	}
}

func TestKeyIsTheWholeLabelOrNothing(t *testing.T) {
	k := parseKey("Gap-BULKER-12")
	if k == nil || k.text != "Gap-BULKER-12" || k.infix != "BULKER" {
		t.Errorf("%+v", k)
	}
	if k := parseKey("OQ-BULKER-1"); k == nil || k.text != "OQ-BULKER-1" {
		t.Errorf("%+v", k)
	}
	for _, label := range []string{"Gap 1", "Open Question 1", "Gap-BULKER-0", "OQ-BULKER-1x", ""} {
		if parseKey(label) != nil {
			t.Errorf("%q has no key", label)
		}
	}
	if entryTypeOf("Gap 1") != "gap" || entryTypeOf("Open Question 1") != "oq" || entryTypeOf("OQ-ABCDE-1") != "oq" {
		t.Error("entry type")
	}
}

func TestRenderLineGivesTheSourceFormBack(t *testing.T) {
	l := &labelledLine{label: "Answer", sep: " :", text: " oui", continuations: []string{"deux", "  trois"}}
	if got := renderLine(l, "\r\n"); got != "- Answer : oui\r\ndeux\r\n  trois" {
		t.Errorf("%q", got)
	}
}
