package main

import (
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"oroboros/emit"
	"oroboros/ir"
	"oroboros/planted"
)

// A VERSION IS ONE VALUE OF ITS TARGET (emit/version.go): programs built as the
// driver builds them, Keep and its retries included, on Go and windows; at each
// analysis the whole target is digested by value, and no version has two
// digests. What the source check cannot see, a field other than the declarations
// or a declaration changed in place, changes the digest here. BigRepr is left
// out, the key holding it, and Defs, which no code of ir reads: a compile writes
// a library definition's result sets there in place, an alias by its set
// (analysismemofix-2026-11-28, found here). Planted: a write that takes no version, and some
// version has two.
//
// AND A TARGET IS FREED (ir/registry.go): every target these builds load is
// collected once they end. Planted: a global that keeps a registry's target.
func TestAVersionIsOneValueOfItsTargetWhichIsFreed(t *testing.T) {
	corpus := [][2]string{{"examples/io/freq.oro", "windows"}, {"examples/io/wc.oro", "windows"}, {"examples/io/wc.oro", "go"}}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	build := func(corpus [][2]string) (analyses, states, twice int, freed bool) {
		emit.PlantDigestWholeTarget = true
		seen := map[int64]string{}
		bad := map[int64]bool{}
		var collected atomic.Int64
		var last *emit.Target
		of, kept := 0, 0
		ir.AnalysisVersionLog = func(tg *emit.Target) {
			if !tg.Sealed() {
				return
			}
			if tg != last {
				last = tg
				of++
				runtime.AddCleanup(tg, func(int) { collected.Add(1) }, 0)
			}
			analyses++
			r, defs := tg.BigRepr, tg.Defs
			tg.BigRepr, tg.Defs = "", nil
			d := tg.LoadedDigest()
			tg.BigRepr, tg.Defs = r, defs
			k := tg.Version()
			if o, ok := seen[k]; ok && o != d {
				bad[k] = true
			} else {
				seen[k] = d
			}
		}
		defer func() { emit.PlantDigestWholeTarget, ir.AnalysisVersionLog = false, nil }()
		for _, c := range corpus {
			exe := filepath.Join(t.TempDir(), "p.exe")
			if err := run("../../targets", "../../"+c[0], c[1], exe, "../../lib", false, false, ""); err != nil {
				t.Fatalf("%s on %s: %v", c[0], c[1], err)
			}
			kept += len(ir.LastKept())
		}
		if kept == 0 {
			t.Fatal("no build kept a definition, so the test cannot see Keep's writes")
		}
		last, ir.AnalysisVersionLog = nil, nil
		for i := 0; i < 40 && collected.Load() < int64(of); i++ {
			runtime.GC()
			time.Sleep(10 * time.Millisecond)
		}
		return analyses, len(seen), len(bad), collected.Load() == int64(of)
	}
	n, states, twice, freed := build(corpus)
	if twice != 0 {
		t.Errorf("%d versions have two values of their target", twice)
	}
	if !freed {
		t.Error("a target is still reachable after its build")
	}
	t.Logf("%d analyses over %d versions, each one value", n, states)

	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantPrimNoVersion = true
	_, _, twice, _ = build(corpus[1:2])
	emit.PlantPrimNoVersion = false
	if twice == 0 {
		t.Error("with writes taking no version some version should have two values, so the witness can fail")
	}
	t.Logf("writes taking no version: %d versions have two values", twice)

	ir.PlantTargetKept = true
	_, _, _, freed = build(corpus[1:2])
	ir.PlantTargetKept = false
	ir.ForgetKeptTargets()
	if freed {
		t.Error("with a global keeping each target every one was freed, so the witness cannot fail")
	}
}
