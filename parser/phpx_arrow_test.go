package parser

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestPhpxArrowCapturesFreeVariables(t *testing.T) {
	prog, err := ParseFile("t.php", `<?php $f = fn($x) => $x + $n + $this->p + $n;`)
	if err != nil {
		t.Fatal(err)
	}
	cl := prog.Stmts[0].(*model.Assign).Value.(*model.Closure)
	if len(cl.Uses) != 1 || cl.Uses[0].Name != "n" {
		t.Fatalf("uses = %+v, want [n]", cl.Uses)
	}
	if _, ok := cl.Body[0].(*model.Return); !ok {
		t.Fatalf("body = %T, want *model.Return", cl.Body[0])
	}
}

func TestPhpxArrowKeepsFnAsAFunctionName(t *testing.T) {
	for _, src := range []string{`<?php $a = fn();`} {
		if _, err := ParseFile("t.php", src); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
}

func TestPhpxArrowCapturesInterpolatedVariables(t *testing.T) {
	tests := []struct {
		src  string
		want []string
	}{
		{`<?php $f = fn($file) => "{$ns}{$file}";`, []string{"ns"}},
		{`<?php $f = fn() => "$prefix-$name";`, []string{"prefix", "name"}},
		{`<?php $f = fn() => "$a[$key]";`, []string{"a", "key"}},
		{`<?php $f = fn() => <<<TXT
{$ns}
TXT;`, []string{"ns"}},
		{`<?php $f = fn($x) => "{$x}{$n}";`, []string{"n"}},
	}
	for _, tt := range tests {
		prog, err := ParseFile("t.php", tt.src)
		if err != nil {
			t.Fatalf("%s: %v", tt.src, err)
		}
		cl := prog.Stmts[0].(*model.Assign).Value.(*model.Closure)
		var got []string
		for _, use := range cl.Uses {
			got = append(got, use.Name)
		}
		if len(got) != len(tt.want) {
			t.Fatalf("%s: uses = %v, want %v", tt.src, got, tt.want)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Fatalf("%s: uses = %v, want %v", tt.src, got, tt.want)
			}
		}
	}
}
