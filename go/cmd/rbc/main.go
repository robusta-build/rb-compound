// Command rbc — the executable of the plugin; it registers `version`, `frontmatter`, `hook`, `bulker`, `harness`, `config` and `run`.
//
// Design: features/frontmatter/__done/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-41, R-GOFOUNDATION-42, R-GOFOUNDATION-43
//
// Design: features/frontmatter/frontmatter-parser/frontmatter-parser.design.md
// Requirements: R-FRONTPARSER-81
//
// Design: features/frontmatter/__done/frontmatter-migrate/frontmatter-migrate.design.md
// Requirements: R-FRONTMIGRATE-61
//
// Design: features/frontmatter/frontmatter-hook/frontmatter-hook.design.md
// Requirements: R-FRONTHOOK-02
//
// Design: features/frontmatter/__done/frontmatter-bulker/frontmatter-bulker.design.md
// Requirements: R-FRONTBULKER-01
//
// Design: features/harness-mechanics/atw-state-file/atw-state-file.design.md
// Requirements: R-ATWSTATEFILE-61, R-ATWSTATEFILE-62, R-ATWSTATEFILE-63
//
// Design: features/harness-mechanics/__done/atw-stop-hook/atw-stop-hook.design.md
// Requirements: R-ATWSTOPHOOK-82
//
// Design: features/harness-mechanics/__done/reintegration-check/reintegration-check.design.md
// Requirements: R-REINTCHECK-01, R-REINTCHECK-02, R-REINTCHECK-03, R-REINTCHECK-04
//
// Design: features/agent-iteration/remove-boundaries-gate/remove-boundaries-gate.design.md
// Requirements: R-REMOVEGATE-01, R-REMOVEGATE-02, R-REMOVEGATE-07
//
// Design: features/harness-mechanics/__done/fixman-budgets/fixman-budgets.design.md
// Requirements: R-FIXMANBUDGETS-01, R-FIXMANBUDGETS-02, R-FIXMANBUDGETS-03, R-FIXMANBUDGETS-04, R-FIXMANBUDGETS-05
//
// Design: features/harness-mechanics/__done/run-report/run-report.design.md
// Requirements: R-RUNREPORT-05
//
// Design: features/harness-delivery/__done/merge-review/merge-review.design.md
// Requirements: R-MERGEREVIEW-01, R-MERGEREVIEW-07, R-MERGEREVIEW-21, R-MERGEREVIEW-22, R-MERGEREVIEW-23
//
// Design: features/harness-delivery/__done/branch-tidy/branch-tidy.design.md
// Requirements: R-BRANCHTIDY-02, R-BRANCHTIDY-26, R-BRANCHTIDY-43, R-BRANCHTIDY-61
//
// Design: features/harness-delivery/permission-guard/permission-guard.design.md
// Requirements: R-PERMISSIONGUARD-04, R-PERMISSIONGUARD-41, R-PERMISSIONGUARD-65
//
// Design: features/harness-delivery/__done/merge-gate/merge-gate.design.md
// Requirements: R-MERGEGATE-41, R-MERGEGATE-42
//
// Design: features/harness-delivery/forge-auto-merge/forge-auto-merge.design.md
// Requirements: R-FORGEAUTOMERGE-81, R-FORGEAUTOMERGE-82, R-FORGEAUTOMERGE-83
//
// Design: features/agent-iteration/drop-roadmap-prepare/drop-roadmap-prepare.design.md
// Requirements: R-DROPROADMAP-25, R-DROPROADMAP-26
//
// Design: features/__done/harness-tuning/__done/modes-presets/modes-presets.design.md
// Requirements: R-MODESPRESETS-02, R-MODESPRESETS-04, R-MODESPRESETS-24
//
// Design: features/__done/harness-tuning/__done/harness-replay/harness-replay.design.md
// Requirements: R-HARNESSREPLAY-01, R-HARNESSREPLAY-07, R-HARNESSREPLAY-61, R-HARNESSREPLAY-62
//
// Design: features/agent-iteration/boss-update/boss-update.design.md
// Requirements: R-BOSSUPDATE-01, R-BOSSUPDATE-02, R-BOSSUPDATE-03, R-BOSSUPDATE-21, R-BOSSUPDATE-22, R-BOSSUPDATE-23, R-BOSSUPDATE-24
//
// Design: features/agent-iteration-2/__done/resolved-key/resolved-key.design.md
// Requirements: R-RESOLVEDKEY-26
//
// Design: features/agent-iteration-3/project-config/project-config.design.md
// Requirements: R-PROJECTCONFIG-21
//
// Design: features/agent-iteration-3/no-git-flow/no-git-flow.design.md
// Requirements: R-NOGITFLOW-42, R-NOGITFLOW-62, R-NOGITFLOW-81
//
// Design: features/agent-iteration-3/version-key/version-key.design.md
// Requirements: R-VERSIONKEY-21
//
// Design: features/agent-iteration-3/audit-journal/audit-journal.design.md
// Requirements: R-AUDITJOURNAL-01, R-AUDITJOURNAL-04, R-AUDITJOURNAL-82
//
// Design: features/agent-iteration-3/run-trace/run-trace.design.md
// Requirements: R-RUNTRACE-61
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/frontmattercmd"
	"github.com/robusta-build/rb-compound/go/internal/rbcversion"
)

// sources is set at link time by cmd/build.
var sources = "dev"

type versionCommand struct{}

func (versionCommand) Name() string { return "version" }

func (versionCommand) Run(_ []string, stdio cli.Stdio) int {
	prefix := sources
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	fmt.Fprintf(stdio.Out, "rbc %s/%s %s %s\n", runtime.GOOS, runtime.GOARCH, rbcversion.Current(), prefix)
	return 0
}

func commands() []cli.Command {
	return []cli.Command{versionCommand{}, frontmattercmd.Command{}, hookCommand{}, bulker.Command{}, harnessCommand{}, configCommand{}, runCommand{}}
}

func main() {
	stdio := cli.Stdio{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	os.Exit(cli.Dispatch(commands(), os.Args[1:], stdio))
}
