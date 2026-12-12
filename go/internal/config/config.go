// Package config — reads and validates `rbc.yaml` at the project root, all or nothing: agent levels and harness defaults.
//
// Design: features/agent-iteration-3/project-config/project-config.design.md
// Requirements: R-PROJECTCONFIG-01, R-PROJECTCONFIG-02, R-PROJECTCONFIG-03, R-PROJECTCONFIG-04, R-PROJECTCONFIG-05, R-PROJECTCONFIG-21, R-PROJECTCONFIG-22, R-PROJECTCONFIG-23, R-PROJECTCONFIG-24
//
// Design: features/agent-iteration-3/ticket-key/ticket-key.design.md
// Requirements: R-TICKETKEY-21, R-TICKETKEY-22, R-TICKETKEY-23, R-TICKETKEY-25
//
// Design: features/agent-iteration-3/no-git-flow/no-git-flow.design.md
// Requirements: R-NOGITFLOW-41
//
// Design: features/agent-iteration-3/version-key/version-key.design.md
// Requirements: R-VERSIONKEY-61, R-VERSIONKEY-62
//
// Design: features/agent-iteration-3/audit-journal/audit-journal.design.md
// Requirements: R-AUDITJOURNAL-81, R-AUDITJOURNAL-82
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// File is the name of the project configuration file.
const File = "rbc.yaml"

type Model string
type Effort string

// Level is the model and effort of one agent; an empty field is not set.
type Level struct {
	Model  Model
	Effort Effort
}

// SettingsOverride holds the settings of rbc.yaml; a nil field reads the built-in default.
type SettingsOverride struct {
	RloqAnswer, StopRight *string
	PullRequest           *bool
}

type DeliveryOverride struct {
	Merge *string
	Tidy  *bool
}

type BudgetsOverride struct{ FixRounds, HookRelaunches, Minutes *int }

type ReplayOverride struct{ Budget *float64 }

// StoriesOverride holds the stories section of rbc.yaml; a nil field reads the default.
type StoriesOverride struct{ TicketRequired *bool }

// Config is the content of a valid rbc.yaml, empty when the file is absent.
type Config struct {
	Agents   map[string]Level
	Settings SettingsOverride
	Delivery DeliveryOverride
	Budgets  BudgetsOverride
	Replay   ReplayOverride
	Stories  StoriesOverride
	Audit    *bool // nil: absent, the audit is off
}

type Source string

const (
	FromFile Source = "rbc.yaml"
	Default  Source = "default"
	Session  Source = "session"
)

// Value is one effective field with its source; Value is empty for the session source.
type Value struct {
	Key    string
	Source Source
	Value  string
}

// KeyError names the dotted key path and the value as written.
type KeyError struct{ Key, Value, Reason string }

func (e *KeyError) Error() string { return e.Key + ": " + e.Value + ": " + e.Reason }

var (
	// ErrUnreadable wraps a file that is not YAML, a top level that is not a mapping, or an I/O error.
	ErrUnreadable = errors.New("unreadable")
	ErrExists     = errors.New("rbc.yaml exists")
)

// The closed sets of the file, read by the harness validation too.
var (
	Models      = []string{"sonnet", "opus", "haiku", "fable"}
	Efforts     = []string{"low", "medium", "high", "xhigh", "max"}
	RloqAnswers = []string{"human", "boss"}
	StopRights  = []string{"free", "stop-list"}
	Merges      = []string{"none", "auto-to-develop"}
)

// Root is the git top level of dir, dir itself outside a repository.
func Root(dir string) string {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir
	out, err := cmd.Output()
	if top := strings.TrimRight(string(out), "\r\n"); err == nil && top != "" {
		return filepath.FromSlash(top)
	}
	return dir
}

// Load reads <root>/rbc.yaml: an absent, empty or comments-only file is an empty Config; else a *KeyError or ErrUnreadable, never a partial Config.
func Load(root string) (Config, error) {
	data, err := os.ReadFile(filepath.Join(root, File))
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, unreadable(err.Error())
	}
	var doc yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return Config{}, nil
		}
		return Config{}, unreadable(strings.Join(strings.Fields(err.Error()), " "))
	}
	top := resolve(doc.Content[0])
	if isNull(top) {
		return Config{}, nil
	}
	if top.Kind != yaml.MappingNode {
		return Config{}, unreadable("the top level is not a mapping")
	}
	return decode(top)
}

func unreadable(reason string) error { return fmt.Errorf("%w: %s", ErrUnreadable, reason) }

func resolve(n *yaml.Node) *yaml.Node {
	for n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

func isNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.Tag == "!!null" }

func written(n *yaml.Node) string {
	switch {
	case isNull(n):
		return "null"
	case n.Kind == yaml.MappingNode && len(n.Content) == 0:
		return "{}"
	case n.Kind == yaml.MappingNode:
		return "{…}"
	case n.Kind == yaml.SequenceNode && len(n.Content) == 0:
		return "[]"
	case n.Kind == yaml.SequenceNode:
		return "[…]"
	}
	return n.Value
}

type entry struct {
	name  string
	key   *yaml.Node
	value *yaml.Node
}

func entries(path string, m *yaml.Node) ([]entry, error) {
	var out []entry
	seen := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := resolve(m.Content[i]), resolve(m.Content[i+1])
		name := k.Value
		if k.Kind != yaml.ScalarNode {
			return nil, &KeyError{path, written(k), "key must be a name"}
		}
		if seen[name] {
			return nil, &KeyError{join(path, name), written(v), "duplicate key"}
		}
		seen[name] = true
		out = append(out, entry{name, k, v})
	}
	return out, nil
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

func oneOf(set []string, n *yaml.Node) bool {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!str" {
		return false
	}
	for _, s := range set {
		if s == n.Value {
			return true
		}
	}
	return false
}

func mustBe(set []string) string {
	if len(set) == 2 {
		return "must be " + set[0] + " or " + set[1]
	}
	return "must be " + strings.Join(set[:len(set)-1], ", ") + " or " + set[len(set)-1]
}

func intValue(n *yaml.Node) (int, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!int" {
		return 0, false
	}
	v, err := strconv.Atoi(n.Value)
	return v, err == nil && v >= 0
}

// Line is the one-line message of a Load error, prefixed by the file name.
func Line(err error) string {
	return "rbc.yaml: " + strings.Join(strings.Fields(err.Error()), " ")
}
