package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A var given a table whole, in a loop's rounds, in one arm of an `if`, and as a literal and a rule; each answer holds the
// caller's first element, 3, where a store that reached the caller's table would change it.
const valueStoreSrc = `use io
fn rounds(t ∈ Array(0..99), n ∈ 0..5) (0..99999) where len(t) >= 4 {
    var a := array { 0 : _ ∈ 0..3 }
    loop i = 0 { i < n -> { if i % 2 == 0 { a := t } else { () }; if len(a) > 0 { a[0] := i + 10 } else { () }; again(i + 1) }; else -> () }
    (if len(a) > 0 { a[0] % 90 } else { 0 }) * 1000 + t[0]
}
fn arm(t ∈ Array(0..99), n ∈ 0..5) (0..99999) where len(t) >= 4 {
    var a := array { 1 : _ ∈ 0..3 }
    if n > 2 { a := t } else { () }
    if len(a) > 0 { a[0] := 50 } else { () }
    (if len(a) > 0 { a[0] % 90 } else { 0 }) * 1000 + t[0]
}
fn literal(k ∈ 0..9) (Int) { var a := array { 0 : _ ∈ 0..3 }; a := array { k, k }; a[0] := 7; a[0] * 10 + a[1] }
fn ruled(k ∈ 0..9) (Int) { var a := array { 0 : _ ∈ 0..3 }; a := array { j * k : j ∈ 0..5 }; a[0] := 7; a[0] * 100 + a[5] }
export fn main() {
    b = alloc(array { 3 + j : j ∈ 0..3 })
    io.print_int(rounds(b, 3)); io.print_int(rounds(b, 4)); io.print_int(rounds(b, 0))
    io.print_int(arm(b, 1)); io.print_int(arm(b, 4))
    io.print_int(literal(4)); io.print_int(ruled(4)); io.print_int(b[0])
}
`

// A STORE INTO A TABLE THAT IS A VALUE IS INTO ITS COPY, as an insert into a map's is (ADR 0216): a := t, and a[0] := 7 leaves t as it was, on every
// target. A name that is no var is still written by nothing. THE PLANTED FAULTS: the store into the value itself, refused as a buffer read after its store (P3), and
// a table asked at the width it had before a copy parted its class from a wider one's, which W11 refuses.
func TestAStoreIntoAValueIsIntoItsCopy(t *testing.T) {
	planted.Beside(t)
	const want = "12003 13003 3 50003 50003 74 720 3"
	targets := []string{"go", "windows"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "js")
	}
	if _, err := exec.LookPath("javac"); err == nil {
		targets = append(targets, "java")
	}
	for _, target := range targets {
		if got, err := runOn(t, valueStoreSrc, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	for src, say := range map[string]string{
		"use io\nexport fn main() { t = array { 1, 2 }; t[0] := 3; io.print_int(t[0]) }\n":                    "make it a buffer where it is bound",
		"use io\nexport fn main() { t = alloc(array { 1 + j : j ∈ 0..3 }); t[0] := 3; io.print_int(t[0]) }\n": "make it a buffer where it is bound",
	} {
		if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("a store into no var: want %q, got %v", say, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant       *bool
		target, say string
	}{{&eval.PlantValueStored, "go", "read here as they were before a store"}, {&ir.PlantWidthBeforeCopies, "windows", "W11"}} {
		// asked of an entry point's text, which the host may call again: its tables are given back, where a program's own are left to its end
		p := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(p, []byte(valueStoreSrc), 0o644); err != nil {
			t.Fatal(err)
		}
		*c.plant = true
		ir.PlantStorageOwedTheSet = c.target == "windows" // which has a table's width from what was put in it too
		ir.PlantProvenTestKept = c.target == "windows"    // and without a test of what is known the two copies are not parted
		err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: p, Target: c.target, Name: "p", Package: "gauntlet", Out: p + ".out"})
		*c.plant, ir.PlantStorageOwedTheSet, ir.PlantProvenTestKept = false, false, false
		if err == nil || !strings.Contains(err.Error(), c.say) {
			t.Errorf("planted on %s: want %q, got %v", c.target, c.say, err)
		}
	}
}
