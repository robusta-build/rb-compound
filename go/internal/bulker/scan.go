package bulker

import (
	"os"
	"sort"
	"strings"
)

// skipDirs are locations, not states: nothing there is pending.
var skipDirs = map[string]bool{"__done": true, "__cancelled": true, "_done": true, "__future": true, "__chore": true, "node_modules": true, "dist": true}

type dirEntry struct {
	name  string
	isDir bool
}

func readDirEntries(path string) []dirEntry {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil
	}
	out := make([]dirEntry, len(entries))
	for i, e := range entries {
		out[i] = dirEntry{e.Name(), e.IsDir()}
	}
	return out
}

// scanSources lists the source documents of an epic folder, sorted in English collation, so no filesystem ordering reaches the output.
func (r runner) scanSources(dir string) []string {
	var found []string
	var walk func(current string)
	walk = func(current string) {
		entries := readDirEntries(current)
		sort.SliceStable(entries, func(i, j int) bool { return compareEN(entries[i].name, entries[j].name) < 0 })
		for _, e := range entries {
			if strings.HasPrefix(e.name, ".") {
				continue
			}
			full := r.env.join(current, e.name)
			if e.isDir {
				if !skipDirs[e.name] {
					walk(full)
				}
				continue
			}
			if docKindOf(e.name) != "" {
				found = append(found, full)
			}
		}
	}
	walk(dir)
	sort.SliceStable(found, func(i, j int) bool { return compareEN(found[i], found[j]) < 0 })
	return found
}
