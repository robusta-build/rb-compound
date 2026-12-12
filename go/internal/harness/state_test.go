package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const atwFile = `{
  "version": 4,
  "presets": [
    "atw"
  ],
  "target": "B6",
  "owner": "",
  "stories": [],
  "settings": {
    "rloqAnswer": "boss",
    "stopRight": "stop-list",
    "pullRequest": true
  },
  "delivery": {
    "branch": "",
    "merge": "none",
    "tidy": true
  },
  "budgets": {
    "fixRounds": 5,
    "hookRelaunches": 3,
    "minutes": 15
  },
  "counters": {
    "fixRounds": {},
    "hookRelaunches": 0
  },
  "attempts": [],
  "stop": null,
  "finished": false
}
`

func decodeFor(t *testing.T, text string) (State, error) {
	t.Helper()
	return decodeState([]byte(text))
}

func fieldOf(t *testing.T, err error) string {
	t.Helper()
	var fe *FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("want *FieldError, got %v", err)
	}
	return fe.Field
}

func TestEncodeOfAtwStateIsTheDocumentedLayout(t *testing.T) {
	got := string(encodeState(newState(ATW, "B6")))
	if got != atwFile {
		t.Fatalf("got\n%s\nwant\n%s", got, atwFile)
	}
}

func TestPmfAndAtwShareFieldsAndDifferByValues(t *testing.T) {
	keys := func(s State) []string {
		var m map[string]json.RawMessage
		_ = json.Unmarshal(encodeState(s), &m)
		var out []string
		for k := range m {
			out = append(out, k)
		}
		return out
	}
	atw, pmf := newState(ATW, "B6"), newState(PMF, "B6")
	if len(keys(atw)) != len(keys(pmf)) || len(keys(atw)) != 12 {
		t.Fatalf("fields differ: %v %v", keys(atw), keys(pmf))
	}
	if strings.Join(pmf.Presets, ",") != "atw,pmf" {
		t.Errorf("presets %v", pmf.Presets)
	}
	want := Settings{RloqAnswer: "boss", StopRight: "stop-list", PullRequest: false}
	if pmf.Settings != want || pmf.Delivery.Tidy || pmf.Delivery.Merge != "none" || pmf.Delivery.Branch != "" {
		t.Errorf("pmf %+v %+v", pmf.Settings, pmf.Delivery)
	}
}

func TestDecodeRoundTrip(t *testing.T) {
	s, err := decodeFor(t, atwFile)
	if err != nil || !bytes.Equal(encodeState(s), []byte(atwFile)) {
		t.Fatalf("%v %+v", err, s)
	}
}

func TestOlderFileTakesDefaults(t *testing.T) {
	s, err := decodeFor(t, `{"version":3,"presets":["atw"],"target":"B1","budgets":{"fixRounds":2}}`)
	if err != nil {
		t.Fatal(err)
	}
	want := newState(ATW, "B1")
	want.Budgets.FixRounds = 2
	if string(encodeState(s)) != string(encodeState(want)) {
		t.Fatalf("got %+v", s)
	}
}

func TestRefusals(t *testing.T) {
	head := `{"version":1,"presets":["atw"],"target":"B1",`
	cases := map[string]struct{ text, field string }{
		"fractional budget": {head + `"budgets":{"fixRounds":2.5}}`, "budgets.fixRounds"},
		"negative budget":   {head + `"budgets":{"fixRounds":-1}}`, "budgets.fixRounds"},
		"negative counter":  {head + `"counters":{"hookRelaunches":-1}}`, "counters.hookRelaunches"},
		"unknown field":     {head + `"colour":"red"}`, "colour"},
		"version above 4":   {`{"version":5,"presets":["atw"],"target":"B1"}`, "version"},
		"batch key":         {`{"version":2,"presets":["atw"],"batch":"B1"}`, "batch"},
		"batch and target":  {`{"version":3,"presets":["atw"],"target":"B1","batch":"B1"}`, "batch"},
		"unknown story key": {head + `"stories":[{"story":"a","status":"running","colour":"red"}]}`, "colour"},
		"bad story status":  {head + `"stories":[{"story":"a","status":"waiting"}]}`, "stories[0].status"},
		"stopped no stop":   {head + `"stories":[{"story":"a","status":"stopped"}]}`, "stories[0].stop"},
		"running with stop": {head + `"stories":[{"story":"a","status":"running","stop":{"motive":4,"detail":"x"}}]}`, "stories[0].stop"},
		"skipped no cause":  {head + `"stories":[{"story":"a","status":"skipped"}]}`, "stories[0].cause"},
		"running cause":     {head + `"stories":[{"story":"a","status":"running","cause":"b"}]}`, "stories[0].cause"},
		"story stop motive": {head + `"stories":[{"story":"a","status":"stopped","stop":{"motive":9,"detail":"x"}}]}`, "stories[0].stop"},
		"missing version":   {`{"presets":["atw"],"target":"B1"}`, "version"},
		"missing presets":   {`{"version":1,"target":"B1"}`, "presets"},
		"missing target":    {`{"version":1,"presets":["atw"]}`, "target"},
		"closed set merge":  {head + `"delivery":{"merge":"force"}}`, "delivery.merge"},
		"closed set right":  {head + `"settings":{"stopRight":"never"}}`, "settings.stopRight"},
		"motive 9":          {head + `"stop":{"motive":9,"detail":"x"}}`, "stop.motive"},
		"motive fractional": {head + `"stop":{"motive":2.5,"detail":"x"}}`, "stop.motive"},
		"empty detail":      {head + `"stop":{"motive":3,"detail":"  "}}`, "stop.detail"},
		"not json":          {`{"version":`, "json"},
	}
	for name, c := range cases {
		_, err := decodeFor(t, c.text)
		if err == nil || errors.Is(err, ErrAbsent) {
			t.Errorf("%s: got %v", name, err)
			continue
		}
		if got := fieldOf(t, err); got != c.field {
			t.Errorf("%s: field %q want %q", name, got, c.field)
		}
	}
}

func TestStoryRunsRoundTripWithTheirStopAndCause(t *testing.T) {
	text := `{"version":3,"presets":["atw"],"target":"e","stories":[` +
		`{"story":"a","dependsOn":[],"status":"stopped","stop":{"motive":4,"detail":"x"}},` +
		`{"story":"b","dependsOn":["a"],"status":"skipped","cause":"a"},{"story":"c","status":"running"}]}`
	s, err := decodeFor(t, text)
	if err != nil || len(s.Stories) != 3 || s.Stories[0].Stop.Motive != BrokenPlan || s.Stories[1].Cause != "a" || s.Stories[2].DependsOn == nil {
		t.Fatalf("%v %+v", err, s)
	}
	out := string(encodeState(s))
	if strings.Contains(out, `"cause": ""`) || !strings.Contains(out, `"dependsOn": []`) {
		t.Errorf("got %s", out)
	}
}

func TestStopIsReadAsWritten(t *testing.T) {
	s, err := decodeFor(t, `{"version":1,"presets":["atw"],"target":"B1","stop":{"motive":3,"detail":"pr to open"},"finished":true}`)
	if err != nil || s.Stop == nil || s.Stop.Motive != UndelegatedOutsideEffect || s.Stop.Detail != "pr to open" || !s.Finished {
		t.Fatalf("%v %+v", err, s)
	}
}

func TestEnforced(t *testing.T) {
	s := newState(PMF, "B1")
	if !s.Enforced() {
		t.Error("pmf state must be enforced")
	}
	s.Settings.StopRight = "free"
	if s.Enforced() {
		t.Error("free stop right must not be enforced")
	}
	s = newState(ATW, "B1")
	s.Finished = true
	if s.Enforced() {
		t.Error("finished state must not be enforced")
	}
}

func TestSpent(t *testing.T) {
	s := newState(ATW, "B1")
	if len(s.Spent()) != 0 {
		t.Fatalf("got %v", s.Spent())
	}
	s.Counters.HookRelaunches = 3
	s.Counters.FixRounds = map[string]int{"FIX-X-1": 7}
	got := s.Spent()
	if len(got) != 1 || got[0] != HookRelaunches {
		t.Fatalf("got %v", got)
	}
}

func TestPackageImportsOnlyFrontmatterConfigAndInfix(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range parsed.Imports {
			allowed := strings.HasSuffix(imp.Path.Value, `/internal/frontmatter"`) || strings.HasSuffix(imp.Path.Value, `/internal/config"`) || strings.HasSuffix(imp.Path.Value, `/internal/infix"`)
			if strings.Contains(imp.Path.Value, ".") && !allowed {
				t.Errorf("%s imports %s", f, imp.Path.Value)
			}
		}
	}
}

func TestVersionOneFileDropsFixRoundsAndReadsAsTheCurrentVersion(t *testing.T) {
	s, err := decodeFor(t, `{"version":1,"presets":["atw"],"target":"B1","counters":{"fixRounds":3,"hookRelaunches":2}}`)
	if err != nil {
		t.Fatal(err)
	}
	if s.Version != schemaVersion || s.Counters.HookRelaunches != 2 || s.Counters.FixRounds == nil || len(s.Counters.FixRounds) != 0 || s.Attempts == nil {
		t.Fatalf("got %+v", s)
	}
}

func TestVersionTwoRefusalsNameTheirPath(t *testing.T) {
	head := `{"version":3,"presets":["atw"],"target":"B1",`
	cases := map[string]struct{ text, field string }{
		"fixRounds integer": {head + `"counters":{"fixRounds":3}}`, "counters.fixRounds"},
		"negative round":    {head + `"counters":{"fixRounds":{"FIX-X-1":-1}}}`, "counters.fixRounds.FIX-X-1"},
		"blank bug":         {head + `"attempts":[{"bug":" ","round":1,"model":"m","changed":"","at":"2026-11-29T10:00:00Z"}]}`, "attempts[0].bug"},
		"blank model":       {head + `"attempts":[{"bug":"b","round":1,"model":"","changed":"","at":"2026-11-29T10:00:00Z"}]}`, "attempts[0].model"},
		"round below one":   {head + `"attempts":[{"bug":"b","round":1,"model":"m","changed":"","at":"2026-11-29T10:00:00Z"},{"bug":"b","round":0,"model":"m","changed":"","at":"2026-11-29T10:00:00Z"}]}`, "attempts[1].round"},
		"at not RFC 3339":   {head + `"attempts":[{"bug":"b","round":1,"model":"m","changed":"","at":"yesterday"}]}`, "attempts[0].at"},
	}
	for name, c := range cases {
		_, err := decodeFor(t, c.text)
		if err == nil {
			t.Errorf("%s: accepted", name)
			continue
		}
		if got := fieldOf(t, err); got != c.field {
			t.Errorf("%s: field %q want %q", name, got, c.field)
		}
	}
}

func TestNullFixRoundsAndAttemptsReadAsEmptyAndWriteAsObjectAndList(t *testing.T) {
	s, err := decodeFor(t, `{"version":3,"presets":["atw"],"target":"B1","counters":{"fixRounds":null},"attempts":null}`)
	if err != nil {
		t.Fatal(err)
	}
	out := string(encodeState(s))
	if !strings.Contains(out, `"fixRounds": {}`) || !strings.Contains(out, `"attempts": []`) || strings.Contains(out, `"fixRounds": null`) || strings.Contains(out, `"attempts": null`) {
		t.Fatalf("got %s", out)
	}
}

func TestLegacyReviewSettingDecodesAndIsDropped(t *testing.T) {
	for _, value := range []string{`"full"`, `"light"`, `"deep"`, `3`, `null`} {
		text := `{"version":3,"presets":["atw"],"target":"B1","settings":{"review":` + value + `}}`
		s, err := decodeFor(t, text)
		if err != nil {
			t.Fatalf("review %s: %v", value, err)
		}
		if strings.Contains(string(encodeState(s)), "review") {
			t.Errorf("review %s: %+v", value, s.Settings)
		}
	}
}

func TestLegacyWorkBranchSettingDecodesAndIsDropped(t *testing.T) {
	for _, value := range []string{`"feature"`, `"current"`, `"nonsense"`, `3`, `null`} {
		text := `{"version":4,"presets":["atw"],"target":"B1","settings":{"workBranch":` + value + `,"pullRequest":false}}`
		s, err := decodeFor(t, text)
		if err != nil {
			t.Fatalf("workBranch %s: %v", value, err)
		}
		if strings.Contains(string(encodeState(s)), "workBranch") || s.Settings.PullRequest {
			t.Errorf("workBranch %s: %+v", value, s.Settings)
		}
	}
}
