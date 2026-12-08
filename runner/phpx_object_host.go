//go:build phpx

package runner

import (
	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
)

func init() {
	phpval.PhpxObjectHost = func(v any) (any, bool) {
		obj, ok := v.(*model.Object)
		if !ok {
			return nil, false
		}
		return phpxHostValue(obj)
	}
}
