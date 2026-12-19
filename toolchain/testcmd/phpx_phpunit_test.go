package testcmd_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpx/toolchain/testcmd"
)

// TestRunVendoredPHPUnit covers the command's other half: a checkout with no
// .phpt fixture and a vendored phpunit is a suite to run, not an empty
// selection, and the entry runs under the same interpreter as the command.
func TestRunVendoredPHPUnit(t *testing.T) {
	writeTree(t, map[string]string{
		"vendor/bin/phpunit": "<?php echo \"PHPUNIT-OK\\n\";\n",
	})

	out, err := captureRun(t, []string{"."}, pkg.Options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{"Suite: vendor/bin/phpunit", "PHPUNIT-OK"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}

// TestRunVendoredPHPUnitMatrixSkipsSuite keeps a fixture matrix from
// starting the suite a fixture tree ships: --matrix compares fixtures across
// runtimes, so a vendor/bin entry below the tree is not a suite to run.
func TestRunVendoredPHPUnitMatrixSkipsSuite(t *testing.T) {
	writeTree(t, map[string]string{
		"suite/tree/vendor/bin/phpunit": "<?php echo \"PHPUNIT-OK\\n\";\n",
		"suite/tree/a.phpt":             "name: a\ndescription: a fixture.\n---\n<?php echo \"a\";\n---\na\n",
	})

	out, err := captureRun(t, []string{"suite/tree/..."}, pkg.Options{Matrix: true})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.Contains(out, "Suite: vendor/bin/phpunit") || strings.Contains(out, "PHPUNIT-OK") {
		t.Fatalf("a matrix run started the vendored suite:\n%s", out)
	}
}

// TestRunVendoredPHPUnitFailure reports the runner's exit as the command's
// failure rather than a passing run.
func TestRunVendoredPHPUnitFailure(t *testing.T) {
	writeTree(t, map[string]string{
		"vendor/bin/phpunit": "<?php exit(1);\n",
	})

	if _, err := captureRun(t, []string{"."}, pkg.Options{}); err == nil {
		t.Fatal("a failing vendored suite returned nil, want an error")
	}
}
