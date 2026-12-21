package bulker_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// The usage text, the version and the usage errors are those of the TypeScript command, byte for byte.

func TestHelpAndVersion(t *testing.T) {
	root := newProject(t)
	for _, args := range [][]string{{"--help"}, {"-h"}, {"--help", "--nope"}, {"x", "--help"}} {
		got := runCLI(root, args...)
		eq(t, strings.Join(args, " "), got.out, golden(t, "cli", "help.out"))
		if got.code != 0 || got.err != "" {
			t.Errorf("%v: exit %d, stderr %q", args, got.code, got.err)
		}
	}
	for _, args := range [][]string{{"--version"}, {"-V"}, {"x", "-V"}} {
		got := runCLI(root, args...)
		eq(t, strings.Join(args, " "), got.out, "0.7.0\n")
		eq(t, "version", got.out, golden(t, "cli", "version.out"))
	}
	if got := runCLI(root, "--version", "--help"); got.out != "0.7.0\n" {
		t.Errorf("the first of --version and --help wins: %q", got.out)
	}
}

func TestUsageErrorsPrintTheErrorThenTheUsageOnStderrAndExit1(t *testing.T) {
	root := newProject(t)
	cases := map[string][]string{
		"no-target.err":           {},
		"resolve-no-target.err":   {"resolve"},
		"two-targets.err":         {"a", "b"},
		"resolve-two-targets.err": {"resolve", "a", "b"},
		"unknown-option.err":      {"--nope", "a"},
		"refresh-no-target.err":   {"refresh"},
		"no-form.err":             {"a"},
		"refresh-no-form.err":     {"refresh", "a", "--json"},
		"resolve-form.err":        {"resolve", "a", "--yaml"},
		"convert-form.err":        {"convert", "a.bulk.md", "--to", "yaml", "--markdown"},
		"convert-no-to.err":       {"convert", "a.bulk.md"},
		"convert-unknown-to.err":  {"convert", "a.bulk.md", "--to", "json"},
		"convert-same-form.err":   {"convert", "a.bulk.yaml", "--to", "yaml"},
		"convert-not-a-bulk.err":  {"convert", "a.epic.md", "--to", "md"},
		"convert-no-file.err":     {"convert", "--to", "md"},
		"to-outside-convert.err":  {"a", "--markdown", "--to", "md"},
		"convert-if-exists.err":   {"convert", "a.bulk.md", "--to", "yaml", "--if-exists"},
		"show-option.err":         {"show", "a", "--json"},
		"show-no-target.err":      {"show"},
		"show-two-targets.err":    {"show", "a", "b"},
	}
	for file, args := range cases {
		got := runCLI(root, args...)
		if got.code != 1 || got.out != "" {
			t.Errorf("%v: exit %d, stdout %q", args, got.code, got.out)
		}
		eq(t, file, got.err, golden(t, "cli", file))
	}
}

func TestUnknownTargetIsAUsageRefusalWithItsWarningOnStderr(t *testing.T) {
	root := newProject(t)
	prose := runCLI(root, "features/nope", "--markdown")
	if prose.code != 1 {
		t.Errorf("exit %d", prose.code)
	}
	eq(t, "stdout", prose.out, golden(t, "cli", "not-found.out"))
	eq(t, "stderr", prose.err, golden(t, "cli", "not-found.err"))
	asJSON := runCLI(root, "features/nope", "--markdown", "--json")
	eq(t, "json", asJSON.out, golden(t, "cli", "not-found.json"))
	eq(t, "json stderr", asJSON.err, "")
	if asJSON.code != 1 {
		t.Errorf("exit %d", asJSON.code)
	}
}

func TestRefreshIsAHiddenAliasOfTheGathering(t *testing.T) {
	root := newProject(t)
	dir := filepath.Join(root, "features", "x")
	write(t, filepath.Join(dir, "x.story.md"), "# S\n\n## Open Questions & Gaps\n\n- OQ-ABCDEF-1: q?\n- Answer:\n")
	plain := runCLI(root, dir, "--markdown", "--json", "--dry-run")
	alias := runCLI(root, "refresh", dir, "--markdown", "--json", "--dry-run")
	eq(t, "alias", alias.out, plain.out)
	if !strings.Contains(plain.out, `"phase": "refresh"`) {
		t.Errorf("phase: %s", plain.out)
	}
}

func TestFlagsMayComeAnywhere(t *testing.T) {
	root := newProject(t)
	dir := filepath.Join(root, "features", "x")
	write(t, filepath.Join(dir, "x.story.md"), "# S\n\n## Open Questions & Gaps\n\n- OQ-ABCDEF-1: q?\n- Answer:\n")
	a := runCLI(root, "--dry-run", "resolve", "--json", dir)
	b := runCLI(root, "resolve", dir, "--json", "--dry-run")
	eq(t, "order", a.out, b.out)
	if !strings.Contains(a.out, `"phase": "resolve"`) {
		t.Errorf("phase: %s", a.out)
	}
}

func TestProseReportNamesInvocationAndDryRun(t *testing.T) {
	root := newProject(t)
	dir := filepath.Join(root, "features", "x")
	write(t, filepath.Join(dir, "x.story.md"), "# S\n\n## Open Questions & Gaps\n\n- OQ-ABCDEF-1: q?\n- Answer:\n")
	got := runCLI(root, "resolve", dir, "--dry-run")
	want := "bulker resolve --dry-run — " + dir + "\n" +
		"bulk: written (" + filepath.Join(dir, "x.bulk.md") + ")\n" +
		"Pending:\n  - OQ-ABCDEF-1 — x.story.md\n" +
		"Warnings:\n  - no bulk at " + filepath.Join(dir, "x.bulk.md") + " — nothing to resolve, gathered from the sources\n" +
		"exit 0\n"
	eq(t, "prose", got.out, want)
	if got.err != "" || got.code != 0 {
		t.Errorf("stderr %q exit %d", got.err, got.code)
	}
	if exists(filepath.Join(dir, "x.bulk.md")) {
		t.Error("--dry-run wrote the bulk")
	}
}
