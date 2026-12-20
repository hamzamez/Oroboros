package main

import (
	"os"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// TestMain applies ORO_PLANTS, as cmd/gen's main does: cmd/build's TestEachFaultFailsItsWitness runs a witness of this
// package's again in a process of its own with its fault on (witnesses-2026-12-10). This package is answered by Go's test cache,
// so it starts no such process itself; an environment variable read here is one the cache keys on.
func TestMain(m *testing.M) {
	core.PlantsFromEnv()
	os.Exit(m.Run())
}
