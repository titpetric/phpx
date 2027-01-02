package flags_test

import (
	"reflect"
	"testing"

	"github.com/titpetric/phpx/internal/flags"
)

// TestPHPCliIniFlags covers php's -n, -c and -d: Pre accepts them with their
// values and leaves the script and its arguments in place.
func TestPHPCliIniFlags(t *testing.T) {
	opts, remaining, err := flags.Pre([]string{
		"-n", "-c", "/etc/php.ini", "-d", "extension=pdo_sqlite",
		"-d", "memory_limit=512M", "cron.php", "--flag",
	})
	if err != nil {
		t.Fatalf("Pre: %v", err)
	}
	if !opts.NoIni || opts.IniFile != "/etc/php.ini" {
		t.Errorf("opts = %+v, want -n and -c /etc/php.ini", opts)
	}
	if want := []string{"extension=pdo_sqlite", "memory_limit=512M"}; !reflect.DeepEqual(opts.IniDefs, want) {
		t.Errorf("IniDefs = %v, want %v", opts.IniDefs, want)
	}
	if want := []string{"cron.php", "--flag"}; !reflect.DeepEqual(remaining, want) {
		t.Errorf("remaining = %v, want %v", remaining, want)
	}
}
