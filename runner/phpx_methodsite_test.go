//go:build phpx

package runner

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestPhpxMethodSite(t *testing.T) {
	fd := &model.FuncDecl{Name: "realPrimaryKey"}
	if got := phpxMethodSiteOf(fd); got != "" {
		t.Fatalf("unrecorded method site = %q, want empty", got)
	}
	phpxRecordMethodSite(fd, "T")
	if got := phpxMethodSiteOf(fd); got != "T" {
		t.Fatalf("method site = %q, want T", got)
	}
	phpxRecordMethodSite(nil, "T")
	if got := phpxMethodSiteOf(nil); got != "" {
		t.Fatalf("nil method site = %q, want empty", got)
	}
}
