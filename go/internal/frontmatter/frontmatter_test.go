package frontmatter

import (
	"reflect"
	"strings"
	"testing"
)

func mustParse(t *testing.T, text string) (Document, []Repair) {
	t.Helper()
	doc, repairs, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return doc, repairs
}

func mustFail(t *testing.T, text string, line int, reason Reason) {
	t.Helper()
	doc, repairs, err := Parse(text)
	le, ok := err.(*LineError)
	if !ok {
		t.Fatalf("Parse(%q): err %v, want *LineError", text, err)
	}
	if le.Line != line || le.Reason != reason {
		t.Errorf("Parse(%q): line %d %s, want line %d %s", text, le.Line, le.Reason, line, reason)
	}
	if len(repairs) != 0 || len(doc.Meta) != 0 {
		t.Errorf("failed read returned repairs %v meta %v", repairs, doc.Meta)
	}
}

func values(m Meta) map[string]string {
	out := map[string]string{}
	for _, e := range m {
		out[e.Key] = e.Value
	}
	return out
}

func TestKeysAreTheFifteenInWritingOrder(t *testing.T) {
	want := []string{"lastUpdate", "feature", "epic", "infix", "status", "statusDate", "commit", "branch", "reintegration", "version", "module", "dependsOn", "owner", "grain", "sources"}
	if !reflect.DeepEqual(Keys(), want) {
		t.Errorf("got %v", Keys())
	}
}

func TestParseReadsScalarsAsTextAndBodyUnchanged(t *testing.T) {
	body := "# Title\r\n\xff raw bytes\n---\nmore"
	doc, repairs := mustParse(t, "---\nlastUpdate: 2026-11-28\ncommit: 1e10234\nbranch: no\nfeature: null\nstatus: 'LANDED'\nfoo:  \"x\"\n---\n"+body)
	got := values(doc.Meta)
	want := map[string]string{"lastUpdate": "2026-11-28", "commit": "1e10234", "branch": "no", "feature": "null", "status": "LANDED", "foo": "x"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if doc.Body != body {
		t.Errorf("body %q", doc.Body)
	}
	if len(repairs) != 0 {
		t.Errorf("repairs %v", repairs)
	}
	if doc.Meta[0].Key != "lastUpdate" || doc.Meta[5].Key != "foo" {
		t.Errorf("read order lost: %v", doc.Meta)
	}
	if doc.Meta[5].Raw != `foo:  "x"` || doc.Meta[0].Raw != "" {
		t.Errorf("raw: %q / %q", doc.Meta[5].Raw, doc.Meta[0].Raw)
	}
}

func TestParseWithoutFrontmatter(t *testing.T) {
	for _, text := range []string{"# Title\nbody\n", "", "--- \nx\n", "\n---\na: b\n---\n"} {
		doc, repairs := mustParse(t, text)
		if len(doc.Meta) != 0 || doc.Body != text || len(repairs) != 0 {
			t.Errorf("%q: %+v %v", text, doc, repairs)
		}
	}
	doc, _ := mustParse(t, "\uFEFFplain\n")
	if doc.Body != "plain\n" {
		t.Errorf("body %q", doc.Body)
	}
}

func TestParseUnclosedBlock(t *testing.T) {
	mustFail(t, "---\nstatus: X\nbody", 1, UnclosedBlock)
	mustFail(t, "---", 1, UnclosedBlock)
	mustFail(t, "---\n\nSome prose\nno closing", 1, UnclosedBlock)
}

func TestParseHorizontalRuleIsNotSwallowed(t *testing.T) {
	mustFail(t, "---\nSome prose here\n---\nmore\n", 2, NotKeyValue)
}

func TestParseStructuredValues(t *testing.T) {
	mustFail(t, "---\nstatus: X\ntags: [a, b]\n---\n", 3, StructuredValue)
	mustFail(t, "---\nstatus:ACTIVE\ntags:\n  - a\n---\n", 3, StructuredValue)
	mustFail(t, "---\ntags:\n  - a\n---\n", 2, StructuredValue)
	mustFail(t, "---\na:\n  b: c\n---\n", 2, StructuredValue)
	mustFail(t, "---\na: |\n  text\n---\n", 2, StructuredValue)
	mustFail(t, "---\na: x\n  y\n---\n", 2, StructuredValue)
	mustFail(t, "---\na: \"x\\ny\"\n---\n", 2, StructuredValue)
	mustFail(t, "---\ninfix:X\na: >\n  text\n---\n", 3, StructuredValue)
}

func TestParseUnsupportedYAML(t *testing.T) {
	mustFail(t, "---\na: &x b\n---\n", 2, UnsupportedYAML)
	mustFail(t, "---\na: !!str b\n---\n", 2, UnsupportedYAML)
	mustFail(t, "---\na: b\nc: *x\n---\n", 3, UnsupportedYAML)
	mustFail(t, "---\nstatus:ACTIVE\na: &x b\n---\n", 3, UnsupportedYAML)
}

func TestParseNotKeyValueAppliesNoOtherRepair(t *testing.T) {
	mustFail(t, "---\ninfix:X\nstatus\n---\n", 3, NotKeyValue)
	mustFail(t, "---\n1a: b\nstatus:ACTIVE # c\n---\n", 2, NotKeyValue)
}

func TestParseRepairsLinePass(t *testing.T) {
	doc, repairs := mustParse(t, "---\nlastUpdate: 2026-11-28\nstatus:ACTIVE\ntitle: Foo: bar\nsources: [story](./a.md), [b](b.md)\nok: fine\n---\nbody")
	want := map[string]string{"lastUpdate": "2026-11-28", "status": "ACTIVE", "title": "Foo: bar", "sources": "[story](./a.md), [b](b.md)", "ok": "fine"}
	if !reflect.DeepEqual(values(doc.Meta), want) {
		t.Errorf("got %v", values(doc.Meta))
	}
	wantRepairs := []Repair{
		{3, "status:ACTIVE", Repaired},
		{4, "title: Foo: bar", Repaired},
		{5, "sources: [story](./a.md), [b](b.md)", Repaired},
	}
	if !reflect.DeepEqual(repairs, wantRepairs) {
		t.Errorf("repairs %v", repairs)
	}
	for _, e := range doc.Meta {
		if e.Key == "ok" && e.Raw != "ok: fine" {
			t.Errorf("a line read alone as the same pair keeps its raw: %q", e.Raw)
		}
		if e.Key == "title" && e.Raw != "" {
			t.Errorf("repaired line keeps no raw: %q", e.Raw)
		}
	}
}

func TestParseCommentsBlanksAndRepeatsInStrictPass(t *testing.T) {
	doc, repairs := mustParse(t, "---\n# comment\nstatus: ACTIVE # old\n\nstatus: OTHER\nfoo: bar # why\nbranch:\n---\n")
	if !reflect.DeepEqual(values(doc.Meta), map[string]string{"status": "ACTIVE", "foo": "bar"}) {
		t.Errorf("got %v", values(doc.Meta))
	}
	want := []Repair{
		{2, "# comment", Comment},
		{3, "status: ACTIVE # old", Comment},
		{4, "", Blank},
		{5, "status: OTHER", RepeatedKey},
		{6, "foo: bar # why", Comment},
		{7, "branch:", EmptyValue},
	}
	if !reflect.DeepEqual(repairs, want) {
		t.Errorf("repairs %v", repairs)
	}
	if doc.Meta[1].Raw != "" {
		t.Errorf("a line with its comment dropped keeps no raw: %q", doc.Meta[1].Raw)
	}
}

func TestParseCommentsBlanksAndRepeatsInLinePass(t *testing.T) {
	doc, repairs := mustParse(t, "---\nstatus:ACTIVE # old\n# c\n\nstatus: B\nfoo: \"a # b\"\nbar: x # y\nempty:\n---\n")
	if !reflect.DeepEqual(values(doc.Meta), map[string]string{"status": "ACTIVE", "foo": "a # b", "bar": "x"}) {
		t.Errorf("got %v", values(doc.Meta))
	}
	want := []Repair{
		{2, "status:ACTIVE # old", Repaired},
		{2, "status:ACTIVE # old", Comment},
		{3, "# c", Comment},
		{4, "", Blank},
		{5, "status: B", RepeatedKey},
		{7, "bar: x # y", Comment},
		{8, "empty:", EmptyValue},
	}
	if !reflect.DeepEqual(repairs, want) {
		t.Errorf("repairs %v", repairs)
	}
}

func TestParseEmptyValueIsAnAbsentKey(t *testing.T) {
	doc, repairs := mustParse(t, "---\nbranch:\nstatus: LANDED\nother: READY\n---\n")
	if _, ok := doc.Meta.Get("branch"); ok {
		t.Error("branch present")
	}
	if v, _ := doc.Meta.Get("status"); v != "LANDED" {
		t.Error(v)
	}
	if v, _ := doc.Meta.Get("other"); v != "READY" {
		t.Error(v)
	}
	if len(repairs) != 1 || repairs[0].Kind != EmptyValue || repairs[0].Line != 2 {
		t.Errorf("repairs %v", repairs)
	}
}

func TestParseIsPure(t *testing.T) {
	text := "---\nstatus:A\n---\nb"
	d1, r1, _ := Parse(text)
	d2, r2, _ := Parse(text)
	if !reflect.DeepEqual(d1, d2) || !reflect.DeepEqual(r1, r2) {
		t.Error("two reads differ")
	}
}

func TestLineErrorMessageNamesTheLine(t *testing.T) {
	_, _, err := Parse("---\na: b\ntags: [x]\n---\n")
	if err == nil || err.Error() != "line 3: structured-value: tags: [x]" {
		t.Errorf("%v", err)
	}
}

func TestStringifyOrderAndQuoting(t *testing.T) {
	doc := Document{Meta: Meta{
		{Key: "zeta", Value: "z"},
		{Key: "status", Value: "ACTIVE"},
		{Key: "lastUpdate", Value: "2026-11-28"},
		{Key: "branch", Value: "no"},
		{Key: "title", Value: "Foo: bar"},
		{Key: "it", Value: "it's #1"},
		{Key: "alpha", Value: "a"},
		{Key: "commit", Value: "1e10234"},
		{Key: "sources", Value: "[a](b)"},
		{Key: "infix", Value: "X"},
		{Key: "s1", Value: "-x"},
		{Key: "s2", Value: "x:"},
		{Key: "s3", Value: " x"},
		{Key: "s4", Value: "x "},
		{Key: "s5", Value: "a#b"},
		{Key: "s6", Value: "it's"},
	}, Body: "body\n"}
	got, err := Stringify(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nlastUpdate: '2026-11-28'\ninfix: X\nstatus: ACTIVE\ncommit: '1e10234'\nbranch: 'no'\nsources: '[a](b)'\nzeta: z\ntitle: 'Foo: bar'\nit: 'it''s #1'\nalpha: a\ns1: '-x'\ns2: 'x:'\ns3: ' x'\ns4: 'x '\ns5: a#b\ns6: it's\n---\nbody\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestStringifyWritesRawAsIs(t *testing.T) {
	doc, _ := mustParse(t, "---\nstatus: X\nfoo:  \"x\"\n---\n")
	out, _ := Stringify(doc)
	if out != "---\nstatus: X\nfoo:  \"x\"\n---\n" {
		t.Errorf("%q", out)
	}
	doc.Meta = doc.Meta.Set("foo", "y")
	out, _ = Stringify(doc)
	if out != "---\nstatus: X\nfoo: y\n---\n" {
		t.Errorf("%q", out)
	}
}

func TestStringifyRefusesWhatItCannotWrite(t *testing.T) {
	for name, m := range map[string]Meta{
		"bad key":      {{Key: "1a", Value: "x"}},
		"key space":    {{Key: "a b", Value: "x"}},
		"repeated":     {{Key: "a", Value: "x"}, {Key: "a", Value: "y"}},
		"line break":   {{Key: "a", Value: "x\ny"}},
		"carriage ret": {{Key: "a", Value: "x\ry"}},
	} {
		out, err := Stringify(Document{Meta: m, Body: "b"})
		if err == nil || out != "" {
			t.Errorf("%s: %q %v", name, out, err)
		}
	}
}

func TestStringifyEmptyMetaWritesNoBlock(t *testing.T) {
	out, _ := Stringify(Document{Body: "body"})
	if out != "body" {
		t.Errorf("%q", out)
	}
	doc, _ := mustParse(t, "\uFEFF---\n---\nbody")
	out, _ = Stringify(doc)
	if out != "\uFEFFbody" {
		t.Errorf("%q", out)
	}
}

func roundTrip(t *testing.T, text string) {
	t.Helper()
	doc, repairs := mustParse(t, text)
	if len(repairs) != 0 {
		t.Errorf("%q: repairs %v", text, repairs)
	}
	out, err := Stringify(doc)
	if err != nil || out != text {
		t.Errorf("round trip\n got %q\nwant %q (%v)", out, text, err)
	}
}

func TestCanonicalRoundTripIsByteForByte(t *testing.T) {
	roundTrip(t, "---\nlastUpdate: '2026-11-28'\nfeature: x\nstatus: LANDED\nfoo:  \"x\"\nbar: 'q'\n---\n# T\n")
	roundTrip(t, "---\r\nlastUpdate: '2026-11-28'\r\nstatus: READY\r\n---\r\nLF body\n")
	roundTrip(t, "\uFEFF---\r\nstatus: X\r\n---\r\nbody\r\n")
	roundTrip(t, "---\nstatus: X\n---")
	roundTrip(t, "no frontmatter\r\nbody")
	roundTrip(t, "")
}

func TestClosingWithoutLineEnding(t *testing.T) {
	doc, _ := mustParse(t, "---\nstatus: X\n---")
	if doc.Body != "" {
		t.Errorf("body %q", doc.Body)
	}
	doc.Meta = doc.Meta.Set("status", "Y")
	out, _ := Stringify(doc)
	if out != "---\nstatus: Y\n---" {
		t.Errorf("%q", out)
	}
	doc.Body = "x"
	out, _ = Stringify(doc)
	if out != "---\nstatus: Y\n---\nx" {
		t.Errorf("%q", out)
	}
}

func TestCRLFBlockWithLFBodyKeepsBoth(t *testing.T) {
	doc, _ := mustParse(t, "---\r\nstatus: X\r\n---\r\nline\nsecond\r\n")
	doc.Meta = doc.Meta.Set("status", "Y").Set("feature", "f")
	out, _ := Stringify(doc)
	if out != "---\r\nfeature: f\r\nstatus: Y\r\n---\r\nline\nsecond\r\n" {
		t.Errorf("%q", out)
	}
}

func TestBOMKeptOnlyWhenRead(t *testing.T) {
	doc, _ := mustParse(t, "\uFEFF---\nstatus: X\n---\nb")
	out, _ := Stringify(doc)
	if out != "\uFEFF---\nstatus: X\n---\nb" {
		t.Errorf("%q", out)
	}
	doc, _ = mustParse(t, "---\nstatus: X\n---\nb")
	out, _ = Stringify(doc)
	if strings.HasPrefix(out, "\uFEFF") {
		t.Errorf("BOM added: %q", out)
	}
}

func TestAddedBlockTakesFirstLineEndingOfBody(t *testing.T) {
	for body, want := range map[string]string{
		"# T\r\nbody\r\n": "---\r\nstatus: X\r\n---\r\n# T\r\nbody\r\n",
		"# T\nbody\r\n":   "---\nstatus: X\n---\n# T\nbody\r\n",
		"one line":        "---\nstatus: X\n---\none line",
		"":                "---\nstatus: X\n---\n",
	} {
		doc, _ := mustParse(t, body)
		doc.Meta = doc.Meta.Set("status", "X")
		out, err := Stringify(doc)
		if err != nil || out != want {
			t.Errorf("%q: got %q want %q", body, out, want)
		}
	}
	doc, _ := mustParse(t, "\uFEFF# T\r\nx")
	doc.Meta = doc.Meta.Set("status", "X")
	if out, _ := Stringify(doc); out != "\uFEFF---\r\nstatus: X\r\n---\r\n# T\r\nx" {
		t.Errorf("%q", out)
	}
}

func TestParseOfStringifyGivesTheSameMetaAndBody(t *testing.T) {
	doc := Document{Meta: Meta{{Key: "title", Value: "Foo: bar # x"}, {Key: "branch", Value: "no"}, {Key: "a", Value: "it's"}}, Body: "---\nb\n"}
	out, err := Stringify(doc)
	if err != nil {
		t.Fatal(err)
	}
	back, repairs := mustParse(t, out)
	if len(repairs) != 0 || back.Body != doc.Body || !reflect.DeepEqual(values(back.Meta), values(doc.Meta)) {
		t.Errorf("%+v %v", back, repairs)
	}
}

func TestMetaGetSetDelete(t *testing.T) {
	var m Meta
	m = m.Set("status", "A").Set("feature", "f").Set("status", "B")
	if v, ok := m.Get("status"); !ok || v != "B" || len(m) != 2 || m[0].Key != "status" {
		t.Errorf("%v", m)
	}
	m = m.Set("feature", "")
	if _, ok := m.Get("feature"); ok || len(m) != 1 {
		t.Errorf("%v", m)
	}
	m = m.Set("a", "1").Set("b", "2").Delete("status", "missing", "a")
	if len(m) != 1 || m[0].Key != "b" {
		t.Errorf("%v", m)
	}
}

func TestStringifyQuotesReintegrationAfterBranch(t *testing.T) {
	doc, _ := mustParse(t, "---\nreintegration: 2026-11-28\nbranch: main\nstatus: DONE\nlastUpdate: 2026-11-28\n---\nb\n")
	got, err := Stringify(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nlastUpdate: '2026-11-28'\nstatus: DONE\nbranch: 'main'\nreintegration: '2026-11-28'\n---\nb\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
