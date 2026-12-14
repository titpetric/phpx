//go:build !phpx

package runner

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestFlatstackObjectStubReadsNothing(t *testing.T) {
	var h flatHost
	if _, handled := h.objectIndex(&model.Object{}, 0); handled {
		t.Fatal("the untagged build has no ArrayAccess read")
	}
	if _, handled := h.objectEntries(&model.Object{}); handled {
		t.Fatal("the untagged build walks no Traversable")
	}
}
