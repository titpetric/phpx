//go:build phpx

package runner

import (
	"sync"

	"github.com/titpetric/phpx/model"
)

// phpxMethodSites records the trait that declared a method, keyed by the
// declaration. A trait's method reaches the composing class flattened, and
// php's ReflectionMethod reports the class as its declaring class while the
// attributes written on the method stay in the trait's file and under the
// trait's name. A sync.Map holds it because two hoists in one runtime read it
// and the declaration is shared by every class that uses the trait.
var phpxMethodSites sync.Map

// phpxRecordMethodSite names the trait a method was declared in.
func phpxRecordMethodSite(fd *model.FuncDecl, owner string) {
	if fd == nil || owner == "" {
		return
	}
	phpxMethodSites.Store(fd, owner)
}

// phpxMethodSiteOf answers the trait a method was declared in, or "".
func phpxMethodSiteOf(fd *model.FuncDecl) string {
	if fd == nil {
		return ""
	}
	if v, ok := phpxMethodSites.Load(fd); ok {
		owner, _ := v.(string)
		return owner
	}
	return ""
}
