package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/rbcversion"
)

var templateSections = []string{"settings", "delivery", "budgets", "replay"}

// Template is the commented file: every section header live and every value line commented, except the stories section, commented whole; harnessDefaults is harness.Effective of an empty Config.
func Template(harnessDefaults []Value) string {
	var b strings.Builder
	b.WriteString(rbcversion.Key + ": " + rbcversion.Current() + "\n")
	b.WriteString("# Compound project configuration. Uncomment the lines you want to change.\n")
	b.WriteString("# An agent without a line follows the model and the effort of the main session.\n\n")
	b.WriteString("agents:\n")
	for _, a := range agents {
		b.WriteString("  # " + a.Name + ": {model: " + string(a.Proposed.Model) + ", effort: " + string(a.Proposed.Effort) + "}\n")
	}
	for _, section := range templateSections {
		b.WriteString("\n" + section + ":\n")
		for _, v := range harnessDefaults {
			if name, ok := strings.CutPrefix(v.Key, section+"."); ok {
				b.WriteString("  # " + name + ": " + v.Value + "\n")
			}
		}
	}
	b.WriteString("\n# stories:\n#   ticketRequired: false   # true: storyman submit refuses a story without ticket\n")
	b.WriteString("\n# audit: false   # true: the hook journals the actions of the sessions in rbc-audit/\n")
	return b.String()
}

// Init creates <root>/rbc.yaml exclusively and returns its path; ErrExists leaves the file untouched.
func Init(root, content string) (string, error) {
	path := filepath.Join(root, File)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return path, ErrExists
	}
	if err != nil {
		return "", err
	}
	if _, err = f.WriteString(content); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err = f.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}
