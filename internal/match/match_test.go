package match

import (
	"strings"
	"testing"
)

// TestRunMatched checks matching plus capture-group extraction.
func TestRunMatched(t *testing.T) {
	results, err := Run(`^(\w+)@([\w.]+)$`, []string{"alice@example.com", "not an email"})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	r := results[0]
	if !r.Matched {
		t.Errorf("line %q should match", r.Line)
	}
	want := []string{"alice", "example.com"}
	if len(r.Groups) != len(want) {
		t.Fatalf("got groups %v, want %v", r.Groups, want)
	}
	for i, g := range want {
		if r.Groups[i] != g {
			t.Errorf("group %d = %q, want %q", i+1, r.Groups[i], g)
		}
	}
}

// TestRunNoMatch checks that unmatched lines report Matched=false and Groups
// stays nil.
func TestRunNoMatch(t *testing.T) {
	results, err := Run(`^zzz`, []string{"alpha", "beta"})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	for _, r := range results {
		if r.Matched {
			t.Errorf("line %q should not match", r.Line)
		}
		if r.Groups != nil {
			t.Errorf("line %q: Groups = %v, want nil", r.Line, r.Groups)
		}
	}

	// A pattern without capture groups must also leave Groups nil on matches.
	results, err = Run(`ab`, []string{"xxabxx"})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !results[0].Matched {
		t.Fatal("xxabxx should match /ab/")
	}
	if results[0].Groups != nil {
		t.Errorf("Groups = %v, want nil for groupless pattern", results[0].Groups)
	}
}

// TestRunBadPattern checks that syntax errors from the hand-written parser
// are reported before compilation.
func TestRunBadPattern(t *testing.T) {
	for _, pattern := range []string{`[a-`, `(ab`, `x)`, `|a`} {
		if _, err := Run(pattern, []string{"x"}); err == nil {
			t.Errorf("Run(%q) succeeded, want error", pattern)
		}
	}
}

// TestSummary checks the "N/M lines matched" header and per-line prefixes.
func TestSummary(t *testing.T) {
	rs := []LineResult{
		{Line: "one", Matched: true},
		{Line: "two", Matched: false, Groups: nil},
		{Line: "three", Matched: true, Groups: []string{"g"}},
	}
	s := Summary(rs)
	if !strings.HasPrefix(s, "2/3 lines matched") {
		t.Errorf("summary header wrong: %q", s)
	}
	for _, want := range []string{"✓ one", "✗ two", "✓ three"} {
		if !strings.Contains(s, want) {
			t.Errorf("summary missing %q:\n%s", want, s)
		}
	}

	if got := Summary(nil); got != "0/0 lines matched" {
		t.Errorf("Summary(nil) = %q, want \"0/0 lines matched\"", got)
	}
}
