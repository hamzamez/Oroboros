package eval_test

import (
	"fmt"
	"math/big"
	"math/rand"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A THEORY'S INSTANCE IS ITS MODULE'S ENTRY POINT (step 5(e2)): the double word's operations staged by the evaluator, at both
// of the theory's widths (Go's digit of 64 bits, the browser's of 32), each run over ℤ on its digits by the claims' runner and
// compared with ℤ/B², and with the same instance staged by the old reducer and lowered. The runner reads IR_A, before fusion
// makes `mod B` a residue map, so what is compared is the staging's meaning, which every later pass shares.
// PlantTheoryByReducer is no fault of a meaning, so this test's fault is the theory's own: PlantDoubleNoCarry drops the sum's
// carry, and the run sees it.
func TestATheoryInstanceIsStagedByTheEvaluator(t *testing.T) {
	if ir.StageEntry == nil {
		t.Fatal("the evaluator did not register its staging of a theory's instance (ir.StageEntry)")
	}
	type op struct {
		fn   string
		n    int // operands, each two digits
		want func(a, b *big.Int, k uint, W *big.Int) (*big.Int, bool, bool)
	}
	mod := func(x, W *big.Int) *big.Int { return new(big.Int).Mod(x, W) }
	signed := func(x, W *big.Int) *big.Int {
		if x.Cmp(new(big.Int).Rsh(W, 1)) >= 0 {
			return new(big.Int).Sub(x, W)
		}
		return x
	}
	ops := []op{
		{"add", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return mod(new(big.Int).Add(a, b), W), false, false
		}},
		{"sub", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return mod(new(big.Int).Sub(a, b), W), false, false
		}},
		{"mul", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return mod(new(big.Int).Mul(a, b), W), false, false
		}},
		{"neg", 1, func(a, _ *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return mod(new(big.Int).Neg(a), W), false, false
		}},
		{"eand", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return new(big.Int).And(a, b), false, false
		}},
		{"eor", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return new(big.Int).Or(a, b), false, false
		}},
		{"exor", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return new(big.Int).Xor(a, b), false, false
		}},
		{"enot", 1, func(a, _ *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return new(big.Int).Xor(a, new(big.Int).Sub(W, big.NewInt(1))), false, false
		}},
		{"ltu", 2, func(a, b *big.Int, _ uint, _ *big.Int) (*big.Int, bool, bool) { return nil, a.Cmp(b) < 0, true }},
		{"leu", 2, func(a, b *big.Int, _ uint, _ *big.Int) (*big.Int, bool, bool) { return nil, a.Cmp(b) <= 0, true }},
		{"eq", 2, func(a, b *big.Int, _ uint, _ *big.Int) (*big.Int, bool, bool) { return nil, a.Cmp(b) == 0, true }},
		{"ne", 2, func(a, b *big.Int, _ uint, _ *big.Int) (*big.Int, bool, bool) { return nil, a.Cmp(b) != 0, true }},
		{"lts", 2, func(a, b *big.Int, _ uint, W *big.Int) (*big.Int, bool, bool) {
			return nil, signed(a, W).Cmp(signed(b, W)) < 0, true
		}},
		{"eshl", 1, func(a, _ *big.Int, k uint, W *big.Int) (*big.Int, bool, bool) {
			return mod(new(big.Int).Lsh(a, k), W), false, false
		}},
		{"eshru", 1, func(a, _ *big.Int, k uint, W *big.Int) (*big.Int, bool, bool) {
			return new(big.Int).Rsh(a, k), false, false
		}},
		{"erem", 1, func(a, _ *big.Int, k uint, W *big.Int) (*big.Int, bool, bool) {
			return mod(a, new(big.Int).Lsh(big.NewInt(1), k)), false, false
		}},
	}
	load := func(target string) *emit.Target {
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	// staged is fn's instance at IR_A: by the evaluator, or by the old reducer and lowered
	staged := func(tg *emit.Target, fn string, byEval bool) *ir.Func {
		t.Helper()
		if byEval {
			r, term, sig, err := emit.DoubleEntry(tg, fn)
			if err != nil {
				t.Fatalf("%s: %v", fn, err)
			}
			r.Defs["#instance"], r.Sigs["#instance"] = term, sig
			f, err := ir.StageEntry(tg, r, "#instance", "dbl."+fn)
			if err != nil {
				t.Fatalf("%s by the evaluator: %v", fn, err)
			}
			return f
		}
		inst, err := emit.DoubleFunc(tg, fn)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		f, err := ir.Lower(tg, "dbl."+fn, inst.Sig, inst.Term, ir.Options{Decided: true})
		if err != nil {
			t.Fatalf("%s by the reducer: %v", fn, err)
		}
		return f
	}
	run := func(tg *emit.Target, f *ir.Func, args []*big.Int) (out []any, end string) {
		e := renv{}
		for i, p := range f.Params {
			e[p] = args[i]
		}
		x := &runner{f: f, tg: tg, rnd: rand.New(rand.NewSource(1))}
		defer func() {
			switch p := recover().(type) {
			case nil:
			case stuck:
				end = p.why
			case falseClaim:
				end = p.what
			default:
				end = fmt.Sprint("the model: ", p)
			}
		}()
		_, out = x.region(f.Body, e)
		return out, ""
	}
	check := func(target string, plant bool) (wrong int) {
		tg := load(target)
		w := uint(emit.DigitWidth(tg))
		B := new(big.Int).Lsh(big.NewInt(1), w)
		W := new(big.Int).Mul(B, B)
		rnd := rand.New(rand.NewSource(int64(w)))
		vals := []*big.Int{big.NewInt(0), big.NewInt(1), new(big.Int).Sub(B, big.NewInt(1)), new(big.Int).Set(B),
			new(big.Int).Sub(new(big.Int).Rsh(W, 1), big.NewInt(1)), new(big.Int).Rsh(W, 1), new(big.Int).Sub(W, big.NewInt(1))}
		for i := 0; i < 12; i++ {
			vals = append(vals, new(big.Int).Rand(rnd, W))
		}
		digits := func(x *big.Int) []*big.Int {
			h, l := new(big.Int).QuoRem(x, B, new(big.Int))
			return []*big.Int{h, l}
		}
		for _, o := range ops {
			ks := []uint{0}
			if o.fn == "eshl" || o.fn == "eshru" || o.fn == "erem" {
				ks = []uint{1, w - 1, w, w + 1, 2*w - 1}
			}
			for _, k := range ks {
				fn := o.fn
				if k > 0 {
					fn = fmt.Sprintf("%s~%d", o.fn, k)
				}
				fe, fr := staged(tg, fn, true), staged(tg, fn, false)
				bs := vals
				if o.n == 1 {
					bs = vals[:1]
				}
				for _, a := range vals {
					for _, b := range bs {
						args := digits(a)
						if o.n == 2 {
							args = append(args, digits(b)...)
						}
						wantN, wantB, isBool := o.want(a, b, k, W)
						ge, ende := run(tg, fe, args)
						gr, endr := run(tg, fr, args)
						if ende != "" || endr != "" {
							t.Fatalf("%s on %s (%v): the run stopped: evaluator %q, reducer %q", fn, target, args, ende, endr)
						}
						show := func(g []any) string { return fmt.Sprint(g) }
						var want string
						if isBool {
							want = fmt.Sprint([]any{wantB})
						} else {
							want = fmt.Sprint([]any{digits(wantN)[0], digits(wantN)[1]})
						}
						if show(ge) != want {
							wrong++
							if !plant {
								t.Errorf("%s on %s at %v: the evaluator's instance gives %s, ℤ/B² %s", fn, target, args, show(ge), want)
							}
						}
						if show(gr) != show(ge) && !plant {
							t.Errorf("%s on %s at %v: the evaluator's instance gives %s, the reducer's %s", fn, target, args, show(ge), show(gr))
						}
					}
				}
			}
		}
		return wrong
	}
	// the planted fault first, each on a target of its own (an instance is cached by its target)
	emit.PlantDoubleNoCarry = true
	if check("go", true) == 0 {
		t.Error("PlantDoubleNoCarry: a sum without its carry ran as ℤ/B²'s, so this test cannot see a wrong instance")
	}
	emit.PlantDoubleNoCarry = false
	for _, target := range []string{"go", "browser"} {
		check(target, false)
	}
}

// THE SIGNED ORDER OF E IS THE WORD'S, at its site: `x * y < 0`, the product past the word in E, is lts at the constant digits
// (0, 0), sread(h) < sread(0), which the evaluator stages as (h + 2⁶³) mod B < 2⁶³ by the order's translation law
// (ir.DifferenceCompared: the difference and its arms' πs are its comparisons' alone), and which the orders' laws read back as
// the high digit's sign, Go's `int(h) < 0`. The planted fault leaves the translated comparison in the Go. (A program's own d = a − b;
// d < 0 needs no E at all: the same law makes it a < b.)
func TestTheSignedOrderOfTheDoubleWordIsTheWords(t *testing.T) {
	code := func() string {
		t.Helper()
		us, err := compileWith("go", "testdata/theory/signed.oro", "", "gen", false, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(us) != 1 {
			t.Fatalf("signed.oro compiles to %d functions", len(us))
		}
		return us[0].Code
	}
	translated := regexp.MustCompile(`9223372036854775808`) // 2⁶³, the translation, in either spelling
	if c := code(); translated.MatchString(c) {
		t.Errorf("x * y < 0 is not the high digit's sign:\n%s", c)
	}
	for _, p := range []struct {
		name string
		on   *bool
	}{{"PlantDifferenceKept", &core.PlantDifferenceKept}} {
		*p.on = true
		c := code()
		*p.on = false
		if !translated.MatchString(c) {
			t.Errorf("%s: x * y < 0 is the high digit's sign still, so this test cannot see the law:\n%s", p.name, c)
		}
	}
}

// A CHOICE IN A TAIL IS A TAIL (ir.TailBranches): ltu, ah < bh || ah == bh && al < bl, is staged as a value and yielded; its body
// ends in that choice as its branch, as the lowerer wrote it, so a printer writes no join variable inside the enclosing one.
// PlantTailIfKept leaves the value yielded.
func TestATailChoiceIsABranch(t *testing.T) {
	body := func() *ir.Region {
		t.Helper()
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", "java"))
		if err != nil {
			t.Fatal(err)
		}
		f, err := ir.DoubleInstance(tg, "ltu")
		if err != nil {
			t.Fatal(err)
		}
		return f.Body
	}
	if b := body(); b.T != ir.TBranch {
		t.Errorf("ltu's body ends in %v, not its choice as a branch", b.T)
	}
	ir.PlantTailIfKept = true
	b := body()
	ir.PlantTailIfKept = false
	if b.T == ir.TBranch {
		t.Error("PlantTailIfKept: ltu's body is a branch still, so this test cannot see the law")
	}
}

// K(ℕ*)'S INSTANCES BY THE EVALUATOR (step 5(e2), theoryentry-2026-12-04), behind ir.NatByEvaluator until all of them stage:
// each instance the reducer builds (whose callers the plan makes; of, the small divisions, fit and mul~tok are no callee on
// either path) is its module's entry point staged and decided under the numeral's sets, as the double word's are. render built
// last: kdlevel's o[sb + jq + k] owes jq <= k − 1, the bound of an arm of jq's start that every back edge keeps (ir/invariant.go,
// PlantArmBoundUnproposed refuses it again).
func TestKNStarsInstancesByTheEvaluator(t *testing.T) {
	prev := ir.NatByEvaluator
	ir.NatByEvaluator = true
	defer func() { ir.NatByEvaluator = prev }()
	tg, err := emit.LoadTarget(filepath.Join("..", "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range []string{"add", "sub", "mul", "sqr", "mul-small", "lt", "le", "gt", "ge", "eq", "div", "rem", "band", "bor",
		"bxor", "bnot", "bshl", "bshr", "bmod", "word", "add~tok", "sub~tok", "mul-small~tok", "bnot~tok", "render"} {
		if _, err := ir.NatCallee(tg, fn); err != nil {
			t.Errorf("%s: %v", fn, err)
		}
	}
	ir.PlantArmBoundUnproposed = true
	if tg, err = emit.LoadTarget(filepath.Join("..", "targets", "windows")); err != nil { // the instances are memoized by the target
		t.Fatal(err)
	}
	if _, err := ir.NatCallee(tg, "render"); err == nil || !strings.Contains(err.Error(), "is an indexing") {
		t.Errorf("PlantArmBoundUnproposed: render %v, so this test cannot see jq's bound", err)
	}
	ir.PlantArmBoundUnproposed = false
	// a returned table's origin through the evaluator's buffers (resultAlloc): read as a build only, no token is found
	ir.PlantTokenBuildsOnly = true
	defer func() { ir.PlantTokenBuildsOnly = false }()
	tg, err = emit.LoadTarget(filepath.Join("..", "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ir.NatCallee(tg, "add~tok"); err == nil || !strings.Contains(err.Error(), "no token serves its result") {
		t.Errorf("PlantTokenBuildsOnly: add~tok %v, so this test cannot see a new buffer's origin", err)
	}
	ir.PlantTokenBuildsOnly = false
	// the token its two last parameters as numbered now (Func.Tok): held apart from them, it names two other values
	ir.PlantTokHeldApart = true
	defer func() { ir.PlantTokHeldApart = false }()
	tg, err = emit.LoadTarget(filepath.Join("..", "targets", "windows"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ir.NatCallee(tg, "add~tok"); err == nil || !strings.Contains(err.Error(), "W12") {
		t.Errorf("PlantTokHeldApart: add~tok %v, so this test cannot see the token renumbered", err)
	}
}

// THE FIXED LIMBS' INSTANCES BY THE EVALUATOR (step 5(e2)), behind ir.LimbByEvaluator: windows' limb programs compile through
// them, each operation decided as the reducer's instances' were (the same counts), the library loaded as the target's own
// theory, which reads the names the target realizes (`trap_if`), where a program's scope hides them (ADR 0161).
func TestTheLimbsInstancesByTheEvaluator(t *testing.T) {
	counts := func(src string, by bool) string {
		t.Helper()
		prev := ir.LimbByEvaluator
		ir.LimbByEvaluator = by
		defer func() { ir.LimbByEvaluator = prev }()
		var b strings.Builder
		if _, err := compileWith("windows", src, "", "gen", false, func(n string) {
			if strings.Contains(n, "integer operations bounded") {
				b.WriteString(n + "\n")
			}
		}); err != nil {
			t.Fatalf("%s (evaluator %v): %v", src, by, err)
		}
		return b.String()
	}
	for _, src := range []string{"../examples/big/fact-limbs.oro", "../gauntlet/differential/cases/big-divmod.oro"} {
		if a, b := counts(src, true), counts(src, false); a != b {
			t.Errorf("%s: by the evaluator\n%s\nby the reducer\n%s", src, a, b)
		}
	}
}
