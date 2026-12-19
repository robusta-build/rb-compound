package bulker_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Scenario: the outputs of the TypeScript bulker, run once with the date 2026-08-08 on the corpus of
// real Compound documents and on a synthetic epic (every kind, ordering, keyless, legacy heading,
// unparsable document), are frozen in testdata/. The Go version replays them byte for byte.

func gatherFeatures(t *testing.T) map[string]string {
	t.Helper()
	features := map[string]string{}
	entries, err := os.ReadDir("testdata/golden")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		features["testdata/corpus/"+e.Name()] = "testdata/golden/" + e.Name()
	}
	features["testdata/synthetic/in/multi"] = "testdata/synthetic/golden"
	return features
}

func TestGatherReplaysTheFrozenTypeScriptOutputs(t *testing.T) {
	for src, gold := range gatherFeatures(t) {
		feature := filepath.Base(src)
		t.Run(feature, func(t *testing.T) {
			root := newProject(t)
			dir := filepath.Join(root, "features", feature)
			copyDir(t, src, dir)
			before := snapshot(t, dir)

			dry := runCLI(root, dir, "--markdown", "--dry-run")
			eq(t, "dry-run prose", scrub(root, dry.out), read(t, gold+"/dry-run.txt"))
			if after := snapshot(t, dir); len(after) != len(before) {
				t.Errorf("--dry-run wrote %v", names(after))
			}

			first := runCLI(root, dir, "--markdown", "--json")
			eq(t, "report", scrub(root, first.out), read(t, gold+"/report.json"))
			after := snapshot(t, dir)
			for name, content := range after {
				if strings.HasSuffix(name, ".bulk.md") {
					eq(t, name, content, read(t, gold+"/"+name))
				} else if content != before[name] {
					t.Errorf("gathering changed the source %s", name)
				}
			}
			goldBulks, _ := filepath.Glob(gold + "/*.bulk.md")
			for _, g := range goldBulks {
				if _, ok := after[filepath.Base(g)]; !ok {
					t.Errorf("bulk %s not written", filepath.Base(g))
				}
			}

			second := runCLI(root, dir, "--markdown", "--json")
			eq(t, "rerun report", scrub(root, second.out), read(t, gold+"/report-rerun.json"))
			if first.code != 0 || second.code != 0 || dry.code != 0 {
				t.Errorf("exit codes %d %d %d", dry.code, first.code, second.code)
			}
		})
	}
}

func TestResolveReplaysTheFrozenTypeScriptOutputs(t *testing.T) {
	cases := []struct{ name, dir, base string }{
		{"design-pipeline-epic", "design-pipeline-epic", "testdata/resolve"},
		{"synthetic", "multi", "testdata/synthetic/resolve"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := newProject(t)
			dir := filepath.Join(root, "features", c.dir)
			copyDir(t, c.base+"/in/"+c.dir, dir)
			sources := snapshot(t, dir)

			first := runCLI(root, "resolve", dir, "--json")
			eq(t, "report", scrub(root, first.out), read(t, c.base+"/report.json"))
			if first.code != 0 {
				t.Errorf("exit %d", first.code)
			}
			after := snapshot(t, dir)
			want := snapshot(t, c.base+"/out/"+c.dir)
			if strings.Join(names(after), ",") != strings.Join(names(want), ",") {
				t.Fatalf("files %v, want %v", names(after), names(want))
			}
			changed := 0
			for name, content := range want {
				eq(t, name, after[name], content)
				if sources[name] != content {
					changed++
				}
			}
			if changed < 2 {
				t.Errorf("only %d files changed: the round copied nothing", changed)
			}

			stamps := map[string]string{}
			for name := range after {
				stamps[name] = mtime(t, filepath.Join(dir, name)).String()
			}
			second := runCLI(root, "resolve", dir, "--json")
			eq(t, "second report", scrub(root, second.out), read(t, c.base+"/report-second.json"))
			for name := range after {
				if mtime(t, filepath.Join(dir, name)).String() != stamps[name] {
					t.Errorf("a second resolve rewrote %s", name)
				}
			}
		})
	}
}

func TestResolveRefusedByAnUnparsableDocumentWritesNothing(t *testing.T) {
	root := newProject(t)
	dir := filepath.Join(root, "features", "multi")
	copyDir(t, "testdata/synthetic/in/multi", dir)
	runCLI(root, dir, "--markdown", "--json")
	bulkPath := filepath.Join(dir, "multi.bulk.md")
	write(t, bulkPath, strings.Replace(read(t, bulkPath), "- Answer:", "- Answer: x", 1))
	before := snapshot(t, dir)

	got := runCLI(root, "resolve", dir, "--json")

	eq(t, "report", scrub(root, got.out), read(t, "testdata/synthetic/golden/resolve-refused.json"))
	if got.code != 3 {
		t.Errorf("exit %d, want 3", got.code)
	}
	after := snapshot(t, dir)
	for name, content := range before {
		if after[name] != content {
			t.Errorf("preflight failure wrote %s", name)
		}
	}
}

var keyedHeadRe = regexp.MustCompile(`(?m)^- ((?:Gap|OQ)-[A-Z]+(?:_[A-Z]+)*-[1-9][0-9]*) ?:`)

// Scenario: the frozen corpus gathered in both forms keeps its Markdown form byte for byte, its YAML form holds the keyed entries of
// the Markdown form in their order, and a conversion of the Markdown form writes neither form again.
func TestTheCorpusGatheredInBothFormsKeepsItsMarkdownAndConvertsWithoutChange(t *testing.T) {
	for src, gold := range gatherFeatures(t) {
		feature := filepath.Base(src)
		t.Run(feature, func(t *testing.T) {
			root := newProject(t)
			dir := filepath.Join(root, "features", feature)
			copyDir(t, src, dir)

			if got := runCLI(root, dir, "--yaml", "--markdown", "--json"); got.code != 0 {
				t.Fatalf("exit %d\n%s", got.code, got.out)
			}
			goldBulks, _ := filepath.Glob(gold + "/*.bulk.md")
			for _, g := range goldBulks {
				md := filepath.Join(dir, filepath.Base(g))
				eq(t, filepath.Base(g), read(t, md), read(t, g))
				yamlPath := strings.TrimSuffix(md, ".md") + ".yaml"
				var mdKeys, yamlKeys []string
				for _, m := range keyedHeadRe.FindAllStringSubmatch(read(t, md), -1) {
					mdKeys = append(mdKeys, m[1])
				}
				if exists(yamlPath) {
					for _, e := range entriesOf(t, read(t, yamlPath)) {
						yamlKeys = append(yamlKeys, e["key"].(string))
					}
				}
				if strings.Join(mdKeys, ",") != strings.Join(yamlKeys, ",") {
					t.Errorf("yaml keys %v, markdown keys %v", yamlKeys, mdKeys)
				}
				if !exists(yamlPath) {
					continue
				}
				before := snapshot(t, dir)
				converted := runCLI(root, "convert", md, "--to", "yaml", "--json")
				if converted.code != 0 || strings.Count(converted.out, `"action": "unchanged"`) != 2 {
					t.Errorf("conversion %s", converted.out)
				}
				unchanged(t, before, dir)
			}
		})
	}
}
