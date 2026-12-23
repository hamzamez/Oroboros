package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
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
	planted.Beside(t)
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
	planted.Beside(t)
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

// A TABLE OF A VARIANT'S CONSTANTS IS STATIC DATA (eval.staticInts, literal): a variant's value is its tag and a slot for each
// payload set, and a slot its tag does not select is ⊥, never read, so 0 in static data. Read at a run-time index, the table is the
// program's one copy; not static, it was made where it was read, at every round of a loop. PlantAbsentNotStatic keeps ⊥ out.
func TestATableOfAVariantsConstantsIsStatic(t *testing.T) {
	planted.Beside(t)
	const src = "set Op(B, R) = 'byte(B) ∪ 'call(R) ∪ 'ret\n" +
		"prog = array { 'call(1), 'byte(97), 'ret, 'byte(98) }\n" +
		"export fn f(n ∈ 0..100) (Int) {\n" +
		"    loop i = 0, s = 0 {\n" +
		"        i >= n -> s\n" +
		"        else -> case prog[i % 4] { 'byte(c) -> again(i + 1, s + c); 'call(r) -> again(i + 1, s + r); 'ret -> again(i + 1, s) }\n" +
		"    }\n" +
		"}\n"
	code, err := genGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	body := code[strings.Index(code, "func GenF"):]
	if strings.Contains(body, ":= []") || !strings.Contains(code, "\nvar ") {
		t.Errorf("want the variant's table static data, read where it is read:\n%s", code)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAbsentNotStatic = true
	code, err = genGo(t, src)
	eval.PlantAbsentNotStatic = false
	if err != nil || !strings.Contains(code[strings.Index(code, "func GenF"):], ":= []") {
		t.Errorf("with ⊥ kept out of static data the table should be made where it is read, so the witness can fail: %v\n%s", err, code)
	}
}

// A PAYLOAD'S SET IS THE VARIANT'S PARAMETER (ADR 0247, core.liftPayloads): `set I = 'byte(0..255) ∪ 'call(0..5)` is the reader's
// generic variant applied at those sets, its claim tag by tag (ADR 0228), so a `case` arm knows `r ∈ 0..5` and a value claimed in I
// owes it; a separation in a constructor is the same; and a message names the set as the program did. Refused, saying the form that
// works: a pub one, and one with parameters of its own. The faults: the shorthand refused as before; the reader's instance shown.
func TestAPayloadsSetIsTheVariantsParameter(t *testing.T) {
	planted.Beside(t)
	const ok = "set I = 'byte(0..255) ∪ 'choice(-9..9) ∪ 'commit(-9..9) ∪ 'call(0..5) ∪ 'ret\n" +
		"starts = array { 2, 58, 82, 110, 134, 150 }\n" +
		"fn step(x ∈ I) (Int) { case x { 'byte(c) -> c; 'choice(d) -> d; 'commit(d) -> 0 - d; 'call(r) -> starts[r]; 'ret -> 0 } }\n" +
		"export fn f(n ∈ 0..5) (Int) { step('call(n)) + step('byte(n * 40)) + step('commit(n)) }\n"
	if _, err := genGo(t, ok); err != nil {
		t.Errorf("each tag's payload in its set: want it compiled, the index starts[r] proven, got %v", err)
	}
	bad := strings.Replace(ok, "f(n ∈ 0..5)", "f(n ∈ 0..9)", 1)
	if _, err := genGo(t, bad); err == nil || !strings.Contains(err.Error(), "is in 0..5") {
		t.Errorf("'call(9) claimed in I: want its payload's set owed, got %v", err)
	}
	const sep = "set V = set { v ∈ 0..9 : v != 5 }\nset W = 'some_(V) ∪ 'no\n" +
		"fn g(x ∈ W) (Int) { case x { 'some_(v) -> 100 / (v - 5); 'no -> 0 } }\n" +
		"export fn f(n ∈ 0..9) (Int) { g('some_(n)) }\n"
	_, err := genGo(t, sep)
	if err == nil || !strings.Contains(err.Error(), "x ∈ W, which does not follow") {
		t.Errorf("a separation payload: want 5 refused, named by the program's set W, got %v", err)
	}
	if _, err := genGo(t, strings.Replace(sep, "n ∈ 0..9", "n ∈ V", 1)); err != nil {
		t.Errorf("a separation payload given its set: want it compiled, got %v", err)
	}
	if _, err := genGo(t, "pub set P = 'a(0..9) ∪ 'b\nexport fn f() (Int) { 1 }\n"); err == nil || !strings.Contains(err.Error(), "pub set R(T)") {
		t.Errorf("a pub variant with a payload's set: want the parameter form said, got %v", err)
	}
	if _, err := genGo(t, "set Q(T) = 'a(T) ∪ 'b(0..9)\nexport fn f() (Int) { 1 }\n"); err == nil || !strings.Contains(err.Error(), "parameters of its own") {
		t.Errorf("a variant with parameters and a payload's set: want the refusal saying so, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantPayloadSetRefused = true
	_, err = genGo(t, ok)
	core.PlantPayloadSetRefused = false
	if err == nil {
		t.Error("with the shorthand refused, a payload's range should be refused, so the witness can fail")
	}
	core.PlantShorthandShownApplied = true
	_, err = genGo(t, sep)
	core.PlantShorthandShownApplied = false
	if err == nil || !strings.Contains(err.Error(), "#sets") {
		t.Errorf("with the reader's instance shown, the message should name W#sets, so the witness can fail: %v", err)
	}
}

// A KNOWN INDEX IS DECIDED NOW (eval.inDomain): at a known index into a table of known length, 0 <= k < n is evaluated, and true it
// owes the prover nothing; false, it is owed and refused as before. PlantKnownIndexOwed owes every one.
func TestAKnownIndexIsDecidedNow(t *testing.T) {
	const src = "t = array { 3, 1, 4, 1, 5, 9, 2, 6 }\nexport fn f(n ∈ 0..7) (Int) { t[2] + t[n] }\n"
	claims := func() int {
		before := ir.ProveTotal.Claims
		if _, err := genGo(t, src); err != nil {
			t.Fatal(err)
		}
		return ir.ProveTotal.Claims - before
	}
	now := claims()
	if _, err := genGo(t, "t = array { 3, 1, 4 }\nexport fn f() (Int) { t[5] }\n"); err == nil || !strings.Contains(err.Error(), "an indexing") {
		t.Errorf("a known index past the table: want it refused as an indexing, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKnownIndexOwed = true
	owed := claims()
	eval.PlantKnownIndexOwed = false
	if owed <= now {
		t.Errorf("with a known index owed, the prover should be asked more (%d against %d), so the witness can fail", owed, now)
	}
}
