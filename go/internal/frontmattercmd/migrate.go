package frontmattercmd

import (
	"fmt"
	"os"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
	"github.com/robusta-build/rb-compound/go/internal/rbcversion"
)

type report struct {
	Version    int          `json:"version"`
	DryRun     bool         `json:"dryRun"`
	Written    []string     `json:"written"`
	Conflicts  []conflict   `json:"conflicts"`
	Repeated   []repeated   `json:"repeated"`
	Repaired   []repaired   `json:"repaired"`
	Unreadable []unreadable `json:"unreadable"`
	Failed     *failure     `json:"failed"`

	unchanged int
}

type conflict struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Key         string `json:"key"`
	Frontmatter string `json:"frontmatter"`
	Marker      string `json:"marker"`
}

type repeated struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Key  string `json:"key"`
}

type repaired struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Kind string `json:"kind"`
}

type unreadable struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

type failure struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

type pendingWrite struct {
	doc  document
	text string
}

// runMigrate migrates every document in memory, then writes the changed ones one by one.
func runMigrate(docs []document, opts options, stdio cli.Stdio) int {
	r := report{Version: 1, DryRun: opts.dryRun, Written: []string{}, Conflicts: []conflict{}, Repeated: []repeated{}, Repaired: []repaired{}, Unreadable: []unreadable{}}
	plan := r.plan(docs)
	code := 0
	switch {
	case len(r.Unreadable) > 0:
		code = 3
	case opts.dryRun:
		for _, w := range plan {
			r.Written = append(r.Written, w.doc.rel)
		}
	default:
		for _, w := range plan {
			if err := replaceFile(w.doc.abs, w.text); err != nil {
				r.Failed = &failure{File: w.doc.rel, Error: err.Error()}
				code = 4
				break
			}
			r.Written = append(r.Written, w.doc.rel)
		}
	}
	if code == 0 && len(r.Conflicts) > 0 {
		code = 3
	}
	if opts.asJSON {
		printJSON(stdio.Out, r)
	} else {
		r.print(stdio)
	}
	return code
}

// plan migrates every document and fills the report; it returns the writes of the conflict-free changed files.
func (r *report) plan(docs []document) []pendingWrite {
	var writes []pendingWrite
	problems := 0
	for _, d := range docs {
		text, err := os.ReadFile(d.abs)
		if err != nil {
			r.Unreadable = append(r.Unreadable, unreadable{File: d.rel, Reason: err.Error()})
			problems++
			continue
		}
		m, err := frontmatter.Migrate(d.kind, string(text), rbcversion.Current())
		if le, ok := err.(*frontmatter.LineError); ok {
			r.Unreadable = append(r.Unreadable, unreadable{File: d.rel, Line: le.Line, Reason: string(le.Reason)})
			problems++
			continue
		} else if err != nil {
			r.Unreadable = append(r.Unreadable, unreadable{File: d.rel, Reason: err.Error()})
			problems++
			continue
		}
		for _, c := range m.Conflicts {
			r.Conflicts = append(r.Conflicts, conflict{d.rel, c.Line, c.Key, c.Frontmatter, c.Marker})
		}
		for _, l := range m.Repeated {
			r.Repeated = append(r.Repeated, repeated{d.rel, l.Line, l.Key})
		}
		if len(m.Conflicts) > 0 {
			problems++
		}
		if m.Changed {
			for _, rp := range m.Repairs {
				r.Repaired = append(r.Repaired, repaired{d.rel, rp.Line, string(rp.Kind)})
			}
			writes = append(writes, pendingWrite{d, m.Text})
		}
	}
	r.unchanged = len(docs) - len(writes) - problems
	return writes
}

func (r *report) print(stdio cli.Stdio) {
	verb := "written"
	if r.DryRun {
		verb = "would write"
	}
	out := stdio.Out
	for _, f := range r.Written {
		fmt.Fprintf(out, "%s %s\n", verb, f)
	}
	for _, c := range r.Conflicts {
		fmt.Fprintf(out, "conflict %s:%d: %s: frontmatter %s, marker %s\n", c.File, c.Line, c.Key, c.Frontmatter, c.Marker)
	}
	for _, p := range r.Repeated {
		fmt.Fprintf(out, "repeated %s:%d: %s\n", p.File, p.Line, p.Key)
	}
	for _, p := range r.Repaired {
		fmt.Fprintf(out, "repaired %s:%d: %s\n", p.File, p.Line, p.Kind)
	}
	for _, u := range r.Unreadable {
		fmt.Fprintf(out, "unreadable %s:%d: %s\n", u.File, u.Line, u.Reason)
	}
	if r.Failed != nil {
		fmt.Fprintf(out, "failed %s: %s\n", r.Failed.File, r.Failed.Error)
	}
	summary := fmt.Sprintf("%d %s, %d conflict, %d unchanged", len(r.Written), verb, len(r.conflictFiles()), r.unchanged)
	if len(r.Unreadable) > 0 {
		summary += fmt.Sprintf(", %d unreadable", len(r.Unreadable))
	}
	fmt.Fprintln(out, summary)
}

func (r *report) conflictFiles() map[string]bool {
	files := map[string]bool{}
	for _, c := range r.Conflicts {
		files[c.File] = true
	}
	return files
}
