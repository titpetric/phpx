package runner_test

import (
	"bytes"
	"testing"

	"github.com/titpetric/phpx/internal/testutil"
	"github.com/titpetric/phpx/parser"
	"github.com/titpetric/phpx/runner"
)

// TestEvalSimpleOperatorShapes runs every operator the direct evaluator
// accepts over variables and literals. The expected output is php 8.4's; a
// shape the direct path answered differently would change a line.
func TestEvalSimpleOperatorShapes(t *testing.T) {
	t.Parallel()

	const source = `<?php
$a = 7; $b = 3;
echo $a + $b, "|", $a - $b, "|", $a * $b, "|", $a / 2, "|", $a % $b, "|", $a ** 2, "\n";
echo ($a == 7), "|", ($a != 7), "|", ($a === 7), "|", ($a !== 7), "|", ($a < $b), "|", ($a <= 7), "|", ($a > $b), "|", ($a >= 7), "\n";
echo ($a & $b), "|", ($a | $b), "|", ($a ^ $b), "|", ($a << 1), "|", ($a >> 1), "\n";
echo ($a > $b && $b > 2), "|", ($a < $b || $b == 3), "|", ($a > $b xor $b > 2), "\n";
echo (($a > $b) <=> ($b > 5)), "|", "x" . $a, "|", -$a, "|", +$b, "|", !$a, "\n";
`
	const want = "10|4|21|3.5|1|49\n1||1|||1|1|1\n3|7|4|14|3\n1|1|\n1|x7|-7|3|\n"

	var out bytes.Buffer
	rt := testutil.Runtime(t, &out, runner.Options{})
	program, err := parser.Parse(source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := out.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
