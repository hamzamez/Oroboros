package emit_test

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A ROUND THAT IS NOT THE LAST GOES ON (ir/sct.go; goeson-2026-12-20): a run with no end is made of rounds that each jump, so a jump's arguments are in what the variables are where one jumps. A writer that stops when the call before wrote
// nothing moves at each jump but the last; a guard orders a name inside a step; a heap's child is below its parent through a choice; and a natural of no known size that is not 0 is at least 1, so its half is below it. Each loop beside them
// that has no end is not proven to have one.
func TestARoundThatGoesOnIsReadBefore(t *testing.T) {
	planted.Beside(t)
	ends := func(body string) bool {
		t.Helper()
		rep := reportGo(t, "export fn f(t ∈ Array(0..3), n ∈ 0..1000, v ∈ Nat) (Nat) where len(t) < 2^30 {\n    "+body+"\n}")
		return rep.Loops > 0 && rep.Terminates == rep.Loops
	}
	const (
		write  = "loop lo = 0, put = 1 { lo >= len(t) -> lo; put == 0 -> lo; else -> { k = t[lo]; again(lo + k, k) } }"
		writes = "loop lo = 0, put = 1 { lo >= len(t) -> lo; put == 1 -> lo; else -> { k = t[lo]; again(lo + k, k) } }" // a call that wrote nothing, for ever
		guard  = "loop lo = 0, m = 0 { lo < 0 || lo >= n || m < lo -> lo; else -> again(m + 1, n - m) }"
		stays  = "loop lo = 0, m = 0 { lo < 0 || lo >= n || m < lo -> lo; else -> again(m, m) }"
		heap   = "loop i = 0 { i >= n -> i; else -> { c ∈ 0..5000 = if i < 7 { 2 * i + 1 } else { 2 * i + 2 }; again(c) } }"
		root   = "loop i = 0 { i >= n -> i; else -> { c ∈ 0..5000 = if i < 7 { 2 * i } else { 2 * i + 2 }; again(c) } }"
		half   = "loop x = v { x == 0 -> x; else -> again(x / 2) }"
		halves = "loop x = v { x == 1 -> x; else -> again(x / 2) }" // of 0, for ever
		shift  = "loop x = 1 << n { x == 0 -> x; else -> again(x / 2) }"
	)
	for body, want := range map[string]bool{write: true, writes: false, guard: true, stays: false, heap: true, root: false, half: true, halves: false, shift: true} {
		if got := ends(body); got != want {
			t.Errorf("%s: proven to end %v, want %v", body, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEndsUnasked = true // the theorem by itself: the prover, asked where it fails, proves two of these its own way (ADR 0329)
	for _, c := range []struct {
		plant *bool
		name  string
		body  string
	}{
		{&ir.PlantNextRoundUnread, "PlantNextRoundUnread", write},
		{&ir.PlantGuardOfNamesAlone, "PlantGuardOfNamesAlone", guard},
		{&ir.PlantUnboundedKeepsItsEnd, "PlantUnboundedKeepsItsEnd", half},
		{&ir.PlantLongShiftAnything, "PlantLongShiftAnything", shift},
	} {
		if !ends(c.body) {
			t.Errorf("the theorem alone does not prove that %s ends", c.body)
		}
		*c.plant = true
		if ends(c.body) {
			t.Errorf("under %s, %s is proven to end still", c.name, c.body)
		}
		*c.plant = false
	}
	ir.PlantEndsUnasked = false
}

// WHAT IS PROVEN TO END ENDS: loops of two variables drawn at random, of guards and steps that may or may not bring them down, and each the compiler proves is run from every small start. One that goes on for longer than its states could last is a
// false proof. And some are proven, and some are not, or the search sees nothing.
func TestALoopProvenToEndEnds(t *testing.T) {
	t.Parallel()
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	type step struct {
		text string
		to   func(x, y, n int) int
	}
	steps := []step{
		{"x", func(x, y, n int) int { return x }}, {"y", func(x, y, n int) int { return y }}, {"0", func(x, y, n int) int { return 0 }},
		{"x + 1", func(x, y, n int) int { return x + 1 }}, {"y + 1", func(x, y, n int) int { return y + 1 }}, {"x + y", func(x, y, n int) int { return x + y }},
		{"x - 1", func(x, y, n int) int { return x - 1 }}, {"y - 1", func(x, y, n int) int { return y - 1 }}, {"x / 2", func(x, y, n int) int { return x / 2 }},
		{"y / 2", func(x, y, n int) int { return y / 2 }}, {"n - x", func(x, y, n int) int { return n - x }}, {"x - y", func(x, y, n int) int { return x - y }},
		{"2 * x", func(x, y, n int) int { return 2 * x }}, {"(x + y) / 2", func(x, y, n int) int { return (x + y) / 2 }}, {"(x + n) / 2", func(x, y, n int) int { return (x + n) / 2 }},
	}
	type test struct {
		text string
		is   func(x, y, n int) bool
	}
	tests := []test{
		{"x >= n", func(x, y, n int) bool { return x >= n }}, {"y >= n", func(x, y, n int) bool { return y >= n }}, {"x == 0", func(x, y, n int) bool { return x == 0 }},
		{"y == 0", func(x, y, n int) bool { return y == 0 }}, {"x <= 0", func(x, y, n int) bool { return x <= 0 }}, {"y <= 0", func(x, y, n int) bool { return y <= 0 }},
		{"x >= y", func(x, y, n int) bool { return x >= y }}, {"x < y", func(x, y, n int) bool { return x < y }}, {"x == y", func(x, y, n int) bool { return x == y }},
		{"x > 40", func(x, y, n int) bool { return x > 40 }}, {"y > 40", func(x, y, n int) bool { return y > 40 }}, {"x < 0", func(x, y, n int) bool { return x < 0 }},
	}
	const starts, longest = 8, 4000
	proven, count := 0, planted.Sample(300)
	if v, err := strconv.Atoi(os.Getenv("ORO_LOOPS")); err == nil {
		count = v
	}
	for k := 0; k < count; k++ {
		var out []test
		for i := 1 + r.Intn(3); i > 0; i-- {
			out = append(out, tests[r.Intn(len(tests))])
		}
		to := [2][2]step{{steps[r.Intn(len(steps))], steps[r.Intn(len(steps))]}, {steps[r.Intn(len(steps))], steps[r.Intn(len(steps))]}}
		arm := tests[r.Intn(len(tests))]
		var ts []string
		for _, e := range out {
			ts = append(ts, e.text)
		}
		body := fmt.Sprintf("loop x = a, y = b { %s -> x; %s -> again(%s, %s); else -> again(%s, %s) }",
			strings.Join(ts, " || "), arm.text, to[0][0].text, to[0][1].text, to[1][0].text, to[1][1].text)
		rep := reportGo(t, "export fn f(a ∈ 0..7, b ∈ 0..7, n ∈ 0..7) (Int) {\n    "+body+"\n}")
		if rep.Loops == 0 || rep.Terminates != rep.Loops {
			continue
		}
		proven++
	run:
		for s := 0; s < starts*starts*starts; s++ {
			x, y, n := s%starts, s/starts%starts, s/starts/starts
			for i := 0; ; i++ {
				gone := false
				for _, e := range out {
					gone = gone || e.is(x, y, n)
				}
				if gone {
					break
				}
				if i > longest {
					t.Errorf("seed %d: proven to end, and from a = %d, b = %d, n = %d it goes on past %d rounds: %s", seed, s%starts, s/starts%starts, n, longest, body)
					break run
				}
				j := 1
				if arm.is(x, y, n) {
					j = 0
				}
				x, y = to[j][0].to(x, y, n), to[j][1].to(x, y, n)
			}
		}
	}
	if proven == 0 || proven == count {
		t.Errorf("%d of %d loops proven to end: the search sees nothing", proven, count)
	}
	t.Logf("%d of %d loops proven to end, from seed %d", proven, count, seed)
}
