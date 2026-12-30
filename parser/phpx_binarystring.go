//go:build phpx

package parser

import (
	"fmt"
	"strings"
)

// phpxBinaryStringStart reports whether a `b` or `B` prefix at l.pos opens a
// binary string or heredoc, php's `b'x'`, `B"x"` and `b<<<ID` forms.
func (l *lexer) phpxBinaryStringStart() bool {
	if l.pos+1 >= len(l.src) || (l.src[l.pos] != 'b' && l.src[l.pos] != 'B') {
		return false
	}
	rest := l.src[l.pos+1:]
	return rest[0] == '\'' || rest[0] == '"' || strings.HasPrefix(rest, "<<<")
}

// phpxBinaryString reads a binary-prefixed string or heredoc. Since php 7 the
// prefix changes no value, so the literal decodes as an ordinary one.
func (l *lexer) phpxBinaryString() error {
	l.advanceRune()
	if l.pos < len(l.src) && (l.src[l.pos] == '\'' || l.src[l.pos] == '"') {
		return l.lexString(l.src[l.pos])
	}
	if !l.phpxHeredoc() {
		return fmt.Errorf("line %d: unexpected character %q", l.line, l.src[l.pos-1])
	}
	return nil
}
