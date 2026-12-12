package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/config"
)

type auditEnv struct {
	t       *testing.T
	project string
	data    string
}

func newAuditEnv(t *testing.T, rbcYaml string) *auditEnv {
	t.Helper()
	project := filepath.Join(t.TempDir(), "shop")
	if err := os.MkdirAll(filepath.Join(project, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := &auditEnv{t, project, filepath.Join(t.TempDir(), "data")}
	if rbcYaml != "" {
		if err := os.WriteFile(filepath.Join(project, "rbc.yaml"), []byte(rbcYaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e *auditEnv) deps(env map[string]string) Deps {
	return Deps{
		Env:         envOf(env),
		Audit:       audit.Open,
		AuditConfig: config.Load,
		Version:     "0.1.0-rc.3",
		Now:         func() time.Time { return time.Date(2026, 12, 12, 10, 41, 7, 0, time.UTC) },
	}
}

func (e *auditEnv) fire(event map[string]any) (int, string, string) {
	e.t.Helper()
	return e.fireWith(event, map[string]string{"CLAUDE_PLUGIN_DATA": e.data})
}

func (e *auditEnv) fireWith(event map[string]any, env map[string]string) (int, string, string) {
	e.t.Helper()
	if _, ok := event["cwd"]; !ok {
		event["cwd"] = e.project
	}
	if _, ok := event["session_id"]; !ok {
		event["session_id"] = "sess-1"
	}
	raw, _ := json.Marshal(event)
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code := RunAudit(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, e.deps(env))
	return code, out.String(), errOut.String()
}

func (e *auditEnv) lines() []map[string]any {
	e.t.Helper()
	files, _ := filepath.Glob(filepath.Join(e.data, "rbc-audit", "*.jsonl"))
	var out []map[string]any
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			if l == "" {
				continue
			}
			var m map[string]any
			if err := json.Unmarshal([]byte(l), &m); err != nil {
				e.t.Fatalf("torn %q", l)
			}
			out = append(out, m)
		}
	}
	return out
}

func (e *auditEnv) one() map[string]any {
	e.t.Helper()
	ls := e.lines()
	if len(ls) != 1 {
		e.t.Fatalf("want one line, got %v", ls)
	}
	return ls[0]
}

func toolEv(name string, input map[string]any) map[string]any {
	return map[string]any{"hook_event_name": "PostToolUse", "tool_name": name, "tool_input": input}
}

func bashEv(command string) map[string]any { return toolEv("Bash", map[string]any{"command": command}) }

func TestAuditOffWritesNothing(t *testing.T) {
	for name, yaml := range map[string]string{"no file": "", "empty": "# nothing\n", "absent": "settings: {}\n", "false": "audit: false\n", "invalid": "audit: maybe\n", "invalid and on": "audit: true\nbogus: 1\n"} {
		t.Run(name, func(t *testing.T) {
			e := newAuditEnv(t, yaml)
			code, out, errOut := e.fire(map[string]any{"hook_event_name": "Stop"})
			if code != 0 || out != "" || errOut != "" {
				t.Fatalf("%d %q %q", code, out, errOut)
			}
			if _, err := os.Stat(e.data); err == nil {
				t.Fatal("data folder created")
			}
		})
	}
}

func TestAuditNeedsThePluginDataFolder(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	for _, env := range []map[string]string{{}, {"CLAUDE_PLUGIN_DATA": ""}} {
		if code, out, errOut := e.fireWith(map[string]any{"hook_event_name": "Stop"}, env); code != 0 || out != "" || errOut != "" {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
	}
	if len(e.lines()) != 0 {
		t.Fatal("line written")
	}
}

func TestAuditTurnedOnBetweenTwoEvents(t *testing.T) {
	e := newAuditEnv(t, "audit: false\n")
	e.fire(map[string]any{"hook_event_name": "Stop"})
	if len(e.lines()) != 0 {
		t.Fatal("line while off")
	}
	_ = os.WriteFile(filepath.Join(e.project, "rbc.yaml"), []byte("audit: true\n"), 0o644)
	e.fire(map[string]any{"hook_event_name": "Stop"})
	if len(e.lines()) != 1 {
		t.Fatal("no line once on")
	}
}

func TestAuditReadsTheProjectRootFromASubfolder(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	sub := filepath.Join(e.project, "go", "internal")
	_ = os.MkdirAll(sub, 0o755)
	e.fire(map[string]any{"hook_event_name": "Stop", "cwd": sub})
	if len(e.lines()) != 1 {
		t.Fatal("audit lost in a subfolder")
	}
}

func TestAuditUnknownEventOrGarbageStdin(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	e.fire(map[string]any{"hook_event_name": "SessionStart"})
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code := RunAudit(cli.Stdio{In: strings.NewReader("not json"), Out: out, Err: errOut}, e.deps(map[string]string{"CLAUDE_PLUGIN_DATA": e.data}))
	if code != 0 || out.Len() != 0 || errOut.Len() != 0 || len(e.lines()) != 0 {
		t.Fatal("something written")
	}
}

func TestAuditStopQuestionPermission(t *testing.T) {
	cases := map[string]map[string]any{
		"stop":       {"hook_event_name": "Stop", "stop_hook_active": true},
		"question":   toolEv("AskUserQuestion", map[string]any{"questions": []any{map[string]any{"question": "secret?"}}}),
		"permission": {"hook_event_name": "Notification", "notification_type": "permission_prompt", "message": "secret"},
	}
	for kind, ev := range cases {
		e := newAuditEnv(t, "audit: true\n")
		e.fire(ev)
		l := e.one()
		if l["kind"] != kind || l["agent"] != nil || l["launcher"] != "main agent" || l["project"] != e.project || l["session"] != "sess-1" || l["v"] != "0.1.0-rc.3" {
			t.Errorf("%s: %v", kind, l)
		}
	}
	e := newAuditEnv(t, "audit: true\n")
	e.fire(map[string]any{"hook_event_name": "Notification", "notification_type": "idle_prompt"})
	if len(e.lines()) != 0 {
		t.Fatal("idle_prompt journaled")
	}
}

func TestAuditRelaunch(t *testing.T) {
	for prompt, want := range map[string]string{"LGTM": "lgtm", " ok ": "ok", "lfg\n": "lfg", "commit": "commit", "lgtm merci": "", "ok.": "", "/rbc:boss": ""} {
		e := newAuditEnv(t, "audit: true\n")
		e.fire(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": prompt})
		ls := e.lines()
		if want == "" {
			if len(ls) != 0 {
				t.Errorf("%q journaled", prompt)
			}
			continue
		}
		if len(ls) != 1 || ls[0]["kind"] != "relaunch" || ls[0]["agent"] != want || ls[0]["launcher"] != "user" {
			t.Errorf("%q: %v", prompt, ls)
		}
	}
}

func TestAuditCallReadsVerbAndTarget(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	story := filepath.Join(e.project, "features", "login")
	_ = os.MkdirAll(story, 0o755)
	_ = os.MkdirAll(filepath.Join(e.project, "features", "e-1"), 0o755)
	cases := []struct{ agent, prompt, verb, target any }{
		{"rbc:storyman", "Mode: atw\nrbc:storyman submit login", "submit", "login"},
		{"rbc:storyman", "rbc:storyman land login", "submit", "login"},
		{"rbc:epicman", "rbc:epicman refresh e-1", "create", "e-1"},
		{"rbc:designman", "rbc:designman features/login/login.story.md", "create", "features/login/login.story.md"},
		{"Explore", "look around", nil, nil},
		{"Explore", "Explore the auth module", nil, nil},
		{"codeman", "Implement it with codeman.", nil, nil},
	}
	for _, c := range cases {
		e.data = filepath.Join(t.TempDir(), "d")
		e.fire(toolEv("Agent", map[string]any{"subagent_type": c.agent, "prompt": c.prompt}))
		l := e.one()
		if l["kind"] != "call" || l["agent"] != c.agent || l["verb"] != c.verb || l["target"] != c.target {
			t.Errorf("%v: %v", c, l)
		}
	}
	e.data = filepath.Join(t.TempDir(), "d")
	e.fire(toolEv("Agent", map[string]any{"subagent_type": "rbc:storyman", "prompt": "rbc:storyman update login"}))
	if l := e.one(); l["feature"] != "login" {
		t.Errorf("feature: %v", l)
	}
}

func TestAuditCallCarriesTheAgentIDAndNoRunWithoutARunKey(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	ev := toolEv("Agent", map[string]any{"subagent_type": "rbc:tddman", "prompt": "rbc:tddman x"})
	ev["tool_response"] = map[string]any{"agentId": "af81"}
	ev["agent_id"] = "bossrun1"
	ev["agent_type"] = "rbc:boss"
	e.fire(ev)
	l := e.one()
	if l["agentId"] != "af81" || l["launcher"] != "rbc:boss" || l["run"] != nil {
		t.Fatalf("%v", l)
	}
}

func TestAuditMessage(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	e.fire(toolEv("SendMessage", map[string]any{"to": "rbc:reviewbot", "message": "private text"}))
	if l := e.one(); l["kind"] != "message" || l["agent"] != "rbc:reviewbot" {
		t.Fatalf("%v", l)
	}
}

func TestAuditWriteOfACompoundDocumentByTheMainAgent(t *testing.T) {
	doc := func(e *auditEnv) string { return filepath.Join(e.project, "features", "login", "login.story.md") }
	cases := map[string]struct {
		old, new string
		want     string
	}{
		"resolution": {"- Answer: lgtm\n", "", "resolution"},
		"status":     {"status: ACTIVE\n", "status: DONE\n", "status-line"},
		"statusDate": {"statusDate: a\n", "statusDate: b\n", "status-line"},
		"progress":   {"## Progress\n- a", "## Progress\n- b", "progress-block"},
		"other":      {"x", "y", "unknown"},
	}
	for name, c := range cases {
		e := newAuditEnv(t, "audit: true\n")
		e.fire(toolEv("Edit", map[string]any{"file_path": doc(e), "old_string": c.old, "new_string": c.new}))
		l := e.one()
		if l["kind"] != "write" || l["verb"] != "edit" || l["agent"] != c.want || l["target"] != doc(e) {
			t.Errorf("%s: %v", name, l)
		}
	}
	e := newAuditEnv(t, "audit: true\n")
	e.fire(toolEv("Write", map[string]any{"file_path": doc(e), "content": "x"}))
	if l := e.one(); l["agent"] != "unknown" {
		t.Errorf("%v", l)
	}
}

func TestAuditNoWriteLineForASubagentOrAnotherFile(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	sub := toolEv("Edit", map[string]any{"file_path": filepath.Join(e.project, "a.story.md"), "old_string": "a", "new_string": "b"})
	sub["agent_id"], sub["agent_type"] = "x1", "rbc:storyman"
	e.fire(sub)
	e.fire(toolEv("Edit", map[string]any{"file_path": filepath.Join(e.project, "main.go"), "old_string": "a", "new_string": "b"}))
	if len(e.lines()) != 0 {
		t.Fatalf("%v", e.lines())
	}
}

func TestAuditGit(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	other := filepath.Join(t.TempDir(), "other")
	_ = os.MkdirAll(filepath.Join(other, ".git"), 0o755)
	cases := []struct {
		tool, command string
		want          []string
	}{
		{"Bash", `git commit -m "fix && git push"`, []string{"commit"}},
		{"Bash", `git commit --amend --no-edit`, []string{"commit"}},
		{"Bash", `git add . && git commit -m x && git push origin main`, []string{"commit", "push"}},
		{"Bash", `git push --dry-run`, nil},
		{"Bash", `git push -n`, nil},
		{"Bash", `git merge --abort`, nil},
		{"Bash", `git merge feat/x`, []string{"merge"}},
		{"Bash", `git status`, nil},
		{"Bash", `GIT_X=1 rtk git commit -m x`, []string{"commit"}},
		{"Bash", `gh pr create --title t`, []string{"pr"}},
		{"Bash", `glab mr create`, []string{"pr"}},
		{"Bash", `git worktree add ../w`, []string{"worktree-add"}},
		{"Bash", `git worktree remove ../w`, []string{"worktree-remove"}},
		{"PowerShell", `git commit -m x; git push`, []string{"commit", "push"}},
		{"Bash", `git commit --dry-run`, nil},
	}
	for _, c := range cases {
		e.data = filepath.Join(t.TempDir(), "d")
		e.fire(toolEv(c.tool, map[string]any{"command": c.command}))
		var got []string
		for _, l := range e.lines() {
			if l["kind"] != "git" || l["feature"] != nil {
				t.Errorf("%q: %v", c.command, l)
			}
			got = append(got, l["agent"].(string))
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%q: got %v want %v", c.command, got, c.want)
		}
	}
	e.data = filepath.Join(t.TempDir(), "d")
	e.fire(bashEv("git -C " + other + " commit -m x"))
	if l := e.one(); l["project"] != other {
		t.Errorf("-C: %v", l)
	}
	e.data = filepath.Join(t.TempDir(), "d")
	e.fire(bashEv("cd " + other + " && git commit -m x"))
	if l := e.one(); l["project"] != other {
		t.Errorf("cd: %v", l)
	}
}

func TestAuditBulker(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	cases := []struct{ command, mode, target string }{
		{"rbc bulker my-epic", "gather", "my-epic"},
		{"rbc bulker resolve features/my-epic", "resolve", "my-epic"},
		{"rbc bulker refresh features/my-epic/my-epic.epic.md", "gather", "my-epic"},
		{"${CLAUDE_PLUGIN_ROOT}/go/bin/rbc bulker resolve features/e/e.bulk.md", "resolve", "e"},
		{"rbc bulker resolve my-epic.bulk.md", "resolve", "shop"},
		{"rbc bulker --dry-run e", "", ""},
		{"rbc bulker --help", "", ""},
		{"rbc bulker", "", ""},
	}
	for _, c := range cases {
		e.data = filepath.Join(t.TempDir(), "d")
		e.fire(bashEv(c.command))
		ls := e.lines()
		if c.mode == "" {
			if len(ls) != 0 {
				t.Errorf("%q journaled", c.command)
			}
			continue
		}
		if len(ls) != 1 || ls[0]["kind"] != "bulker" || ls[0]["agent"] != c.mode || ls[0]["target"] != c.target {
			t.Errorf("%q: %v", c.command, ls)
		}
	}
}

func TestAuditBulkerBareFileNameTakesTheFolderOfTheCd(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	dir := filepath.Join(e.project, "features", "e")
	_ = os.MkdirAll(dir, 0o755)
	e.fire(bashEv("cd " + dir + " && rbc bulker resolve e.bulk.md"))
	if l := e.one(); l["target"] != "e" || l["agent"] != "resolve" {
		t.Fatalf("%v", l)
	}
}

func TestAuditPrivacy(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	e.fire(bashEv(`git commit -m "SECRETWORDS"`))
	e.fire(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": "lgtm SECRETWORDS"})
	e.fire(toolEv("SendMessage", map[string]any{"to": "a", "message": "SECRETWORDS"}))
	e.fire(toolEv("Agent", map[string]any{"subagent_type": "a", "prompt": "a SECRETWORDS"}))
	files, _ := filepath.Glob(filepath.Join(e.data, "rbc-audit", "*"))
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		if bytes.Contains(raw, []byte("SECRET")) {
			t.Fatalf("leak in %s", raw)
		}
	}
}

func TestAuditAWriteFailureIsSilent(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	_ = os.WriteFile(e.data, nil, 0o644)
	if code, out, errOut := e.fire(map[string]any{"hook_event_name": "Stop"}); code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestAuditProjectEmptyOutsideAnyRepository(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	_ = os.RemoveAll(filepath.Join(e.project, ".git"))
	e.fire(map[string]any{"hook_event_name": "Stop", "cwd": e.project})
	if l := e.one(); l["project"] != "" {
		t.Fatalf("%v", l)
	}
}

func TestAuditProjectOfAWorktreeIsItsOwnRoot(t *testing.T) {
	e := newAuditEnv(t, "audit: true\n")
	_ = os.RemoveAll(filepath.Join(e.project, ".git"))
	_ = os.WriteFile(filepath.Join(e.project, ".git"), []byte("gitdir: /x"), 0o644)
	sub := filepath.Join(e.project, "sub")
	_ = os.MkdirAll(sub, 0o755)
	e.fire(map[string]any{"hook_event_name": "Stop", "cwd": sub})
	if l := e.one(); l["project"] != e.project {
		t.Fatalf("%v", l)
	}
}
