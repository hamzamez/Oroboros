package ir

import (
	"github.com/hamzamez/Oroboros/planted"
	"math/big"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A MASK BY 2ⁿ − 1 IS π_n (fuse.go): x & (2ⁿ − 1) = x mod 2ⁿ on every integer, so the term under it is fused as under the `mod`.
// A digit's window written with the mask, ((x << s) & (2^64 − 1)) | (y >> (64 − s)), held x << s exactly, a numeral of any size on
// windows, where the same window written with `mod 2^64` was a word's shift (shifts-2026-12-17); and (x << s) & (2^32 − 1) the
// same below the word. Run with storage on windows: the answers, and no table, which a numeral is, in either function. A mask
// Fuse wrote of a `mod` is no root again. THE PLANTED FAULTS: no mask a root, and the numerals come back; a written mask
// re-rooted, and Go refuses a program the double word holds.
func TestAMaskIsAResidue(t *testing.T) {
	const src = "export fn g(x ∈ 0..2^64-1, y ∈ 0..2^64-1, s ∈ 1..63) (0..2^64-1) { ((x << s) & (2^64 - 1)) | (y >> (64 - s)) }\n" +
		"export fn h(x ∈ 0..2^40, y ∈ 0..1, s ∈ 0..30) (0..2^32-1) { (x << s) & (2^32 - 1) }\n"
	n := func(s string) cval { v, _ := new(big.Int).SetString(s, 10); return cval{i: v} }
	points := [][]cval{
		{n("18446744073709551615"), n("18446744073709551615"), n("1")},
		{n("12345678901234567890"), n("9876543210987654321"), n("17")},
		{n("1"), n("18446744073709551615"), n("63")},
		{n("1099511627776"), n("1"), n("30")},
	}
	mask := func(bits uint) *big.Int {
		return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), bits), big.NewInt(1))
	}
	gWant := func(k int) string {
		x, y, s := points[k][0].i, points[k][1].i, uint(points[k][2].i.Int64())
		r := new(big.Int).And(new(big.Int).Lsh(x, s), mask(64))
		return r.Or(r, new(big.Int).Rsh(y, 64-s)).String()
	}
	p := program(t, src)
	count, seen := 0, 0
	numerals := func() (int, ownedRuns) {
		count, seen = 0, 0
		var mu sync.Mutex
		was := OwnedHook
		OwnedHook = func(tg *emit.Target, f *Func) {
			mu.Lock()
			defer mu.Unlock()
			if !strings.HasPrefix(f.Name, "t-") {
				return
			}
			seen++
			// a numeral is a table: a function of words holds none
			for _, ty := range f.Types {
				if isTable(ty) {
					count++
				}
			}
		}
		err := CompileWhole(p, "windows")
		OwnedHook = was
		if err != nil {
			t.Fatal(err)
		}
		o, err := ownedOf(t, p, points, nil)
		if err != nil {
			t.Fatal(err)
		}
		return count, o
	}
	c, o := numerals()
	if c > 0 || seen == 0 || len(o.faults) > 0 || len(o.leaks) > 0 || o.runs == 0 {
		t.Errorf("want each window a word's: %d values held in tables in %d functions, faults %v, leaks %v, %d runs", c, seen, o.faults, o.leaks, o.runs)
	}
	// the answers of g, run with storage (ownedOf asks one function's answer of `want`; h is asked by its own run below)
	o2, err := ownedOf(t, program(t, strings.SplitAfter(src, "\n")[0]), points, gWant)
	if err != nil || len(o2.wrong) > 0 || o2.runs != len(points) {
		t.Errorf("g's answers: %v, wrong %v, %d runs", err, o2.wrong, o2.runs)
	}
	hPoints := [][]cval{{n("1099511627776"), n("0"), n("30")}, {n("123456789"), n("1"), n("13")}}
	o3, err := ownedOf(t, program(t, strings.SplitAfter(src, "\n")[1]), hPoints, func(k int) string {
		x, s := hPoints[k][0].i, uint(hPoints[k][2].i.Int64())
		return new(big.Int).And(new(big.Int).Lsh(x, s), mask(32)).String()
	})
	if err != nil || len(o3.wrong) > 0 || o3.runs != len(hPoints) {
		t.Errorf("h's answers: %v, wrong %v, %d runs", err, o3.wrong, o3.runs)
	}
	// A MASK FUSE WROTE OF A `mod` IS NO NEW ROOT: re-rooted after the double word's ring, it wrapped one of the double word's
	// operations, and Go refused the program (random seed 473822900142)
	rerooted := program(t, "export fn g(n ∈ 0..4, c ∈ -2^63..2^63-1) (Int) {\n"+
		"    s = loop i = 0, s = 3 { i >= n -> s; else -> again(i + 1, ((((c * 1) mod 2^127) mod 2^127) mod 2^31)) }\n"+
		"    (s >> 81) mod 2^25 + (s >> 33) mod 2^41\n"+
		"}\n")
	if err := CompileWhole(rerooted, "go"); err != nil {
		t.Errorf("a mod fused once, then held in the double word: want it compiled on Go, %v", err)
	}
	// AND THE MASK A `mod 2^64` BECOMES on an unsigned word, the same: re-rooted, it wrapped the double word's `or` of a shift
	// (random seed 806426924117)
	rerooted64 := program(t, "export fn g(n ∈ 0..4, a ∈ 0..2^64-1) (Int) {\n"+
		"    s = loop i = 0, s = 151 { i >= n -> s; else -> again(i + 1, (((((a * s) mod 2^130) >> 49) mod 2^127) mod 2^64)) }\n"+
		"    s >> 1\n"+
		"}\n")
	if err := CompileWhole(rerooted64, "go"); err != nil {
		t.Errorf("a mod 2^64 fused once, over the double word's shift: want it compiled on Go, %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantMaskRerooted, PlantRingUnread, PlantReadBackRingOnly = true, true, true
	err = CompileWhole(rerooted, "go")
	PlantMaskRerooted, PlantRingUnread, PlantReadBackRingOnly = false, false, false
	if err == nil {
		t.Error("with a fused mask taken as a root again: want Go's refusal, the test sees nothing")
	}
	PlantMask64Rerooted, PlantRingUnread, PlantReadBackRingOnly = true, true, true
	err = CompileWhole(rerooted64, "go")
	PlantMask64Rerooted, PlantRingUnread, PlantReadBackRingOnly = false, false, false
	if err == nil {
		t.Error("with the mask of a mod 2^64 taken as a root again: want Go's refusal, the test sees nothing")
	}
	PlantMaskNoRoot, PlantRingUnread, PlantReadBackRingOnly = true, true, true
	c, _ = numerals()
	PlantMaskNoRoot, PlantRingUnread, PlantReadBackRingOnly = false, false, false
	if c == 0 {
		t.Error("with no mask a root: want x << s held exactly, the test sees nothing")
	}
}
