package bulker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

var skipLabels = map[string]string{
	"empty-answer":       "Answer still empty",
	"not-in-source":      "no longer in its source — typically integrated by its owner",
	"answered-in-source": "answered differently in its source — never overwritten",
}

func invocationOf(phase Phase) string {
	switch phase {
	case "resolve":
		return "bulker resolve"
	case "convert":
		return "bulker convert"
	}
	return "bulker"
}

func list(title string, items []string) []string {
	if len(items) == 0 {
		return nil
	}
	lines := []string{title + ":"}
	for _, item := range items {
		lines = append(lines, "  - "+item)
	}
	return lines
}

func nameOf(ref EntryRef) string {
	key := "(keyless) " + ref.Head
	if ref.Key != nil {
		key = *ref.Key
	}
	return key + " — " + ref.Source
}

// renderReport is the prose form of the report, without its final line ending. The exit code is the machine contract; this is not parsed.
func renderReport(report Report, dryRun bool) string {
	header := invocationOf(report.Phase)
	if dryRun {
		header += " --dry-run"
	}
	bulk := "bulk: " + report.Bulk.Action
	if report.Bulk.Path != "" {
		bulk += " (" + report.Bulk.Path + ")"
	}
	lines := []string{header + " — " + report.Target, bulk}
	if report.BulkYaml != nil {
		lines = append(lines, "bulk yaml: "+report.BulkYaml.Action+" ("+report.BulkYaml.Path+")")
	}
	var items []string
	for _, ref := range report.Applied {
		items = append(items, nameOf(ref))
	}
	lines = append(lines, list("Applied", items)...)
	items = nil
	for _, ref := range report.Pending {
		items = append(items, nameOf(ref))
	}
	lines = append(lines, list("Pending", items)...)
	items = nil
	for _, ref := range report.Skipped {
		label, ok := skipLabels[ref.Reason]
		if !ok {
			label = ref.Reason
		}
		items = append(items, nameOf(ref.EntryRef)+" — "+label)
	}
	lines = append(lines, list("Skipped", items)...)
	items = nil
	for _, ref := range report.Refused {
		items = append(items, nameOf(ref.EntryRef)+" — "+ref.Label)
	}
	lines = append(lines, list("Refused", items)...)
	items = nil
	for _, e := range report.Unparsable {
		items = append(items, fmt.Sprintf("%s:%d — %s", e.Path, e.Line, e.Reason))
	}
	lines = append(lines, list("Unparsable", items)...)
	lines = append(lines, list("Warnings", report.Warnings)...)
	lines = append(lines, list("Follow-ups", report.FollowUps)...)
	lines = append(lines, fmt.Sprintf("exit %d", report.ExitCode))
	return strings.Join(lines, "\n")
}

// jsonReport is `JSON.stringify(report, null, 2)` and its final line ending; empty lists are `[]`, never `null`.
func jsonReport(report Report) string {
	if report.Applied == nil {
		report.Applied = []EntryRef{}
	}
	if report.Pending == nil {
		report.Pending = []EntryRef{}
	}
	if report.Skipped == nil {
		report.Skipped = []SkippedEntry{}
	}
	if report.Refused == nil {
		report.Refused = []RefusedEntry{}
	}
	if report.Unparsable == nil {
		report.Unparsable = []ParseError{}
	}
	if report.Warnings == nil {
		report.Warnings = []string{}
	}
	if report.FollowUps == nil {
		report.FollowUps = []string{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	enc.Encode(report)
	return buf.String()
}
