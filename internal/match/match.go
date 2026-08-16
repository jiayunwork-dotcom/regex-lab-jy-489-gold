// Package match validates a pattern with the hand-written parser in
// internal/reparse and then executes it with the standard library regexp
// package, which guarantees correct matching semantics.
package match

import (
	"fmt"
	"regexp"
	"strings"

	"regex-lab/internal/reparse"
)

// LineResult holds the outcome of testing one input line.
type LineResult struct {
	Line    string
	Matched bool
	Groups  []string // captured groups; nil when unmatched or no groups
}

// Run validates the pattern with reparse.Parse (so syntax errors are
// reported with positions before any compilation happens), compiles it with
// regexp, and tests every line. It returns an error for an invalid pattern.
func Run(pattern string, lines []string) ([]LineResult, error) {
	if _, _, err := reparse.Parse(pattern); err != nil {
		return nil, err
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("match: %w", err)
	}
	results := make([]LineResult, 0, len(lines))
	for _, line := range lines {
		r := LineResult{Line: line}
		if sub := re.FindStringSubmatch(line); sub != nil {
			r.Matched = true
			if len(sub) > 1 {
				r.Groups = sub[1:]
			}
		}
		results = append(results, r)
	}
	return results, nil
}

// Summary formats results as "N/M lines matched" followed by one line per
// input line prefixed with a check mark or a cross.
func Summary(rs []LineResult) string {
	matched := 0
	for _, r := range rs {
		if r.Matched {
			matched++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d/%d lines matched", matched, len(rs))
	for _, r := range rs {
		mark := "✗"
		if r.Matched {
			mark = "✓"
		}
		b.WriteString("\n")
		b.WriteString(mark)
		b.WriteString(" ")
		b.WriteString(r.Line)
	}
	return b.String()
}
