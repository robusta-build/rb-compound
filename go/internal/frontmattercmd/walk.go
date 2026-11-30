package frontmattercmd

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

type document struct {
	rel, abs string
	kind     frontmatter.DocKind
}

var skippedDirs = map[string]bool{"_done": true, "__chore": true, "node_modules": true, "dist": true}

// walk lists the documents under the target, in path order, `/` separators in rel.
func walk(s scope) ([]document, error) {
	var docs []document
	err := filepath.WalkDir(s.target, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		switch {
		case path == s.target:
			return nil
		case d.Type()&fs.ModeSymlink != 0, strings.HasPrefix(name, "."):
			return skip(d)
		case d.IsDir():
			if skippedDirs[name] {
				return fs.SkipDir
			}
			return nil
		}
		kind, ok := frontmatter.KindOf(name)
		if !ok {
			return nil
		}
		rel, err := filepath.Rel(s.root, path)
		if err != nil {
			return err
		}
		docs = append(docs, document{rel: filepath.ToSlash(rel), abs: path, kind: kind})
		return nil
	})
	sort.Slice(docs, func(i, j int) bool { return docs[i].rel < docs[j].rel })
	return docs, err
}

func skip(d fs.DirEntry) error {
	if d.IsDir() {
		return fs.SkipDir
	}
	return nil
}
