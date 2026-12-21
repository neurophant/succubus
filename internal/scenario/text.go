// SPDX-License-Identifier: MIT

package scenario

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ReplaceScalar puts a value in the place of one scalar of the text of a scenario file: at the
// line and the column the parser placed the scalar, and the rest of the text stands as it was
// — its comments, its styles, its order. The value is written as a scalar in single quotes,
// which carries any text of one line. A scalar that does not stand on one line of its own is
// not replaced.
func ReplaceScalar(text []byte, scalar *yaml.Node, value string) ([]byte, error) {
	if scalar.Kind != yaml.ScalarNode {
		return nil, errors.New("the node is no scalar")
	}
	if strings.ContainsAny(value, "\r\n") {
		return nil, fmt.Errorf("the value %q carries a line break: one scalar of one line takes none", value)
	}
	lines := strings.Split(string(text), "\n")
	if scalar.Line < 1 || scalar.Line > len(lines) || scalar.Column < 1 || scalar.Column > len(lines[scalar.Line-1]) {
		return nil, fmt.Errorf("the scalar stands at %d:%d, outside the text", scalar.Line, scalar.Column)
	}
	line := lines[scalar.Line-1]
	start := scalar.Column - 1
	end, err := scalarEnd(line, start, scalar.Style)
	if err != nil {
		return nil, fmt.Errorf("%d:%d: %w", scalar.Line, scalar.Column, err)
	}
	lines[scalar.Line-1] = line[:start] + "'" + strings.ReplaceAll(value, "'", "''") + "'" + line[end:]
	return []byte(strings.Join(lines, "\n")), nil
}

// scalarEnd returns where a scalar that begins on a line ends: after its closing quote, or —
// plain — before the comment that follows it, or at the end of the line.
func scalarEnd(line string, start int, style yaml.Style) (int, error) {
	const untold = "the scalar does not stand on one line of its own"
	switch {
	case style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		return 0, errors.New(untold)
	case style&yaml.SingleQuotedStyle != 0:
		for i := start + 1; i < len(line); i++ {
			// Two apostrophes in a row are one apostrophe of the value, not the end.
			if line[i] == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i++
					continue
				}
				return i + 1, nil
			}
		}
	case style&yaml.DoubleQuotedStyle != 0:
		for i := start + 1; i < len(line); i++ {
			if line[i] == '\\' {
				i++
				continue
			}
			if line[i] == '"' {
				return i + 1, nil
			}
		}
	default:
		if cut := strings.Index(line[start:], " #"); cut >= 0 {
			return start + cut, nil
		}
		return len(line), nil
	}
	return 0, errors.New(untold)
}
