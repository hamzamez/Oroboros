package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP ALONG A ROW READS A SLICE OF IT ON GO (ir/golang/rowread.go; rowread-2026-12-31): the slice is what every turn reads, so it is taken where each turn reads it, the loop is left at its bound alone, and there is a turn.
func TestALoopAlongARowReadsASlice(t *testing.T) {
	planted.Beside(t)
	const head = `use io
use os
fn made(m ∈ 0..100) (t ∈ Array(0..100)) ensure len(t) == m {
    var t := array { 0 : _ ∈ 0..m - 1 }
    loop i = 0 invariant 0 <= i && len(t) == m { i >= m -> (); else -> { t[i] := (i * i + 3) mod 101; again(i + 1) } }
    t
}
`
	// the way from i to j through k, in place: row k is read while row i is written, and at i = k they are one
	const ways = head + `export fn main() () {
    n = len(os.Args()) mod 1 + 5
    m = made(n * n)
    var d := m
    loop k = 0 invariant 0 <= k && len(d) == n * n { k >= n -> (); else -> {
        loop i = 0 invariant 0 <= i && len(d) == n * n { i >= n -> (); else -> {
            a = d[i * n + k]
            loop j = 0 invariant 0 <= j && len(d) == n * n { j >= n -> (); else -> {
                x = a + d[k * n + j]
                if x < d[i * n + j] { d[i * n + j] := x }
                again(j + 1)
            } }
            again(i + 1)
        } }
        again(k + 1)
    } }
    loop p = 0 { p >= n * n -> (); else -> { io.print_int(d[p]); again(p + 1) } }
}
`
	// a row of no places, past the table's end
	const none = head + `fn sum(t ∈ Array(0..100), b ∈ 0..100, n ∈ 0..50) (Nat) where n == 0 || b + n <= len(t) { loop j = 0, s = 0 invariant 0 <= j { j >= n -> s; else -> again(j + 1, s + t[b + j]) } }
export fn main() () { a = len(os.Args()) mod 1; t = made(a + 9); io.print_int(sum(t, a + 2, a + 7)); io.print_int(sum(t, a + 90, a)) }
`
	// a place an arm alone reads, and one no turn comes to
	const arm = head + `fn sum(t ∈ Array(0..100), b ∈ 0..100, n ∈ 0..50) (Nat) { loop j = 0, s = 0 invariant 0 <= j { j >= n -> s; else -> again(j + 1, s + (if b + j < len(t) { t[b + j] } else { 1 })) } }
export fn main() () { a = len(os.Args()) mod 1; t = made(a + 9); io.print_int(sum(t, a + 2, a + 12)) }
`
	const early = head + `fn at(t ∈ Array(0..100), b ∈ 0..100, x ∈ 0..100, n ∈ 0..50) (Nat) where b < len(t) {
    loop j = 0 invariant 0 <= j && b + j < len(t) { j >= n -> n; else -> if t[b + j] == x || b + j + 1 == len(t) { j } else { again(j + 1) } }
}
export fn main() () { a = len(os.Args()) mod 1; t = made(a + 9); io.print_int(at(t, a + 2, a + 19, a + 50)); io.print_int(at(t, a + 2, a + 100, a + 50)) }
`
	for _, c := range []struct {
		what, src, want string
		rows            bool
	}{
		{"ways", ways, "3 4 7 12 19 28 32 35 40 47 2 6 9 14 21 26 30 33 24 45 53 40 60 27 72", true},
		{"none", none, "224 0", true},
		{"arm", arm, "229", false},
		{"early", early, "2 6", false},
	} {
		if got, err := runOn(t, c.src, "go"); err != nil || strings.Join(strings.Fields(got), " ") != c.want {
			t.Errorf("%s: want %s, got %q, %v", c.what, c.want, got, err)
		}
		dir := t.TempDir()
		src, out := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.go")
		if err := os.WriteFile(src, []byte(c.src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := gen.Run(gen.Options{Target: "go", Name: "x", Package: "main", Out: out, Targets: "../../targets", Path: "../../lib", Src: src}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		if has := strings.Contains(text, "row0"); has != c.rows {
			t.Errorf("%s: reads a slice %v, want %v\n%s", c.what, has, c.rows, text)
		}
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantRowOfNoTurn = true
	_, err := runOnMayFail(t, none, "go")
	golang.PlantRowOfNoTurn = false
	if err == nil || err.Error() != "exit status 2" {
		t.Errorf("with a row taken where there is no turn: want Go's panic, got %v", err)
	}
	golang.PlantRowOfAnArm = true
	_, err = runOnMayFail(t, arm, "go")
	golang.PlantRowOfAnArm = false
	if err == nil || err.Error() != "exit status 2" {
		t.Errorf("with a row taken of what an arm reads: want Go's panic, got %v", err)
	}
}
