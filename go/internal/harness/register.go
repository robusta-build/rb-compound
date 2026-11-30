package harness

import (
	"regexp"
	"strconv"
	"strings"
)

type Cost string

const (
	ReversibleInStory Cost = "reversible-in-story"
	ReversibleInEpic  Cost = "reversible-in-epic"
	TouchesOutside    Cost = "touches-outside"
)

type Confidence string

const (
	High   Confidence = "high"
	Medium Confidence = "medium"
	Low    Confidence = "low"
)

type Reason string

const (
	Malformed       Reason = "malformed"
	DuplicateNumber Reason = "duplicate-number"
	DuplicateKey    Reason = "duplicate-key"
)

type Ruling struct {
	Line       int
	Number     int
	Origin     string
	Key        string
	File       string
	Decided    string
	Why        string
	Cost       Cost
	Confidence Confidence
}

type Problem struct {
	Line   int
	Reason Reason
	Other  int
}

type Register struct {
	Rulings  []Ruling
	Problems []Problem
}

var (
	decisionLine = regexp.MustCompile(`^- D(\d+) — (atw|user)(?: (\S+))? — (\S+) — decided: (.*?)\. Why: (.*)\. Cost-if-wrong: (reversible-in-story|reversible-in-epic|touches-outside)\. Confidence: (high|medium|low)\.$`)
	numberedLine = regexp.MustCompile(`^- D(\d+) — `)
)

type numberedSeen struct {
	line     int
	newStyle bool
}

type keyAt struct{ key, file string }

// ReadRegister reads the text of a register, never a file.
func ReadRegister(text string) Register {
	var reg Register
	numbers := map[int][]numberedSeen{}
	keys := map[keyAt]int{}
	for i, raw := range strings.Split(text, "\n") {
		lineNo := i + 1
		line := strings.TrimRight(raw, " \r")
		head := numberedLine.FindStringSubmatch(line)
		if head == nil {
			continue
		}
		number, _ := strconv.Atoi(head[1])
		newStyle := strings.Contains(line, "decided:") || strings.Contains(line, "Cost-if-wrong:")
		ruling, ok := parseRuling(lineNo, line)
		if newStyle && !ok {
			reg.Problems = append(reg.Problems, Problem{Line: lineNo, Reason: Malformed})
		}
		for _, earlier := range numbers[number] {
			if newStyle || earlier.newStyle {
				reg.Problems = append(reg.Problems, Problem{Line: lineNo, Reason: DuplicateNumber, Other: earlier.line})
				break
			}
		}
		numbers[number] = append(numbers[number], numberedSeen{lineNo, newStyle})
		if !ok {
			continue
		}
		if ruling.Origin == "atw" && ruling.Key != "" {
			id := keyAt{ruling.Key, ruling.File}
			if earlier, dup := keys[id]; dup {
				reg.Problems = append(reg.Problems, Problem{Line: lineNo, Reason: DuplicateKey, Other: earlier})
			} else {
				keys[id] = lineNo
			}
		}
		reg.Rulings = append(reg.Rulings, ruling)
	}
	return reg
}

func parseRuling(lineNo int, line string) (Ruling, bool) {
	m := decisionLine.FindStringSubmatch(line)
	if m == nil || strings.TrimSpace(m[5]) == "" || strings.TrimSpace(m[6]) == "" {
		return Ruling{}, false
	}
	number, _ := strconv.Atoi(m[1])
	return Ruling{Line: lineNo, Number: number, Origin: m[2], Key: m[3], File: m[4],
		Decided: m[5], Why: m[6], Cost: Cost(m[7]), Confidence: Confidence(m[8])}, true
}
