package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/config"
)

func overridden() config.Config {
	return config.Config{Agents: map[string]config.Level{
		"storyman": {Model: "opus"}, "bsman": {Model: "fable", Effort: "max"}, "docman": {Effort: "low"},
	}}
}

func levelsDeps(t *testing.T, env map[string]string, cfg func(string) (config.Config, error)) Deps {
	t.Helper()
	if env == nil {
		env = map[string]string{}
	}
	env["CLAUDE_PLUGIN_ROOT"] = pluginWith(t, []byte("---\nname: x\n---\nroutine body\n"))
	return Deps{Env: envOf(env), Executable: noExecutable, Draw: fixedDraw(0.5), Config: cfg}
}

func runEvent(t *testing.T, d Deps, stdin string) (int, map[string]any) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(cli.Stdio{In: strings.NewReader(stdin), Out: &out, Err: &errb}, d)
	var got map[string]any
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("%v: %s", err, out.String())
		}
	}
	return code, got
}

func contextOf(m map[string]any) string {
	h, _ := m["hookSpecificOutput"].(map[string]any)
	s, _ := h["additionalContext"].(string)
	return s
}

func fixed(c config.Config) func(string) (config.Config, error) {
	return func(string) (config.Config, error) { return c, nil }
}

func TestLevelsTableRows(t *testing.T) {
	want := "Agent levels (rbc.yaml). On each Agent call, pass `model` and `effort` from this table; for an agent with no row, pass the model and effort of the session.\n" +
		"- rbc:bsman: model fable, effort max\n" +
		"- rbc:docman: model of the session, effort low\n" +
		"- rbc:storyman: model opus, no effort (pass none)\n" +
		"Other agents: model and effort of the session."
	if got := levelsTable(overridden()); got != want {
		t.Fatalf("got\n%s", got)
	}
	if levelsTable(config.Config{}) != "" {
		t.Fatal("table without override")
	}
}

func TestSessionStartAppendsTableAfterRoutine(t *testing.T) {
	_, out := runEvent(t, levelsDeps(t, nil, fixed(overridden())), `{"hook_event_name":"SessionStart","source":"resume"}`)
	ctx := contextOf(out)
	if !strings.Contains(ctx, "routine body\n\nAgent levels") && !strings.Contains(ctx, "routine body\nAgent levels") {
		t.Fatalf("%q", ctx)
	}
}

func TestSessionStartWithoutOverrideAddsNothing(t *testing.T) {
	_, with := runEvent(t, levelsDeps(t, nil, fixed(config.Config{})), `{"hook_event_name":"SessionStart","source":"resume"}`)
	_, without := runEvent(t, levelsDeps(t, nil, nil), `{"hook_event_name":"SessionStart","source":"resume"}`)
	if strings.Contains(contextOf(with), "Agent levels") || with["systemMessage"] != nil || without["systemMessage"] != nil {
		t.Fatalf("%v", with)
	}
}

func TestInvalidRbcYamlWarnsAndInjectsNoTable(t *testing.T) {
	bad := func(string) (config.Config, error) {
		return config.Config{}, &config.KeyError{Key: "budgets.minutes", Value: "-1", Reason: "must be an integer >= 0"}
	}
	_, out := runEvent(t, levelsDeps(t, nil, bad), `{"hook_event_name":"SessionStart","source":"resume"}`)
	if !strings.Contains(contextOf(out), "routine body") || strings.Contains(contextOf(out), "Agent levels") {
		t.Fatalf("%q", contextOf(out))
	}
	if out["systemMessage"] != "rbc.yaml: budgets.minutes: -1: must be an integer >= 0; agent levels not injected" {
		t.Fatalf("%v", out["systemMessage"])
	}
	_, sub := runEvent(t, levelsDeps(t, nil, bad), `{"hook_event_name":"SubagentStart","agent_id":"a","agent_type":"general-purpose","cwd":"`+t.TempDir()+`"}`)
	if sub["systemMessage"] == nil || contextOf(sub) != "" {
		t.Fatalf("%v", sub)
	}
}

func TestTableOverTheCapIsDroppedWithAWarning(t *testing.T) {
	d := levelsDeps(t, nil, fixed(overridden()))
	big := "---\nname: x\n---\n" + strings.Repeat("a", 9850) + "\n"
	d.Env = envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": pluginWith(t, []byte(big))})
	_, out := runEvent(t, d, `{"hook_event_name":"SessionStart","source":"resume"}`)
	if strings.Contains(contextOf(out), "Agent levels") || !strings.Contains(out["systemMessage"].(string), "agent levels not injected") {
		t.Fatalf("%v", out["systemMessage"])
	}
}

func TestSubagentStartCarriesTheTableWithoutStateFile(t *testing.T) {
	d := levelsDeps(t, nil, fixed(overridden()))
	_, out := runEvent(t, d, `{"hook_event_name":"SubagentStart","agent_id":"a","agent_type":"general-purpose","cwd":"`+t.TempDir()+`"}`)
	if !strings.HasPrefix(contextOf(out), "Agent levels (rbc.yaml)") {
		t.Fatalf("%v", out)
	}
	_, none := runEvent(t, levelsDeps(t, nil, fixed(config.Config{})), `{"hook_event_name":"SubagentStart","agent_id":"a","agent_type":"x"}`)
	if none != nil {
		t.Fatalf("stdout should be empty: %v", none)
	}
}

func TestTableReadsTheFileAtEachEvent(t *testing.T) {
	cur := config.Config{}
	d := levelsDeps(t, nil, func(string) (config.Config, error) { return cur, nil })
	stdin := `{"hook_event_name":"SubagentStart","agent_id":"a","agent_type":"x"}`
	if _, out := runEvent(t, d, stdin); out != nil {
		t.Fatal("first call")
	}
	cur = overridden()
	if _, out := runEvent(t, d, stdin); !strings.Contains(contextOf(out), "rbc:bsman") {
		t.Fatal("edited file not read")
	}
}

func TestWelcomeOncePerPluginData(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	env := map[string]string{"CLAUDE_PLUGIN_DATA": data}
	start := `{"hook_event_name":"SessionStart","source":"startup"}`
	_, first := runEvent(t, levelsDeps(t, env, nil), start)
	if first["systemMessage"] != welcomeMessage {
		t.Fatalf("%v", first["systemMessage"])
	}
	if _, err := os.Stat(filepath.Join(data, "welcome-shown")); err != nil {
		t.Fatal(err)
	}
	if _, second := runEvent(t, levelsDeps(t, env, nil), start); second["systemMessage"] != nil {
		t.Fatalf("shown twice: %v", second["systemMessage"])
	}
}

func TestWelcomeSkippedHeadlessResumedOrWithoutData(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	headless := map[string]string{"CLAUDE_PLUGIN_DATA": data, "CLAUDE_CODE_ENTRYPOINT": "sdk-cli"}
	if _, out := runEvent(t, levelsDeps(t, headless, nil), `{"hook_event_name":"SessionStart","source":"startup"}`); out["systemMessage"] != nil {
		t.Fatal("headless")
	}
	if _, err := os.Stat(filepath.Join(data, "welcome-shown")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("marker written by a headless session")
	}
	if _, out := runEvent(t, levelsDeps(t, map[string]string{"CLAUDE_PLUGIN_DATA": data}, nil), `{"hook_event_name":"SessionStart","source":"resume"}`); out["systemMessage"] != nil {
		t.Fatal("resume")
	}
	if _, out := runEvent(t, levelsDeps(t, nil, nil), `{"hook_event_name":"SessionStart","source":"startup"}`); out["systemMessage"] != nil {
		t.Fatal("no data dir")
	}
}

func TestWelcomeSkippedWhenTheMarkerCannotBeWritten(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runEvent(t, levelsDeps(t, map[string]string{"CLAUDE_PLUGIN_DATA": file}, nil), `{"hook_event_name":"SessionStart","source":"startup"}`)
	if code != 0 || out["systemMessage"] != nil {
		t.Fatalf("%d %v", code, out)
	}
}
