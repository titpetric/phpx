//go:build !phpx

package ps

import (
	"github.com/titpetric/phpx/runner"
)

// phpxRegisterGD adds nothing to the untagged build.
func phpxRegisterGD(*runner.Runtime, gdRoot) {}
