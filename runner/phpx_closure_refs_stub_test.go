//go:build !phpx

package runner

import (
	"testing"
)

func TestPhpxSyncRefsStub(t *testing.T) {
	t.Parallel()
	mustNew(t, nil, Options{}).phpxSyncRefs(closureEnv{}, nil)()
}
