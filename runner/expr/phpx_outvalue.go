//go:build phpx

package expr

import (
	"github.com/titpetric/phpx/model"
)

// phpxOutValueArgs leaves the argument list alone: openssl_encrypt reports the
// GCM tag through its setter parameter and openssl_decrypt reads the tag as an
// ordinary sixth argument, so neither needs a second copy of its value.
func (dc *directCompiler) phpxOutValueArgs(_ *model.Call, args []closure) ([]closure, error) {
	return args, nil
}
