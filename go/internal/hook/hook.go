// Package hook — the SessionStart hook: the body of compound-routine as session context, and the free-version reminder.
//
// Design: features/frontmatter/frontmatter-hook/frontmatter-hook.design.md
// Requirements: R-FRONTHOOK-02, R-FRONTHOOK-21, R-FRONTHOOK-22, R-FRONTHOOK-23, R-FRONTHOOK-24, R-FRONTHOOK-41, R-FRONTHOOK-42, R-FRONTHOOK-43, R-FRONTHOOK-44, R-FRONTHOOK-45, R-FRONTHOOK-46, R-FRONTHOOK-61
package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

const (
	contextCap    = 10000
	rootToken     = "${CLAUDE_PLUGIN_ROOT}"
	header        = "rb-compound:compound-routine is loaded below; do not load it again with the Skill tool."
	skillPath     = "skills/compound-routine/SKILL.md"
	reminderOneIn = 40
)

// Env looks up one environment variable; ok is false when it is unset. os.LookupEnv satisfies it.
type Env func(key string) (value string, ok bool)

// Draw returns a number in [0, 1). rand.Float64 of math/rand/v2 satisfies it.
type Draw func() float64

type output struct {
	SystemMessage      string             `json:"systemMessage,omitempty"`
	HookSpecificOutput hookSpecificOutput `json:"hookSpecificOutput"`
}

type hookSpecificOutput struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

// Run is the SessionStart hook: the JSON on stdio.Out and 0, or one line on stdio.Err, nothing on stdio.Out, and 1.
func Run(stdio cli.Stdio, env Env, executable func() (string, error), draw Draw) int {
	root, err := pluginRoot(env, executable)
	if err == nil {
		var context string
		if context, err = sessionContext(root); err == nil {
			out := output{
				SystemMessage:      reminderOf(stdio.In, env, draw),
				HookSpecificOutput: hookSpecificOutput{"SessionStart", context},
			}
			enc := json.NewEncoder(stdio.Out)
			enc.SetEscapeHTML(false)
			if err = enc.Encode(out); err == nil {
				return 0
			}
		}
	}
	fmt.Fprintf(stdio.Err, "rb-compound hook: %s\n", err)
	return 1
}

func pluginRoot(env Env, executable func() (string, error)) (string, error) {
	if v, ok := env("CLAUDE_PLUGIN_ROOT"); ok && v != "" {
		return v, nil
	}
	path, err := executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return "", fmt.Errorf("cannot locate the plugin folder: %w", err)
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(path))), nil
}

func sessionContext(root string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(skillPath)))
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return "", fmt.Errorf("cannot read %s: %w", skillPath, err)
	}
	body, err := bodyOf(string(raw))
	if err != nil {
		return "", err
	}
	context := header + "\n" + strings.ReplaceAll(body, rootToken, root)
	if n := utf8.RuneCountInString(context); n > contextCap {
		return "", fmt.Errorf("context of %d characters exceeds %d; compound-routine loads by its description", n, contextCap)
	}
	return context, nil
}

// bodyOf drops the header only when line 1 is exactly "---", then the leading lines of spaces and tabs.
func bodyOf(text string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	start := 0
	if lines[0] == "---" {
		close := -1
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				close = i
				break
			}
		}
		if close == -1 {
			return "", fmt.Errorf("the front matter of %s is never closed", skillPath)
		}
		start = close + 1
	}
	body := strings.Join(lines[start:], "\n")
	for {
		nl := strings.IndexByte(body, '\n')
		if nl < 0 || strings.Trim(body[:nl], " \t") != "" {
			return body, nil
		}
		body = body[nl+1:]
	}
}

// reminderOf is the systemMessage of this start, or empty; it never fails and never panics.
func reminderOf(in io.Reader, env Env, draw Draw) (message string) {
	defer func() {
		if recover() != nil {
			message = ""
		}
	}()
	if sourceOf(readStdin(in)) != "startup" || !interactive(env) {
		return ""
	}
	raw, _ := env("CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER")
	state := readLicense(raw)
	if state.kind == "valid" || !(draw() < 1.0/reminderOneIn) {
		return ""
	}
	return reminderText(state)
}

func readStdin(in io.Reader) string {
	if in == nil {
		return ""
	}
	if f, ok := in.(*os.File); ok {
		if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
			return ""
		}
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return ""
	}
	return string(b)
}

func sourceOf(stdin string) string {
	var input map[string]any
	if json.Unmarshal([]byte(stdin), &input) != nil {
		return ""
	}
	source, _ := input["source"].(string)
	return source
}
