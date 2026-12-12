package hook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/config"
)

const (
	welcomeMarker  = "welcome-shown"
	welcomeMessage = "Welcome to Compound: https://robusta.build/rbcompound. An optional rbc.yaml at the project root sets agent levels and harness defaults; rbc config init writes its template."
)

// levels reads rbc.yaml at this event: the table of the overridden agents, or the warning of an invalid file; both empty without Deps.Config or without override.
func levels(deps Deps, cwd string) (table, warning string) {
	if deps.Config == nil {
		return "", ""
	}
	cfg, err := deps.Config(cwd)
	if err != nil {
		return "", config.Line(err) + "; agent levels not injected"
	}
	return levelsTable(cfg), ""
}

func levelsTable(cfg config.Config) string {
	var rows []string
	for _, a := range config.Agents() {
		l, ok := cfg.Agents[a.Name]
		if !ok {
			continue
		}
		model, effort := "model of the session", "no effort (pass none)"
		if l.Model != "" {
			model = "model " + string(l.Model)
		}
		if l.Effort != "" {
			effort = "effort " + string(l.Effort)
		}
		rows = append(rows, fmt.Sprintf("- rbc:%s: %s, %s", a.Name, model, effort))
	}
	if len(rows) == 0 {
		return ""
	}
	return "Agent levels (rbc.yaml). On each Agent call, pass `model` and `effort` from this table; for an agent with no row, pass the model and effort of the session.\n" +
		strings.Join(rows, "\n") + "\nOther agents: model and effort of the session."
}

// welcomeOf is the welcome message of the first interactive startup after installation, once per CLAUDE_PLUGIN_DATA; empty when the marker cannot be created.
func welcomeOf(source string, env Env) string {
	if source != "startup" || !interactive(env) {
		return ""
	}
	dir, _ := env("CLAUDE_PLUGIN_DATA")
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		return ""
	}
	f, err := os.OpenFile(filepath.Join(dir, welcomeMarker), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return ""
	}
	f.Close()
	return welcomeMessage
}

func joinLines(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "\n")
}
