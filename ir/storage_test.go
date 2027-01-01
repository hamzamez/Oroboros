package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A TABLE'S STORAGE IS ITS LAYOUT (ADR 0092). The pass asks `alloc(n, w)` for
// each table, and w must be the bytes every access reads an element by: one
// for a Boolean, eight for an integer. A wrong w is a region shorter than the
// accesses, so the expectations are literals, not ElemBytes.
func TestATablesStorageIsItsLayout(t *testing.T) {
	widths := func(src string) []int64 {
		t.Helper()
		c, err := compiled(t, "windows", src) // staged by the compiler that ships (viagen_test.go)
		if err != nil {
			t.Fatal(err)
		}
		tg, f := c.Target, c.entry(t, c.A)
		if n := Storage(tg, f); n == 0 {
			t.Fatal("no table was given storage")
		}
		konst := map[V]int64{}
		var out []int64
		f.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op == OConst && s.Lit.Kind == core.KInt {
					konst[s.Res[0]] = s.Lit.Int
				}
				if s.Op == OCall && (s.Name == "alloc" || s.Name == "alloc-raw") {
					out = append(out, konst[s.Args[1]])
				}
			}
		})
		return out
	}
	for _, c := range []struct {
		what, src string
		want      int64
	}{
		// each table read at a run-time index, and each literal with a run-time element: the evaluator reads a store's value
		// back and makes a literal of constants static data (ADR 0209), with no allocation to ask
		// THE LAYOUT IS THE CLASS'S FINAL REPRESENTATION (Theorem D′,
		// files-2026-11-16): a table whose elements are proven bytes is held in
		// bytes and allocated so, one past the byte in words
		{"a Boolean table", "export fn f(n ∈ 1..100) (Bool) { var t := array { false : _ ∈ 0..n-1 }; t[0] := true; t[n - 1] }", 1},
		{"bytes in a table", "export fn f(n ∈ 1..100) (Int) { var t := array { 0 : _ ∈ 0..n-1 }; t[0] := n; t[n - 1] }", 1},
		{"a table of words", "export fn f(n ∈ 1..100) (Int) { var t := array { 0 : _ ∈ 0..n-1 }; t[0] := n * 2^40; t[n - 1] }", 8},
		{"a table of 32-bit words", "export fn f(n ∈ 1..100) (Int) { var t := array { 0 : _ ∈ 0..n-1 }; t[0] := n * 1000; t[n - 1] }", 4},
		{"an array literal of bytes", "export fn f(n ∈ 0..1) (Int) { t = array { n + 5, 6, 7 }; t[n] }", 1},
		{"an array literal of words", "export fn f(n ∈ 0..1) (Int) { t = array { n + 2^40, 6, 7 }; t[n] }", 8},
		{"an array literal of 16-bit words", "export fn f(n ∈ 0..1) (Int) { t = array { n + 500, 6, 7 }; t[n] }", 2},
	} {
		got := widths(c.src)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: alloc asked %v bytes an element, want [%d]", c.what, got, c.want)
		}
	}

	// THE PLANTED FAULT: every table one byte an element. The release's checker refuses it first, the widths asked at and given back at two
	// (TestAFileReadIsReleasedByItsOwnLayout), so it is off here, and W15 says it.
	PlantStorageFault, PlantReleaseWidthUnread = true, true
	_, err := compiled(t, "windows", "export fn f(n ∈ 1..100) (Int) { var t := array { 0 : _ ∈ 0..n-1 }; t[0] := n * 1000; t[n - 1] }")
	PlantStorageFault, PlantReleaseWidthUnread = false, false
	if err == nil || !strings.Contains(err.Error(), "W15") {
		t.Errorf("every table one byte an element: %v; want W15", err)
	}
	// AND THE SECOND PLANTED FAULT, the width taken before Theorem D′'s classes:
	// the table of bytes is allocated 8 bytes an element again
	PlantStorageWidthIRA, PlantLayoutNarrowed, PlantReleaseWidthUnread = true, true, true
	defer func() { PlantStorageWidthIRA, PlantLayoutNarrowed, PlantReleaseWidthUnread = false, false, false }()
	if got := widths("export fn f(n ∈ 1..100) (Int) { var t := array { 0 : _ ∈ 0..n-1 }; t[0] := n; t[n - 1] }"); len(got) != 1 || got[0] != 8 {
		t.Errorf("with the width taken before the classes the table of bytes asked %v; want [8], the fault", got)
	}
}
