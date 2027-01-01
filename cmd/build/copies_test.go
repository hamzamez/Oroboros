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

// a copy of the first places by a rule, one stored into after, one of five places, one of a buffer that goes on, one made anew at each round, one of texts, and one of integers of any size, which a buffer writes in
const copiesSrc = `use io
use time
fn sum(t ∈ Array(0..999)) (r ∈ Nat) { loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, (s * 3 + t[i]) mod 65536) } }
fn doubled(t ∈ Array(0..999), n ∈ 0..100) (r ∈ Array(0..999)) where n <= len(t) {
    var b := array { t[i] : i ∈ 0..n - 1 }
    loop i = 0 invariant 0 <= i { i >= n -> (); else -> { b[i] := b[i] * 2 mod 1000; again(i + 1) } }
    alloc(b)
}
export fn main() {
    k = if time.unix() < 0 { 1 } else { 0 }
    t = alloc(array { (i * 37 + k) % 500 : i ∈ 0..19 })
    part = alloc(array { t[i] : i ∈ 0..6 + k })
    var b := array { t[i] : i ∈ 0..19 }
    b[3] := 7
    kept = alloc(b)
    var h := array { t[i] : i ∈ 0..4 }
    h[k] := 5
    b[4] := 8
    r = loop j = 0, s = 0 { j >= 5 -> s; else -> { var c := array { t[i] : i ∈ 0..9 + j }; c[j] := j; again(j + 1, (s + sum(alloc(c))) mod 65536) } }
    big = alloc(array { 2^70 + i + k : i ∈ 0..4 })
    var g := array { big[i] : i ∈ 0..3 }
    g[1] := big[1] * 3
    io.print_line(decimal(len(part)) ++ " " ++ decimal(sum(part)) ++ " " ++ decimal(sum(doubled(t, 12))) ++ " " ++ decimal(sum(kept)) ++ " " ++ decimal(sum(alloc(h))) ++ " " ++ decimal(sum(alloc(b))) ++ " " ++ decimal(sum(t)) ++ " " ++ decimal(r) ++ " " ++ decimal(g[1] - big[1] * 3 + big[1] - big[0]))
}
`

// A COPY OF A TABLE'S BEGINNING IS ONE OPERATION OF GO'S (ir/plan/copies.go), and what is copied is what was there. The browser and Windows copy place by place, and say the same.
func TestACopyIsOneOperation(t *testing.T) {
	planted.Beside(t)
	want, err := runOnMayFail(t, copiesSrc, "windows")
	if err != nil {
		t.Fatal(err)
	}
	answersOn(t, copiesSrc, want, "browser", "go")
	if !strings.HasPrefix(want, "7 ") || !strings.HasSuffix(strings.TrimSpace(want), " 1") {
		t.Errorf("seven places were asked for, and big[1] - big[0]: %s", want)
	}
	emitted := func() string {
		dir := t.TempDir()
		in, out := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.go")
		if err := os.WriteFile(in, []byte(copiesSrc), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := gen.Run(gen.Options{Target: "go", Name: "t", Package: "main", Out: out, Targets: "../../targets", Path: "../../lib", Src: in}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	copies := func(text string) (appended, moved int) {
		return strings.Count(text, "{}, "), strings.Count(text, "\tcopy(")
	}
	if a, m := copies(emitted()); a < 3 || m < 1 || a+m < 4 {
		t.Errorf("%d tables are copied by append and %d of a known length by copy, and four at least are", a, m)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantCopiedWhole = true
	got, err := runOnMayFail(t, copiesSrc, "go")
	golang.PlantCopiedWhole = false
	if err == nil && got == want {
		t.Error("PlantCopiedWhole: a part is the whole table, and the answers are right all the same")
	}
	golang.PlantCopiedByPlaces = true
	if a, m := copies(emitted()); a+m != 0 {
		t.Errorf("PlantCopiedByPlaces: %d are copied by one operation all the same", a+m)
	}
	golang.PlantCopiedByPlaces = false
}
