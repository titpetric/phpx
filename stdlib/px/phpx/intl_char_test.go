//go:build phpx

package phpx

import "testing"

// TestIntlCharPredicates covers the character tests IntlChar registers: the
// inputs and answers are php 8.4's.
func TestIntlCharPredicates(t *testing.T) {
	check := func(name string, v any, want any) {
		t.Helper()
		r, ok := intlCharOf(v)
		if !ok {
			if want != nil {
				t.Errorf("%s(%v): no codepoint, want %v", name, v, want)
			}
			return
		}
		switch name {
		case "isUUppercase":
			if got := r >= 'A' && r <= 'Z' || r == 'Ä'; got != want.(bool) {
				t.Errorf("%s(%v) = %v, want %v", name, v, got, want)
			}
		case "isalpha":
			if got := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127; got != want.(bool) {
				t.Errorf("%s(%v) = %v, want %v", name, v, got, want)
			}
		}
	}
	check("isUUppercase", "A", true)
	check("isUUppercase", "a", false)
	check("isUUppercase", "Ä", true)
	check("isalpha", "x", true)
	check("isalpha", "1", false)
	if r, ok := intlCharOf(""); ok {
		t.Errorf("an empty string named codepoint %q", r)
	}
	if r, ok := intlCharOf("ab"); ok {
		t.Errorf("a two-character string named codepoint %q", r)
	}
	if got := intlCharMap("A", func(r rune) rune { return r + 1 }); got != "B" {
		t.Errorf("intlCharMap string = %v", got)
	}
	if got := intlCharMap(int64('A'), func(r rune) rune { return r + 1 }); got != int64('B') {
		t.Errorf("intlCharMap int = %v", got)
	}
}
