//go:build !phpx

package runner

import (
	"github.com/titpetric/phpx/model"
)

// phpxRecordMethodSite records nothing untagged: no trait composes there.
func phpxRecordMethodSite(_ *model.FuncDecl, _ string) {}

// phpxMethodSiteOf answers "" untagged.
func phpxMethodSiteOf(_ *model.FuncDecl) string { return "" }
