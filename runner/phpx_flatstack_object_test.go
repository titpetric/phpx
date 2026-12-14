//go:build phpx

package runner

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestFlatstackObjectWithoutSurfaceFallsBack(t *testing.T) {
	var h flatHost
	if _, handled := h.objectIndex(&model.Object{}, 0); handled {
		t.Fatal("an object with no offsetGet is not indexed")
	}
	if _, handled := h.objectEntries(&model.Object{}); handled {
		t.Fatal("an object with no iterator walks its properties")
	}
}
