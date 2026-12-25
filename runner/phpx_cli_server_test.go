package runner

import (
	"strconv"
	"testing"
)

// TestCLIServerNamesTheScript pins the $_SERVER names php's cli SAPI sets: the
// path the command line spelled under four keys, an empty DOCUMENT_ROOT, and
// the request time as a number.
func TestCLIServerNamesTheScript(t *testing.T) {
	c := NewContext()
	c.SAPI = "cli"
	c.PhpxSetCLIServer("bin/app.php")

	for _, name := range []string{"PHP_SELF", "SCRIPT_NAME", "SCRIPT_FILENAME", "PATH_TRANSLATED"} {
		if got := c.Server[name]; got != "bin/app.php" {
			t.Errorf("%s = %q, want the script path", name, got)
		}
	}
	if docRoot, ok := c.Server["DOCUMENT_ROOT"]; !ok || docRoot != "" {
		t.Errorf("DOCUMENT_ROOT = %q, %v, want an empty name that is present", docRoot, ok)
	}
	if _, err := strconv.ParseInt(c.Server["REQUEST_TIME"], 10, 64); err != nil {
		t.Errorf("REQUEST_TIME = %q, want seconds: %v", c.Server["REQUEST_TIME"], err)
	}
	if _, err := strconv.ParseFloat(c.Server["REQUEST_TIME_FLOAT"], 64); err != nil {
		t.Errorf("REQUEST_TIME_FLOAT = %q, want a float: %v", c.Server["REQUEST_TIME_FLOAT"], err)
	}

	// ServerMap answers both times as numbers, as php does.
	m := c.ServerMap()
	if _, ok := m.Read("REQUEST_TIME").(int64); !ok {
		t.Errorf("$_SERVER[REQUEST_TIME] = %T, want an int", m.Read("REQUEST_TIME"))
	}
	if _, ok := m.Read("REQUEST_TIME_FLOAT").(float64); !ok {
		t.Errorf("$_SERVER[REQUEST_TIME_FLOAT] = %T, want a float", m.Read("REQUEST_TIME_FLOAT"))
	}
}

// TestCLIServerCarriesEnvironment pins that the process environment joins
// $_SERVER as php's cli SAPI does, while the SAPI names win over an env of
// the same spelling.
func TestCLIServerCarriesEnvironment(t *testing.T) {
	t.Setenv("PHPX_TEST_SERVER_ENV", "from-env")
	t.Setenv("PHP_SELF", "from-env")
	c := NewContext()
	c.SAPI = "cli"
	c.PhpxSetCLIServer("bin/app.php")

	if got := c.ServerMap().Read("PHPX_TEST_SERVER_ENV"); got != "from-env" {
		t.Errorf("$_SERVER[PHPX_TEST_SERVER_ENV] = %v, want from-env", got)
	}
	if got := c.Server["PHP_SELF"]; got != "bin/app.php" {
		t.Errorf("PHP_SELF = %q, want the SAPI script path", got)
	}
}
