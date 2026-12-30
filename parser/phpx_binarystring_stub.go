//go:build !phpx

package parser

// phpxBinaryStringStart answers the untagged build, which reads no binary prefix.
func (l *lexer) phpxBinaryStringStart() bool { return false }

// phpxBinaryString answers the untagged build; phpxBinaryStringStart never opens it.
func (l *lexer) phpxBinaryString() error { return nil }
