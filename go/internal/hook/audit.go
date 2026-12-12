package hook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
	"github.com/robusta-build/rb-compound/go/internal/cli"
)

// RunAudit journals one hook event when the rbc.yaml of its cwd turns the audit on; it prints nothing and returns 0 whatever happens.
func RunAudit(stdio cli.Stdio, deps Deps) (code int) {
	defer func() { _ = recover() }()
	ev := parseEvent(readStdin(stdio.In))
	dataDir, _ := deps.Env("CLAUDE_PLUGIN_DATA")
	if dataDir == "" || ev.Cwd == "" || deps.Audit == nil || deps.AuditConfig == nil || !auditable(ev) {
		return 0
	}
	root := findProject(ev.Cwd)
	if root == "" {
		root = ev.Cwd
	}
	cfg, err := deps.AuditConfig(root)
	if err != nil || cfg.Audit == nil || !*cfg.Audit {
		return 0
	}
	now := time.Now
	if deps.Now != nil {
		now = deps.Now
	}
	journal := deps.Audit(dataDir, deps.Version)
	for _, l := range auditLines(ev) {
		l.At, l.Session = now(), ev.SessionID
		_ = journal.Append(l)
	}
	return 0
}

func auditable(ev Event) bool {
	switch ev.HookEventName {
	case "UserPromptSubmit", "Stop", "Notification", "PostToolUse":
		return true
	}
	return false
}

func ptr(s string) *string { return &s }

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// auditLines builds the lines of one event from the event alone; At and Session are set by the caller.
func auditLines(ev Event) []audit.Line {
	base := audit.Line{Project: findProject(ev.Cwd), Launcher: launcherOf(ev)}
	if ev.AgentType == "rbc:boss" && ev.AgentID != "" {
		base.Run = ptr(ev.AgentID)
	}
	switch ev.HookEventName {
	case "Stop":
		base.Kind = audit.KindStop
		return []audit.Line{base}
	case "Notification":
		if ev.NotificationType != "permission_prompt" {
			return nil
		}
		base.Kind = audit.KindPermission
		return []audit.Line{base}
	case "UserPromptSubmit":
		word := strings.ToLower(strings.TrimSpace(ev.Prompt))
		if !oneOf(audit.RelaunchWords, word) {
			return nil
		}
		base.Kind, base.Launcher, base.Agent = audit.KindRelaunch, "user", ptr(word)
		return []audit.Line{base}
	case "PostToolUse":
		return toolLines(ev, base)
	}
	return nil
}

func launcherOf(ev Event) string {
	if ev.AgentID != "" && ev.AgentType != "" {
		return ev.AgentType
	}
	return "main agent"
}

func toolLines(ev Event, base audit.Line) []audit.Line {
	var in map[string]json.RawMessage
	_ = json.Unmarshal(ev.ToolInput, &in)
	text := func(key string) string {
		var v string
		_ = json.Unmarshal(in[key], &v)
		return v
	}
	switch ev.ToolName {
	case "AskUserQuestion":
		base.Kind = audit.KindQuestion
		return []audit.Line{base}
	case "SendMessage":
		base.Kind, base.Agent = audit.KindMessage, nilIfEmpty(text("to"))
		return []audit.Line{base}
	case "Agent":
		return []audit.Line{callLine(ev, base, text("subagent_type"), text("prompt"))}
	case "Edit", "Write", "MultiEdit":
		return writeLines(ev, base, in, text("file_path"))
	case "Bash", "PowerShell":
		d := posix
		if ev.ToolName == "PowerShell" {
			d = powershell
		}
		return shellLines(commandField(ev.ToolInput), d, ev.Cwd, base)
	}
	return nil
}

var (
	slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	verbs  = map[string]string{"update": "update", "resolve": "resolve", "submit": "submit", "done": "done", "prepare": "prepare",
		"reopen": "reopen", "refine": "update", "land": "submit", "refresh": "create", "create": "create"}
	docSuffixes = []string{".epic.md", ".story.md", ".brainstorm.md", ".design.md", ".fix.md", ".bulk.md"}
)

func isDocument(path string) bool {
	for _, s := range docSuffixes {
		if strings.HasSuffix(path, s) {
			return true
		}
	}
	return false
}

func callLine(ev Event, base audit.Line, agent, prompt string) audit.Line {
	base.Kind, base.Agent = audit.KindCall, nilIfEmpty(agent)
	base.AgentID = agentIDOf(ev.ToolResponse)
	verb, target := readCall(base.Project, agent, prompt)
	base.Verb, base.Target = nilIfEmpty(verb), nilIfEmpty(target)
	base.Feature = featureOf(base.Project, target)
	return base
}

// readCall reads the verb and the target on the first prompt line naming the agent.
func readCall(project, agent, prompt string) (verb, target string) {
	if agent == "" {
		return "", ""
	}
	short := agent[strings.LastIndex(agent, ":")+1:]
	for _, line := range strings.Split(prompt, "\n") {
		i, n := indexWord(line, agent), len(agent)
		if i < 0 {
			if i, n = indexWord(line, short), len(short); i < 0 {
				continue
			}
		}
		words := strings.Fields(line[i+n:])
		if len(words) > 0 {
			if v, ok := verbs[strings.ToLower(words[0])]; ok {
				verb, words = v, words[1:]
			}
		}
		if len(words) > 0 {
			if w := strings.Trim(words[0], "`'\".,;:()"); isDocument(w) || slugRe.MatchString(w) && featureFolder(project, w) {
				target = w
			}
		}
		if verb == "" && target != "" {
			verb = "create"
		}
		return verb, target
	}
	return "", ""
}

func agentIDOf(response json.RawMessage) *string {
	var r map[string]json.RawMessage
	if json.Unmarshal(response, &r) != nil {
		return nil
	}
	for _, key := range []string{"agentId", "agent_id"} {
		var v string
		if json.Unmarshal(r[key], &v) == nil && v != "" {
			return &v
		}
	}
	return nil
}

func writeLines(ev Event, base audit.Line, in map[string]json.RawMessage, path string) []audit.Line {
	if ev.AgentID != "" || !isDocument(path) {
		return nil
	}
	var olds, news []string
	add := func(raw map[string]json.RawMessage) {
		var o, n string
		_ = json.Unmarshal(raw["old_string"], &o)
		_ = json.Unmarshal(raw["new_string"], &n)
		olds, news = append(olds, o), append(news, n)
	}
	add(in)
	var edits []map[string]json.RawMessage
	_ = json.Unmarshal(in["edits"], &edits)
	for _, e := range edits {
		add(e)
	}
	base.Kind, base.Verb, base.Target = audit.KindWrite, ptr("edit"), ptr(path)
	base.Agent = ptr(writeKind(strings.Join(olds, "\n"), strings.Join(news, "\n")))
	base.Feature = featureOf(base.Project, path)
	return []audit.Line{base}
}

var statusKey = regexp.MustCompile(`(?m)^(status|statusDate|commit):`)

func writeKind(old, new string) string {
	switch {
	case strings.Count(old, "- Answer:") > strings.Count(new, "- Answer:"):
		return "resolution"
	case statusKey.MatchString(old) || statusKey.MatchString(new):
		return "status-line"
	case strings.Contains(old, "## Progress") || strings.Contains(new, "## Progress"):
		return "progress-block"
	}
	return "unknown"
}

// findProject is the nearest ancestor of dir holding .git, file or folder; empty when none.
func findProject(dir string) string {
	for dir = filepath.Clean(dir); dir != ""; {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
	return ""
}

// featureOf is the feature of a target: the folder of a story, brainstorm, design or fix path, or a slug naming a feature folder without epic file.
func featureOf(project, target string) *string {
	switch {
	case target == "" || project == "":
		return nil
	case strings.HasSuffix(target, ".story.md") || strings.HasSuffix(target, ".brainstorm.md") || strings.HasSuffix(target, ".design.md") || strings.HasSuffix(target, ".fix.md"):
		return nilIfEmpty(filepath.Base(filepath.Dir(filepath.ToSlash(target))))
	case !slugRe.MatchString(target):
		return nil
	}
	for _, dir := range featureFolders(project, target) {
		if epics, _ := filepath.Glob(filepath.Join(dir, "*.epic.md")); len(epics) == 0 {
			return ptr(target)
		}
	}
	return nil
}

var wordChar = regexp.MustCompile(`[A-Za-z0-9_-]`)

// indexWord is the first place of name in line that is not inside a longer word, else -1.
func indexWord(line, name string) int {
	for from := 0; from < len(line); {
		i := strings.Index(line[from:], name)
		if i < 0 {
			return -1
		}
		i += from
		end := i + len(name)
		if (i == 0 || !wordChar.MatchString(line[i-1:i])) && (end == len(line) || !wordChar.MatchString(line[end:end+1])) {
			return i
		}
		from = i + 1
	}
	return -1
}

// featureFolders lists features/<slug> and features/*/<slug> that are folders of the project.
func featureFolders(project, slug string) []string {
	if project == "" {
		return nil
	}
	features := filepath.Join(project, "features")
	nested, _ := filepath.Glob(filepath.Join(features, "*", slug))
	var out []string
	for _, dir := range append([]string{filepath.Join(features, slug)}, nested...) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			out = append(out, dir)
		}
	}
	return out
}

func featureFolder(project, slug string) bool { return len(featureFolders(project, slug)) > 0 }
