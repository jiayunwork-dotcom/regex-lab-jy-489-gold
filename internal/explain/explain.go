// Package explain renders a human-readable, line-by-line explanation of an
// AST produced by internal/reparse.
package explain

import (
	"fmt"
	"strings"

	"regex-lab/internal/reparse"
)

// Explain returns one human-readable line per AST node, with nested nodes
// indented under their parents.
func Explain(n reparse.Node) []string {
	var lines []string
	walk(n, "", &lines)
	return lines
}

func walk(n reparse.Node, indent string, lines *[]string) {
	switch v := n.(type) {
	case reparse.Literal:
		*lines = append(*lines, fmt.Sprintf("%sliteral '%c'", indent, v.Ch))
	case reparse.Any:
		*lines = append(*lines, indent+"any single character")
	case reparse.CharClass:
		*lines = append(*lines, indent+describeClass(v))
	case reparse.Star:
		*lines = append(*lines, indent+"zero or more of:")
		walk(v.Child, indent+"  ", lines)
	case reparse.Plus:
		*lines = append(*lines, indent+"one or more of:")
		walk(v.Child, indent+"  ", lines)
	case reparse.Quest:
		*lines = append(*lines, indent+"optional:")
		walk(v.Child, indent+"  ", lines)
	case reparse.Concat:
		for _, part := range v.Parts {
			walk(part, indent, lines)
		}
	case reparse.Alt:
		*lines = append(*lines, indent+"one of the following alternatives:")
		for i, opt := range v.Options {
			*lines = append(*lines, fmt.Sprintf("%s  alternative %d:", indent, i+1))
			walk(opt, indent+"    ", lines)
		}
	case reparse.Group:
		*lines = append(*lines, fmt.Sprintf("%scapture group %d:", indent, v.Idx))
		walk(v.Child, indent+"  ", lines)
	case reparse.Anchor:
		if v.Start {
			*lines = append(*lines, indent+"start of line")
		} else {
			*lines = append(*lines, indent+"end of line")
		}
	}
}

func describeClass(cc reparse.CharClass) string {
	parts := make([]string, 0, len(cc.Items))
	for _, it := range cc.Items {
		switch {
		case it.Named == "d":
			parts = append(parts, "any digit (0-9)")
		case it.Named == "w":
			parts = append(parts, "any word character (a-z, A-Z, 0-9, _)")
		case it.Named == "s":
			parts = append(parts, "any whitespace character")
		case it.Lo == it.Hi:
			parts = append(parts, fmt.Sprintf("'%c'", it.Lo))
		default:
			parts = append(parts, fmt.Sprintf("range %c-%c", it.Lo, it.Hi))
		}
	}
	joined := strings.Join(parts, ", ")
	if cc.Negated {
		return "any character except: " + joined
	}
	if len(parts) == 1 {
		it := cc.Items[0]
		if it.Named == "" && it.Lo != it.Hi {
			return fmt.Sprintf("one char in range %c-%c", it.Lo, it.Hi)
		}
		if it.Named == "" {
			return fmt.Sprintf("the character '%c'", it.Lo)
		}
		return parts[0]
	}
	return "one of: " + joined
}

// GroupCount returns the number of capture groups in the AST.
func GroupCount(n reparse.Node) int {
	switch v := n.(type) {
	case reparse.Group:
		return 1 + GroupCount(v.Child)
	case reparse.Star:
		return GroupCount(v.Child)
	case reparse.Plus:
		return GroupCount(v.Child)
	case reparse.Quest:
		return GroupCount(v.Child)
	case reparse.Concat:
		count := 0
		for _, part := range v.Parts {
			count += GroupCount(part)
		}
		return count
	case reparse.Alt:
		count := 0
		for _, opt := range v.Options {
			count += GroupCount(opt)
		}
		return count
	default:
		return 0
	}
}
