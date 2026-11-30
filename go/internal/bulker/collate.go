package bulker

import (
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

var collator = collate.New(language.English)

// compareEN is `localeCompare(…, 'en')`: ICU collation, not byte order.
func compareEN(a, b string) int { return collator.CompareString(a, b) }
