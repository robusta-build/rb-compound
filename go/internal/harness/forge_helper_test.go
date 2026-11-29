package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario of reference: `gh` or `glab` is the test binary itself; FAKE_SCRIPT names a JSON list of rules, the first rule
// whose `match` is contained in the joined arguments answers with its stdout, its stderr and its exit code.
// FAKE_RECORD collects one line per call: arguments, working directory, GH_PROMPT_DISABLED, NO_PROMPT, separated by tabs.

type scriptRule struct {
	Match  string `json:"match"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Exit   int    `json:"exit"`
}

func fakeScripted() int {
	var rules []scriptRule
	data, err := os.ReadFile(os.Getenv("FAKE_SCRIPT"))
	if err == nil {
		err = json.Unmarshal(data, &rules)
	}
	if err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		return 9
	}
	joined := strings.Join(os.Args[1:], " ")
	if record := os.Getenv("FAKE_RECORD"); record != "" {
		cwd, _ := os.Getwd()
		f, _ := os.OpenFile(record, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		f.WriteString(strings.Join([]string{strings.ReplaceAll(joined, "\n", `\n`), cwd, os.Getenv("GH_PROMPT_DISABLED"), os.Getenv("NO_PROMPT")}, "\t") + "\n")
		f.Close()
	}
	for _, rule := range rules {
		if strings.Contains(joined, rule.Match) {
			os.Stdout.WriteString(rule.Stdout)
			if rule.Stderr != "" {
				os.Stderr.WriteString(rule.Stderr + "\n")
			}
			return rule.Exit
		}
	}
	os.Stderr.WriteString("no rule for " + joined + "\n")
	return 9
}

// fakeCLI is a scripted gh or glab: Path is the executable, Env its environment, Calls the recorded lines.
type fakeCLI struct {
	Path   string
	Env    []string
	record string
}

func newFakeCLI(t *testing.T, rules ...scriptRule) fakeCLI {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "script.json")
	data, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, data, 0o644); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(dir, "record")
	return fakeCLI{Path: os.Args[0], Env: []string{"GO_WANT_HELPER_PROCESS=1", "FAKE_SCRIPT=" + script, "FAKE_RECORD=" + record}, record: record}
}

// Calls returns the recorded lines, each split on tabs.
func (f fakeCLI) Calls() [][]string {
	data, _ := os.ReadFile(f.record)
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line != "" {
			calls = append(calls, strings.Split(line, "\t"))
		}
	}
	return calls
}

func (f fakeCLI) Args() []string {
	var out []string
	for _, c := range f.Calls() {
		out = append(out, c[0])
	}
	return out
}

func ok(match, stdout string) scriptRule { return scriptRule{Match: match, Stdout: stdout} }

func failing(match, stderr string) scriptRule {
	return scriptRule{Match: match, Stderr: stderr, Exit: 1}
}
