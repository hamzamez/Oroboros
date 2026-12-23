package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE IS MADE WHERE IT WAS WRITTEN (ADR 0071, bound.go; boundtable-2026-12-23): in front of the loop, where the program wrote it there. In the loop, where it
// was written there, where alloc asks for one of its own, and where a rule's arithmetic rests on what the loop's guard says.
func TestATableIsMadeWhereItWasWritten(t *testing.T) {
	const src = `use go/hash/crc32

export fn row(n ∈ 0..100, a ∈ 0..200) (0..100000) {
    t = array { a, a + 1, a + 2, 9 }
    loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, s + t[i mod 4]) }
}
export fn copied(n ∈ 0..100, a ∈ 0..200) (0..100000) {
    t = array { a, 2, 3, 9 }
    loop i = 0, s = 0 { i >= n -> s; else -> { q = { var b := t; b[0] := i; b }; again(i + 1, s + q[i mod 4]) } }
}
export fn rule(n ∈ 0..100) (0..4294967295) {
    data = array { k mod 251 : k ∈ 0..999 }
    loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, crc32.ChecksumIEEE(data)) }
}
export fn inside(n ∈ 0..100) (0..100000) {
    loop i = 0, s = 0 { i >= n -> s; else -> { t = array { i, i + 1, 3, 9 }; again(i + 1, s + t[i mod 4]) } }
}
export fn own(n ∈ 0..100, a ∈ 0..200) (0..100000) {
    t = array { a, 2, 3, 9 }
    loop i = 0, s = 0 { i >= n -> s; else -> { q = alloc(t); again(i + 1, s + q[i mod 4]) } }
}
export fn guarded(n ∈ 0..100, a ∈ 0..9000000000000000000) (0..4294967295) {
    t = array { (a * 100 + k) mod 256 : k ∈ 0..3 }
    loop i = 0, s = 0 { i >= n -> s; a >= 1000 -> 0; else -> again(i + 1, crc32.ChecksumIEEE(t)) }
}
`
	file := filepath.Join(t.TempDir(), "bound.oro")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	// each function's tables, made before its loop and in it
	where := func() string {
		us, err := compileWith("go", file, "", "a", false, nil)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, u := range us {
			before, in := 0, 0
			var walk func(r *ir.Region, loop bool)
			walk = func(r *ir.Region, loop bool) {
				if r == nil {
					return
				}
				for _, s := range r.Stmts {
					if s.Op == ir.OArray || s.Op == ir.OTabulate {
						if loop {
							in++
						} else {
							before++
						}
					}
					for _, sub := range s.Sub {
						walk(sub, loop || s.Op == ir.OLoop)
					}
				}
				walk(r.Then, loop)
				walk(r.Else, loop)
			}
			walk(u.Func.Body, false)
			out = append(out, fmt.Sprintf("%s %d %d", u.Func.Name[strings.LastIndex(u.Func.Name, "-")+1:], before, in))
		}
		return strings.Join(out, ", ")
	}
	const want = "copied 1 0, guarded 0 1, inside 0 1, own 0 1, row 1 0, rule 1 0"
	if got := where(); got != want {
		t.Errorf("tables made before each loop and in it: %s, want %s", got, want)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		fault *bool
		want  string
	}{
		{&eval.PlantTableMadeEachTurn, "copied 0 1, guarded 0 1, inside 0 1, own 0 1, row 0 1, rule 0 1"},
		{&eval.PlantGuardForgotten, "copied 1 0, guarded 1 0, inside 0 1, own 0 1, row 1 0, rule 1 0"},
	} {
		*c.fault = true
		got := where()
		*c.fault = false
		if got != c.want {
			t.Errorf("under the fault: %s, want %s", got, c.want)
		}
	}
}
