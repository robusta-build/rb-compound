package bulker

import (
	"reflect"
	"testing"
)

func TestSplitLinesKeepsEveryOffsetAndEndingAndTreatsALoneCRAsAnEnding(t *testing.T) {
	text := "a\r\nb\rc\n\nd"
	got := splitLines(text)
	want := []textLine{
		{"a", "\r\n", 0, 3, 1},
		{"b", "\r", 3, 5, 2},
		{"c", "\n", 5, 7, 3},
		{"", "\n", 7, 8, 4},
		{"d", "", 8, 9, 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got := splitLines(""); len(got) != 1 || got[0].number != 1 || got[0].end != 0 {
		t.Errorf("empty text is one empty line: %+v", got)
	}
	if got := splitLines("x\n"); len(got) != 1 {
		t.Errorf("a final ending opens no line: %+v", got)
	}
}

func TestDetectEolCountsAndFavoursLFOnATie(t *testing.T) {
	cases := map[string]string{"": "\n", "a\n": "\n", "a\r\nb\r\n": "\r\n", "a\r\nb\n": "\n", "a\r\nb\r\nc\n": "\r\n", "a\rb": "\n"}
	for text, want := range cases {
		if got := detectEol(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}

func TestApplySplicesEditsRightToLeftAndRefusesAnOverlap(t *testing.T) {
	got := applySplices("0123456789", []splice{{6, 8, "XYZ"}, {1, 2, ""}, {9, 9, "!"}})
	if got != "02345XYZ8!9" {
		t.Errorf("got %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Error("an overlap is a programming error")
		}
	}()
	applySplices("0123456789", []splice{{1, 5, "a"}, {4, 6, "b"}})
}

func TestTrimAndSpaceFollowTheJavaScriptSpaceSet(t *testing.T) {
	for _, s := range []string{"\xEF\xBB\xBF x \xEF\xBB\xBF", "\xC2\xA0x\xE2\x80\x83", "\xE3\x80\x80x\xE2\x80\xA8"} {
		if got := trimJS(s); got != "x" {
			t.Errorf("%q: %q", s, got)
		}
	}
	if trimJS("\x00x\x00") != "\x00x\x00" {
		t.Error("NUL is no space")
	}
	if !isBlank("\xEF\xBB\xBF - \xC2\xA0") || !isBlank("") || !isBlank("-") || isBlank("- x") {
		t.Error("blank, or an empty bullet")
	}
}

func TestLastUpdateOfABulkIsReadWithTheJavaScriptMultilineAnchors(t *testing.T) {
	cases := map[string]string{
		"# Epic ABCDE\n\n**Last update:** 2026-08-08\n**Epic:** x\n": "2026-08-08",
		"**Last update:**   2026-08-08  \r\n":                        "2026-08-08",
		"x\r**Last update:** 2026-08-08\r":                           "2026-08-08",
		"**Last update:** \n**Epic:** x\n":                           "",
		"**Last update:** a b\n":                                     "",
		"no stamp\n":                                                 "",
	}
	for text, want := range cases {
		if got := lastUpdateOf(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

func TestTheBoldInfixMarkerIsFoundOnAnyLineOfTheText(t *testing.T) {
	cases := map[string]string{
		"# T\n\n**Infix:** ABCDE\n":            "ABCDE",
		"**Infix :** ABCDEFGHIJKLMNO  \r\nx":   "ABCDEFGHIJKLMNO",
		"\xEF\xBB\xBF# T\n**Infix:** ABCDE":    "ABCDE",
		"**Infix:** ABCD\n":                    "",
		"**Infix:** ABCDEFGHIJKLMNOP\n":        "ABCDEFGHIJKLMNOP",
		"**Infix:** AGENT_LEVELS\n":            "AGENT_LEVELS",
		"**Infix:** ABCDEFGHIJKLMNOPQRS\n":     "",
		"**Infix:** A_B_C\n":                   "",
		"**Infix:** AGENT__LEVELS\n":           "",
		"**Infix:** abcde\n":                   "",
		"**Infix:** ABCDE trailing\n":          "",
		"  **Infix:** ABCDE\n":                 "",
		"a\r**Infix:** ABCDE\r":                "ABCDE",
		"**Infix:**\n\nABCDE\n":                "ABCDE",
		"**Infix:** ABCDE\n**Infix:** FGHIJ\n": "ABCDE",
	}
	for text, want := range cases {
		if got := boldInfixOf(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
