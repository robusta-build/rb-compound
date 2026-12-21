package bulker

import (
	"fmt"
	"io"
	"os/signal"
	"strings"
	"syscall"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

func (r runner) show(input string) (string, Report) {
	t, ref := r.resolveTarget(input)
	if ref != nil {
		return "", refusalReport("refresh", input, ref)
	}
	l := r.loadSources(t)
	plan, view := r.bulkOf(t, l.sources, nil, true)
	report := gatheringReport("refresh", t, l, plan, true)
	report.Bulk, report.BulkYaml = outcomes(t, formSet{yaml: true}, "none")
	report.Unparsable = append(report.Unparsable, l.unopenedFolders...)
	return view.yaml(r.version), report
}

func printShown(target string, opts Options, stdio cli.Stdio) int {
	// Ignored, else Go ends the process on a closed pipe before the write returns its error.
	signal.Ignore(syscall.SIGPIPE)
	bulk, report := newRunner(opts).show(target)
	if report.ExitCode != 0 {
		line(stdio.Err, strings.Join(report.Warnings, "\n"))
		return report.ExitCode
	}
	if _, err := io.WriteString(stdio.Out, bulk); err != nil {
		line(stdio.Err, "cannot write the bulk to stdout: "+err.Error())
		return 4
	}
	fmt.Fprint(stdio.Err, jsonReport(report))
	return 0
}
