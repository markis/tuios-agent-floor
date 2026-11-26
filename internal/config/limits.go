package config

import (
	"strings"
)

// What a file may hold. The decoder's time and memory grow with the square of the nesting, of the
// length of a key and of the length of a line, so the size of the file alone bounds none of them,
// and a process that is out of memory is dead, with no panic to recover. Nothing this program
// reads needs more than a few short lines of one level, so the rule is simple, not TOML's own:
// what it does not allow is refused whole, as malformed.
const (
	maxSize  = 16 << 10
	maxLine  = 1 << 10
	maxDepth = 8
	maxParts = 8
)

// check refuses a file that holds a multi-line string (`"""` or `”'`, anywhere), a line of more
// than maxLine bytes, brackets (`[` and `{`) nested deeper than maxDepth, or a dotted key of more
// than maxParts parts. Strings and comments of a line are not counted: a string is closed by its
// quote (a basic one skips what a backslash escapes, a literal one has no escapes), a comment is
// the rest of the line. A line whose string is not closed is the decoder's to refuse.
func check(text string) error {
	if strings.Contains(text, `"""`) || strings.Contains(text, `'''`) {
		return problem("multi-line strings are not read")
	}
	depth := 0
	for line := range strings.SplitSeq(text, "\n") {
		if len(line) > maxLine {
			return problem("a line of more than 1 KiB")
		}
		dots := 0
		for i := 0; i < len(line); i++ {
			switch line[i] {
			case '#':
				i = len(line)
			case '"', '\'':
				i = closing(line, i)
			case '[', '{':
				depth++
				dots = 0
				if depth > maxDepth {
					return problem("nested deeper than 8 levels")
				}
			case ']', '}':
				depth = max(depth-1, 0)
				dots = 0
			case ',', '=':
				dots = 0
			case '.':
				dots++
				if dots >= maxParts {
					return problem("a key of more than 8 parts")
				}
			}
		}
	}
	return nil
}

// closing is the index of the quote that closes the string opened at i, or the end of the line.
func closing(line string, i int) int {
	quote := line[i]
	for j := i + 1; j < len(line); j++ {
		switch {
		case quote == '"' && line[j] == '\\':
			j++
		case line[j] == quote:
			return j
		}
	}
	return len(line)
}
