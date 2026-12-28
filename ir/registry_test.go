package ir

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A TARGET IS FREED when nothing of its compile is in use (registry.go): a
// program with kept definitions and K(ℕ*) instances compiled on Go and windows,
// the targets dropped, and each collected. Planted: a global that keeps a
// registry's target, and none is.
func TestATargetIsFreed(t *testing.T) {
	freed := func() (done, of int) {
		var n atomic.Int64
		for _, c := range [][2]string{{"../examples/json/tree.oro", "windows"}, {"../examples/json/tree.oro", "go"}} {
			tg, _, err := compilePath(t, c[0], c[1], Options{})
			if err != nil {
				t.Fatal(err)
			}
			if c[1] == "windows" {
				if _, err := natCallee(tg, "add"); err != nil {
					t.Fatal(err)
				}
				if len(regOf(tg).callees) == 0 {
					t.Fatal("no program function was registered, so the test cannot see the registry")
				}
			}
			runtime.AddCleanup(tg, func(int) { n.Add(1) }, 0)
			of++
			tg = nil
		}
		for i := 0; i < 40 && n.Load() < int64(of); i++ {
			runtime.GC()
			time.Sleep(10 * time.Millisecond)
		}
		return int(n.Load()), of
	}
	if done, of := freed(); done != of {
		t.Errorf("%d of %d targets freed after their compile", done, of)
	}
	if !planted.Due(t) {
		return
	}
	PlantTargetKept = true
	defer func() { PlantTargetKept, keptTargets = false, []*emit.Target(nil) }()
	if done, of := freed(); done == of {
		t.Errorf("with a global keeping each target, all %d were freed, so the test cannot fail", of)
	}
}
