package explain

import (
	"strings"
	"testing"

	"regex-lab/internal/reparse"
)

func mustParse(t *testing.T, pattern string) reparse.Node {
	t.Helper()
	root, _, err := reparse.Parse(pattern)
	if err != nil {
		t.Fatalf("Parse(%q) returned error: %v", pattern, err)
	}
	return root
}

// TestExplainOutput checks the human-readable lines produced for each node
// kind.
func TestExplainOutput(t *testing.T) {
	lines := Explain(mustParse(t, `[a-z]`))
	if len(lines) != 1 || lines[0] != "one char in range a-z" {
		t.Errorf("got %v, want [one char in range a-z]", lines)
	}

	lines = Explain(mustParse(t, `.`))
	if len(lines) != 1 || lines[0] != "any single character" {
		t.Errorf("got %v, want [any single character]", lines)
	}

	lines = Explain(mustParse(t, `(ab)+`))
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"capture group 1:", "one or more of:", "literal 'a'", "literal 'b'"} {
		if !strings.Contains(joined, want) {
			t.Errorf("explanation of (ab)+ missing %q:\n%s", want, joined)
		}
	}

	lines = Explain(mustParse(t, `^a|b$`))
	joined = strings.Join(lines, "\n")
	for _, want := range []string{"start of line", "end of line", "alternative 1:", "alternative 2:"} {
		if !strings.Contains(joined, want) {
			t.Errorf("explanation of ^a|b$ missing %q:\n%s", want, joined)
		}
	}

	lines = Explain(mustParse(t, `[^abc]`))
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "any character except: ") {
		t.Errorf("got %v, want negated class line", lines)
	}

	lines = Explain(mustParse(t, `colou?r`))
	joined = strings.Join(lines, "\n")
	if !strings.Contains(joined, "optional:") {
		t.Errorf("explanation of colou?r missing \"optional:\":\n%s", joined)
	}

	lines = Explain(mustParse(t, `\d*`))
	joined = strings.Join(lines, "\n")
	for _, want := range []string{"zero or more of:", "any digit (0-9)"} {
		if !strings.Contains(joined, want) {
			t.Errorf("explanation of \\d* missing %q:\n%s", want, joined)
		}
	}
}

// TestGroupCount checks capture-group counting across nesting shapes.
func TestGroupCount(t *testing.T) {
	cases := map[string]int{
		`abc`:        0,
		`a(b)c`:      1,
		`((a)b)(c)`:  3,
		`(a|b)+(c?)`: 2,
		`(x(y(z)))`:  3,
	}
	for pattern, want := range cases {
		if got := GroupCount(mustParse(t, pattern)); got != want {
			t.Errorf("GroupCount(%q) = %d, want %d", pattern, got, want)
		}
	}
}
