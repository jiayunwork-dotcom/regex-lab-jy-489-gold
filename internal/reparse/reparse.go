// Package reparse implements a hand-written tokenizer and recursive-descent
// parser that turns a regular-expression pattern into an AST. It deliberately
// does not use the standard library regexp package for parsing.
package reparse

import "fmt"

// Node is a node in the parsed regular-expression AST.
type Node interface{ isNode() }

// Literal matches one specific character.
type Literal struct{ Ch byte }

// Any matches any single character (".").
type Any struct{}

// ClassItem is one element inside a character class: either a character
// range/single character (Lo/Hi, with Lo == Hi for single characters) or a
// named shorthand class (Named is "d", "w" or "s").
type ClassItem struct {
	Lo, Hi byte
	Named  string
}

// CharClass matches one character from a set of items, or from the
// complement of that set when Negated is true.
type CharClass struct {
	Negated bool
	Items   []ClassItem
}

// Star matches zero or more repetitions of Child.
type Star struct{ Child Node }

// Plus matches one or more repetitions of Child.
type Plus struct{ Child Node }

// Quest matches zero or one occurrence of Child.
type Quest struct{ Child Node }

// Concat matches its parts in sequence.
type Concat struct{ Parts []Node }

// Alt matches exactly one of its options.
type Alt struct{ Options []Node }

// Group is a capture group numbered from 1 in order of appearance.
type Group struct {
	Idx   int
	Child Node
}

// Anchor matches the start (Start) or end of the input line.
type Anchor struct{ Start bool }

func (Literal) isNode()   {}
func (Any) isNode()       {}
func (CharClass) isNode() {}
func (Star) isNode()      {}
func (Plus) isNode()      {}
func (Quest) isNode()     {}
func (Concat) isNode()    {}
func (Alt) isNode()       {}
func (Group) isNode()     {}
func (Anchor) isNode()    {}

// TokenType identifies the kind of a Token.
type TokenType int

const (
	TokEOF TokenType = iota
	TokLiteral
	TokEscape
	TokDot
	TokStar
	TokPlus
	TokQuest
	TokPipe
	TokLParen
	TokRParen
	TokLBracket
	TokRBracket
	TokCaret
	TokDollar
	TokDash
)

var tokNames = map[TokenType]string{
	TokEOF:      "end of pattern",
	TokLiteral:  "LITERAL",
	TokEscape:   "ESCAPE",
	TokDot:      "DOT",
	TokStar:     "STAR",
	TokPlus:     "PLUS",
	TokQuest:    "QUEST",
	TokPipe:     "PIPE",
	TokLParen:   "LPAREN",
	TokRParen:   "RPAREN",
	TokLBracket: "LBRACKET",
	TokRBracket: "RBRACKET",
	TokCaret:    "CARET",
	TokDollar:   "DOLLAR",
	TokDash:     "DASH",
}

// Token is one lexical token of a pattern. Pos is the byte offset in the
// original pattern where the token starts.
type Token struct {
	Type  TokenType
	Pos   int
	Ch    byte   // literal character for TokLiteral
	Named string // shorthand name for TokEscape ("d", "w" or "s")
}

func (t Token) String() string {
	switch t.Type {
	case TokLiteral:
		return fmt.Sprintf("LITERAL %q", string(t.Ch))
	case TokEscape:
		return fmt.Sprintf("ESCAPE \\%s", t.Named)
	default:
		return tokNames[t.Type]
	}
}

func errAt(pos int, format string, a ...any) error {
	return fmt.Errorf("reparse: "+format+" at position %d", append(a, pos)...)
}

// Tokenize converts a pattern into a token stream. It reports errors, each
// carrying the offending byte position, for: an unclosed "[", an unclosed
// "(", an unmatched ")", an alternation "|" at a branch boundary (start or
// end of the pattern, or adjacent to "(" or ")"), a reversed character range
// such as [z-a], an empty character class, an empty group, and a dangling
// backslash.
func Tokenize(pattern string) ([]Token, error) {
	var toks []Token
	depth := 0
	var openPositions []int
	n := len(pattern)
	for i := 0; i < n; i++ {
		c := pattern[i]
		switch c {
		case '\\':
			if i+1 >= n {
				return nil, errAt(i, "dangling escape")
			}
			i++
			e := pattern[i]
			if e == 'd' || e == 'w' || e == 's' {
				toks = append(toks, Token{Type: TokEscape, Pos: i - 1, Named: string(e)})
			} else {
				toks = append(toks, Token{Type: TokLiteral, Pos: i - 1, Ch: e})
			}
		case '.':
			toks = append(toks, Token{Type: TokDot, Pos: i})
		case '*':
			toks = append(toks, Token{Type: TokStar, Pos: i})
		case '+':
			toks = append(toks, Token{Type: TokPlus, Pos: i})
		case '?':
			toks = append(toks, Token{Type: TokQuest, Pos: i})
		case '|':
			if i == 0 {
				return nil, errAt(i, "alternation '|' at start of pattern")
			}
			if i == n-1 {
				return nil, errAt(i, "alternation '|' at end of pattern")
			}
			if pattern[i-1] == '|' || pattern[i-1] == '(' {
				return nil, errAt(i, "empty branch before '|'")
			}
			if pattern[i+1] == '|' || pattern[i+1] == ')' {
				return nil, errAt(i, "empty branch after '|'")
			}
			toks = append(toks, Token{Type: TokPipe, Pos: i})
		case '(':
			if i+1 < n && pattern[i+1] == ')' {
				return nil, errAt(i+1, "empty group")
			}
			depth++
			openPositions = append(openPositions, i)
			toks = append(toks, Token{Type: TokLParen, Pos: i})
		case ')':
			if depth == 0 {
				return nil, errAt(i, "unmatched ')'")
			}
			depth--
			toks = append(toks, Token{Type: TokRParen, Pos: i})
		case '[':
			j := i + 1
			neg := false
			if j < n && pattern[j] == '^' {
				neg = true
				j++
			}
			contentStart := j
			k := j
			for k < n {
				if pattern[k] == ']' {
					break
				}
				if pattern[k] == '\\' {
					k++
				}
				k++
			}
			if k >= n {
				return nil, errAt(i, "unclosed '['")
			}
			if k == contentStart {
				return nil, errAt(i, "empty character class")
			}
			toks = append(toks, Token{Type: TokLBracket, Pos: i})
			if neg {
				toks = append(toks, Token{Type: TokCaret, Pos: i + 1})
			}
			prevPlain := false
			for m := contentStart; m < k; m++ {
				ch := pattern[m]
				switch {
				case ch == '\\':
					if m+1 >= k {
						return nil, errAt(m, "dangling escape in character class")
					}
					e := pattern[m+1]
					if e == 'd' || e == 'w' || e == 's' {
						toks = append(toks, Token{Type: TokEscape, Pos: m, Named: string(e)})
					} else {
						toks = append(toks, Token{Type: TokLiteral, Pos: m, Ch: e})
					}
					m++
					prevPlain = false
				case ch == '-' && prevPlain && m+1 < k && pattern[m+1] != '\\':
					lo, hi := pattern[m-1], pattern[m+1]
					if lo > hi {
						return nil, errAt(m-1, "invalid character range %c-%c", lo, hi)
					}
					toks = append(toks, Token{Type: TokDash, Pos: m})
					prevPlain = false
				default:
					toks = append(toks, Token{Type: TokLiteral, Pos: m, Ch: ch})
					prevPlain = true
				}
			}
			toks = append(toks, Token{Type: TokRBracket, Pos: k})
			i = k
		case '^':
			toks = append(toks, Token{Type: TokCaret, Pos: i})
		case '$':
			toks = append(toks, Token{Type: TokDollar, Pos: i})
		default:
			toks = append(toks, Token{Type: TokLiteral, Pos: i, Ch: c})
		}
	}
	if depth > 0 {
		return nil, errAt(openPositions[len(openPositions)-1], "unclosed '('")
	}
	return toks, nil
}

type parser struct {
	toks   []Token
	pos    int
	groups []int // start offsets of capture groups, in order of appearance
}

// Parse tokenizes and parses a pattern, returning the AST root and the start
// offsets of all capture groups. The number of capture groups is len(groups).
// An empty pattern is an error, as is any syntax error detected during
// tokenizing or parsing.
func Parse(pattern string) (Node, []int, error) {
	if pattern == "" {
		return nil, nil, fmt.Errorf("reparse: empty pattern")
	}
	toks, err := Tokenize(pattern)
	if err != nil {
		return nil, nil, err
	}
	p := &parser{toks: toks}
	root, err := p.parseAlt()
	if err != nil {
		return nil, nil, err
	}
	if p.pos != len(toks) {
		return nil, nil, errAt(toks[p.pos].Pos, "unexpected %s", toks[p.pos])
	}
	return root, p.groups, nil
}

func (p *parser) peek() Token {
	if p.pos < len(p.toks) {
		return p.toks[p.pos]
	}
	return Token{Type: TokEOF, Pos: len(p.toks)}
}

func (p *parser) parseAlt() (Node, error) {
	first, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	options := []Node{first}
	for p.peek().Type == TokPipe {
		p.pos++
		next, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		options = append(options, next)
	}
	if len(options) == 1 {
		return options[0], nil
	}
	return Alt{Options: options}, nil
}

func (p *parser) parseConcat() (Node, error) {
	var parts []Node
	if p.peek().Type == TokCaret {
		p.pos++
		parts = append(parts, Anchor{Start: true})
	}
	for {
		t := p.peek()
		if t.Type == TokEOF || t.Type == TokPipe || t.Type == TokRParen {
			break
		}
		part, err := p.parseRepeat()
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return nil, errAt(p.peek().Pos, "empty subexpression")
	}
	if len(parts) == 1 {
		return parts[0], nil
	}
	return Concat{Parts: parts}, nil
}

func (p *parser) parseRepeat() (Node, error) {
	atom, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	for {
		switch p.peek().Type {
		case TokStar:
			p.pos++
			atom = Star{Child: atom}
		case TokPlus:
			p.pos++
			atom = Plus{Child: atom}
		case TokQuest:
			p.pos++
			atom = Quest{Child: atom}
		default:
			return atom, nil
		}
	}
}

func (p *parser) parseAtom() (Node, error) {
	t := p.peek()
	switch t.Type {
	case TokLiteral:
		p.pos++
		return Literal{Ch: t.Ch}, nil
	case TokEscape:
		p.pos++
		return CharClass{Items: []ClassItem{{Named: t.Named}}}, nil
	case TokDot:
		p.pos++
		return Any{}, nil
	case TokDollar:
		p.pos++
		return Anchor{Start: false}, nil
	case TokCaret:
		// A caret that is not at the start of a branch is a literal.
		p.pos++
		return Literal{Ch: '^'}, nil
	case TokLParen:
		p.pos++
		p.groups = append(p.groups, t.Pos)
		idx := len(p.groups) - 1
		child, err := p.parseAlt()
		if err != nil {
			return nil, err
		}
		if p.peek().Type != TokRParen {
			return nil, errAt(t.Pos, "unclosed group opened")
		}
		p.pos++
		return Group{Idx: idx, Child: child}, nil
	case TokLBracket:
		p.pos++
		return p.parseClass()
	default:
		return nil, errAt(t.Pos, "unexpected %s", t)
	}
}

func (p *parser) parseClass() (Node, error) {
	cc := CharClass{}
	if p.peek().Type == TokCaret {
		p.pos++
		cc.Negated = true
	}
	for {
		t := p.peek()
		if t.Type == TokRBracket {
			p.pos++
			break
		}
		if t.Type == TokEOF {
			return nil, errAt(t.Pos, "unclosed '['")
		}
		switch t.Type {
		case TokLiteral:
			p.pos++
			if p.peek().Type == TokDash && p.pos+1 < len(p.toks) && p.toks[p.pos+1].Type == TokLiteral {
				hiTok := p.toks[p.pos+1]
				if t.Ch > hiTok.Ch {
					return nil, errAt(t.Pos, "invalid character range %c-%c", t.Ch, hiTok.Ch)
				}
				cc.Items = append(cc.Items, ClassItem{Lo: t.Ch, Hi: hiTok.Ch})
				p.pos += 2
			} else {
				cc.Items = append(cc.Items, ClassItem{Lo: t.Ch, Hi: t.Ch})
			}
		case TokEscape:
			p.pos++
			cc.Items = append(cc.Items, ClassItem{Named: t.Named})
		case TokDash:
			p.pos++
			cc.Items = append(cc.Items, ClassItem{Lo: '-', Hi: '-'})
		default:
			return nil, errAt(t.Pos, "unexpected %s in character class", t)
		}
	}
	return cc, nil
}
