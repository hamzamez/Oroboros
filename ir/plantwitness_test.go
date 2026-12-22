package ir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// TestMain applies ORO_PLANTS, as cmd/gen's main does: cmd/build's TestEachFaultFailsItsWitness runs a witness of this
// package's again in a process of its own with its fault on (witnesses-2026-12-10). This package is answered by Go's test cache,
// so it starts no such process itself; an environment variable read here is one the cache keys on.
func TestMain(m *testing.M) {
	core.PlantsFromEnv()
	code := m.Run()
	if genPath != "" { // genBinary's, 18 MB: 689 of them, 12 GB, were found on 2026-12-22
		os.RemoveAll(filepath.Dir(genPath))
	}
	os.Exit(code)
}
