package ir

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/planted"
)

// THE ONE RULE OF COPYING IS A TABLE'S TOO (contract.go, wordTable; tablecopy-2026-12-19): a loop's variable begun with a table which is not
// the function's to give, a constant in read-only data, the caller's, or one still used after, owned nothing that came to it, and each
// round's table was lost. Each program here makes one a round; none is lost, none is given back twice, and the answers are its meaning's.
func TestALoopBegunWithAnothersTableFreesItsOwn(t *testing.T) {
	const step = "fn step(a, k) {\n    var o := array { 0 : _ ∈ 0..7 }\n    loop i = 0, c = 0 {\n        i >= 8 -> o\n" +
		"        else -> { t = a[i] * k + c; o[i] := t % 256; again(i + 1, t / 256) }\n    }\n}\n"
	rounds := func(begin string) string {
		return "loop acc = " + begin + ", i = 2 { i > n -> acc; else -> again(step(acc, i), i + 1) }"
	}
	// n! from 1, or from 1 + 2·256, its byte k
	fact := func(from int64) func(p [2]int64) string {
		return func(p [2]int64) string {
			x := big.NewInt(from)
			for i := int64(2); i <= p[0]; i++ {
				x.Mul(x, big.NewInt(i))
			}
			return new(big.Int).And(x.Rsh(x, uint(8*p[1])), big.NewInt(255)).String()
		}
	}
	for _, c := range []struct {
		what, src string
		val       func(p [2]int64) string
	}{
		{"a constant", step + "export fn f(n ∈ 0..20, k ∈ 0..7) (Int) { t = " + rounds("array { 1, 0, 0, 0, 0, 0, 0, 0 }") + "; t[k] }\n", fact(1)},
		{"what a closed loop leaves", "fn one(v) {\n    var b := array { 0 : _ ∈ 0..7 }\n    loop i = 0, r = v { i >= 8 -> b; else -> { b[i] := r % 256; again(i + 1, r / 256) } }\n}\n" +
			step + "export fn f(n ∈ 0..20, k ∈ 0..7) (Int) { t = " + rounds("one(513)") + "; t[k] }\n", fact(513)},
		{"a table still used after", step + "export fn f(n ∈ 0..20, k ∈ 0..7) (Int) {\n    b = alloc(array { if j == n - n { 1 } else { 0 } : j ∈ 0..7 })\n    t = " +
			rounds("b") + "\n    t[k] + b[k] - b[k]\n}\n", fact(1)},
		{"one arm of a choice a constant", step + "export fn f(n ∈ 0..20, k ∈ 0..7) (Int) {\n    b = if n > 25 { step(array { 1, 0, 0, 0, 0, 0, 0, 0 }, n) } else { array { 1, 0, 0, 0, 0, 0, 0, 0 } }\n    t = " +
			rounds("b") + "\n    t[k]\n}\n", fact(1)},
	} {
		at := [][2]int64{{0, 0}, {1, 3}, {5, 0}, {9, 2}, {20, 7}}
		var points [][]cval
		for _, p := range at {
			points = append(points, ints(p[0], p[1]))
		}
		run := func() ownedRuns {
			o, err := ownedOf(t, program(t, c.src), points, func(k int) string { return c.val(at[k]) })
			if err != nil || o.runs != len(at) {
				t.Fatalf("%s: %v, %d runs, %v", c.what, err, o.runs, o.ended)
			}
			return o
		}
		o := run()
		if bad := append(append(o.faults, o.wrong...), o.leaks...); len(bad) > 0 {
			t.Errorf("%s: %s", c.what, strings.Join(bad, "; "))
		}
		if !planted.Due(t) {
			continue
		}
		PlantTablesUncopied = true
		o = run()
		PlantTablesUncopied = false
		if len(o.leaks) == 0 {
			t.Errorf("%s: with tables not copied nothing is lost, so the test sees nothing", fmt.Sprint(c.what))
		}
	}
}

// A TABLE OF TEXTS FREES THEM (release.go, containStrings; tablecopy-2026-12-19): however each text came into it, made in one place, given by a
// choice, or a literal beside made ones, by a rule or by stores, in the function or in one it calls, whose answer says the texts are its
// table's (emit.Prim's Owns). Each was lost: a text is its bytes' table by another name since 2026-12-13, and the table of texts looked for a
// text by the name of its root.
func TestATableOfTextsFreesThem(t *testing.T) {
	// answered by a definition called twice, so kept as a function of its own where the program is large enough
	const names = "fn names(n ∈ 0..5) (Array(String)) { alloc(array { if j % 2 == 0 { decimal(j * 1000) } else { decimal(j) ++ \"!\" } : j ∈ 0..n - 1 }) }\n"
	for _, c := range []struct {
		what, src string
		faults    []*bool // each loses a text, put back
	}{
		{"by a rule, each a number's", "export fn f(n ∈ 0..5) (Int) {\n    t = alloc(array { decimal(j * 1000) : j ∈ 0..n - 1 })\n    len(t)\n}\n",
			[]*bool{&PlantPutBornAlone}},
		{"by a rule, born in one place", "export fn f(n ∈ 0..5) (Int) {\n    t = alloc(array { utf8_decode(alloc(array { 65 + k : k ∈ 0..j })) : j ∈ 0..n - 1 })\n    len(t)\n}\n",
			[]*bool{&PlantPutByItsRoot}},
		{"a literal beside made ones", "export fn f(n ∈ 0..5) (Int) {\n    t = alloc(array { if j < 2 { decimal(j * 1000) } else { \"x\" } : j ∈ 0..n - 1 })\n    len(t)\n}\n",
			[]*bool{&PlantPutBornAlone}},
		{"read before it dies", "export fn f(n ∈ 0..5) (Bool) {\n    t = alloc(array { decimal(j * 1000) : j ∈ 0..n })\n    s = t[0] ++ \"-\"\n    s == \"0-\"\n}\n",
			[]*bool{&PlantPutBornAlone}},
		{"answered by a definition, round by round", names + "export fn f(n ∈ 0..5) (Int) {\n    loop i = 0, s = 0 { i >= 4 -> s; else -> { t = names(n); u = names(i); again(i + 1, s + len(t) + len(u)) } }\n}\n",
			[]*bool{&PlantPutBornAlone}},
	} {
		at := []int64{0, 1, 3, 5}
		var points [][]cval
		for _, n := range at {
			points = append(points, ints(n))
		}
		run := func() ownedRuns {
			o, err := ownedOf(t, program(t, c.src), points, nil)
			if err != nil || len(o.faults) > 0 || o.runs != len(at) {
				t.Fatalf("%s: %v, %v, %d runs, %v", c.what, err, o.faults, o.runs, o.ended)
			}
			return o
		}
		if o := run(); len(o.leaks) > 0 {
			t.Errorf("%s: %s", c.what, strings.Join(o.leaks, "; "))
		}
		if !planted.Due(t) {
			continue
		}
		for k, p := range c.faults {
			*p = true
			o := run()
			*p = false
			if len(o.leaks) == 0 {
				t.Errorf("%s: with fault %d nothing is lost, so the test sees nothing", c.what, k)
			}
		}
	}
}

// AN INTERMEDIATE THE LIMBS CANNOT HOLD IS THE INTEGERS' (limbs.go, beyondWidth; limbheld-2026-12-19): a − b is −10³⁰ at n = 6, in two words
// and so demanded by nothing, held exactly because the sum that reads it is. On the fixed limbs of the result's set it stopped the export,
// whose answer is in the set (gauntlet/differential/cases/big-negmid.oro, which asks it of numbers written out, folded while compiling).
func TestAnIntermediateOnLimbsIsTheIntegers(t *testing.T) {
	const src = "export fn f(n ∈ 0..6) (0..2^200) {\n    a = 5000000000000000000000000000000\n    b = 1000000000000000000000000000000 * n\n    d = a - b\n    d + b\n}\n"
	points := [][]cval{ints(0), ints(5), ints(6)}
	o, err := ownedOf(t, program(t, src), points, nil)
	if err != nil || len(o.faults) > 0 || len(o.leaks) > 0 || o.runs != len(points) {
		t.Errorf("%v, %v, %v, %d runs of %d, %v", err, o.faults, o.leaks, o.runs, len(points), o.ended)
	}
	if !planted.Due(t) {
		return
	}
	PlantLimbsAskedOfDemand = true
	o, err = ownedOf(t, program(t, src), points, nil)
	PlantLimbsAskedOfDemand = false
	if err == nil && o.runs == len(points) {
		t.Error("asked of what is demanded alone, the limbs should stop the run at 6, so the witness can fail")
	}
}
