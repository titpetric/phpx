package ps

import (
	"testing"
)

func TestPhpxStartVerbs(t *testing.T) {
	cases := []struct {
		body string
		want string
		utf8 bool
	}{
		{`(*UTF8)\A[a-z]+\z`, `\A[a-z]+\z`, true},
		{`(*UTF)\w+`, `\w+`, true},
		{`(*UCP)\w+`, `\w+`, true},
		{`(*UTF8)(*UCP)\w+`, `\w+`, true},
		{`(*NO_JIT)(*UTF8)\w+`, `\w+`, true},
		{`(?<name>\w+)`, `(?<name>\w+)`, false},
		{`\A(*UTF8)x`, `\A(*UTF8)x`, false},
	}
	for _, c := range cases {
		got, utf8 := phpxStartVerbs(c.body)
		if got != c.want || utf8 != c.utf8 {
			t.Errorf("phpxStartVerbs(%q) = %q, %v; want %q, %v", c.body, got, utf8, c.want, c.utf8)
		}
	}
}
