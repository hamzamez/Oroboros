package main

import (
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
	"oroboros/planted"
)

// A REFUSAL SAYS WHAT IS KNOWN (ir/known.go, the book's finding 312; hamza, 2026-12-08: "agree"): where a claim does not follow,
// the facts the decision set against it, in the program's names and notation, those connected to the goal's variables through
// the facts, the nearest first, at most eight, and how many more; a bound that is the target word's, and a length's 0 <=, say how
// a value is held and are left out. `t[i]` with `i <= n` and `n <= len(t)` knows 0 <= i, i <= n, n <= len(t), and not that
// i < len(t). THE PLANTED FAULTS: the line unsaid; every fact said, the word's bounds among them.
func TestARefusalSaysWhatIsKnown(t *testing.T) {
	const chain = "export fn get(t ∈ Array(Int), i ∈ Int, n ∈ Int) (Int) where 0 <= i && i <= n && n <= len(t) { t[i] }\n"
	_, err := genGo(t, chain)
	if err == nil || !strings.Contains(err.Error(), "i < len(t) does not follow\n  known: 0 <= i, i <= n, n <= len(t)") {
		t.Errorf("want the facts in the program's names, nearest first; got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "9223372036854775807") {
		t.Errorf("a bound at the target's word is no fact of the program: %v", err)
	}
	// ten facts, eight said
	const many = "export fn sum(a ∈ 0..100, b ∈ 0..100, c ∈ 0..100, d ∈ 0..100, g ∈ 0..100) (Int) { s ∈ 0..100 = a + b + c + d + g; s }\n"
	// counted on the known: line alone, which the values where the claim is false follow (refusal-model-2026-12-17)
	knownLine := func(msg string) string {
		i := strings.Index(msg, "known: ")
		if i < 0 {
			return ""
		}
		msg = msg[i:]
		if j := strings.IndexByte(msg, '\n'); j >= 0 {
			msg = msg[:j]
		}
		return msg
	}
	if _, err := genGo(t, many); err == nil || !strings.Contains(err.Error(), "(and 2 more)") || strings.Count(knownLine(err.Error()), ", ") != 7 {
		t.Errorf("want eight facts and (and 2 more); got %v", err)
	}
	ir.PlantKnownUnsaid = true
	_, err = genGo(t, chain)
	ir.PlantKnownUnsaid = false
	if err == nil || strings.Contains(err.Error(), "known:") {
		t.Errorf("under PlantKnownUnsaid no known: line, got %v", err)
	}
	ir.PlantKnownUnfiltered = true
	_, err = genGo(t, chain)
	ir.PlantKnownUnfiltered = false
	if err == nil || !strings.Contains(err.Error(), "9223372036854775807") {
		t.Errorf("under PlantKnownUnfiltered the word's bounds should be said, got %v", err)
	}
}

// A REFUSAL SAYS NO FACT TWICE, AND NO NAME THE PROGRAM DOES NOT HAVE (the book's findings 315 and 316; ir/known.go): a bound beside a tighter one of the same terms, or beside the
// equation that gives it, is left out; a value only the compiler named is no subject. The faults say each.
func TestARefusalSaysNoFactTwice(t *testing.T) {
	const src = "export fn get(t ∈ Array(0..9), i ∈ 0..50) (Int) where len(t) == 10 && i <= 13 { if i <= 11 { t[i] } else { 0 } }\n"
	_, err := genGo(t, src)
	if err == nil || !strings.Contains(err.Error(), "i <= 11") || strings.Contains(err.Error(), "i <= 13") || strings.Contains(err.Error(), "i <= 50") || strings.Contains(err.Error(), "9 < len(t)") {
		t.Errorf("want the tightest bounds alone, got %v", err)
	}
	ir.PlantKnownImplied = true
	_, err = genGo(t, src)
	ir.PlantKnownImplied = false
	if err == nil || !strings.Contains(err.Error(), "i <= 13") {
		t.Errorf("with the implied facts said: want i <= 13, got %v", err)
	}
	// the count a host's call answered, which the program named r and the fact reaches by the compiler's `result#1` alone
	const win = `use windows/winuser
use windows/windef
use windows/fileapi
fn touch(w ∈ windef.HWND) {
    (b, r) = { var t := array { 0 : _ ∈ 0..63 }; n = winuser.GetWindowTextA(w, t); (t, n) }
    case { r >= 0 -> ignore(fileapi.DeleteFileA(b)); else -> () }
}
export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "x", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) { 'some(w) -> touch(w); 'none -> () }
}
`
	if _, err := genWin(t, win); err == nil || !strings.Contains(err.Error(), "which does not follow here") || strings.Contains(err.Error(), "#1`") {
		t.Errorf("want the refusal with no name of the compiler's, got %v", err)
	}
	ir.PlantKnownCompilersName = true
	_, err = genWin(t, win)
	ir.PlantKnownCompilersName = false
	if err == nil || !strings.Contains(err.Error(), "result#1") {
		t.Errorf("with the compiler's names said: want result#1, got %v", err)
	}
}

// A REFUSAL'S VALUES ARE OF WHAT IT SAYS (ir/known.go's falseAt, the book's finding 328): the model projected onto the goal's
// variables and the `known:` line's, the rest quantified away. A sort's run width inside the library (`w`), which neither line
// names, is not said beside `len(t)`; a claim owed inside a helper still says the program's `m`, which its message names.
// PlantFalseAtUnprojected says every named variable of the model, the library's `w = 2` among them.
func TestAFalseAtSaysOnlyWhatTheRefusalNames(t *testing.T) {
	const unsorted = "use sort\n\n" +
		"fn least(a ∈ Array(0..1000)) (r ∈ Int)\n" +
		"    where len(a) >= 1 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])\n" +
		"    ensure ∀ k ∈ 0..len(a)-1 : r <= a[k]\n" +
		"{\n    a[0]\n}\n\n" +
		"export fn lowest(t ∈ Array(0..1000)) (Int) where len(t) >= 1 {\n    least(sort.by(t, fn(u, v) { v - u }))\n}\n"
	const helper = "fn small(x ∈ Int) (Int) where x <= 10 {\n    x\n}\n\n" +
		"fn pick(k ∈ Int) (Int) {\n    j = k + 1\n    small(j)\n}\n\n" +
		"export fn main(m ∈ 0..20) (Int) {\n    pick(m)\n}\n"
	falseAt := func(src string) string {
		_, err := genGo(t, src)
		if err == nil {
			t.Fatalf("want a refusal of\n%s", src)
		}
		for _, l := range strings.Split(err.Error(), "\n") {
			if strings.HasPrefix(l, "  false at: ") {
				return strings.TrimPrefix(l, "  false at: ")
			}
		}
		return ""
	}
	if got := falseAt(unsorted); got != "len(t) = 2" {
		t.Errorf("the unsorted table's values: want len(t) = 2 alone, got %q", got)
	}
	if got := falseAt(helper); got != "m = 10" {
		t.Errorf("a helper's claim: want the program's m = 10, which its message names, got %q", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFalseAtUnprojected = true
	got := falseAt(unsorted)
	ir.PlantFalseAtUnprojected = false
	if !strings.Contains(got, "w = ") {
		t.Errorf("under PlantFalseAtUnprojected the library's w should be said, so the witness can fail, got %q", got)
	}
}

// A TABLE BY A RULE IS ITS GRAPH WHERE IT IS READ AT A RUN-TIME INDEX (eval.ruleGraph, jsongrammar-2026-12-17): a concatenation
// of constant tables by a rule, read at an unknown i, is one table of constants, one load; read as its rule, it was a search
// over the concatenation's structure. A rule whose value needs the run's values is still its rule. PlantRuleReadAsRule reads
// every rule as its rule.
func TestATableByARuleIsItsGraph(t *testing.T) {
	const src = "fn cat(a, b) { array { if k < len(a) { a[k] } else { b[k - len(a)] } : k ∈ 0..len(a) + len(b) - 1 } }\n" +
		"t = cat(cat(array { 5, 6 }, array { 7 }), array { 8, 9 })\n" +
		"export fn f(i ∈ 0..4) (Int) { t[i] }\n" +
		"export fn g(i ∈ 0..4, x ∈ 0..9) (Int) { array { k + x : k ∈ 0..4 }[i] }\n" +
		"export fn h(i ∈ 0..9) (Int) { array { k * k : k ∈ 0..9 }[i] }\n"
	code, err := genGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	fn := func(name string) string {
		i := strings.Index(code, "func "+name)
		if i < 0 {
			t.Fatalf("no %s in\n%s", name, code)
		}
		body := code[i:]
		if j := strings.Index(body[1:], "\nfunc "); j >= 0 {
			body = body[:j+1]
		}
		return body
	}
	if f := fn("GenF"); strings.Contains(f, "if (v0 <") || strings.Count(f, "[v0]") != 1 {
		t.Errorf("want the concatenation read as one table at i:\n%s", f)
	}
	if g := fn("GenG"); !strings.Contains(g, "+") {
		t.Errorf("a rule of the run's x is its rule, k + x at i:\n%s", g)
	}
	if h := fn("GenH"); strings.Contains(h, "[v0]") || !strings.Contains(h, "*") {
		t.Errorf("a rule of arithmetic alone is computed at i, i * i, as chapter 14's fused table:\n%s", h)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRuleReadAsRule = true
	code, err = genGo(t, src)
	eval.PlantRuleReadAsRule = false
	if err != nil || !strings.Contains(code, "if (v0 <") {
		t.Errorf("read as its rule, the concatenation should be a search on i, so the witness can fail: %v\n%s", err, code)
	}
	eval.PlantRuleGraphAlways = true
	code, err = genGo(t, src)
	eval.PlantRuleGraphAlways = false
	if h := code[strings.Index(code, "func GenH"):]; err != nil || !strings.Contains(h, "[v0]") {
		t.Errorf("with every rule a graph, the squares should be loaded, so the witness can fail: %v\n%s", err, h)
	}
}
