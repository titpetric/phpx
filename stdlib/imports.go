package stdlib

// Blank imports wire the standard binding packages into any binary that uses
// stdlib: each bindings package registers its areas from init(), and Mount
// runs the installers.
import (
	_ "github.com/titpetric/phpx/stdlib/go/bindings"
	_ "github.com/titpetric/phpx/stdlib/ps/bindings"
	_ "github.com/titpetric/phpx/stdlib/px/phpx"
)
