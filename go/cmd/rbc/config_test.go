package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

func runConfig(t *testing.T, cwd string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := configCommand{Cwd: cwd}.Run(args, cli.Stdio{In: strings.NewReader(""), Out: &out, Err: &errb})
	return code, out.String(), errb.String()
}

func putRbc(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "rbc.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConfigCheck(t *testing.T) {
	dir := t.TempDir()
	if code, out, _ := runConfig(t, dir, "check"); code != 0 || out != "" {
		t.Fatalf("absent: %d %q", code, out)
	}
	putRbc(t, dir, "# only comments\n")
	if code, out, _ := runConfig(t, dir, "check", dir); code != 0 || out != "" {
		t.Fatalf("comments: %d %q", code, out)
	}
	putRbc(t, dir, "agents:\n  bsman: {model: gpt-5}\n")
	code, out, _ := runConfig(t, dir, "check")
	if code != 1 || out != "rbc.yaml: agents.bsman.model: gpt-5: must be sonnet, opus, haiku or fable\n" {
		t.Fatalf("invalid: %d %q", code, out)
	}
	putRbc(t, dir, "- list\n")
	if code, out, _ := runConfig(t, dir, "check"); code != 1 || !strings.HasPrefix(out, "rbc.yaml: unreadable: ") {
		t.Fatalf("unreadable: %d %q", code, out)
	}
}

func TestConfigUsage(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{}, {"nope"}, {"check", "--x"}, {"check", filepath.Join(dir, "missing")}, {"check", dir, "extra"}} {
		if code, out, errs := runConfig(t, dir, args...); code != 5 || out != "" || strings.Count(errs, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
}

func TestConfigShow(t *testing.T) {
	dir := t.TempDir()
	putRbc(t, dir, "agents:\n  bsman: {model: fable}\nbudgets: {fixRounds: 8}\n")
	code, out, _ := runConfig(t, dir, "show")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(lines) != 39 || lines[0] != "agents.boss.model session" {
		t.Fatalf("%d, %d lines, %q", code, len(lines), lines[0])
	}
	for _, want := range []string{"agents.bsman.model rbc.yaml fable", "agents.bsman.effort session", "settings.rloqAnswer default boss", "budgets.fixRounds rbc.yaml 8", "replay.budget default 25", "stories.ticketRequired default false", "audit default false"} {
		if !strings.Contains("\n"+out, "\n"+want+"\n") {
			t.Errorf("missing %q", want)
		}
	}
	putRbc(t, dir, "bad: 1\n")
	if code, out, _ := runConfig(t, dir, "show"); code != 1 || out != "rbc.yaml: bad: 1: unknown key\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestConfigInitWritesTemplateThenRefuses(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := runConfig(t, dir, "init")
	path := filepath.Join(dir, "rbc.yaml")
	if code != 0 || strings.TrimSpace(out) != path {
		t.Fatalf("%d %q", code, out)
	}
	before, _ := os.ReadFile(path)
	if code, out, _ := runConfig(t, dir, "check"); code != 0 || out != "" {
		t.Fatalf("template invalid: %q", out)
	}
	code, out, errs := runConfig(t, dir, "init")
	after, _ := os.ReadFile(path)
	if code != 1 || out != "" || !strings.HasPrefix(errs, "rbc.yaml exists: ") || !bytes.Equal(before, after) {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestHarnessWriteOnInvalidRbcYamlExitsOneWritingNothing(t *testing.T) {
	dir := harnessRepo(t)
	putRbc(t, dir, "budgets: {minutes: -3}\n")
	code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "x")
	if code != 1 || out != "" || errOut != "rbc.yaml: budgets.minutes: -3: must be an integer >= 0\n" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness-state.json")); !os.IsNotExist(err) {
		t.Fatal("state file written")
	}
}

func TestConfigCheckErrorStaysOnOneLine(t *testing.T) {
	dir := t.TempDir()
	putRbc(t, dir, "settings: {rloqAnswer: \"a\\nb\"}\n")
	if _, out, _ := runConfig(t, dir, "check"); strings.Count(out, "\n") != 1 {
		t.Fatalf("%q", out)
	}
}

func TestConfigGet(t *testing.T) {
	dir := t.TempDir()
	if code, out, _ := runConfig(t, dir, "get", "stories.ticketRequired"); code != 0 || out != "false\n" {
		t.Fatalf("default: %d %q", code, out)
	}
	putRbc(t, dir, "stories: {ticketRequired: true}\nbudgets: {fixRounds: 8}\nagents:\n  bsman: {model: fable}\n")
	for key, want := range map[string]string{"stories.ticketRequired": "true\n", "budgets.fixRounds": "8\n", "agents.bsman.model": "fable\n", "agents.boss.model": "session\n"} {
		if code, out, _ := runConfig(t, dir, "get", key, dir); code != 0 || out != want {
			t.Errorf("%s: %d %q", key, code, out)
		}
	}
	for _, args := range [][]string{{"get"}, {"get", "nope"}, {"get", "stories.ticketRequired", dir, "extra"}} {
		if code, out, errs := runConfig(t, dir, args...); code != 5 || out != "" || strings.Count(errs, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
	putRbc(t, dir, "stories: {ticketRequired: yes}\n")
	code, out, errs := runConfig(t, dir, "get", "stories.ticketRequired")
	if code != 1 || out != "" || errs != "rbc.yaml: stories.ticketRequired: yes: must be true or false\n" {
		t.Fatalf("invalid: %d %q %q", code, out, errs)
	}
}

func TestConfigCheckRefusesABadTicketRequired(t *testing.T) {
	dir := t.TempDir()
	putRbc(t, dir, "stories: {ticketRequired: maybe}\n")
	if code, out, _ := runConfig(t, dir, "check"); code != 1 || out != "rbc.yaml: stories.ticketRequired: maybe: must be true or false\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestConfigCheckNamesAnInvalidAuditValue(t *testing.T) {
	dir := t.TempDir()
	putRbc(t, dir, "audit: maybe\n")
	if code, out, _ := runConfig(t, dir, "check"); code != 1 || out != "rbc.yaml: audit: maybe: must be true or false\n" {
		t.Fatalf("%d %q", code, out)
	}
	putRbc(t, dir, "audit: true\n")
	if code, out, _ := runConfig(t, dir, "show"); code != 0 || !strings.Contains("\n"+out, "\naudit rbc.yaml true\n") {
		t.Fatalf("%d %q", code, out)
	}
}
