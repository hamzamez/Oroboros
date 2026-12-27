package build

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN OPEN CLAIM IS RUN, UNDER -checked (ADR 0145 L6, ADR 0232; eval/runclaim.go): a claim the compiler does not prove, whose quantifiers range over finitely many integers, is computed
// where it is stated, on every target: true, the program goes on; false, it stops there and says so. A false one is refused, and so is one of every integer, or of a
// function of the logic. Every claim is proven, run or refused.
func TestAnOpenClaimIsRun(t *testing.T) {
	planted.Beside(t)
	// n is 1, by its first argument, of which the compiler knows nothing, and every claim below is true of 1 and not of 0, so none is proven or false while compiling; of the count itself it knows what the arm that is chosen by it says
	prog := func(claim string) string {
		return "use io\nuse os\n\nfn low(t ∈ Array(0..99)) (Int) where (∀ i ∈ 0..len(t) - 1 : t[i] <= 8) { t[0] }\n" +
			"fn half(n ∈ 0..99) (r ∈ Int) ensure 2 * r == n { n / 2 }\n" +
			"fn up(n ∈ 0..9) (Int) { loop i = 0 invariant i * i <= 40 { i >= n -> i; else -> again(i + 1) } }\n" +
			"export fn main() {\n    a = os.Args()\n    c = len(a)\n    n = if c > 0 && a[0] != \"?\" { 1 } else { 0 }\n    t = alloc(array { 3 * k + n : k ∈ 0..2 })\n    " + claim + "\n    io.print_int(7)\n}\n"
	}
	cases := []struct{ what, claim, stops string }{
		{"a ∀", "assert ∀ i ∈ 0..len(t) - 1 : t[i] != 3", "assert ∀ i ∈ 0..len(t) - 1 : t[i] <= 6"},
		{"an ∃", "assert ∃ i ∈ 0..len(t) - 1 : t[i] == 4", "assert ∃ i ∈ 0..len(t) - 1 : t[i] == 6"},
		{"one in another", "assert ∀ i ∈ 0..len(t) - 1 : ∀ j ∈ 0..len(t) - 1 : i < j ⇒ t[i] + t[j] != 3", "assert ∀ i ∈ 0..len(t) - 1 : ∀ j ∈ 0..len(t) - 1 : t[i] != t[j] + 3"},
		{"a range with a hole", "assert ∀ i ∈ 0..2 : i != 1 ⇒ t[i] != 6", "assert ∀ i ∈ 0..2 : i != 0 ⇒ t[i] != 4"},
		{"an element", "assert 4 ∈ elems(t)", "assert 5 ∈ elems(t)"},
		{"a segment's element", "assert 4 ∈ elems(t[0:2])", "assert 7 ∈ elems(t[0:2])"}, // t's last is 7, past the segment
		{"a call's", "io.print_int(low(array { 9 - n }))", "io.print_int(low(array { 9 * n }))"},
		{"a set's", "k ∈ 1..1 = t[0]", "k ∈ 0..3 = t[1]"},
		{"an index", "io.print_int(t[3 - n])", "io.print_int(t[4 * n])"},
		{"a promise", "io.print_int(half(2 * n) - 1)", "io.print_int(half(t[0]))"},
		{"an invariant", "io.print_int(up(9 - 3 * n))", "io.print_int(up(8 * n))"},
	}
	// ONE PROGRAM A TARGET of those that are true, run once, and one of those that are false, each an arm of its own, whose facts are its own, that the count of arguments given it chooses: 6 builds, where a program for each was 66
	var trues, falses strings.Builder
	for i, c := range cases {
		fmt.Fprintf(&trues, "if c < 50 { %s\n ignore(0) }\n    ", c.claim)
		fmt.Fprintf(&falses, "if c == %d { %s\n ignore(0) }\n    ", i+1, c.stops)
	}
	for _, target := range []string{"go", "java", "windows"} { // the browser has no os.Args: below
		out, stopped, err := runChecked(t, prog(trues.String()), target, "a")
		if err != nil || stopped || !strings.HasSuffix(out, "7") {
			t.Errorf("%s, every claim true: %q, stopped %v, %v; want it to go on to 7", target, out, stopped, err)
		}
		again, err := buildChecked(t, prog(falses.String()), target)
		if err != nil {
			t.Errorf("%s, the false claims: %v", target, err)
			continue
		}
		args := []string{}
		for _, c := range cases {
			if out, stopped := again(args...); !stopped || strings.HasSuffix(out, "7") { // the program's own name is the first of its arguments
				t.Errorf("%s, %s false: %q, stopped %v; want it to stop before 7", target, c.what, out, stopped)
			}
			args = append(args, "a")
		}
		if out, stopped := again(args...); stopped || !strings.HasSuffix(out, "7") {
			t.Errorf("%s, no claim chosen: %q, stopped %v; want it to go on to 7, so that the claim is what stops the others", target, out, stopped)
		}
	}
	for _, c := range cases { // and without the flag, refused, each for itself: no other claim of its program is open
		src, at := prog(c.claim), "main, line 12: "
		if c.what == "a promise" {
			at = "half, line 5: "
		} else {
			src = strings.Replace(src, "2 * r == n", "2 * r <= n", 1)
		}
		if c.what == "an invariant" {
			at = "up, line 6: "
		} else {
			src = strings.Replace(src, "i * i <= 40", "i <= n", 1)
		}
		if _, err := runOnMayFail(t, src, "go"); err == nil {
			t.Errorf("%s is proven, so nothing here is open", c.what)
		} else if !strings.Contains(err.Error(), at) {
			t.Errorf("%s: %v, want what is not proven at %q", c.what, err, at)
		}
	}
	for what, c := range map[string][2]string{
		"false":                    {"assert 2 * n == 2 * n + 1", "`assert` is false"},
		"of every integer":         {"assert ∀ k ∈ Int : k * k * n != 5 * n + 3 * t[0]", "it is of every integer, or of a set without end"},
		"of a function of nothing": {"assert sq(t[0]) == 1", "it speaks of sq, a function of the logic"},
	} {
		src := prog(c[0]) + "fn sq(k ∈ Nat) (Int) { if k == 0 { 0 } else { sq(k - 1) + 2 * k - 1 } }\n"
		if what == "of a function of nothing" { // and a theorem is proven, whatever the flag: it is of no call, where it could be run
			bad := src + "fn least(k ∈ Nat) () ensure sq(k) > k { if k > 0 { assert least(k - 1) } }\n"
			if _, _, err := runChecked(t, bad, "go"); err == nil || !strings.Contains(err.Error(), "least, line 16: the body does not establish its `ensure`") {
				t.Errorf("a false lemma under -checked: %v", err)
			}
		}
		if _, _, err := runChecked(t, src, "go"); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("a claim %s: %v; want it refused, %q", what, err, c[1])
		}
	}
	// A SOLVER THAT CERTIFIES: the board is checked where it is given, and one wrong is never shown
	b, err := os.ReadFile("../../examples/table/certified.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	wrong := plantOnce(t, src, "(p + k / 3) * 9 + q + k % 3 != i && b[(p + k / 3) * 9 + q + k % 3] == d -> false", "k > 9 -> false") // the boxes forgotten
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, stopped, err := runChecked(t, src, target); err != nil || stopped || !strings.HasPrefix(out, "534678912") {
			t.Errorf("%s: certified.oro: %q, stopped %v, %v", target, out, stopped, err)
		}
	}
	if out, stopped, err := runChecked(t, wrong, "go"); err != nil || !stopped || out != "" {
		t.Errorf("a solver that forgets the boxes: %q, stopped %v, %v; want it to stop and show nothing", out, stopped, err)
	}
	if !planted.Due(t) {
		return
	}
	plant := func(p *bool, src string) (string, bool, error) {
		*p = true
		defer func() { *p = false }()
		return runChecked(t, src, "go")
	}
	if _, _, err := plant(&eval.PlantOpenRefused, src); err == nil {
		t.Error("with an open claim refused under -checked too, certified.oro should be refused")
	}
	if out, stopped, err := plant(&eval.PlantOpenBelieved, wrong); err != nil || stopped || out == "" {
		t.Errorf("with an open claim believed the wrong board should be shown: %q, stopped %v, %v", out, stopped, err)
	}
	eval.PlantCheckStagedOver = true
	if out, stopped, err := runChecked(t, prog("io.print_int(t[4 * n])"), "windows"); err != nil || stopped {
		t.Errorf("staged over, windows should read past the table and go on: %q, stopped %v, %v", out, stopped, err)
	}
	eval.PlantCheckStagedOver = false
	if _, stopped, err := plant(&ir.PlantFalseRun, prog("assert 2 * n == 2 * n + 1")); err != nil || !stopped {
		t.Errorf("with a false claim left to the run it should compile and stop: stopped %v, %v", stopped, err)
	}
}
