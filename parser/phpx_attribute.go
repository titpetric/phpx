//go:build phpx

package parser

import "strings"

// phpxSkipAttribute drops a `#[ ... ]` attribute group, up to its closing
// bracket, so one written inside a parameter list ends where the group ends and
// not at the end of the line. Reflection reads the groups from the source text.
// A comment inside the group is skipped whole: an apostrophe in prose is not a
// string, and a bracket in one does not close the group.
func (l *lexer) phpxSkipAttribute() bool {
	depth := 0
	i := l.pos + 1
	for i < len(l.src) {
		switch c := l.src[i]; c {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				for l.pos <= i {
					l.advanceRune()
				}
				return true
			}
		case '<':
			if strings.HasPrefix(l.src[i:], "<<<") {
				if end := phpxHeredocEnd(l.src, i); end >= 0 {
					i = end
					continue
				}
			}
		case '\'', '"':
			i++
			for i < len(l.src) && l.src[i] != c {
				if l.src[i] == '\\' {
					i++
				}
				i++
			}
		case '/':
			if strings.HasPrefix(l.src[i:], "//") {
				i = skipToLineEnd(l.src, i)
				continue
			}
			if strings.HasPrefix(l.src[i:], "/*") {
				i = skipBlock(l.src, i)
				continue
			}
		case '#':
			if i > l.pos+1 {
				i = skipToLineEnd(l.src, i)
				continue
			}
		}
		i++
	}
	return false
}

// skipToLineEnd answers the index of the newline closing a line comment.
func skipToLineEnd(src string, i int) int {
	for i < len(src) && src[i] != '\n' {
		i++
	}
	return i
}

// skipBlock answers the index after the `*/` closing a block comment.
func skipBlock(src string, i int) int {
	if end := strings.Index(src[i+2:], "*/"); end >= 0 {
		return i + 2 + end + 2
	}
	return len(src)
}
