package gen

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS KNOWN AFTER AN ARM THAT ENDS (ADR 0090: ⊥ then k is ⊥). `if n > 9 { abandon("…") } else { () }; k` is `if n > 9 { abandon("…") } else { k }`, so k knows n ≤ 9 as it does in the arm; and nothing before the choice does, nor in what is beside it.
func TestWhatIsKnownAfterAnArmThatEnds(t *testing.T) {
	planted.Beside(t)
	proven := map[string]string{
		"a comparison":             "export fn f(n ∈ 0..100) (0..9) { if n > 9 { abandon(\"x\") } else { () }; n }",
		"the other arm ends":       "export fn f(n ∈ 0..100) (0..9) { if n <= 9 { () } else { abandon(\"x\") }; n }",
		"either of two":            "export fn f(n ∈ 0..100, m ∈ 0..100) (0..14) { if n > 9 || m > 5 { abandon(\"x\") } else { () }; n + m }",
		"an index, by its table":   "export fn f(a ∈ Array(0..255), i ∈ -1000..1000) (0..255) { if i < 0 || i >= len(a) { abandon(\"x\") } else { () }; a[i] }",
		"both, and the other ends": "export fn f(a ∈ Array(0..255), i ∈ -1000..1000) (0..255) { if 0 <= i && i < len(a) { () } else { abandon(\"x\") }; a[i] }",
		"one after another":        "export fn f(n ∈ 0..100) (3..9) { if n > 9 { abandon(\"x\") } else { () }; if n < 3 { abandon(\"y\") } else { () }; n }",
		"in a loop, of its count":  "export fn f(most ∈ 0..9, a ∈ Array(0..255)) (0..9) { loop n = 0, i = 0 { i >= len(a) -> n; else -> { if n >= most { abandon(\"x\") } else { () }; again(n + 1, i + 1) } } }",
	}
	for what, src := range proven {
		for _, target := range []string{"go", "browser", "windows"} {
			if _, err := surfaceGen(t, target, map[string]string{"p.oro": src}); err != nil {
				t.Errorf("%s, on %s: %v", what, target, err)
			}
		}
	}
	false_ := map[string]string{
		"one less than is known":   "export fn f(n ∈ 0..100) (0..8) { if n > 9 { abandon(\"x\") } else { () }; n }",
		"of what was made before":  "export fn f(n ∈ 0..100) (0..9) { y = n + 1; if n > 9 { abandon(\"x\") } else { () }; y }",
		"one of two, said of both": "export fn f(n ∈ 0..100, m ∈ 0..100) (0..9) { if n > 9 && m > 5 { abandon(\"x\") } else { () }; n }",
		"of another table":         "export fn f(a ∈ Array(0..255), b ∈ Array(0..255), i ∈ 0..1000) (0..255) { if i >= len(b) { abandon(\"x\") } else { () }; a[i] }",
		"in the arm beside it":     "export fn f(n ∈ 0..100, c ∈ Bool) (0..9) { if c { if n > 9 { abandon(\"x\") } else { () }; n } else { n } }",
		"after the arm it is in":   "export fn f(n ∈ 0..100, c ∈ Bool) (0..9) { if c { if n > 9 { abandon(\"x\") } else { () } } else { () }; n }",
	}
	for what, src := range false_ {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "does not establish") && !strings.Contains(err.Error(), "does not follow") {
			t.Errorf("%s: it is false, and is told %v", what, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAfterOneUnknown = true
	ir.PlantArmsForgotten = true // what an if's arms learned says it too (ir/pastarms.go)
	for what, src := range proven {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil {
			t.Errorf("planted, nothing is known after the arm, and %s is proven", what)
		}
	}
	eval.PlantAfterOneUnknown = false
	ir.PlantArmsForgotten = false
	eval.PlantAfterOneOther = true
	defer func() { eval.PlantAfterOneOther = false }()
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": strings.Replace(proven["a comparison"], "0..9", "10..100", 1)}); err != nil {
		t.Errorf("planted, the arm that ended says what is known after: %v", err)
	}
}

// WHAT IS KNOWN IS NO CODE: an assumption is of the decision, so a program that ends with one prints as it did before it was made, a choice in a tail still a return, and one with code after it computes no truth value for it.
func TestWhatIsKnownAfterAnArmIsNoCode(t *testing.T) {
	planted.Beside(t)
	tail := map[string]string{"p.oro": "fn quarter(n ∈ 0..100) (Int) { if n > 9 { abandon(\"x\") } else { n } }\nexport fn f(n ∈ 0..100) (Int) { quarter(n) }"}
	then := map[string]string{"p.oro": "export fn f(n ∈ 0..100) (Int) { if n > 9 { abandon(\"x\") } else { () }; n * n }"}
	text := func(target string, files map[string]string) string {
		t.Helper()
		out, err := surfaceGen(t, target, files)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := text("go", tail); strings.Contains(out, "var ") || !strings.Contains(out, "return") {
		t.Errorf("a choice in a tail is a variable's:\n%s", out)
	}
	if out := text("windows", then); strings.Contains(out, "alloca i1") {
		t.Errorf("a truth value nobody reads is computed:\n%s", out)
	}
	if !planted.Due(t) {
		return
	}
	defer func() {
		ir.PlantTailSaidKept, llvm.PlantUnreadChoicePrinted, llvm.PlantUnreadResultStored = false, false, false
	}()
	ir.PlantTailSaidKept = true
	if out := text("go", tail); !strings.Contains(out, "var ") {
		t.Errorf("planted, what is known kept at the end, and the choice is a return still:\n%s", out)
	}
	llvm.PlantUnreadChoicePrinted, llvm.PlantUnreadResultStored = true, true // either rule alone leaves it out
	if out := text("windows", then); !strings.Contains(out, "alloca i1") {
		t.Errorf("planted, the unread choice printed, and no truth value is:\n%s", out)
	}
}

// ONE ANSWER TO WHAT IS READ: a loop's invariant of a map's length is computed for the decision alone, a chain of choices and comparisons each read by the next and the last by none. All of it is no code, or some of it would read what is not there
// (examples/map/hailstone.oro on windows, 2026-12-24).
func TestWhatIsAssumedOfALengthIsNoCode(t *testing.T) {
	planted.Beside(t)
	src := map[string]string{"p.oro": `export fn f(top ∈ 2..1000, k ∈ 0..2000) (0..1000) {
    m = { var m := map(1001)
        loop n = 1 invariant 1 <= n && len(m) < n { n > top -> (); else -> { m[n] := top - n; again(n + 1) } }
        m }
    case m[k] { 'some(l) -> l; 'none -> 0 }
}`}
	// undefined is a value the text reads and no line of its function makes
	undefined := func() string {
		t.Helper()
		out, err := surfaceGen(t, "windows", src)
		if err != nil {
			t.Fatal(err)
		}
		value := regexp.MustCompile(`%v[0-9]+[a-z]*\b`)
		for _, f := range strings.Split(out, "\ndefine ")[1:] {
			head, body, _ := strings.Cut(f, "\n")
			made := map[string]bool{}
			for _, v := range value.FindAllString(head, -1) {
				made[v] = true
			}
			for _, l := range strings.Split(body, "\n") {
				if v, _, ok := strings.Cut(strings.TrimSpace(l), " = "); ok {
					made[v] = true
				}
			}
			for _, v := range value.FindAllString(body, -1) {
				if !made[v] {
					return v
				}
			}
		}
		return ""
	}
	if v := undefined(); v != "" {
		t.Errorf("%s is read and is made nowhere", v)
	}
	if !planted.Due(t) {
		return
	}
	defer func() { llvm.PlantUnreadReaderPrinted = false }()
	llvm.PlantUnreadReaderPrinted = true
	if v := undefined(); v == "" {
		t.Error("planted, what reads an unread choice printed, and every value is made")
	}
}
