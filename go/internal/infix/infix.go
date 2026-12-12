// Package infix — the rule of a document infix and its derivation from the slug, both ways.
//
// Design: features/agent-iteration-3/infix-grammar/infix-grammar.design.md
// Requirements: R-INFIXGRAMMAR-01, R-INFIXGRAMMAR-02, R-INFIXGRAMMAR-03, R-INFIXGRAMMAR-04
package infix

import (
	"regexp"
	"strings"
)

const (
	// Shape is the regexp source of the strict structure, without counts.
	Shape = `[A-Z]+(?:_[A-Z]+)*`
	// Loose is the regexp source of the tolerant key reading.
	Loose = `[A-Za-z0-9]+(?:_[A-Za-z0-9]+)*`
	// Rule is the rule in one line, quoted by every message that refuses an infix.
	Rule = "at least 5 letters, at most 18 characters, uppercase letters, an underscore only between two words"

	minLetters = 5
	maxLength  = 18
)

var (
	infixShape = regexp.MustCompile(`^` + Shape + `$`)
	slugShape  = regexp.MustCompile(`^[a-z]+(?:-[a-z]+)*$`)
)

// Valid reports whether s follows the infix rule.
func Valid(s string) bool { return infixShape.MatchString(s) && countsHold(s, "_") }

// ValidSlug reports whether s is the slug side of the rule.
func ValidSlug(s string) bool { return slugShape.MatchString(s) && countsHold(s, "-") }

// FromSlug derives the infix of a slug, false when the slug is outside its grammar.
func FromSlug(slug string) (string, bool) {
	if !ValidSlug(slug) {
		return "", false
	}
	return strings.ToUpper(strings.ReplaceAll(slug, "-", "_")), true
}

// ToSlug derives the slug of an infix, false when the infix is outside the rule.
func ToSlug(infix string) (string, bool) {
	if !Valid(infix) {
		return "", false
	}
	return strings.ToLower(strings.ReplaceAll(infix, "_", "-")), true
}

func countsHold(s, separator string) bool {
	return len(s) <= maxLength && len(s)-strings.Count(s, separator) >= minLetters
}
