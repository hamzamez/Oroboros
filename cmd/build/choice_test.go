package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// how many letters t has, each counted by a sum that adds one or nothing
const choiceOfData = `use io
use time
fn letters(t ∈ Array(0..127)) (r ∈ Nat) {
    loop i = 0, n = 0 invariant 0 <= n && n <= i {
        i >= len(t) -> n
        else -> { c = t[i]; again(i + 1, if 97 <= c && c <= 122 || 65 <= c && c <= 90 { n + 1 } else { n }) }
    }
}
export fn main() {
    k = if time.unix() < 0 { 2 } else { 1 }
    io.print_int(letters(array { (i * 7 + k) mod 128 : i ∈ 0..999 }))
}
`

// how many letters t begins with
const choiceOfControl = `use io
use time
fn begins(t ∈ Array(0..127)) (r ∈ Nat) {
    loop i = 0 {
        i >= len(t) -> i
        else -> { c = t[i]; if 97 <= c && c <= 122 || 65 <= c && c <= 90 { again(i + 1) } else { i } }
    }
}
export fn main() {
    k = if time.unix() < 0 { 2 } else { 1 }
    io.print_int(begins(array { 65 + (i + k) mod 40 : i ∈ 0..999 }))
}
`

// an arm that divides by what the other says is 0, and one whose number is past the word where the other is taken
const choiceOfWhatFails = `use io
use time
fn over(a ∈ 0..1000, b ∈ 0..1000) (r ∈ 0..1001) { (if b > 0 { a / b } else { 6 }) + 1 }
fn twice(a ∈ 0..2^63-1) (r ∈ 0..2^63-1) { if a < 2^62 { a * 2 } else { 5 } }
export fn main() {
    z = if time.unix() < 0 { 1 } else { 0 }
    io.print_line(decimal(over(900 + z, 30)) ++ " " ++ decimal(over(900, z)) ++ " " ++ decimal(twice(2^62 + z)) ++ " " ++ decimal(twice(2^62 - 1 - z)))
}
`

// the numbers of t that are not 0, kept in order, and how many they are: whether one is kept is asked twice, by what writes it and by the count
const choiceAsked = `use io
use time
fn kept(t ∈ Array(0..255), b ∈ Array(0..255) inout) (r ∈ Nat) where len(t) <= len(b) {
    loop i = 0, n = 0 invariant 0 <= n && n <= i {
        i >= len(t) -> n
        else -> {
            c = t[i]
            if c == 0 { () } else { b[n] := c }
            again(i + 1, if c == 0 { n } else { n + 1 })
        }
    }
}
export fn main() {
    k = if time.unix() < 0 { 2 } else { 1 }
    var b := array { 0 : _ ∈ 0..999 }
    n = kept(array { (i * 7 + k) mod 4 : i ∈ 0..999 }, b)
    io.print_int(n * 1000 + b[0] * 100 + b[1] * 10 + b[2])
}
`

// A CHOICE IS DATA OR CONTROL BY WHO READS IT (ir/llvm, chosen): a number chosen, and the truth value that chooses it, are computed; a truth value that only says where to go is made by going
// there; a number chosen by what a branch is taken by already goes with the branch; and an arm that may fail is computed where it is taken.
func TestAChoiceIsDataOrControl(t *testing.T) {
	letters := 0
	for i := 0; i < 1000; i++ {
		if c := (i*7 + 1) % 128; 97 <= c && c <= 122 || 65 <= c && c <= 90 {
			letters++
		}
	}
	answersOn(t, choiceOfData, itoa(letters), "windows")
	answersOn(t, choiceOfControl, "25", "windows")
	answersOn(t, choiceAsked, "750132", "windows") // 1, 0, 3, 2 and again, the 0 not kept
	answersOn(t, choiceOfWhatFails, "31 7 5 9223372036854775806", "windows", "windows32")
	// the choices a program's own function computes
	computed := func(src, f string) int {
		in := filepath.Join(t.TempDir(), "p.oro")
		os.WriteFile(in, []byte(src), 0o644)
		if err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: in, Target: "windows", Name: "x", Package: "x", Out: in + ".ll"}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(in + ".ll")
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, part := range strings.Split(string(b), "\ndefine ")[1:] {
			if head, _, _ := strings.Cut(part, "\n"); strings.Contains(head, "main") || strings.Contains(head, f) {
				body, _, _ := strings.Cut(part, "\n}")
				n += strings.Count(body, " = select i1")
			}
		}
		return n
	}
	if n := computed(choiceOfData, "letters"); n < 4 {
		t.Errorf("a count's choice and the three of its test are computed, and %d are", n)
	}
	asked := computed(choiceAsked, "kept")
	control, fails := computed(choiceOfControl, "begins"), computed(choiceOfWhatFails, "over")
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name   string
		fault  *bool
		src, f string
		wrong  func(int) bool
	}{
		{"PlantChoiceBranches", &llvm.PlantChoiceBranches, choiceOfData, "letters", func(n int) bool { return n < 4 }},
		{"PlantControlComputed", &llvm.PlantControlComputed, choiceOfControl, "begins", func(n int) bool { return n > control }},
		{"PlantAskedComputed", &llvm.PlantAskedComputed, choiceAsked, "kept", func(n int) bool { return n > asked }},
		{"PlantAnyArmComputed", &llvm.PlantAnyArmComputed, choiceOfWhatFails, "over", func(n int) bool { return n > fails }}, // LLVM may put it behind a branch again, so its text is asked and not its answer
	} {
		*c.fault = true
		n := computed(c.src, c.f)
		*c.fault = false
		if !c.wrong(n) {
			t.Errorf("%s went unnoticed: %d choices computed", c.name, n)
		}
	}
}
