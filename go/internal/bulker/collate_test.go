package bulker

import (
	"reflect"
	"sort"
	"testing"
)

// The order of `localeCompare(…, 'en')` as Node (ICU) computes it, frozen: case folded first, `_` before `-`,
// accents next to their letter, digits as characters.
var icuOrder = []string{
	"_x.md", "-x.md", "1.md", "10.md", "2.md", "a b.md", "a_b.story.md", "a-b.story.md", "a.b.md", "a.md", "A.md", "ä.md",
	"ab.md", "aB.md", "az.md", "B-c.story.md", "b.md", "e-note.story.md", "é-note.story.md", "features/a_b/c.md",
	"features/a-b/c.md", "features/a/b.md", "features/A/c.md", "features/ab/c.md", "features/aB/c.md", "multi.epic.md",
	"Multi.story.md", "resume.md", "Resume.md", "résumé.md", "ss.md", "ß.md", "Sub/a.md", "sub/deep.design.md", "x y.md",
	"x_y.md", "x-y.md", "X-y.md", "x.md", "z-last.story.md", "z.md", "Z.md",
}

func TestEnglishCollationEqualsTheICUOrderOfNode(t *testing.T) {
	shuffled := append([]string(nil), icuOrder...)
	for i := range shuffled {
		j := (i*7 + 3) % len(shuffled)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}
	sort.SliceStable(shuffled, func(i, j int) bool { return compareEN(shuffled[i], shuffled[j]) < 0 })
	if !reflect.DeepEqual(shuffled, icuOrder) {
		t.Errorf("got\n%q\nwant\n%q", shuffled, icuOrder)
	}
}
