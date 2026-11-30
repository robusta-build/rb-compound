package frontmattercmd

import (
	"fmt"
	"os"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

func runCheck(docs []document, opts options, stdio cli.Stdio) int {
	findings := []frontmatter.Finding{}
	failed := false
	for _, d := range docs {
		text, err := os.ReadFile(d.abs)
		if err != nil {
			fmt.Fprintf(stdio.Err, "unreadable %s: %v\n", d.rel, err)
			failed = true
			continue
		}
		findings = append(findings, frontmatter.Check(d.kind, d.rel, string(text))...)
	}
	for _, f := range findings {
		if f.Severity == frontmatter.SeverityError {
			failed = true
		}
	}
	if opts.asJSON {
		printJSON(stdio.Out, struct {
			Version  int                   `json:"version"`
			Findings []frontmatter.Finding `json:"findings"`
		}{1, findings})
	} else {
		for _, f := range findings {
			key := ""
			if f.Key != "" {
				key = " " + f.Key
			}
			fmt.Fprintf(stdio.Out, "%s:%d: %s: %s%s\n", f.File, f.Line, f.Severity, f.Reason, key)
		}
	}
	if failed {
		return 3
	}
	return 0
}
