package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A MAP'S CLAIM IS ITS VALUES', vals(m) = m ∘ keys(m) being a table (ADR 0197 item 3, ir/mapcontent.go): owed where a map is given, claimed where one is made, in a loop or a definition's own, whatever its values are. Each is a true program and
// the same with one number changed, which makes it false.
var mapClaims = []struct{ what, src, was, is, why string }{
	{"a call's", "fn sum(m ∈ Map(Int, 0..9)) (0..9) { case m[1] { 'some(x) -> x; 'none -> 0 } }\nexport fn f(n ∈ 0..9) (Int) { var t := map(4); t[1] := n; sum(t) + sum(t) }", "f(n ∈ 0..9)", "f(n ∈ 0..90)", "parameter m is in Map(Int, 0..9), which is not proven"},
	{"a loop's", "fn fill(n ∈ 0..50) (Map(Int, 0..9)) { var t := map(60); loop i = 0 { i < n -> { t[i] := i % 10; again(i + 1) }; else -> () }; t }\nexport fn f(n ∈ 0..50) (Int) { len(fill(n)) }", "i % 10", "i % 11", "does not establish that its result is in Map(Int, 0..9)"},
	{"a record's components, each its own", "set T = record { n ∈ 0..9, k ∈ 0..100 }\nfn fill(n ∈ 0..50) (Map(Int, T)) { var t := map(60); loop i = 0 { i < n -> { t[i] := record { n : i % 10, k : i * 2 }; again(i + 1) }; else -> () }; t }\nexport fn f(n ∈ 0..50) (Int) { len(fill(n)) }", "i % 10", "i % 11", "does not establish that its result is in Map(Int, record"},
	{"a record's, assumed of a parameter", "set T = record { n ∈ 0..9, k ∈ 0..100 }\nfn sum(m ∈ Map(Int, T)) (0..9) { case m[1] { 'some(x) -> x.n; 'none -> 0 } }\nexport fn f(n ∈ 0..9) (Int) { var t := map(4); t[1] := record { n : n, k : 100 }; sum(t) }", "(0..9) { case", "(0..8) { case", "sum, line 2: the body does not establish 0 <= result && result <= 8"},
	{"what a definition leaves in one it is lent", "fn put(m ∈ Map(Int, 0..9) inout, v ∈ 0..9) where len(m) < 4 { m[1] := v }\nexport fn f(n ∈ 0..9) (Int) { var t := map(4); put(t, n); len(t) }", "v ∈ 0..9", "v ∈ 0..90", "put, line 1: the body does not establish that what it leaves in the map it is lent is in Map(Int, 0..9)"},
	{"what an entry was and is", "fn up(m ∈ Map(Int, 0..9) inout, k ∈ 0..3) where len(m) < 4 { v = case m[k] { 'some(x) -> x; 'none -> 0 }; m[k] := if v < 9 { v + 1 } else { v } }\nexport fn f(n ∈ 0..3) (Int) { var t := map(4); up(t, n); len(t) }", "v < 9", "v <= 9", "up, line 1: the body does not establish that what it leaves"},
	{"a record's count, which the loop's steps keep in the word", "set T = record { n ∈ Int, k ∈ 0..999 }\nexport fn f(n ∈ 0..5000) (Int) { var t := map(60); loop i = 0 { i < n && len(t) < 60 -> { a = case t[i % 7] { 'some(x) -> x.n; 'none -> 0 }; t[i % 7] := record { n : a + 1, k : i % 1000 }; again(i + 1) }; else -> () }; len(t) }", "a + 1", "a * 2 + 1", "cannot be proven to stay inside the word"},
	{"what no interval says, of what is put in", "fn put(m ∈ Map(Int, 0..9) inout, v ∈ 0..99, w ∈ 0..90) where len(m) < 4 && w <= v && v <= w + 9 { m[1] := v - w }\nexport fn f(n ∈ 0..9) (Int) { var t := map(4); put(t, n, 0); len(t) }", "v <= w + 9", "v <= w + 10", "put, line 1: the body does not establish that what it leaves"},
}

func TestAMapsClaimIsOfItsValues(t *testing.T) {
	t.Parallel()
	for _, c := range mapClaims {
		if n := strings.Count(c.src, c.was); n != 1 {
			t.Fatalf("%s: %q is there %d times", c.what, c.was, n)
		}
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": c.src}); err != nil {
			t.Errorf("%s: a true claim is refused: %v", c.what, err)
		}
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": strings.Replace(c.src, c.was, c.is, 1)}); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s, with %s: want it refused, %q, got %v", c.what, c.is, c.why, err)
		}
	}
}

func TestAMapsClaimIsOfItsValuesByEachRule(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what  string
		plant *bool
		of    int
		false bool // the fault believes the false program; else it refuses the true one
	}{
		{"the claim owed of nothing", &eval.PlantMapValuesUnowed, 0, true},
		{"a lent map's asked of nobody", &eval.PlantLentMapUnclaimed, 4, true},
		{"what is put in unsaid", &ir.PlantInsertOwnUnsaid, 7, true},
		{"one hull for every component", &ir.PlantColumnsJoined, 3, false},
		{"a column read without what is known of them all", &ir.PlantColumnUnreduced, 6, false},
	} {
		m := mapClaims[c.of]
		src := m.src
		if c.false {
			src = strings.Replace(src, m.was, m.is, 1)
		}
		*c.plant = true
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		*c.plant = false
		if (err == nil) != c.false {
			t.Errorf("%s: want believed %v, got %v", c.what, c.false, err)
		}
	}
}
