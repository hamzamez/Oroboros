package llvm

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

func loadTarget(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTargetLayers("windows", []string{"../../targets"}, []string{"../../lib"})
	if err != nil {
		t.Fatal(err)
	}
	return tg
}

// flagsIR has one operation of each kind the flags rule decides: an add of two
// non-negative operands (nuw nsw), one of an unbounded operand (nsw), a sub
// whose subtrahend is at most its minuend (nuw nsw), one that may go below zero
// (nsw), an add fused under `mod 2ⁿ` (no flag: its residue is the answer), and
// a product in the double word (nuw nsw at i128, its proof in E; ADR 0103),
// read back by a remainder.
const flagsIR = `(ir 1
  (target windows)
  (stage P)
  (ops add sub mul rem mod const yield)
  (func t-flags (params (%0 (int 0 10)) (%1 (int 0 5)) (%2 int) (%3 (int 5 9)))
    (results int int int int int int)
    (region
      (val (%10 (int 9223372036854775807 9223372036854775807)) (const 9223372036854775807))
      (val (%9 (int 0 92233720368547758070)) (mul double %0 %10))
      (val (%12 (int 10 10)) (const 10))
      (val (%11 (int 0 9)) (rem exact %9 %12))
      (val (%4 (int 0 15)) (add exact %0 %1))
      (val (%5 int) (add exact %2 %1))
      (val (%6 (int 0 9)) (sub exact %3 %1))
      (val (%7 (int -5 10)) (sub exact %0 %1))
      (val (%8 int) (add wrap %2 %2))
      (yield %4 %5 %6 %7 %8 %11))))
`

// unjustified checks every flag printed on an add or sub against the IR's own
// facts (llvm.md §1): `nsw` only on an exact operation, `nuw` only where the
// operands' proven ranges keep it from wrapping as unsigned. It answers the
// first flag its proof does not support.
func unjustified(f *ir.Func, out string) string {
	def := map[ir.V]*ir.Stmt{}
	f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	ends := func(v ir.V) (float64, float64) {
		lo, hi, ok := core.IntRangeBig(f.Types[v])
		if !ok || lo == nil || hi == nil {
			return -1e300, 1e300
		}
		l, _ := new(big.Float).SetInt(lo).Float64()
		h, _ := new(big.Float).SetInt(hi).Float64()
		return l, h
	}
	// at i64 the word's operations, at i128 the double word's (ADR 0103)
	re := regexp.MustCompile(`%v(\d+) = (add|sub|mul)((?: nuw| nsw)*) i(?:64|128)`)
	for _, m := range re.FindAllStringSubmatch(out, -1) {
		n, _ := strconv.Atoi(m[1])
		s := def[ir.V(n)]
		if s == nil {
			continue
		}
		fl := m[3]
		if strings.Contains(fl, "nsw") && s.Mode != ir.MExact && s.Mode != ir.MDouble {
			return fmt.Sprintf("%%v%d: nsw on a %s operation", n, s.Mode)
		}
		if strings.Contains(fl, "nuw") {
			alo, _ := ends(s.Args[0])
			blo, bhi := ends(s.Args[1])
			ok := alo >= 0 && blo >= 0
			if s.Op == ir.OSub {
				ok = blo >= 0 && alo >= bhi
			}
			if !ok {
				return fmt.Sprintf("%%v%d: nuw on %s %s, %s", n, s.Op, f.Types[s.Args[0]], f.Types[s.Args[1]])
			}
		}
	}
	return ""
}

func printFlags(t *testing.T) (*ir.Func, string) {
	t.Helper()
	tg := loadTarget(t)
	p, err := ir.Read(flagsIR)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Func(tg, p.Funcs[0])
	if err != nil {
		t.Fatal(err)
	}
	return p.Funcs[0], out
}

// A FLAG IS WRITTEN ONLY WHERE THE IR PROVED IT, and each one it can prove is
// written: the printer states the IR's proofs, and only them (ADR 0080 item 2).
func TestAFlagIsTheIRsProof(t *testing.T) {
	f, out := printFlags(t)
	for _, want := range []string{
		"%v4 = add nuw nsw i64 %v0, %v1",
		"%v5 = add nsw i64 %v2, %v1",
		"%v6 = sub nuw nsw i64 %v3, %v1",
		"%v7 = sub nsw i64 %v0, %v1",
		"%v8 = add i64 %v2, %v2",
		"%v9 = mul nuw nsw i128 ",
		"= urem i128 %v9, 10",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in\n%s", want, out)
		}
	}
	if why := unjustified(f, out); why != "" {
		t.Errorf("a flag without its proof: %s\n%s", why, out)
	}
}

// THE PLANTED FAULT: nuw written on every exact add and sub. The witness above
// must refuse it, or it proves nothing.
func TestAFlagWithoutItsProofIsCaught(t *testing.T) {
	plantNuwFault = true
	defer func() { plantNuwFault = false }()
	f, out := printFlags(t)
	if why := unjustified(f, out); why == "" {
		t.Errorf("the planted nuw passed the witness:\n%s", out)
	}
}

// THE PRINTER IS A FUNCTION OF ITS INPUT: printed twice, one text.
func TestThePrinterIsAFunctionOfItsInput(t *testing.T) {
	_, a := printFlags(t)
	_, b := printFlags(t)
	if a != b {
		t.Errorf("two printings differ:\n%s\n---\n%s", a, b)
	}
}

// A TARGET STATES ITS REALIZATIONS (ADR 0088): each of the language's
// operators is the declaration windows.oro names, and nothing is found by
// spelling; LLVM's own `shl` keeps its own domain.
func TestATargetStatesItsRealizations(t *testing.T) {
	tg := loadTarget(t)
	if !tg.States() {
		t.Fatal("windows states no realization")
	}
	if why := unstated(tg); why != "" {
		t.Error(why)
	}
	if rs, _, _ := tg.RealizedNames("<<"); len(rs) != 2 || rs[1] != "llvm.shl" {
		t.Errorf("<<'s realizations are %v, want lang.shl then llvm.shl", rs)
	}
	if c := tg.Prims.At("+").Checked; c != "lang.add-checked" {
		t.Errorf("+'s checked form is %q", c)
	}
}

// THE PLANTED FAULT: names found by spelling on a stating target, so `<<` is
// LLVM's `shl`, partial past 63. TestATargetStatesItsRealizations must see it.
func TestASpelledRealizationIsCaught(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	emit.PlantSpellingFault = true
	defer func() { emit.PlantSpellingFault = false }()
	if unstated(loadTarget(t)) == "" {
		t.Errorf("with the spelling fault planted, every name is still the declaration stated: the check cannot fail")
	}
}

// unstated is the first of the language's names a target realizes otherwise
// than it states, or "".
func unstated(tg *emit.Target) string {
	for _, op := range []string{"+", "-", "*", "/", "%", "=", "<", "<=", ">", ">=", "&", "|", "⊕", "~", "<<", ">>", "mod", "string-of", core.ConcatName, "abandon", "trap-if"} {
		r, ok := tg.Realized[op]
		if !ok {
			return op + " is not stated"
		}
		names, _, _ := emit.SplitRealized(r)
		first := names[0]
		// A TERM REALIZES IT (ADR 0089): no template; the IR inlines the term.
		if tg.IsDefinition(first) {
			if got := tg.Prims.At(op).Form; got != "" {
				return fmt.Sprintf("%s is %q, want no template: %s is a term", op, got, first)
			}
			continue
		}
		if got, want := tg.Prims.At(op).Form, tg.Prims.At(first).Form; got != want || got == "" {
			return fmt.Sprintf("%s is %q, want %s's %q", op, got, first, want)
		}
	}
	return ""
}

func loadTarget32(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTargetLayers("windows32", []string{"../../targets"}, []string{"../../lib"})
	if err != nil {
		t.Fatal(err)
	}
	return tg
}
