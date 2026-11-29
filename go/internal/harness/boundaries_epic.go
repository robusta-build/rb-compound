package harness

import (
	"path"
	"strings"
)

type BoundaryMode string

const (
	ReadOnly             BoundaryMode = "read-only"
	ModifiableByThisEpic BoundaryMode = "modifiable-by-this-epic"
)

// EpicBoundary is one `###` block of the epic's `## Boundaries` section, read as written.
type EpicBoundary struct {
	Title string   // head line without `### `
	Kind  string   // the word before the first backticked name: module, app, package, skill…
	Name  string   // the first backticked name; a roadmap.yaml id at module zoom
	Modes []string // every `Mode` line value, in order
	Path  string   // the `Path` line value, empty when absent
}

func (b EpicBoundary) moduleZoom() bool { return b.Kind == "module" || b.Kind == "app" }

// ReadEpicBoundaries returns the blocks of the `## Boundaries` section; reads text, never a file.
func ReadEpicBoundaries(epic string) []EpicBoundary {
	var blocks []EpicBoundary
	inSection, inFence, fence := false, false, ""
	for _, raw := range strings.Split(strings.ReplaceAll(epic, "\r\n", "\n"), "\n") {
		line := strings.TrimRight(raw, " \t")
		if marker := fenceMarker(line); marker != "" {
			switch {
			case !inFence:
				inFence, fence = true, marker
			case marker == fence:
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}
		switch {
		case !inSection:
			inSection = line == "## Boundaries"
		case strings.HasPrefix(line, "### "):
			blocks = append(blocks, newEpicBoundary(line[len("### "):]))
		case strings.HasPrefix(line, "## "), line == "##":
			return blocks
		case len(blocks) > 0:
			readField(&blocks[len(blocks)-1], line)
		}
	}
	return blocks
}

func fenceMarker(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	for _, marker := range []string{"```", "~~~"} {
		if strings.HasPrefix(trimmed, marker) {
			return marker
		}
	}
	return ""
}

func newEpicBoundary(title string) EpicBoundary {
	b := EpicBoundary{Title: strings.TrimSpace(title)}
	open := strings.Index(b.Title, "`")
	if open < 0 {
		return b
	}
	if words := strings.Fields(b.Title[:open]); len(words) > 0 {
		b.Kind = words[len(words)-1]
	}
	if length := strings.Index(b.Title[open+1:], "`"); length >= 0 {
		b.Name = b.Title[open+1 : open+1+length]
	}
	return b
}

func readField(b *EpicBoundary, line string) {
	if value, ok := fieldValue(line, "Mode"); ok {
		b.Modes = append(b.Modes, value)
	} else if value, ok := fieldValue(line, "Path"); ok && b.Path == "" {
		b.Path = value
	}
}

func fieldValue(line, name string) (string, bool) {
	rest, ok := strings.CutPrefix(line, name)
	if !ok {
		return "", false
	}
	rest, ok = strings.CutPrefix(strings.TrimLeft(rest, " \t"), ":")
	if !ok {
		return "", false
	}
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(rest), "`")), true
}

// cleanBoundaryPath is the repository-relative path with `/`, false when absolute, empty or leaving the repository.
func cleanBoundaryPath(raw string) (string, bool) {
	p := strings.ReplaceAll(raw, "\\", "/")
	if strings.HasPrefix(p, "/") || (len(p) > 1 && p[1] == ':') {
		return "", false
	}
	p = path.Clean(p)
	if p == "." || p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	return p, true
}

// epicCarriesMode is true when a block of the epic's `## Boundaries` carries a `Mode` line; shared by the report check and the gate.
func epicCarriesMode(epic string) bool {
	for _, block := range ReadEpicBoundaries(epic) {
		if len(block.Modes) > 0 {
			return true
		}
	}
	return false
}
