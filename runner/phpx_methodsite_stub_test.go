//go:build !phpx

package runner

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestPhpxMethodSiteUntagged(t *testing.T) {
	phpxRecordMethodSite(&model.FuncDecl{Name: "m"}, "T")
	if got := phpxMethodSiteOf(&model.FuncDecl{Name: "m"}); got != "" {
		t.Fatalf("untagged method site = %q, want empty", got)
	}
}
