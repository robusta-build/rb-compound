package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testTemplate = `{"permissions":{"allow":["Bash(git status *)","PowerShell(git status *)"],"deny":["Bash(git push * develop)","PowerShell(git push * develop)"]}}`

type permissionsDirs struct{ config, project, template string }

func permissionsFixture(t *testing.T, user, project, local string) permissionsDirs {
	t.Helper()
	root := t.TempDir()
	d := permissionsDirs{config: filepath.Join(root, "config"), project: filepath.Join(root, "project"), template: filepath.Join(root, "template.json")}
	write := func(path, content string) {
		if content == "" {
			return
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(d.template, testTemplate)
	write(filepath.Join(d.config, "settings.json"), user)
	write(filepath.Join(d.project, ".claude", "settings.json"), project)
	write(filepath.Join(d.project, ".claude", "settings.local.json"), local)
	return d
}

func (d permissionsDirs) check(t *testing.T) []string {
	t.Helper()
	failures, err := CheckPermissions(PermissionsInput{Template: d.template, ConfigDir: d.config, Project: d.project})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, f := range failures {
		lines = append(lines, f.Line())
	}
	return lines
}

func settings(allow, deny string) string {
	return `{"permissions":{"allow":[` + allow + `],"deny":[` + deny + `]}}`
}

func TestCheckPermissionsConformingUnionOfThreeFiles(t *testing.T) {
	d := permissionsFixture(t,
		settings(`"Bash(git status *)"`, ""),
		settings(`"PowerShell(git status *)"`, `"Bash(git push * develop)"`),
		settings("", `"PowerShell(git push * develop)"`))
	if lines := d.check(t); len(lines) != 0 {
		t.Fatalf("got %v", lines)
	}
}

func TestCheckPermissionsMissingRulesInTemplateOrder(t *testing.T) {
	d := permissionsFixture(t, `{}`, "", "")
	want := []string{
		"missing allow Bash(git status *)", "missing allow PowerShell(git status *)",
		"missing deny Bash(git push * develop)", "missing deny PowerShell(git push * develop)",
	}
	if got := d.check(t); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v", got)
	}
}

func TestCheckPermissionsSameStringInTheSameListOnly(t *testing.T) {
	d := permissionsFixture(t, settings(`"Bash(git push * develop)","Bash(git status *)","PowerShell(git status *)"`, `"Bash(git status *)"`), "", "")
	got := strings.Join(d.check(t), "|")
	if !strings.Contains(got, "missing deny Bash(git push * develop)") {
		t.Errorf("a rule sitting in the other list counted as present: %v", got)
	}
}

func TestCheckPermissionsExtraPushAllow(t *testing.T) {
	cases := []struct {
		rule  string
		extra bool
	}{
		{"Bash", true}, {"Bash(*)", true}, {"PowerShell", true}, {"PowerShell(*)", true},
		{"Bash(git push *)", true}, {"Bash(git push origin feature/x)", true}, {"Bash(git -C * push *)", true},
		{"Bash(git:*)", true}, {"Bash(git *)", true}, {"Bash(git push:*)", true}, {"PowerShell(GIT PUSH *)", true},
		{"Bash(git status *)", false}, {"Bash(git commit *)", false}, {"Read(*)", false}, {"Bash(npm test)", false},
		{"Bash(echo push git)", false}, {"WebFetch", false},
	}
	for _, c := range cases {
		d := permissionsFixture(t, settings(`"Bash(git status *)","PowerShell(git status *)","`+c.rule+`"`, `"Bash(git push * develop)","PowerShell(git push * develop)"`), "", "")
		got := strings.Join(d.check(t), "|")
		if has := strings.Contains(got, "extra allow "+c.rule); has != c.extra {
			t.Errorf("%s: extra=%v want %v (%s)", c.rule, has, c.extra, got)
		}
	}
}

func TestCheckPermissionsExtraLinesNameTheFileAndKeepFileOrder(t *testing.T) {
	d := permissionsFixture(t, settings(`"Bash(git status *)","PowerShell(git status *)","Bash"`, `"Bash(git push * develop)","PowerShell(git push * develop)"`),
		settings(`"Bash(git push *)"`, ""), settings(`"Bash(git push *)"`, ""))
	got := d.check(t)
	want := []string{
		"extra allow Bash (" + filepath.Join(d.config, "settings.json") + ")",
		"extra allow Bash(git push *) (" + filepath.Join(d.project, ".claude", "settings.json") + ")",
		"extra allow Bash(git push *) (" + filepath.Join(d.project, ".claude", "settings.local.json") + ")",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v", got)
	}
}

func TestCheckPermissionsErrors(t *testing.T) {
	d := permissionsFixture(t, "{broken", "", "")
	if _, err := CheckPermissions(PermissionsInput{Template: d.template, ConfigDir: d.config, Project: d.project}); err == nil || !strings.Contains(err.Error(), "settings.json") {
		t.Errorf("invalid settings file not named: %v", err)
	}
	d = permissionsFixture(t, "", "", "")
	if _, err := CheckPermissions(PermissionsInput{Template: filepath.Join(d.config, "absent.json"), ConfigDir: d.config, Project: d.project}); err == nil {
		t.Error("absent template accepted")
	}
	_ = os.WriteFile(d.template, []byte(`{"permissions":{"allow":3}}`), 0o644)
	if _, err := CheckPermissions(PermissionsInput{Template: d.template, ConfigDir: d.config, Project: d.project}); err == nil {
		t.Error("invalid template accepted")
	}
}

func TestPermissionsTemplateOfThePlugin(t *testing.T) {
	template := filepath.Join("..", "..", "..", "hooks", "permissions.template.json")
	d := permissionsFixture(t, "", "", "")
	failures, err := CheckPermissions(PermissionsInput{Template: template, ConfigDir: d.config, Project: d.project})
	if err != nil {
		t.Fatal(err)
	}
	var allow, deny []string
	for _, f := range failures {
		switch f.Reason {
		case MissingAllow:
			allow = append(allow, f.Rule)
		case MissingDeny:
			deny = append(deny, f.Rule)
		}
	}
	if len(allow) != 16 || len(deny) != 16 {
		t.Fatalf("allow %d deny %d", len(allow), len(deny))
	}
	if allow[0] != "Bash(git status *)" || allow[8] != "PowerShell(git status *)" || deny[7] != "Bash(git push --mirror*)" || deny[15] != "PowerShell(git push --mirror*)" {
		t.Errorf("order: %v %v", allow, deny)
	}
	for _, r := range allow {
		if strings.Contains(r, "push") {
			t.Errorf("rule allowing push: %s", r)
		}
	}
}
