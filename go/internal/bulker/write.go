package bulker

import (
	"fmt"
	"os"
	"path/filepath"
)

// The system calls the write phase makes, swapped by the tests to force a failure.
var (
	writeTemp  = func(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }
	renameFile = os.Rename
	removeFile = os.Remove
)

type ioFailure struct {
	path    string
	message string
	written []string // files already replaced when the failure hit
}

func tempName(basename string, index int) string {
	return fmt.Sprintf(".%s.bulker-%d-%d.tmp", basename, os.Getpid(), index)
}

// applyEdits writes each file beside its target then renames it over its target, atomic for a same-directory rename on APFS and
// NTFS. A failure reports the files already replaced rather than pretending nothing happened.
func applyEdits(edits []fileEdit) *ioFailure {
	var written []string
	for index, edit := range edits {
		if edit.kind == "delete" {
			if _, err := os.Stat(edit.path); err == nil {
				if err := removeFile(edit.path); err != nil {
					return &ioFailure{edit.path, err.Error(), written}
				}
			}
			written = append(written, edit.path)
			continue
		}
		temp := filepath.Join(filepath.Dir(edit.path), tempName(filepath.Base(edit.path), index))
		if err := writeTemp(temp, edit.content); err != nil {
			removeFile(temp)
			return &ioFailure{edit.path, err.Error(), written}
		}
		if err := renameFile(temp, edit.path); err != nil {
			removeFile(temp)
			return &ioFailure{edit.path, err.Error(), written}
		}
		written = append(written, edit.path)
	}
	return nil
}
