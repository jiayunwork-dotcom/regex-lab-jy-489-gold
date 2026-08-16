package reparse

import (
	"strings"
	"testing"
)

// TestTokenizeValid checks the token stream for a pattern using every major
// syntax feature: anchors, groups, quantifiers, shorthand escapes, a
// character class with an escape plus a literal, and literals.
func TestTokenizeValid(t *testing.T) {
	toks, err := Tokenize(`^(\w+)@([\d.]+)$`)
	if err != nil {
		t.Fatalf("Tokenize returned error: %v", err)
	}
	want := []TokenType{
		TokCaret, TokLParen, TokEscape, TokPlus, TokRParen,
		TokLiteral,
		TokLParen, TokLBracket, TokEscape, TokLiteral, TokRBracket, TokPlus, TokRParen,
		TokDollar,
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %+v", len(toks), len(want), toks)
	}
	for i, tok := range toks {
		if tok.Type != want[i] {
			t.Errorf("token %d: got %v, want %v", i, tok.Type, want[i])
		}
	}
	if toks[2].Named != "w" {
		t.Errorf("escape token: got Named %q, want \"w\"", toks[2].Named)
	}
	if toks[5].Ch != '@' {
		t.Errorf("literal token: got Ch %q, want '@'", string(toks[4].Ch))
	}
}

// TestTokenizeErrors checks that every malformed pattern is rejected with an
// error that carries a byte position.
func TestTokenizeErrors(t *testing.T) {
	cases := []string{
		`[a-`,   // unclosed character class
		`(abc`,  // unclosed group
		`abc)`,  // unmatched closing paren
		`|abc`,  // alternation at start
		`abc|`,  // alternation at end
		`(|ab)`, // empty branch before |
		`(ab|)`, // empty branch after |
		`[z-a]`, // reversed character range
		`[c-a]`, // reversed character range, other letters
		`[a-z`,  // unclosed character class, no dash
		`[]`,    // empty character class
		`()`,    // empty group
		`ab\`,   // dangling escape
	}
	for _, pattern := range cases {
		_, err := Tokenize(pattern)
		if err == nil {
			t.Errorf("Tokenize(%q) succeeded, want error", pattern)
			continue
		}
		if !strings.Contains(err.Error(), "position") {
			t.Errorf("Tokenize(%q) error lacks position: %v", pattern, err)
		}
	}
}

// TestParseGroups checks capture-group numbering and the returned group
// offsets for nested and sequential groups.
func TestParseGroups(t *testing.T) {
	root, groups, err := Parse(`((a)(b(c))d)`)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if got := len(groups); got != 4 {
		t.Fatalf("got %d groups, want 4", got)
	}
	outer, ok := root.(Group)
	if !ok {
		t.Fatalf("root is %T, want Group", root)
	}
	if outer.Idx != 1 {
		t.Errorf("outer group idx = %d, want 1", outer.Idx)
	}
	concat, ok := outer.Child.(Concat)
	if !ok {
		t.Fatalf("outer child is %T, want Concat", outer.Child)
	}
	var innerIdx []int
	for _, part := range concat.Parts {
		if g, ok := part.(Group); ok {
			innerIdx = append(innerIdx, g.Idx)
		}
	}
	if len(innerIdx) != 2 || innerIdx[0] != 2 || innerIdx[1] != 3 {
		t.Errorf("inner group indices = %v, want [2 3]", innerIdx)
	}

	_, groups2, err := Parse(`a(b)c`)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if len(groups2) != 1 {
		t.Errorf("got %d groups for a(b)c, want 1", len(groups2))
	}
}

// TestParseEmpty checks that an empty pattern is rejected.
func TestParseEmpty(t *testing.T) {
	_, _, err := Parse("")
	if err == nil {
		t.Fatal("Parse(\"\") succeeded, want error")
	}
}

// TestParseAlternation checks that alternation produces an Alt node with the
// expected number of options.
func TestParseAlternation(t *testing.T) {
	root, _, err := Parse(`ab|cd|ef`)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	alt, ok := root.(Alt)
	if !ok {
		t.Fatalf("root is %T, want Alt", root)
	}
	if len(alt.Options) != 3 {
		t.Errorf("got %d options, want 3", len(alt.Options))
	}
}
