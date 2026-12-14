//go:build !phpx

package runner

import (
	"github.com/titpetric/phpx/flatstack/engine"
	"github.com/titpetric/phpx/model"
)

// objectIndex answers the untagged build, which carries no ArrayAccess surface.
func (h flatHost) objectIndex(_ *model.Object, _ any) (any, bool) { return nil, false }

// objectEntries answers the untagged build, which carries no Traversable walk.
func (h flatHost) objectEntries(_ *model.Object) ([]engine.Entry, bool) { return nil, false }
