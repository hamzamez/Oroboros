package emit

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// THE LANGUAGE OWNS INTEGER ARITHMETIC, on exactly `=`'s argument.
//
// Until this, `=` was the ONLY integer operator the language had: `(+ 1 2)` was
// "not bound", every gauntlet program lived in `examples/native/` writing
// `go.+` or `x64.add`, and the differential harness carried a macro table
// expanding `@add` into four spellings. Every portability claim in the
// repository was really a claim about `go.+`.
//
// integers.md asked the eleven questions on all four hosts and found them to
// AGREE on everything inside ADR 0012's window, which is what makes these
// promotable: division truncates toward zero, the remainder takes the
// dividend's sign, and `(a/b)*b + a%b == a`.
func TestEveryTargetProvidesTheLanguageOperators(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"../targets/go", "../targets/js", "../targets/java", "../targets/windows"} {
		tg, err := LoadTarget(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range []string{"+", "-", "*", "/", "%", "<", "<=", ">", ">=", "="} {
			p, ok := tg.Prims.Get(op)
			if !ok {
				t.Errorf("%s does not provide %q; a target may not decline a language "+
					"construct, and the compiler is what finds the implementation", dir, op)
				continue
			}
			if len(p.Args) != 2 {
				t.Errorf("%s: %q has %d argument(s), want 2", dir, op, len(p.Args))
			}
			// A TARGET THAT STATES ITS REALIZATIONS (ADR 0088) may realize an
			// operator by a term over its host's operations (ADR 0089), which
			// has no template: what it owes is the statement.
			if tg.States() {
				if _, stated := tg.Realized[op]; !stated {
					t.Errorf("%s: %q is not stated by a `realize`", dir, op)
				}
				continue
			}
			if p.Form == "" {
				t.Errorf("%s: %q has no emission template", dir, op)
			}
		}
	}
}

// A COMPARISON YIELDS A BOOLEAN AND ARITHMETIC DOES NOT, and the search has to
// enforce it — otherwise a host that spells something `<` for another purpose
// could be picked, or `+` could resolve to a predicate.
func TestTheOperatorSearchRespectsTheResultKind(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"../targets/go", "../targets/java", "../targets/windows"} {
		tg, err := LoadTarget(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range []string{"<", "<=", ">", ">=", "="} {
			if got := tg.Prims.At(op).Result; got != "bool" {
				t.Errorf("%s: %q returns %q, want bool", dir, op, got)
			}
		}
		for _, op := range []string{"+", "-", "*", "/", "%"} {
			if got := tg.Prims.At(op).Result; got == "bool" {
				t.Errorf("%s: %q returns bool", dir, op)
			}
		}
	}
}

// GO'S FLOAT ADDITION MUST NEVER BE PICKED FOR `+`. Go declares `+` for
// integers and `f+` for floats; the search compares the whole unqualified name,
// so `f+` cannot match `+`.
func TestFloatArithmeticIsNotPromoted(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	// The TEMPLATES are identical — `%s + %s` for both — so the emission cannot
	// tell them apart, and neither can a test that compares it. What separates
	// them is the result type, which is exactly what the host declared.
	if got := tg.Prims.At("+").Result; got != "int" {
		t.Errorf("`+` on Go returns %q, want int — Go's float addition is `f+` "+
			"and must not be picked, which the search gets right by comparing "+
			"the whole unqualified name", got)
	}
	if got := tg.Prims.At("go.f+").Result; got != "go.float64" {
		t.Fatalf("go.f+ returns %q, so this test is no longer discriminating", got)
	}
}

// JAVASCRIPT'S `/` IS FLOAT DIVISION — `7 / 2` is 3.5 — where the other three
// divide integers and truncate toward zero. So the language's `/` must resolve
// to that host's declared integer division instead, which is the parasite model
// doing its job: the host that lacks the operation says how to get it, in its
// own file, and no other target learns that JavaScript is different.
//
// This is the one place the promotion is not just a rename, and without it the
// same source printed 7003 on three targets and 7003.5 on the fourth.
func TestJavaScriptDivisionIsIntegerDivision(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/js")
	if err != nil {
		t.Fatal(err)
	}
	// Asserted as PROPERTIES rather than one exact string, because the template
	// has already had to grow once — for negative zero — and a test that pins
	// the spelling fails on every future fix rather than on a regression.
	for _, op := range []string{"/", "%"} {
		got := tg.Prims.At(op).Form
		if got == "%s / %s" {
			t.Errorf("the language's %q resolved to JavaScript's FLOAT division; "+
				"7 / 2 is 3.5 there and 3 everywhere else", op)
		}
		if strings.Contains(got, "| 0") || strings.Contains(got, "|0") {
			t.Errorf("%q on JavaScript uses `| 0`, which coerces to int32 and "+
				"wraps every value past 2^31 — well inside the window: %s", op, got)
		}
		// NEGATIVE ZERO: `Math.trunc(-1/2)` and `-2 % 2` are both `-0` on V8 and
		// `0` on the other three. It compares equal, `String(-0)` is "0", and
		// every arithmetic operation normalises it — so it hides everywhere
		// except a raw print, where `console.log` shows `-0`. `+ 0` maps it to
		// `0` and is the identity on every other value.
		if !strings.Contains(got, "+ 0") {
			t.Errorf("%q on JavaScript does not normalise negative zero: %s\n"+
				"the same program printed 0 on three targets and -0 on one", op, got)
		}
	}
	if got := tg.Prims.At("/").Form; !strings.Contains(got, "Math.trunc") {
		t.Errorf("`/` on JavaScript is %q, want a truncating division", got)
	}
}

// THE BOOLEAN OPERATIONS ARE THE LANGUAGE'S ON EVERY TARGET (ADR 0082), which
// reversed this test's predecessor, TestBitwiseIsNotPromoted. Its measurement
// stands: JavaScript's `&` coerces to int32, so `(2^32) & -1` is 0 on V8. What
// changed is the reading: that `&` is π₃₂ˢ of the and, a lowering, not the and.
// So JavaScript's language `&` must NOT be its own `&` unqualified: it is
// realized per result window, each realization's declared result set the
// window where it computes the and, and the IR picks by the proven result.
func TestTheBitOperationsAreTheLanguagesOnEveryTarget(t *testing.T) {
	t.Parallel()
	ops := []string{"&", "|", "⊕", "~", "<<", ">>", "mod"}
	for _, dir := range []string{"go", "java", "js", "windows"} {
		tg, err := LoadTarget("../targets/" + dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range ops {
			p, ok := tg.Prims.Get(op)
			if !ok {
				t.Errorf("%s: the language's %q is not realized", dir, op)
				continue
			}
			if p.Result != "int" {
				t.Errorf("%s: %q's result is %q; a language operation's is the language's, int", dir, op, p.Result)
			}
		}
	}
	js, _ := LoadTarget("../targets/js")
	// the S₃₂ and U₃₂ windows, where V8's operator is the and, and the whole
	// word, where only the split is (integers.md §0b, pairsel-2026-11-21)
	windows := map[string][2]int64{"": {-1 << 31, 1<<31 - 1}, "-u32": {0, 1<<32 - 1}, "-s53": {-(1<<53 - 1), 1<<53 - 1}}
	for _, op := range []string{"&", "|", "⊕"} {
		rs, _, _ := js.RealizedNames(op)
		if len(rs) != 3 {
			t.Errorf("js: %q has realizations %v, want the whole word's, the S₃₂ and the U₃₂", op, rs)
			continue
		}
		// THE FIRST HOLDS ON THE WHOLE WORD (ADR 0088 item 4), the later ones in
		// their windows (ADR 0225)
		for i, name := range rs {
			w := windows[name[len(rs[1]):]]
			if whole := windows["-s53"]; (i == 0) != (w == whole) {
				t.Errorf("js: %q's realization %d is %s, and the first alone holds on the whole word", op, i+1, name)
			}
			lo, hi, ok := core.IntRange(js.Prims.At(name).Result)
			// A REALIZATION DECLARED OVER THE WHOLE WORD would let the IR pick it
			// for a 40-bit and, and V8 would truncate it: the planted fault this
			// check refuses is `and` declared `(Int)`.
			if !ok || lo < w[0] || hi > w[1] {
				t.Errorf("js: %s declares its result %q, outside the window %v where V8's operator is the and", name, js.Prims.At(name).Result, w)
			}
			// PAST THE 32-BIT WINDOWS ONLY THE SPLIT IS THE AND: a realization
			// there that is V8's bare operator truncates a 40-bit and
			if hi > 1<<32-1 && !strings.Contains(js.Prims.At(name).Form, "4294967296") {
				t.Errorf("js: %s declares its result %q past 32 bits, and its form %q is not the split", name, js.Prims.At(name).Result, js.Prims.At(name).Form)
			}
		}
	}
	if f := js.Prims.At("<<").Form; !strings.Contains(f, "2 **") {
		t.Errorf("js: the language's `<<` is %q; JavaScript's own `<<` is int32, a·2ᵏ is the product", f)
	}
	java, _ := LoadTarget("../targets/java")
	if f := java.Prims.At(">>").Form; !strings.Contains(f, "Math.min") {
		t.Errorf("java: the language's `>>` is %q; Java masks the count by 63, and ⌊a/2⁶⁴⌋ is a's sign", f)
	}
}

// A LANGUAGE OPERATOR'S RESULT IS THE LANGUAGE'S, NOT THE HOST'S — and this is
// the test for a soundness hole, not for tidiness.
//
// `targets/js` declares everything `any` on purpose: JavaScript has one number
// type and untyped containers, so one declaration serves every element type.
// `addCore` copies the host's primitive when it promotes `+` to the language,
// and it used to copy the RESULT TYPE too — so the language's `+` returned
// `any` on that host.
//
// `emit/interval.go`'s transfer function ignores any operation whose result is
// not `int`. So the analysis counted ZERO integer operations on JavaScript, and
// `emit.Unbounded` returns success when there is nothing to prove:
//
//	fib without a declaration    go REFUSED   java REFUSED   windows REFUSED
//	                             js  compiled
//
// ADR 0019's bounded-by-default was enforced on three targets and VACUOUS on
// the fourth — and the fourth is the one whose failure mode is silent precision
// loss, which is the case the ADR's own headline example is about: fib(100)
// wraps on Go and the JVM and comes back 354224848179262000000 on V8. The
// refusal fired everywhere except where it mattered most.
//
// It is sound to say `int` because these names are the LANGUAGE's: their
// arguments are already declared `(int int)`, and integers.md measured all four
// hosts agreeing on their meaning inside the window. Only the result had been
// left to whatever the host happened to say.
func TestTheLanguagesArithmeticIsTypedByTheLanguage(t *testing.T) {
	t.Parallel()
	for _, dir := range []string{"../targets/go", "../targets/js", "../targets/java", "../targets/windows"} {
		tg, err := LoadTarget(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range []string{"+", "-", "*", "/", "%"} {
			if got := tg.Prims.At(op).Result; got != "int" {
				t.Errorf("%s: the language's %q returns %q, not int — the interval "+
					"analysis skips it, so bounded-by-default is vacuous on this "+
					"target", dir, op, got)
			}
		}
	}
}
