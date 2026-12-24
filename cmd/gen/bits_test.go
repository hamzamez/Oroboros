package gen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const openAssert = "an `assert` "

func bitsAt(set, claim string) string {
	return "export fn f(x ∈ " + set + ", y ∈ " + set + ") (r ∈ Int) {\n    assert " + claim + "\n    7\n}\n"
}

// A BIT OPERATION IS ITS DIGITS', one at a time: the quotient and the remainder by a power of two of x ⊕ y are those of x and of y, by the same operation, and at one digit it is its table of truth; and it is a function of its operands. By the floor on ℤ, by the truncation where
// both are natural, and of a negative number not.
func TestABitOperationIsOfItsDigits(t *testing.T) {
	planted.Beside(t)
	const n = "0..2^32"
	same := "export fn f(t ∈ Array(0..99), p ∈ 0..99, i ∈ 0..9, j ∈ 0..9) (r ∈ Int) where len(t) >= 10 && i == j {\n    assert t[i] ⊕ p == p ⊕ t[j]\n    7\n}\n"
	verdicts(t, []struct{ what, src, why string }{
		{"the rest of ⊕", bitsAt(n, "(x ⊕ y) / 2 == (x / 2) ⊕ (y / 2)"), ""},
		{"the rest of &", bitsAt(n, "(x & y) / 2 == (x / 2) & (y / 2)"), ""},
		{"the rest of |, by a byte", bitsAt(n, "(x | y) / 256 == (x / 256) | (y / 256)"), ""},
		{"by a shift, of any integer", bitsAt("-99..99", "(x ⊕ y) >> 4 == (x >> 4) ⊕ (y >> 4)"), ""},
		{"the digit of ⊕", bitsAt(n, "(x ⊕ y) % 2 == (if x % 2 == y % 2 { 0 } else { 1 })"), ""},
		{"the digit of |", bitsAt(n, "(x | y) % 2 == (if x % 2 + y % 2 == 0 { 0 } else { 1 })"), ""},
		{"the digit of &", bitsAt(n, "(x & y) % 2 == (if x % 2 + y % 2 == 2 { 1 } else { 0 })"), ""},
		{"a constant's", bitsAt(n, "(x ⊕ 1) / 2 == x / 2"), ""},
		{"of equal operands", same, ""},

		{"another operation's", bitsAt(n, "(x | y) / 2 == (x / 2) ⊕ (y / 2)"), openAssert},
		{"another digit", bitsAt(n, "(x ⊕ y) % 2 == (if x % 2 == y % 2 { 1 } else { 0 })"), openAssert},
		{"by no power of two", bitsAt(n, "(x ⊕ y) / 3 == (x / 3) ⊕ (y / 3)"), openAssert},
		{"truncated, of a negative one", bitsAt("-99..99", "(x ⊕ y) / 2 == (x / 2) ⊕ (y / 2)"), openAssert},
		{"of other operands", strings.Replace(same, "i == j", "i <= j", 1), openAssert},
	})
	if !planted.Due(t) {
		return
	}
	digit := bitsAt(n, "(x ⊕ y) % 2 == (if x % 2 == y % 2 { 0 } else { 1 })")
	if !refusedWith(t, &ir.PlantBitsOneNumber, digit) {
		t.Error("with nothing said of its digits, a bit operation's last should be any")
	}
	if !refusedWith(t, &ir.PlantXorQuantified, digit) {
		t.Error("with ⊕ read as a quantifier's variable, its remainder should be an unknown")
	}
	if !refusedWith(t, &ir.PlantBitsIncongruent, same) {
		t.Error("with a bit operation no function of its operands, equal ones should give two values")
	}
}

// A HOST'S PROMISE MAY BE OF A LIBRARY'S FUNCTION, OnesCount64's of hamming's weight: a program that speaks of the weight knows it of the count, bound or in the claim itself, and one that does not compiles as it did. The promise is of the function's own sets, and past them nothing is known.
func TestAHostsPromiseIsOfALibrarysFunction(t *testing.T) {
	planted.Beside(t)
	const head = "use hamming\nuse go/math/bits\n"
	bound := head + "export fn f(x ∈ 0..2^32) (r ∈ Int) {\n    n = bits.OnesCount64(x)\n    assert n == hamming.weight(64, x)\n    n\n}\n"
	inClaim := head + "export fn f(x ∈ 0..2^32) (r ∈ Int) {\n    assert bits.OnesCount64(x) == hamming.weight(64, x)\n    7\n}\n"
	past := head + "export fn f(x ∈ -5..5) (r ∈ Int) {\n    assert bits.OnesCount64(x) == hamming.weight(64, x)\n    7\n}\n"
	each := head + "export fn f(t ∈ Array(0..99), k ∈ 0..9) (r ∈ Int) where len(t) >= 10 {\n    assert ∀ i ∈ 0..9 : bits.OnesCount64(t[i]) == hamming.weight(64, t[i])\n    7\n}\n"
	verdicts(t, []struct{ what, src, why string }{
		{"of a value", bound, ""},
		{"in a claim", inClaim, ""},
		{"of each", each, ""},
		{"where nothing speaks of it", "use go/math/bits\nexport fn f(x ∈ 0..2^32) (r ∈ 0..64) { bits.OnesCount64(x) }\n", ""},
		{"past the function's sets", past, openAssert},
		{"another number", strings.Replace(bound, "n == hamming.weight(64, x)", "n == hamming.weight(64, x) + 1", 1), openAssert},
	})
	if !planted.Due(t) {
		return
	}
	eval.PlantClaimCallsUnrun = true // a claim's call is run in a proof apart too, where the promise is the host's `ensure` (eval/element.go), so that is off beside it
	unsaid := refusedWith(t, &eval.PlantHostLawUnsaid, inClaim)
	eval.PlantClaimCallsUnrun = false
	if !unsaid {
		t.Error("with a promise not said in a claim, the function there should be any of its set")
	}
	emit.PlantLibraryNameAsWritten = true
	_, err := genGo(t, bound)
	emit.PlantLibraryNameAsWritten = false
	if err == nil {
		t.Error("with a library's name as its module's import spells it, the promise should be of a name nothing else says")
	}
	loads := func() bool {
		tg, err := emit.LoadTargetLayers("go", []string{"../../targets"}, []string{"../../lib"})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range tg.Defs["go/math/bits"] {
			if f.Kind == "use" && f.Name == "hamming" {
				return true
			}
		}
		return false
	}
	if loads() {
		t.Error("a program that uses math/bits loads the library its promise is of, and says nothing of it")
	}
	emit.PlantPromiseLoadsItsLibrary = true
	if !loads() {
		t.Error("with the import kept, the module should have it: this asks nothing")
	}
	emit.PlantPromiseLoadsItsLibrary = false
	ir.PlantLawPastItsSets = true
	_, err = genGo(t, past)
	ir.PlantLawPastItsSets = false
	if err != nil {
		t.Errorf("with a promise taken past its sets, one past them should be believed: %v", err)
	}
}

// Each library's function a declaration promises something of is one the library has: a name it has not would be a promise lost without a word.
func TestADeclarationsLibraryNamesAreTheLibrarys(t *testing.T) {
	t.Parallel()
	met := 0
	for _, target := range []string{"go", "browser", "java", "windows"} {
		tg, err := emit.LoadTargetLayers(target, []string{"../../targets"}, []string{"../../lib"})
		if err != nil {
			t.Fatal(err)
		}
		for n, p := range tg.Prims.All() {
			for _, c := range []*core.Term{p.Where, p.Ensures} {
				eachName(c, func(name string) {
					i := strings.LastIndex(name, ".")
					if i <= 0 {
						return
					}
					src, err := os.ReadFile(filepath.Join("../../lib", filepath.FromSlash(name[:i])+".oro"))
					if err != nil { // no library's: the target's own
						return
					}
					met++
					says := `pub fn ` + regexp.QuoteMeta(name[i+1:]) + `\(`
					if strings.HasPrefix(name[i+1:], "'") { // a constructor of a set of the library's
						says = `(?m)^\s*pub set [^\n]*` + regexp.QuoteMeta(name[i+1:]) + `\b`
					}
					if !regexp.MustCompile(says).Match(src) {
						t.Errorf("%s: %s promises something of %s, which lib/%s.oro does not have", target, n, name, name[:i])
					}
				})
			}
		}
	}
	if met == 0 {
		t.Error("no declaration names a library's function: this test reads nothing")
	}
}

func eachName(t *core.Term, f func(string)) {
	if t == nil {
		return
	}
	if t.Kind == core.KName {
		f(t.Name)
	}
	for _, k := range t.Kids {
		eachName(k, f)
	}
}

// A FUNCTION WHOSE PROOF USES A LEMMA IS STILL A FUNCTION, and may be what a comparator compares by.
func TestAComparatorsFunctionMayUseALemma(t *testing.T) {
	src := "use sort\nfn half(n ∈ Nat) (Int) { if n <= 1 { 0 } else { half(n - 2) + 1 } }\nfn halves(n ∈ Nat) () ensure 2 * half(n) <= n && n <= 2 * half(n) + 1 { if n > 1 { assert halves(n - 2) } }\n" +
		"fn of(n ∈ 0..99) (r ∈ 0..49) ensure 2 * r <= n && n <= 2 * r + 1 {\n    assert halves(n)\n    n / 2\n}\n" +
		"export fn f(t ∈ Array(0..99)) (r ∈ 0..99) where len(t) > 0 {\n    s = sort.by(t, fn(x, y) { of(x) - of(y) })\n    s[0]\n}\n"
	verdicts(t, []struct{ what, src, why string }{{"by half", src, ""}})
	if planted.Due(t) && !refusedWith(t, &eval.PlantLemmaImpure, src) {
		t.Error("with a lemma read as a value of the function that uses it, the comparator should be refused")
	}
}

// A DEFINITION IN A CLAIM KEEPS ITS PROMISE, a theorem of it: where its body applies a host's function there is nothing else to know of its value. One whose promise is not proven once, for every argument of its sets, brings none; and past its sets nothing is known.
func TestADefinitionInAClaimKeepsItsPromise(t *testing.T) {
	planted.Beside(t)
	const head = "use hamming\nuse go/math/bits as word\nset Print = 0..2^63-1\n" +
		"fn far(x ∈ Print, y ∈ Print) (r ∈ 0..64) ensure r == hamming.apart(64, x, y) {\n    assert hamming.differ(64, x, y)\n    word.OnesCount64(x ⊕ y)\n}\n"
	of := func(claim string) string {
		return head + "export fn f(t ∈ Array(0..2^63-1), p ∈ 0..2^63-1, z ∈ -5..5) (r ∈ Int) where len(t) > 0 {\n    " + claim + "\n    7\n}\n"
	}
	one := of("assert far(p, t[0]) == hamming.apart(64, p, t[0])")
	// under -checked, a claim not proven is each call's, and run there: it says nothing of a call that is not made
	openly := "use go/math/bits as word\nfn few(x ∈ 0..2^32, k ∈ 0..100) (r ∈ Int) ensure r <= k { word.OnesCount64(x) }\nexport fn f(x ∈ 0..2^32) (r ∈ Int) {\n    n = few(x, 70)\n    assert CLAIM\n    n\n}\n"
	// what a body claims is each call's to owe, and a claim makes no call: the promise stands on it only where it is proven
	const counts = "use go/math/bits as word\nfn g(n ∈ 0..9) (r ∈ Int) ensure r REL { c = word.OnesCount64(n)\n assert c REL\n c }\n"
	const through = "fn h(n ∈ 0..9) (r ∈ Int) ensure r REL { g(n) }\n"
	const asks = "export fn f(k ∈ 0..3) (Int) { assert OF(k) REL\n k }\n"
	said := func(text, of, rel string) string {
		return strings.NewReplacer("REL", rel, "OF", of).Replace(text + asks)
	}
	onItsWord := said(counts, "g", "== 5")
	verdicts(t, []struct{ what, src, why string }{
		{"its body's claim proven", said(counts, "g", ">= 0"), ""},
		{"its body's claim not proven", onItsWord, openAssert},
		{"one it calls has a claim not proven", said(counts+through, "h", "== 5"), openAssert},
		{"of one", one, ""},
		{"of each", of("assert ∀ q ∈ 0..len(t) - 1 : far(p, t[q]) == hamming.apart(64, p, t[q])"), ""},
		{"the value the program computed", of("d = far(p, t[0])\n    assert d == far(p, t[0])"), ""},
		{"its body still", of("assert far(p, t[0]) == word.OnesCount64(p ⊕ t[0])"), ""},

		{"another number", of("assert far(p, t[0]) == hamming.apart(64, p, t[0]) + 1"), openAssert},
		{"past its sets", of("assert far(p, z) == hamming.apart(64, p, z)"), openAssert},
	})
	checked := func() error { // whether the claim is taken as proven: open, it would be run, and of a host's function it is not
		dir := t.TempDir()
		src := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(src, []byte(strings.Replace(openly, "CLAIM", "few(x, 3) <= 3", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", src, "go", filepath.Join(dir, "p.go"), "", "../../lib", true, "")
	}
	// refused where the call is run for the claim, by its own promise
	if err := checked(); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`, r <= k") {
		t.Errorf("a promise not proven, of a call that is not made: want it refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	if !refusedWith(t, &eval.PlantDefinitionLawUnsaid, one) {
		t.Error("with a definition unfolded and its promise left, the claim should not follow")
	}
	// the claim's call run in a proof apart owes what its body claims, a second guard, off beside each
	eval.PlantPromiseOnItsBodysWord, eval.PlantClaimCallsUnrun = true, true
	err := logicGen(t, onItsWord)
	eval.PlantPromiseOnItsBodysWord = false
	if err != nil {
		t.Errorf("with a promise taken on its body's own word, the false claim should follow: %v", err)
	}
	eval.PlantOpenDefinitionLaw = true
	err = checked()
	eval.PlantOpenDefinitionLaw, eval.PlantClaimCallsUnrun = false, false
	if err != nil {
		t.Errorf("with a promise believed that is not proven, the claim should follow from it: %v", err)
	}
}
