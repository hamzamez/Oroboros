//go:build windows

package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const mapKeysSrc = `use io
use time
use sort
use order
fn said(t ∈ Array(String)) (r ∈ String) { loop i = 0, s = "" { i >= len(t) -> s; else -> again(i + 1, s ++ t[i] ++ ".") } }
fn counted(t ∈ Array(String)) (m ∈ Map(String, 0..99)) where len(t) <= 50 {
    var m := map(99)
    loop i = 0 invariant 0 <= i && len(m) <= i { i >= len(t) -> (); else -> { m[t[i]] := i; again(i + 1) } }
    m
}
fn of(m ∈ Map(String, 0..99)) (r ∈ Array(String)) { sort.by(keys(m), order.compare_strings) }
export fn main() {
    k = time.unix() mod 1
    ws = alloc(array { string_of(97 + (i * 7 + k) % 5) ++ string_of(122 - i % 3) : i ∈ 0..11 })
    m = counted(ws)
    up = sort.by(keys(m), order.compare_strings)
    down = sort.by(keys(m), order.reversed(order.compare_strings))
    io.print_line(said(up))
    io.print_line(said(down))
    io.print_line(said(of(m)))
    ks = keys(m)
    at = sort.by(array { i : i ∈ 0..len(ks) - 1 }, fn(i, j) { order.compare_strings(ks[i], ks[j]) })
    io.print_line(said(alloc(array { ks[at[i]] : i ∈ 0..len(at) - 1 })))
    l = map { "q" : 1 + k, "c" : 2, "z" : 3 }
    io.print_line(said(sort.by(keys(l), order.compare_strings)))
    var n := map(9)
    n[30 + k] := 1
    n[4] := 2
    n[17] := 3
    ns = sort.by(keys(n), fn(a, b) { a - b })
    loop i = 0 { i >= len(ns) -> (); else -> { io.print_line(decimal(ns[i])); again(i + 1) } }
}
`

// one sort of a map's words, whose function gives the table of them back
const oneKeySortSrc = `use io
use os
use sort
use order
export fn main() {
    av = os.Args()
    var m := map(100)
    loop i = 0 { i >= len(av) || i >= 90 || len(m) >= 99 -> (); else -> { m[av[i]] := i; again(i + 1) } }
    ls = sort.by(keys(m), order.compare_strings)
    loop i = 0 { i >= len(ls) -> (); else -> { io.print_line(ls[i]); again(i + 1) } }
}
`

// A MAP'S KEYS ARE OF THE SORT PUT IN IT (mapkeys-2027-01-01): they were said to be integers, so the library's sort of a map's words was refused, "ks is Array(String), but Array(Int) is required here". And a word read out of a
// table that gives no words back is not the table's, so on Windows the sort may give the table back before the words are read. PLANTED: each as it was, and the program is refused.
func TestAMapsWordsAreSorted(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("programs are built and run; -short skips them")
	}
	const want = "ax.ay.az.bx.bz.cx.cy.cz.dy.dz.ex.ey. ey.ex.dz.dy.cz.cy.cx.bz.bx.az.ay.ax. ax.ay.az.bx.bz.cx.cy.cz.dy.dz.ex.ey. ax.ay.az.bx.bz.cx.cy.cz.dy.dz.ex.ey. c.q.z. 4 17 30"
	answersOn(t, mapKeysSrc, want, "go", "browser", "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	// a build compiles a second way where the first is refused, so the first is asked alone
	refused := func(target, src string) string {
		dir := t.TempDir()
		p := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := gen.Run(gen.Options{Target: target, Name: "t", Package: "main", Out: filepath.Join(dir, "t.out"), Targets: "../../targets", Path: "../../lib", Src: p}); err != nil {
			return err.Error()
		}
		return ""
	}
	eval.PlantKeysAreIntegers = true
	if s := refused("go", mapKeysSrc); !strings.Contains(s, "Array(Int) is required here") && !strings.Contains(s, "is given a number") {
		t.Errorf("PlantKeysAreIntegers: %q", s)
	}
	eval.PlantKeysAreIntegers = false
	if s := refused("windows", oneKeySortSrc); s != "" {
		t.Errorf("a map's words sorted once: %s", s)
	}
	ir.PlantWordsAreTheTables = true
	if s := refused("windows", oneKeySortSrc); !strings.Contains(s, "is used after it is released") {
		t.Errorf("PlantWordsAreTheTables: %q", s)
	}
	ir.PlantWordsAreTheTables = false
}
