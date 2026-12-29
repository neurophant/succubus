// SPDX-License-Identifier: MIT

package walk

import (
	"regexp"
	"regexp/syntax"
	"strings"
)

// example returns a text a regular expression takes, read from the expression itself, and
// whether it holds one: a literal as it is written, the first of alternatives, the least of
// the repetitions, a letter of a class — and nothing for the bounds of a line, of a text and
// of a word. An expression that takes nothing, or whose text it does not take, yields none.
func example(pattern string) (string, bool) {
	parsed, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return "", false
	}
	text, ok := of(parsed)
	if !ok {
		return "", false
	}
	re, err := regexp.Compile(pattern)
	if err != nil || !re.MatchString(text) {
		return "", false
	}
	return text, true
}

// of reads one node of an expression as a text the node takes.
func of(re *syntax.Regexp) (string, bool) {
	switch re.Op {
	case syntax.OpLiteral:
		return string(re.Rune), true
	case syntax.OpCharClass:
		if len(re.Rune) == 0 {
			return "", false
		}
		return string(friendly(re.Rune)), true
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return "x", true
	case syntax.OpConcat:
		var text strings.Builder
		for _, part := range re.Sub {
			s, ok := of(part)
			if !ok {
				return "", false
			}
			text.WriteString(s)
		}
		return text.String(), true
	case syntax.OpAlternate:
		for _, part := range re.Sub {
			if s, ok := of(part); ok {
				return s, true
			}
		}
		return "", false
	case syntax.OpQuest, syntax.OpStar, syntax.OpEmptyMatch:
		return "", true
	case syntax.OpPlus:
		return of(re.Sub[0])
	case syntax.OpRepeat:
		if re.Min == 0 {
			return "", true
		}
		s, ok := of(re.Sub[0])
		return strings.Repeat(s, re.Min), ok
	case syntax.OpCapture:
		return of(re.Sub[0])
	case syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText,
		syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		return "", true
	}
	return "", false
}

// friendly returns the character of a class that a path and a parameter are written with: a
// lowercase letter where the class holds one, else a digit, else an uppercase letter, else
// the first character of the class.
func friendly(ranges []rune) rune {
	for _, class := range []struct{ low, high rune }{{'a', 'z'}, {'0', '9'}, {'A', 'Z'}} {
		for i := 0; i+1 < len(ranges); i += 2 {
			if lo, hi := ranges[i], ranges[i+1]; lo <= class.high && hi >= class.low {
				return max(lo, class.low)
			}
		}
	}
	return ranges[0]
}
