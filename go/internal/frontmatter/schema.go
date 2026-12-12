package frontmatter

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

type DocKind string

type Presence string

const (
	Required Presence = "required"
	Optional Presence = "optional"
	Unknown  Presence = "unknown"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

const (
	UnknownKey     Reason = "unknown-key"
	StatusOutOfSet Reason = "status-out-of-set"
	NoFrontmatter  Reason = "no-frontmatter"
	MissingKey     Reason = "missing-key"
	BadValue       Reason = "bad-value"
	CommaInLink    Reason = "comma-in-link"
	RepairedLine   Reason = "repaired-line"
	BoldMarker     Reason = "bold-marker"
)

var kindSuffixes = []struct {
	suffix string
	kind   DocKind
}{{".epic.md", "epic"}, {".story.md", "story"}, {".design.md", "design"}, {".brainstorm.md", "brainstorm"}, {".fix.md", "fix"}}

// KindOf gives the kind of a file name by its suffix; false for .bulk.md, .prd.md and any other file.
func KindOf(name string) (DocKind, bool) {
	for _, s := range kindSuffixes {
		if strings.HasSuffix(name, s.suffix) {
			return s.kind, true
		}
	}
	return "", false
}

var requiredKeys = map[DocKind][]string{
	"epic":       {"epic", "infix", "version"},
	"story":      {"feature", "infix", "status"},
	"design":     {"feature", "infix", "status"},
	"brainstorm": {"infix"},
	"fix":        {"owner", "infix", "status"},
}

var optionalKeys = map[DocKind][]string{
	"epic":       {"dependsOn", "ticket", "status"},
	"brainstorm": {"feature"},
	"story":      {"resolved", "dependsOn", "ticket"},
}

// carriedBy lists, per kind and status-carried key, the statuses that carry it.
var carriedBy = map[DocKind]map[string][]string{
	"story": {
		"statusDate": {"SUBMITTED", "DONE", "cancelled"},
		"commit":     {"SUBMITTED", "DONE"},
		"branch":     {"DONE"},
	},
	"design": {
		"statusDate": {"APPROVED", "IMPLEMENTED"},
		"commit":     {"IMPLEMENTED"},
	},
}

var statusSets = map[DocKind][2][]string{
	"epic":   {{"cancelled"}, nil},
	"story":  {{"ACTIVE", "SUBMITTED", "DONE", "cancelled"}, {"LANDED", "READY"}},
	"design": {{"DRAFT", "APPROVED", "IMPLEMENTED"}, nil},
	"fix":    {{"OPEN", "CLOSED"}, nil},
}

// KeyPresence reads frontmatter.md §Presence per kind; status "" when the document has none.
func KeyPresence(kind DocKind, key, status string) Presence {
	if !isKnown(key) {
		return Unknown
	}
	key = canonical(key)
	if slices.Contains(requiredKeys[kind], key) {
		return Required
	}
	if slices.Contains(optionalKeys[kind], key) {
		return Optional
	}
	if key == "rbc" {
		return Optional
	}
	if kind == "design" && key == "sources" {
		return Optional
	}
	if carrying, ok := carriedBy[kind][key]; ok && slices.Contains(carrying, currentStatus(status)) {
		return Optional
	}
	return Unknown
}

func currentStatus(status string) string {
	switch status {
	case "LANDED":
		return "SUBMITTED"
	case "READY":
		return "ACTIVE"
	}
	return status
}

// Statuses gives the written words, then the legacy words; epic has `cancelled` only, brainstorm none.
func Statuses(kind DocKind) (written, legacy []string) {
	set := statusSets[kind]
	return slices.Clone(set[0]), slices.Clone(set[1])
}

var (
	datePattern     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	commitPattern   = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	linkPattern     = regexp.MustCompile(`\[([^\]]*)\]\(([^)]*)\)`)
	slugListPattern = regexp.MustCompile(`^[^\s,]+(, [^\s,]+)*$`)
	ticketPattern   = regexp.MustCompile(`^[^\s,]+$`)
)

// Validate is ok when value fits the key's grammar; otherwise the reason.
func Validate(kind DocKind, key, value string) (reason Reason, ok bool) {
	switch canonical(key) {
	case "statusDate", "resolved":
		if !datePattern.MatchString(value) {
			return BadValue, false
		}
		if _, err := time.Parse("2006-01-02", value); err != nil {
			return BadValue, false
		}
	case "commit":
		if !commitPattern.MatchString(value) {
			return BadValue, false
		}
	case "status":
		written, legacy := Statuses(kind)
		if !slices.Contains(written, value) && !slices.Contains(legacy, value) {
			return StatusOutOfSet, false
		}
	case "version":
		if !slices.Contains([]string{"POC", "MVP", "V1", "V2"}, value) {
			return BadValue, false
		}
	case "dependsOn":
		if (kind == "story" || kind == "epic") && !slugListPattern.MatchString(value) {
			return BadValue, false
		}
	case "ticket":
		if !ticketPattern.MatchString(value) {
			return BadValue, false
		}
	case "sources":
		for _, m := range linkPattern.FindAllStringSubmatch(value, -1) {
			if strings.Contains(m[1], ",") || strings.Contains(m[2], ",") {
				return CommaInLink, false
			}
		}
	}
	return "", true
}

// Severity of a finding reason.
func (r Reason) Severity() Severity {
	switch r {
	case UnknownKey, CommaInLink, RepairedLine, BoldMarker:
		return SeverityWarning
	}
	return SeverityError
}
