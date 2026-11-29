package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// PermissionsInput names the files compared: the plugin template, the config directory, the worktree root.
type PermissionsInput struct {
	Template  string // the plugin's hooks/permissions.template.json
	ConfigDir string // $CLAUDE_CONFIG_DIR, else ~/.claude
	Project   string // worktree root, else the working directory
}

// PermissionReason is the kind of a permission failure.
type PermissionReason string

const (
	MissingAllow   PermissionReason = "missing allow"
	MissingDeny    PermissionReason = "missing deny"
	ExtraPushAllow PermissionReason = "extra allow"
)

// PermissionFailure is one rule of the template missing, or one allow rule of the settings opening git push.
type PermissionFailure struct {
	Reason PermissionReason
	Rule   string
	Source string // settings file holding the rule, ExtraPushAllow only
}

// Line is the printed form of the failure.
func (f PermissionFailure) Line() string {
	if f.Reason == ExtraPushAllow {
		return fmt.Sprintf("%s %s (%s)", f.Reason, f.Rule, f.Source)
	}
	return fmt.Sprintf("%s %s", f.Reason, f.Rule)
}

type permissionLists struct {
	Permissions struct {
		Allow []string `json:"allow"`
		Deny  []string `json:"deny"`
	} `json:"permissions"`
}

func readPermissions(path string, mustExist bool) (permissionLists, error) {
	var lists permissionLists
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && !mustExist {
		return lists, nil
	}
	if err != nil {
		return lists, err
	}
	if err := json.Unmarshal(data, &lists); err != nil {
		return lists, fmt.Errorf("%s: invalid settings: %w", path, err)
	}
	return lists, nil
}

// CheckPermissions compares the union of the three settings files with the template; empty means conforming.
func CheckPermissions(in PermissionsInput) ([]PermissionFailure, error) {
	template, err := readPermissions(in.Template, true)
	if err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	paths := []string{
		filepath.Join(in.ConfigDir, "settings.json"),
		filepath.Join(in.Project, ".claude", "settings.json"),
		filepath.Join(in.Project, ".claude", "settings.local.json"),
	}
	files := make([]permissionLists, len(paths))
	allow, deny := map[string]bool{}, map[string]bool{}
	for i, p := range paths {
		if files[i], err = readPermissions(p, false); err != nil {
			return nil, err
		}
		for _, r := range files[i].Permissions.Allow {
			allow[r] = true
		}
		for _, r := range files[i].Permissions.Deny {
			deny[r] = true
		}
	}
	var out []PermissionFailure
	for _, r := range template.Permissions.Allow {
		if !allow[r] {
			out = append(out, PermissionFailure{Reason: MissingAllow, Rule: r})
		}
	}
	for _, r := range template.Permissions.Deny {
		if !deny[r] {
			out = append(out, PermissionFailure{Reason: MissingDeny, Rule: r})
		}
	}
	inTemplate := map[string]bool{}
	for _, r := range template.Permissions.Allow {
		inTemplate[r] = true
	}
	for i, p := range paths {
		for _, r := range files[i].Permissions.Allow {
			if !inTemplate[r] && opensPush(r) {
				out = append(out, PermissionFailure{Reason: ExtraPushAllow, Rule: r, Source: p})
			}
		}
	}
	return out, nil
}

var ruleShape = regexp.MustCompile(`^(Bash|PowerShell)(?:\((.*)\))?$`)

var pushSamples = []string{"git push", "git push origin develop", "git -C x push origin main", "git -c k=v push origin master"}

// opensPush is true for an allow rule of Bash or PowerShell that may let a push of a protected branch through.
func opensPush(rule string) bool {
	m := ruleShape.FindStringSubmatch(rule)
	if m == nil {
		return false
	}
	tool, spec := m[1], m[2]
	if !strings.Contains(rule, "(") || strings.TrimSpace(spec) == "*" {
		return true
	}
	if tool == "PowerShell" {
		spec = strings.ToLower(spec)
	}
	words := strings.Fields(strings.TrimSuffix(spec, ":*"))
	gitAt := -1
	for i, w := range words {
		if gitAt < 0 && w == "git" {
			gitAt = i
		} else if gitAt >= 0 && w == "push" {
			return true
		}
	}
	pattern := spec
	if strings.HasSuffix(pattern, ":*") {
		pattern = strings.TrimSuffix(pattern, ":*") + "*"
	}
	for _, sample := range pushSamples {
		if globMatch(pattern, sample) {
			return true
		}
	}
	return false
}

// globMatch matches text against pattern, where `*` is any text.
func globMatch(pattern, text string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == text
	}
	if !strings.HasPrefix(text, parts[0]) {
		return false
	}
	text = text[len(parts[0]):]
	for _, mid := range parts[1 : len(parts)-1] {
		at := strings.Index(text, mid)
		if at < 0 {
			return false
		}
		text = text[at+len(mid):]
	}
	return strings.HasSuffix(text, parts[len(parts)-1])
}
