package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A MAP'S VALUES ARE ANY INTEGERS (mapvalues-research): a map's value class is a table's element (ztable.go), held in ℤ where what is
// inserted leaves the words, and on windows the map of numerals is a map of indices into a table of them (mapnum.go), whose
// numerals the table owns. Catalan's numbers by their recurrence, memoized in a map, then one value written over (its numeral
// freed) or a new key inserted, run with storage: the answers, and every cell given back once. THE PLANTED FAULTS: a map's values
// held in the word, and refused at their first product; a map of numerals unfactored, its values in the word's cells, refused;
// and what an insert writes over kept, which the run with storage finds lost.
func TestAMapsValuesAreAnyIntegers(t *testing.T) {
	const src = "fn cat(n ∈ 0..40, k ∈ 0..9) (Nat) {\n" +
		"    var m := map(64)\n" +
		"    m[0] := 1\n" +
		"    loop j = 1 {\n" +
		"        j > n -> {\n" +
		"            old = case m[k] { 'some(x) -> x; 'none -> 0 }\n" +
		"            m[k] := old * 1000000000000000000000000000000 + 1\n" +
		"            a = case m[n] { 'some(x) -> x; 'none -> 0 }\n" +
		"            b = case m[k] { 'some(x) -> x; 'none -> 0 }\n" +
		"            a + b\n" +
		"        }\n" +
		"        else -> {\n" +
		"            c = loop i = 0, s = 0 {\n" +
		"                i >= j -> s\n" +
		"                else -> {\n" +
		"                    a = case m[i] { 'some(x) -> x; 'none -> 0 }\n" +
		"                    b = case m[j - 1 - i] { 'some(x) -> x; 'none -> 0 }\n" +
		"                    again(i + 1, s + a * b)\n" +
		"                }\n" +
		"            }\n" +
		"            m[j] := c\n" +
		"            again(j + 1)\n" +
		"        }\n" +
		"    }\n" +
		"}\n" +
		"export fn f(n ∈ 0..40, k ∈ 0..9) (0..999999) { cat(n, k) mod 1000000 }\n"
	at := [][2]int64{{0, 0}, {1, 5}, {7, 3}, {9, 9}, {40, 2}, {3, 7}}
	var points [][]cval
	for _, p := range at {
		points = append(points, ints(p[0], p[1]))
	}
	want := func(i int) string {
		n, k := at[i][0], at[i][1]
		c := []*big.Int{big.NewInt(1)}
		for j := int64(1); j <= n; j++ {
			s := new(big.Int)
			for i := int64(0); i < j; i++ {
				s.Add(s, new(big.Int).Mul(c[i], c[j-1-i]))
			}
			c = append(c, s)
		}
		old := new(big.Int)
		if k <= n {
			old.Set(c[k])
		}
		b := new(big.Int).Mul(old, new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil))
		b.Add(b, big.NewInt(1))
		a := c[n]
		if k == n {
			a = b
		}
		r := new(big.Int).Add(a, b)
		return r.Mod(r, big.NewInt(1000000)).String()
	}
	p := program(t, src)
	o, err := ownedOf(t, p, points, want)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.leaks) > 0 || len(o.faults) > 0 || len(o.wrong) > 0 || o.runs != len(at) {
		t.Errorf("want the answers and every cell given back once: leaks %v, faults %v, wrong %v, %d runs of %d, ended %v", o.leaks, o.faults, o.wrong, o.runs, len(at), o.ended)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what  string
		plant *bool
	}{{"a map's values held in the word", &PlantMapValuesAWord}, {"a map of numerals in the word's cells", &PlantMapNumeralsInCells}} {
		*c.plant = true
		err := CompileWhole(p, "windows")
		*c.plant = false
		if err == nil {
			t.Errorf("with %s: want Catalan's numbers refused on windows, the test sees nothing", c.what)
		}
	}
	// an insert over a key frees the numeral it writes over: kept, the storage run loses it
	PlantOverwrittenKept = true
	o, err = ownedOf(t, p, points, want)
	PlantOverwrittenKept = false
	if err != nil || len(o.leaks) == 0 {
		t.Errorf("with what an insert writes over kept: want a numeral lost, the test sees nothing: %v %v", err, o.faults)
	}
	PlantMapValuesAWord = true
	err = CompileWhole(p, "go")
	PlantMapValuesAWord = false
	if err == nil {
		t.Error("with a map's values held in the word: want Catalan's numbers refused on Go, the test sees nothing")
	}
}

// A READ JOINED WITH A CONSTANT IS A BORROW (bigconst.go's choice among borrows): `case m[i] { 'some(x) -> x; 'none -> 0 }` reads the
// map's table of numerals and the zero in read-only data, nobody's storage, so nothing is copied. Factored after the constants were
// read, the read was no table's element yet, the 0 was made fresh, and the read was copied to agree with it at every turn of
// Catalan's inner loop: 17% of its run (mapvalues-2026-12-17); the answer is computed from its last read, which, answered as it is,
// leaves the loop after the map dies and is copied rightly. THE PLANTED FAULT factors late again. And a value shared: one numeral
// under two keys, a read put under another key and its key written over, at a capacity given at run time, run with storage.
func TestAMapsReadIsABorrow(t *testing.T) {
	const src = "fn g(c ∈ 4..100, n ∈ 0..3) (Nat) {\n" +
		"    var m := map(c)\n" +
		"    x = 10^40 + n\n" +
		"    m[1] := x\n" +
		"    m[2] := x\n" +
		"    y = case m[1] { 'some(v) -> v; 'none -> 0 }\n" +
		"    m[3] := y\n" +
		"    m[1] := y * y\n" +
		"    s = loop i = 1, s = 0 {\n" +
		"        i > 3 -> s\n" +
		"        else -> again(i + 1, s + case m[i] { 'some(v) -> v; 'none -> 0 })\n" +
		"    }\n" +
		"    s + len(m)\n" +
		"}\n" +
		"export fn f(c ∈ 4..100, n ∈ 0..3) (0..999999) { g(c, n) mod 1000000 }\n"
	at := [][2]int64{{4, 0}, {9, 1}, {100, 2}, {5, 3}}
	var points [][]cval
	for _, q := range at {
		points = append(points, ints(q[0], q[1]))
	}
	want := func(k int) string {
		x := new(big.Int).Exp(big.NewInt(10), big.NewInt(40), nil)
		x.Add(x, big.NewInt(at[k][1]))
		r := new(big.Int).Mul(x, x)
		r.Add(r, x).Add(r, x).Add(r, big.NewInt(3))
		return r.Mod(r, big.NewInt(1000000)).String()
	}
	p := program(t, src)
	o, err := ownedOf(t, p, points, want)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.leaks) > 0 || len(o.faults) > 0 || len(o.wrong) > 0 || o.runs != len(at) {
		t.Errorf("want the answers and every cell given back once: leaks %v, faults %v, wrong %v, %d runs of %d, ended %v", o.leaks, o.faults, o.wrong, o.runs, len(at), o.ended)
	}
	copies := func() int {
		n := 0
		var mu sync.Mutex
		was := OwnedHook
		OwnedHook = func(tg *emit.Target, f *Func) {
			mu.Lock()
			defer mu.Unlock()
			if strings.HasPrefix(f.Name, natPrefix) {
				return
			}
			f.Walk(func(r *Region) {
				for _, s := range r.Stmts {
					if s.Op == OCall && s.Name == natPrefix+"copy" {
						n++
					}
				}
			})
		}
		defer func() { OwnedHook = was }()
		if err := CompileWhole(program(t, "fn cat(n ∈ 0..40) (Nat) {\n"+
			"    var m := map(64)\n"+
			"    m[0] := 1\n"+
			"    loop j = 1 {\n"+
			"        j > n -> case m[n] { 'some(x) -> x + 1; 'none -> 0 }\n"+
			"        else -> {\n"+
			"            c = loop i = 0, s = 0 {\n"+
			"                i >= j -> s\n"+
			"                else -> again(i + 1, s + case m[i] { 'some(x) -> x; 'none -> 0 } * case m[j - 1 - i] { 'some(x) -> x; 'none -> 0 })\n"+
			"            }\n"+
			"            m[j] := c\n"+
			"            again(j + 1)\n"+
			"        }\n"+
			"    }\n"+
			"}\n"+
			"export fn f(n ∈ 0..40) (0..999999) { cat(n) mod 1000000 }\n"), "windows"); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := copies(); n > 0 {
		t.Errorf("Catalan's reads joined with 0: want no numeral copied, %d copies", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantMapSplitLate = true
	n := copies()
	PlantMapSplitLate = false
	if n == 0 {
		t.Error("with the map factored late: want its reads copied, the test sees nothing")
	}
}

// A MAP LITERAL'S VALUES ARE THE HULL OF ITS ENTRIES (interval.go), as a table literal's: read as its type's range, the word, a value
// 10³⁰ + n was read in [−2⁶³, 2⁶³), a false fact, and g's true claim Nat was refused for it (its lower end; no answer was found
// wrong, the comparison with 2⁶³ − 1 not being decided by it). And on windows a
// literal is a map of keys to positions with the table of its values, a map frozen and copied into a `var` copies both (mapnum.go):
// run with storage, the copy written and its source read after. THE PLANTED FAULT reads a literal's values as the word again, and
// Nat is refused.
func TestAMapLiteralsValuesAreItsEntries(t *testing.T) {
	const src = "fn g(n ∈ 0..9) (Nat) {\n" +
		"    m = map { 1 : 10^30 + n, 2 : 5, 7 : 10^25 }\n" +
		"    a = case m[n] { 'some(v) -> v; 'none -> 0 }\n" +
		"    past = case m[n] { 'some(v) -> if v > 9223372036854775807 { 1 } else { 0 }; 'none -> 0 }\n" +
		"    w = {\n" +
		"        var p := map(4)\n" +
		"        p[1] := 10^30 + n\n" +
		"        p[2] := 5\n" +
		"        p\n" +
		"    }\n" +
		"    var u := w\n" +
		"    u[2] := a * 3 + 1\n" +
		"    b = case u[2] { 'some(v) -> v; 'none -> 0 }\n" +
		"    c = case w[2] { 'some(v) -> v; 'none -> 0 }\n" +
		"    d = case u[1] { 'some(v) -> v; 'none -> 0 }\n" +
		"    a + b + c + d + past\n" +
		"}\n" +
		"export fn f(n ∈ 0..9) (0..999999) { g(n) mod 1000000 }\n"
	ns := []int64{0, 1, 2, 7, 9}
	var points [][]cval
	for _, n := range ns {
		points = append(points, ints(n))
	}
	want := func(k int) string {
		n := ns[k]
		e30 := new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)
		a, past := new(big.Int), int64(0)
		switch n {
		case 1:
			a.Add(e30, big.NewInt(1))
			past = 1
		case 2:
			a.SetInt64(5)
		case 7:
			a.Exp(big.NewInt(10), big.NewInt(25), nil)
			past = 1
		}
		b := new(big.Int).Mul(a, big.NewInt(3))
		b.Add(b, big.NewInt(1))
		d := new(big.Int).Add(e30, big.NewInt(n))
		r := new(big.Int).Add(a, b)
		r.Add(r, big.NewInt(5)).Add(r, d).Add(r, big.NewInt(past))
		return r.Mod(r, big.NewInt(1000000)).String()
	}
	p := program(t, src)
	o, err := ownedOf(t, p, points, want)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.leaks) > 0 || len(o.faults) > 0 || len(o.wrong) > 0 || o.runs != len(ns) {
		t.Errorf("want the answers and every cell given back once: leaks %v, faults %v, wrong %v, %d runs of %d, ended %v", o.leaks, o.faults, o.wrong, o.runs, len(ns), o.ended)
	}
	if !planted.Due(t) {
		return
	}
	PlantMapLiteralDeclared = true
	o, err = ownedOf(t, p, points, want)
	PlantMapLiteralDeclared = false
	if err == nil {
		t.Errorf("with a literal's values read as the word: want the true claim Nat refused, the test sees nothing: wrong %v", o.wrong)
	}
}
