package bulker_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
)

const craneEpic = "---\nepic: crane-watch\ninfix: CRANE_WATCH\n---\n# Epic : Watch the cranes\n\n## Feature Statement\n\nAs a dispatcher, I want…\n\n" +
	"## Context\n\nFirst paragraph.\n\nSecond paragraph.\n\n## Open Questions & Gaps\n\n- OQ-CRANE_WATCH-1: Which crane first?\n- Answer:\n"

const craneStory = "---\nrbc: 0.1.0-rc.3\ninfix: CRANE_FEED\n---\n# Story\n\n## Open Questions & Gaps\n\n" +
	"- OQ-CRANE_FEED-3: Which feed wins on a tie?\n- Proposition: The newest.\n- Rationale: Ties are rare.\n- Rloq: true\n- Route: storyman\n- Answer:\n"

const craneYAML = `rbc: 0.1.0-rc.4
epic: "crane-watch"
infix: "CRANE_WATCH"
title: "Watch the cranes"
featureStatement: "As a dispatcher, I want…"
context: |-
  First paragraph.

  Second paragraph.
questions:
  - source: "feat.epic.md"
    key: "OQ-CRANE_WATCH-1"
    question: "Which crane first?"
  - source: "feat.story.md"
    key: "OQ-CRANE_FEED-3"
    question: "Which feed wins on a tie?"
    proposition: "The newest."
    rationale: "Ties are rare."
    rloq: "true"
    route: "storyman"
    rbc: 0.1.0-rc.3
`

const craneMarkdown = "# Epic CRANE_WATCH\n\n**Last update:** 2026-08-08\n**Epic:** feat\n\n" +
	"2 entries across 2 documents: 0 gaps, 2 open questions.\n0 filled Answers ready for `bulker resolve`, 2 pending.\n\n" +
	"### Epic OQ (feat.epic.md)\n\nOpen Questions:\n\n- OQ-CRANE_WATCH-1: Which crane first?\n- Answer:\n\n" +
	"## Story CRANE_FEED\n\n### Story OQ (feat.story.md)\n\nOpen Questions:\n\n" +
	"- OQ-CRANE_FEED-3: Which feed wins on a tie?\n- Proposition: The newest.\n- Rationale: Ties are rare.\n- Rloq: true\n- Route: storyman\n" +
	"- Yaml: {rbc: 0.1.0-rc.3}\n- Answer:\n"

func (f fixture) at(version string) bulker.Options {
	o := f.opts()
	o.Version = version
	return o
}

func cranes(t *testing.T) fixture {
	return newFeature(t, map[string]string{"feat.epic.md": craneEpic, "feat.story.md": craneStory})
}

func yamlMap(t *testing.T, text string) map[string]any {
	t.Helper()
	m := map[string]any{}
	if err := yaml.Unmarshal([]byte(text), &m); err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	return m
}

func entriesOf(t *testing.T, text string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, q := range yamlMap(t, text)["questions"].([]any) {
		out = append(out, q.(map[string]any))
	}
	return out
}

// setYAMLAnswer gives the entry of key an `answer` line at its canonical place, the text written as YAML after `answer:`.
func (f fixture) setYAMLAnswer(key, value string) {
	text := f.read("feat.bulk.yaml")
	at := strings.Index(text, `key: "`+key+`"`)
	end := len(text)
	for _, next := range []string{"\n    rbc:", "\n  - "} {
		if i := strings.Index(text[at:], next); i >= 0 && at+i+1 < end {
			end = at + i + 1
		}
	}
	write(f.t, f.path("feat.bulk.yaml"), text[:end]+"    answer: "+value+"\n"+text[end:])
}

func unchanged(t *testing.T, before map[string]string, dir string) {
	t.Helper()
	after := snapshot(t, dir)
	if strings.Join(names(after), ",") != strings.Join(names(before), ",") {
		t.Fatalf("files %v, want %v", names(after), names(before))
	}
	for name, content := range before {
		if after[name] != content {
			t.Errorf("%s was written", name)
		}
	}
}

func TestAYamlGatheringWritesTheFlatTemplateFromTheEpicAndTheSources(t *testing.T) {
	f := cranes(t)

	report := bulker.Gather(f.dir, yamlOnly, f.at("0.1.0-rc.4"))

	if report.ExitCode != 0 || report.BulkYaml == nil || report.BulkYaml.Action != "written" || report.BulkYaml.Path != f.path("feat.bulk.yaml") {
		t.Fatalf("%+v", report)
	}
	eq(t, "yaml form", f.read("feat.bulk.yaml"), craneYAML)
	if exists(f.path("feat.bulk.md")) || report.Bulk.Action != "none" {
		t.Errorf("the Markdown form was not asked: %+v", report.Bulk)
	}
	if len(report.Warnings) != 0 {
		t.Errorf("warnings %v", report.Warnings)
	}
}

func TestTheYamlVersionDefaultsToTheExecutable(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())
	if !strings.HasPrefix(f.read("feat.bulk.yaml"), "rbc: 0.0.0-dev\n") {
		t.Errorf("%s", f.read("feat.bulk.yaml"))
	}
}

func TestBothFormsCarryTheSameEntriesAndTheMarkdownOnlyWhatTheEpicDoesNotGive(t *testing.T) {
	f := cranes(t)

	report := bulker.Gather(f.dir, twoForms, f.at("0.1.0-rc.4"))

	if report.ExitCode != 0 || report.Bulk.Action != "written" || report.BulkYaml.Action != "written" {
		t.Fatalf("%+v", report)
	}
	eq(t, "yaml form", f.read("feat.bulk.yaml"), craneYAML)
	eq(t, "markdown form", f.read("feat.bulk.md"), craneMarkdown)
}

func TestAGatheringWithoutAFormReadsAndWritesNothing(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": "# S\n\n## Open Questions & Gaps\n\n- OQ-BULKER-1: a\n- Answer: x\n- Answer: y\n"})
	before := snapshot(t, f.dir)

	report := bulker.Gather(f.dir, nil, f.opts())

	if report.ExitCode != 1 || len(report.Unparsable) != 0 || len(report.Warnings) != 1 || report.Warnings[0] != "a gathering names its form: --yaml, --markdown or both" {
		t.Fatalf("%+v", report)
	}
	unchanged(t, before, f.dir)
}

func TestTheEpicSectionsAreReadUnderTheNewTitlesElseTheLegacyOnes(t *testing.T) {
	section := "\n## Open Questions & Gaps\n\n- OQ-CRANE_WATCH-1: q\n- Answer:\n"
	cases := []struct {
		name, epic                string
		title, statement, context any
	}{
		{"new titles", "# Epic: T\n\n## Feature Statement\n\nS\n\n## Context\n\nC\n" + section, "T", "S", "C"},
		{"legacy titles", "# Epic : T\n\n## Epic\n\nS\n\n## Contexte & architecture cible\n\nC\n" + section, "T", "S", "C"},
		{"english legacy context", "# T\n\n## Context & target architecture\n\nC\n" + section, "T", nil, "C"},
		{"both, the new wins", "# Epic: T\n\n## Epic\n\nold S\n\n## Feature Statement\n\nS\n\n## Contexte & architecture cible\n\nold C\n\n## Context\n\nC\n" + section, "T", "S", "C"},
		{"neither", "# Epic\n" + section, nil, nil, nil},
		{"a heading inside a fence is no title", "```\n# not a title\n```\n\n## Feature Statement\n\n```\n## not a heading\n```\nS\n" + section, nil, "```\n## not a heading\n```\nS", nil},
		{"an empty body is absent", "# Epic: T\n\n## Feature Statement\n\n\n## Context\n\nC\n" + section, "T", nil, "C"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFeature(t, map[string]string{"feat.epic.md": "---\ninfix: CRANE_WATCH\n---\n" + c.epic})
			if r := bulker.Gather(f.dir, yamlOnly, f.opts()); r.ExitCode != 0 || len(r.Warnings) != 0 {
				t.Fatalf("%+v", r)
			}
			m := yamlMap(t, f.read("feat.bulk.yaml"))
			for field, want := range map[string]any{"title": c.title, "featureStatement": c.statement, "context": c.context} {
				if got, ok := m[field]; want == nil && ok || want != nil && got != want {
					t.Errorf("%s = %#v, want %#v", field, got, want)
				}
			}
			if m["epic"] != "feat" || m["infix"] != "CRANE_WATCH" {
				t.Errorf("epic %v, infix %v", m["epic"], m["infix"])
			}
		})
	}
}

func TestAFolderWithoutEpicGivesNoEpicFieldsAndTheInfixOfItsStory(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})

	report := bulker.Gather(f.dir, yamlOnly, f.opts())

	if report.ExitCode != 0 || len(report.Warnings) != 0 {
		t.Fatalf("%+v", report)
	}
	m := yamlMap(t, f.read("feat.bulk.yaml"))
	for _, field := range []string{"epic", "title", "featureStatement", "context"} {
		if _, ok := m[field]; ok {
			t.Errorf("%s written", field)
		}
	}
	if m["infix"] != "BULKER" {
		t.Errorf("infix %v", m["infix"])
	}
}

func TestAKeylessEntryStaysInTheMarkdownAndIsNamedOnceAsLeftOutOfTheYaml(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": "# S\n\n**Infix:** BULKER\n\n## Open Questions & Gaps\n\n- OQ-BULKER-1: keyed\n- Answer:\n\n- Gap 2: keyless\n- Answer:\n"})

	report := bulker.Gather(f.dir, twoForms, f.opts())

	if !strings.Contains(f.read("feat.bulk.md"), "- Gap 2: keyless") || strings.Contains(f.read("feat.bulk.yaml"), "keyless") {
		t.Fatalf("md\n%s\nyaml\n%s", f.read("feat.bulk.md"), f.read("feat.bulk.yaml"))
	}
	named := 0
	for _, w := range report.Warnings {
		if strings.Contains(w, "Gap 2: keyless") {
			named++
			if !strings.HasSuffix(w, "left out of the YAML form") {
				t.Errorf("warning %q", w)
			}
		}
	}
	if named != 1 {
		t.Errorf("named %d times: %v", named, report.Warnings)
	}

	write(t, f.path("feat.bulk.md"), strings.Replace(f.read("feat.bulk.md"), "keyless\n- Answer:", "keyless\n- Answer: typed", 1))
	back := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.opts())
	if back.ExitCode != 0 || !strings.Contains(f.read("feat.bulk.md"), "- Gap 2: keyless\n- Answer: typed") {
		t.Fatalf("%+v\n%s", back, f.read("feat.bulk.md"))
	}
}

func TestAnEpicWhoseEntriesAreAllKeylessGetsNoYamlFile(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": "# S\n\n**Infix:** BULKER\n\n## Open Questions & Gaps\n\n- Gap 1: keyless\n- Answer:\n"})

	report := bulker.Gather(f.dir, yamlOnly, f.opts())

	if report.ExitCode != 0 || report.BulkYaml.Action != "none" || exists(f.path("feat.bulk.yaml")) {
		t.Fatalf("%+v", report)
	}
}

func TestTextsThatReadAsAnotherTypeStayStrings(t *testing.T) {
	values := []string{"no", "on", "2026", "1e10", "null"}
	sect := "\n## Open Questions & Gaps\n\n"
	for i, v := range values {
		sect += "- OQ-BULKER-" + strconv.Itoa(i+1) + ": " + v + "\n- Proposition: " + v + "\n- Answer:\n\n"
	}
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", sect)})
	bulker.Gather(f.dir, markdown, f.opts())
	for i, v := range values {
		f.answer("feat.bulk.md", "OQ-BULKER-"+strconv.Itoa(i+1), v)
	}

	bulker.Gather(f.dir, twoForms, f.opts())

	text := f.read("feat.bulk.yaml")
	for i, e := range entriesOf(t, text) {
		for _, field := range []string{"question", "proposition", "answer"} {
			if e[field] != values[i] {
				t.Errorf("%s of entry %d reads %#v, want the string %q", field, i+1, e[field], values[i])
			}
		}
		if !strings.Contains(text, `answer: "`+values[i]+`"`) {
			t.Errorf("answer %q not double quoted\n%s", values[i], text)
		}
	}
}

func TestTheClientKeysSurviveAConversionRoundTripAndAnotherVersionWritesNothing(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.at("0.1.0-rc.4"))
	client := strings.Replace(f.read("feat.bulk.yaml"), "epic: ", "project: HARBOR\nmodule: CRANES\nepic: ", 1)
	client = strings.Replace(client, "questions:\n", "reviewer: \"nico\"\nquestions:\n", 1) + "    priority: 2\n"
	write(t, f.path("feat.bulk.yaml"), client)

	toMarkdown := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.at("0.2.0"))

	if toMarkdown.ExitCode != 0 || toMarkdown.Phase != "convert" || toMarkdown.Bulk.Action != "written" || toMarkdown.BulkYaml.Action != "unchanged" || len(toMarkdown.Warnings) != 0 {
		t.Fatalf("%+v", toMarkdown)
	}
	md := f.read("feat.bulk.md")
	for _, want := range []string{"**Epic:** feat\n**Yaml:** {project: HARBOR, module: CRANES, reviewer: \"nico\"}\n\n", "- Route: storyman\n- Yaml: {rbc: 0.1.0-rc.3, priority: 2}\n- Answer:\n", "- Proposition: The newest.\n"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q\n%s", want, md)
		}
	}
	eq(t, "yaml after the conversion", f.read("feat.bulk.yaml"), client)

	if err := os.Remove(f.path("feat.bulk.yaml")); err != nil {
		t.Fatal(err)
	}
	toYAML := bulker.Convert(f.path("feat.bulk.md"), bulker.FormYAML, f.at("0.2.0"))

	if toYAML.ExitCode != 0 || toYAML.Bulk.Action != "unchanged" || toYAML.BulkYaml.Action != "written" {
		t.Fatalf("%+v", toYAML)
	}
	eq(t, "yaml rebuilt from the markdown", f.read("feat.bulk.yaml"), strings.Replace(client, "rbc: 0.1.0-rc.4", "rbc: 0.2.0", 1))

	before := snapshot(t, f.dir)
	again := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.at("9.9.9"))
	if again.ExitCode != 0 || again.Bulk.Action != "unchanged" || again.BulkYaml.Action != "unchanged" {
		t.Fatalf("%+v", again)
	}
	unchanged(t, before, f.dir)
	regather := bulker.Gather(f.dir, twoForms, f.at("9.9.9"))
	if regather.Bulk.Action != "unchanged" || regather.BulkYaml.Action != "unchanged" {
		t.Fatalf("%+v", regather)
	}
	unchanged(t, before, f.dir)
}

func TestARegatherKeepsTheClientKeysAndAnEntryTakesItsOwnKeysAway(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())
	client := strings.Replace(f.read("feat.bulk.yaml"), "epic: ", "project: HARBOR\nmodule: CRANES\nepic: ", 1)
	client = strings.Replace(client, "questions:\n", "reviewer: [a, b]\nquestions:\n", 1) + "    priority: 2\n"
	write(t, f.path("feat.bulk.yaml"), client)
	write(t, f.path("feat.story.md"), strings.Replace(craneStory, "The newest.", "The oldest.", 1))

	bulker.Gather(f.dir, yamlOnly, f.opts())

	m := yamlMap(t, f.read("feat.bulk.yaml"))
	if m["project"] != "HARBOR" || m["module"] != "CRANES" || len(m["reviewer"].([]any)) != 2 {
		t.Errorf("client keys lost\n%s", f.read("feat.bulk.yaml"))
	}
	story := entriesOf(t, f.read("feat.bulk.yaml"))[1]
	if story["priority"] != 2 || story["proposition"] != "The oldest." {
		t.Errorf("entry %v", story)
	}

	write(t, f.path("feat.story.md"), strings.Replace(craneStory, "- Answer:", "- Answer: done", 1))
	bulker.Gather(f.dir, yamlOnly, f.opts())

	text := f.read("feat.bulk.yaml")
	if strings.Contains(text, "priority") || strings.Contains(text, "OQ-CRANE_FEED-3") || !strings.Contains(text, "project: HARBOR") {
		t.Errorf("%s", text)
	}
}

func TestAYamlAnswerIsCopiedIntoItsSourceAndEachFormOnDiskIsRebuilt(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, twoForms, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"The newest wins."`)

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || len(report.Applied) != 1 || report.Bulk.Action != "written" || report.BulkYaml.Action != "written" {
		t.Fatalf("%+v", report)
	}
	if !strings.Contains(f.read("feat.story.md"), "- Route: storyman\n- Answer: The newest wins.\n") {
		t.Errorf("source\n%s", f.read("feat.story.md"))
	}
	for _, form := range []string{"feat.bulk.md", "feat.bulk.yaml"} {
		if text := f.read(form); strings.Contains(text, "OQ-CRANE_FEED-3") || !strings.Contains(text, "OQ-CRANE_WATCH-1") {
			t.Errorf("%s not rebuilt\n%s", form, text)
		}
	}
}

func TestAGatheringKeepsAnAnswerTypedInTheOtherForm(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, twoForms, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"The newest wins."`)

	report := bulker.Gather(f.dir, markdown, f.opts())

	if report.ExitCode != 0 || report.BulkYaml == nil || report.BulkYaml.Action != "unchanged" {
		t.Fatalf("%+v", report)
	}
	if !strings.Contains(f.read("feat.bulk.md"), "- Yaml: {rbc: 0.1.0-rc.3}\n- Answer: The newest wins.\n") {
		t.Errorf("%s", f.read("feat.bulk.md"))
	}
	if !strings.Contains(f.read("feat.bulk.yaml"), `answer: "The newest wins."`) {
		t.Errorf("%s", f.read("feat.bulk.yaml"))
	}
}

func TestEveryEntryAnsweredDeletesBothForms(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, twoForms, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"yes"`)
	f.answer("feat.bulk.md", "OQ-CRANE_WATCH-1", "the red one")

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || len(report.Applied) != 2 || report.Bulk.Action != "deleted" || report.BulkYaml.Action != "deleted" {
		t.Fatalf("%+v", report)
	}
	if exists(f.path("feat.bulk.md")) || exists(f.path("feat.bulk.yaml")) {
		t.Error("a form survived")
	}
	if !strings.Contains(f.read("feat.epic.md"), "- Answer: the red one") || !strings.Contains(f.read("feat.story.md"), "- Answer: yes") {
		t.Error("an answer was not copied")
	}
}

func TestTwoDifferentAnswersForOneEntryRefuseEveryWrite(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, twoForms, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"b"`)
	f.answer("feat.bulk.md", "OQ-CRANE_FEED-3", "a")
	before := snapshot(t, f.dir)

	resolved := bulker.Resolve(f.dir, f.opts())
	gathered := bulker.Gather(f.dir, twoForms, f.opts())
	converted := bulker.Convert(f.path("feat.bulk.md"), bulker.FormYAML, f.opts())

	for name, r := range map[string]bulker.Report{"resolve": resolved, "gathering": gathered, "conversion": converted} {
		want := 1
		if name == "resolve" {
			want = 3
		}
		if r.ExitCode != want || len(r.Refused) != 1 || r.Refused[0].Reason != "conflict" || *r.Refused[0].Key != "OQ-CRANE_FEED-3" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	unchanged(t, before, f.dir)
}

func TestAnswersEqualOnceTrimmedAreNoConflictAndTheMarkdownTextIsKept(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, twoForms, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"same"`)
	f.answer("feat.bulk.md", "OQ-CRANE_FEED-3", " same ")

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || !strings.Contains(f.read("feat.story.md"), "- Answer:  same \n") {
		t.Fatalf("%+v\n%s", report, f.read("feat.story.md"))
	}
}

func TestAYamlAnswerLosesItsTrailingBreakAndABlankLineCannotReachTheMarkdown(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", "|\n      first\n      second")

	if r := bulker.Resolve(f.dir, f.opts()); r.ExitCode != 0 {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(f.read("feat.story.md"), "- Answer: first\nsecond\n") || strings.HasSuffix(f.read("feat.story.md"), "\n\n") {
		t.Errorf("%q", f.read("feat.story.md"))
	}

	g := cranes(t)
	bulker.Gather(g.dir, twoForms, g.opts())
	g.setYAMLAnswer("OQ-CRANE_FEED-3", "|\n      first\n\n      second")
	before := snapshot(t, g.dir)

	resolved := bulker.Resolve(g.dir, g.opts())
	gathered := bulker.Gather(g.dir, yamlOnly, g.opts())

	for name, r := range map[string]bulker.Report{"resolve": resolved, "gathering": gathered} {
		if r.ExitCode == 0 || len(r.Refused) != 1 || r.Refused[0].Reason != "unrepresentable" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	unchanged(t, before, g.dir)

	if err := os.Remove(g.path("feat.bulk.md")); err != nil {
		t.Fatal(err)
	}
	if r := bulker.Gather(g.dir, yamlOnly, g.opts()); r.ExitCode != 0 || len(r.Refused) != 0 {
		t.Errorf("a run writing only the YAML form refused: %+v", r)
	}
}

func TestA01BulkIsRefusedNamingItsFormat(t *testing.T) {
	f := cranes(t)
	write(t, f.path("feat.bulk.yaml"), "bulkFormat: 1\nquestions: []\n")
	before := snapshot(t, f.dir)

	resolved := bulker.Resolve(f.dir, f.opts())
	gathered := bulker.Gather(f.dir, markdown, f.opts())
	converted := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.opts())

	for name, r := range map[string]bulker.Report{"resolve": resolved, "gathering": gathered, "conversion": converted} {
		want := 1
		if name == "resolve" {
			want = 3
		}
		if r.ExitCode != want || len(r.Unparsable) != 1 || r.Unparsable[0].Path != f.path("feat.bulk.yaml") || r.Unparsable[0].Line != 1 ||
			r.Unparsable[0].Reason != "bulk format 0.1 (bulkFormat: 1) is not read: rebuild the bulk with rbc bulker <target> --yaml" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	unchanged(t, before, f.dir)
}

func TestAnUnreadableYamlFormWritesNothing(t *testing.T) {
	entry := "  - source: \"feat.story.md\"\n    key: \"OQ-CRANE_FEED-3\"\n    question: \"q\"\n"
	cases := map[string]struct {
		text string
		line int
	}{
		"not yaml":                  {"questions: [\n", 1},
		"root not a mapping":        {"- a\n", 1},
		"no questions":              {"rbc: 1\n", 1},
		"questions not a sequence":  {"questions: x\n", 1},
		"an entry not a mapping":    {"questions:\n  - x\n", 2},
		"an entry without key":      {"questions:\n  - source: \"feat.story.md\"\n    question: \"q\"\n", 2},
		"a key repeated in a map":   {"questions:\n" + entry + "    question: \"again\"\n", 5},
		"a key outside the grammar": {"questions:\n  - source: \"feat.story.md\"\n    key: \"Gap 1\"\n    question: \"q\"\n", 3},
		"one key in two entries":    {"questions:\n" + entry + entry, 6},
		"a text field not a scalar": {"questions:\n  - source: \"feat.story.md\"\n    key: \"OQ-CRANE_FEED-3\"\n    question: [a]\n", 4},
		"a repeated top-level key":  {"rbc: 1\nrbc: 2\nquestions: []\n", 2},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := cranes(t)
			write(t, f.path("feat.bulk.yaml"), c.text)
			before := snapshot(t, f.dir)

			r := bulker.Resolve(f.dir, f.opts())

			if r.ExitCode != 3 || len(r.Unparsable) != 1 || r.Unparsable[0].Path != f.path("feat.bulk.yaml") || r.Unparsable[0].Line != c.line {
				t.Errorf("%+v", r)
			}
			unchanged(t, before, f.dir)
		})
	}
}

func TestASpaceBeforeTheColonComesBackCanonicalWithItsTextUnchanged(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	bulker.Gather(f.dir, markdown, f.opts())
	bulker.Convert(f.path("feat.bulk.md"), bulker.FormYAML, f.opts())
	if err := os.Remove(f.path("feat.bulk.md")); err != nil {
		t.Fatal(err)
	}

	report := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.opts())

	md := f.read("feat.bulk.md")
	if report.ExitCode != 0 || !strings.Contains(md, "- OQ-BULKER-1: faut-il publier ?\n- Proposition: oui\n- Rationale: parce que\n- Answer:\n") {
		t.Fatalf("%+v\n%s", report, md)
	}
	if !strings.HasPrefix(md, "# Epic BULKER\n\n**Last update:** "+today+"\n**Epic:** feat\n") || !strings.Contains(md, "## Story BULKER\n\n### Story OQ (feat.story.md)") {
		t.Errorf("%s", md)
	}
}

func TestAResolveOverAMarkdownOnlyBulkNeverCreatesTheYaml(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, markdown, f.opts())
	f.answer("feat.bulk.md", "OQ-CRANE_FEED-3", "yes")

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 0 || report.BulkYaml != nil || exists(f.path("feat.bulk.yaml")) {
		t.Fatalf("%+v", report)
	}
	empty := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section)})
	if r := bulker.Resolve(empty.dir, empty.opts()); r.ExitCode != 0 || exists(empty.path("feat.bulk.yaml")) || !exists(empty.path("feat.bulk.md")) {
		t.Fatalf("%+v", r)
	}
}

func TestAYamlFormAloneOnDiskIsResolvedWithIfExists(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())
	f.setYAMLAnswer("OQ-CRANE_FEED-3", `"yes"`)
	o := f.opts()
	o.IfExists = true

	report := bulker.Resolve(f.dir, o)

	if report.ExitCode != 0 || len(report.Applied) != 1 || exists(f.path("feat.bulk.md")) || report.Bulk.Action != "none" {
		t.Fatalf("%+v", report)
	}
}

func TestALenientYamlReadsAndConvertsWithoutWarning(t *testing.T) {
	f := cranes(t)
	write(t, f.path("feat.bulk.yaml"), "questions:\n  - source: \"feat.story.md\"\n    key: \"OQ-CRANE_FEED-3\"\n    question: Which feed wins on a tie?\n    answer: 2026\n    rbc: [1, 2]\n    route: ~\n")

	report := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.opts())

	if report.ExitCode != 0 || len(report.Warnings) != 0 || len(report.Unparsable) != 0 {
		t.Fatalf("%+v", report)
	}
	md := f.read("feat.bulk.md")
	if !strings.Contains(md, "- OQ-CRANE_FEED-3: Which feed wins on a tie?\n- Yaml: {rbc: [1, 2]}\n- Answer: 2026\n") || strings.Contains(md, "Route") {
		t.Errorf("%s", md)
	}
	if !strings.HasPrefix(md, "# Epic CRANE_WATCH\n") || !strings.Contains(md, "## Story CRANE_FEED\n") {
		t.Errorf("the # Epic infix is not the epic's, or the story name not its first key's: %s", md)
	}
}

func TestTheReportNamesTheYamlFormWhenAskedOrOnDisk(t *testing.T) {
	f := cranes(t)
	markdownOnly := runCLI(f.root, f.dir, "--markdown", "--json")
	if strings.Contains(markdownOnly.out, "bulkYaml") {
		t.Errorf("%s", markdownOnly.out)
	}
	asked := runCLI(f.root, f.dir, "--yaml", "--json")
	if !strings.Contains(asked.out, "\"bulk\": {\n    \"path\": \""+f.path("feat.bulk.md")+"\",\n    \"action\": \"unchanged\"\n  },\n  \"bulkYaml\": {\n    \"path\": \""+f.path("feat.bulk.yaml")+"\",\n    \"action\": \"written\"\n  },") {
		t.Errorf("%s", asked.out)
	}
	onDisk := runCLI(f.root, f.dir, "--markdown")
	if !strings.Contains(onDisk.out, "bulk: unchanged ("+f.path("feat.bulk.md")+")\nbulk yaml: unchanged ("+f.path("feat.bulk.yaml")+")\n") {
		t.Errorf("%s", onDisk.out)
	}
	converted := runCLI(f.root, "convert", f.path("feat.bulk.yaml"), "--to", "md", "--dry-run")
	if converted.code != 0 || !strings.HasPrefix(converted.out, "bulker convert --dry-run — "+f.dir+"\n") {
		t.Errorf("%+v", converted)
	}
	asJSON := runCLI(f.root, "convert", f.path("feat.bulk.md"), "--to=yaml", "--json")
	if asJSON.code != 0 || !strings.Contains(asJSON.out, `"phase": "convert"`) {
		t.Errorf("%+v", asJSON)
	}
}

func TestASourceStillRefusesAYamlLine(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": story("**Infix:** BULKER", section+"- Yaml: {a: 1}\n")})

	report := bulker.Gather(f.dir, markdown, f.opts())

	if len(report.Unparsable) != 1 || !strings.Contains(report.Unparsable[0].Reason, "unrecognised field line `- Yaml:`") {
		t.Fatalf("%+v", report)
	}
}

func TestAMarkdownYamlLineThatIsNoFlowMappingMakesTheFormUnreadable(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, markdown, f.opts())
	write(t, f.path("feat.bulk.md"), strings.Replace(f.read("feat.bulk.md"), "- Yaml: {rbc: 0.1.0-rc.3}", "- Yaml: rbc", 1))

	report := bulker.Resolve(f.dir, f.opts())

	if report.ExitCode != 3 || len(report.Unparsable) != 1 || report.Unparsable[0].Path != f.path("feat.bulk.md") {
		t.Fatalf("%+v", report)
	}
}

func TestAYamlBulkFileIsATarget(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())

	report := bulker.Gather(f.path("feat.bulk.yaml"), markdown, f.opts())

	if report.ExitCode != 0 || report.Target != f.dir || !exists(f.path("feat.bulk.md")) {
		t.Fatalf("%+v", report)
	}
}

func TestAMarkdownFormBulkerWroteParsesAndRendersToTheSameBytes(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, markdown, f.opts())
	write(t, f.path("feat.bulk.md"), strings.Replace(f.read("feat.bulk.md"), "**Epic:** feat\n", "**Epic:** feat\n**Yaml:** {project: HARBOR, extra: {a: 1}}\n", 1))

	report := bulker.Convert(f.path("feat.bulk.md"), bulker.FormYAML, f.opts())

	if report.ExitCode != 0 || report.Bulk.Action != "unchanged" || report.BulkYaml.Action != "written" {
		t.Fatalf("%+v", report)
	}
	if m := yamlMap(t, f.read("feat.bulk.yaml")); m["project"] != "HARBOR" || m["extra"].(map[string]any)["a"] != 1 {
		t.Errorf("%s", f.read("feat.bulk.yaml"))
	}

	f.answer("feat.bulk.md", "OQ-CRANE_FEED-3", "line one\n  line two")
	if r := bulker.Convert(f.path("feat.bulk.md"), bulker.FormYAML, f.opts()); r.ExitCode != 0 || entriesOf(t, f.read("feat.bulk.yaml"))[1]["answer"] != "line one\n  line two" {
		t.Errorf("%+v\n%s", r, f.read("feat.bulk.yaml"))
	}
}

func TestConvertRefusesTheSameFormAMissingFileAndANonBulkFile(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, markdown, f.opts())
	before := snapshot(t, f.dir)

	for name, r := range map[string]bulker.Report{
		"same form":    bulker.Convert(f.path("feat.bulk.md"), bulker.FormMarkdown, f.opts()),
		"missing file": bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.opts()),
		"not a bulk":   bulker.Convert(f.path("feat.epic.md"), bulker.FormYAML, f.opts()),
		"unknown form": bulker.Convert(f.path("feat.bulk.md"), bulker.Form("json"), f.opts()),
	} {
		if r.ExitCode != 1 || r.Phase != "convert" || len(r.Warnings) != 1 {
			t.Errorf("%s: %+v", name, r)
		}
	}
	unchanged(t, before, f.dir)
}

func TestAliasesAreExpandedAndAnchorsAndTagsDropped(t *testing.T) {
	f := cranes(t)
	bulker.Gather(f.dir, yamlOnly, f.opts())
	text := strings.Replace(f.read("feat.bulk.yaml"), "questions:\n", "team: &crew {lead: ana}\nbackup: *crew\nlabel: !custom red\ncount: !!str 5\nquestions:\n", 1)
	write(t, f.path("feat.bulk.yaml"), text)

	report := bulker.Convert(f.path("feat.bulk.yaml"), bulker.FormMarkdown, f.opts())

	written := f.read("feat.bulk.yaml")
	if report.ExitCode != 0 || strings.ContainsAny(written, "&*!") {
		t.Fatalf("%+v\n%s", report, written)
	}
	m := yamlMap(t, written)
	if m["backup"].(map[string]any)["lead"] != "ana" || m["label"] != "red" || m["count"] != "5" {
		t.Errorf("%s", written)
	}
}

func TestAnEntryWhoseTextIsNotUTF8StaysOutOfTheYamlAndIsNamed(t *testing.T) {
	f := newFeature(t, map[string]string{"feat.story.md": "# S\n\n**Infix:** BULKER\n\n## Open Questions & Gaps\n\n- OQ-BULKER-1: bad \xff byte\n- Answer:\n\n- OQ-BULKER-2: fine\n- Answer:\n"})

	report := bulker.Gather(f.dir, twoForms, f.opts())

	if report.ExitCode != 0 || strings.Contains(f.read("feat.bulk.yaml"), "OQ-BULKER-1") || !strings.Contains(f.read("feat.bulk.md"), "OQ-BULKER-1") {
		t.Fatalf("%+v", report)
	}
	if len(report.Warnings) != 1 || !strings.Contains(report.Warnings[0], "OQ-BULKER-1") || !strings.HasSuffix(report.Warnings[0], "left out of the YAML form") {
		t.Errorf("%v", report.Warnings)
	}
}

func TestASelfReferentialAliasOrAnAliasBombIsAnUnreadableForm(t *testing.T) {
	bomb := "a: &a [x, x, x, x, x, x, x, x, x]\n"
	for i, prev := 'b', 'a'; i <= 'k'; i, prev = i+1, i {
		bomb += string(i) + ": &" + string(i) + " [*" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + ", *" + string(prev) + "]\n"
	}
	cases := map[string]struct{ file, text string }{
		"yaml cycle":     {"feat.bulk.yaml", "loop: &a [*a]\nquestions: []\n"},
		"yaml bomb":      {"feat.bulk.yaml", bomb + "questions: []\n"},
		"markdown cycle": {"feat.bulk.md", "# Epic CRANE_WATCH\n\n**Last update:** 2026-08-08\n**Epic:** feat\n**Yaml:** {loop: &a [*a]}\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := cranes(t)
			write(t, f.path(c.file), c.text)
			before := snapshot(t, f.dir)

			r := bulker.Resolve(f.dir, f.opts())

			if r.ExitCode != 3 || len(r.Unparsable) != 1 || r.Unparsable[0].Path != f.path(c.file) || !strings.Contains(r.Unparsable[0].Reason, "alias") {
				t.Errorf("%+v", r)
			}
			unchanged(t, before, f.dir)
		})
	}
}

func TestAliasBombsSpreadOverTheMarkdownLinesShareOneBudget(t *testing.T) {
	refs := func(name string) string {
		return "[" + strings.TrimSuffix(strings.Repeat("*"+name+", ", 9), ", ") + "]"
	}
	bomb := "{a: &a [x, x, x, x, x, x, x, x, x], b: &b " + refs("a") + ", c: &c " + refs("b") + ", d: &d " + refs("c") + ", e: &e " + refs("d") + "}"
	f := cranes(t)
	bulker.Gather(f.dir, markdown, f.opts())
	text := strings.Replace(f.read("feat.bulk.md"), "**Epic:** feat\n", "**Epic:** feat\n**Yaml:** "+bomb+"\n", 1)
	write(t, f.path("feat.bulk.md"), strings.Replace(text, "- Yaml: {rbc: 0.1.0-rc.3}", "- Yaml: "+bomb, 1))
	before := snapshot(t, f.dir)

	r := bulker.Resolve(f.dir, f.opts())

	if r.ExitCode != 3 || len(r.Unparsable) != 1 || !strings.Contains(r.Unparsable[0].Reason, "alias") {
		t.Errorf("%+v", r)
	}
	unchanged(t, before, f.dir)
}
