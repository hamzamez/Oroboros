package emit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A FUNCTION A HOST CALLS ANSWERS WHAT ITS CLAIM SAYS, AS THE HOST'S VALUES. The host is given f̂ = s ∘ f ∘ r (absent.go), r the retraction of a call's
// results (retract.go) and s its section. s is defined on the structure of the answer's set, as r is:
//
//	s(A × B)           = s(A) × s(B)
//	s(Option(E))       = 'some(x) ↦ x,        'none ↦ E's absent point
//	s(Result(T, E))    = 'ok(t) ↦ (s(t), E's absent point),   'err(e) ↦ (T's zeros, e)
//	s(Result((), E))   = 'ok(()) ↦ E's absent point,          'err(e) ↦ e
//
// and r ∘ s = id, since r reads the error first. The zeros beside an error are what Go's own functions give there: a caller reads them only where the error is
// nil (callbackanswers-2026-12-23).

// AnswerSets are the host values a claim's answer is, its lent buffers taken off: none for the unit.
func AnswerSets(result string) []string {
	r := UnlentResult(result)
	if r == "" || r == core.UnitType {
		return nil
	}
	if cs := core.ProdTypes(r); len(cs) > 1 {
		return cs
	}
	return []string{r}
}

// answerShape is the shape of a claim's answer where it is more than one Option or one value, whose encoding is absent.go's; nil where it is not.
func (tg *Target) answerShape(c CallbackSig) *shape {
	if c.Answer == nil || c.Raw {
		return nil
	}
	sh, err := tg.shapeOf(c.Answer, c.Mod)
	if err != nil || !sh.sums() || sh.option != "" {
		return nil
	}
	return sh
}

// sums says a variant is in it: a product of leaves is the host's already.
func (s *shape) sums() bool {
	return s.payload != nil || s.option != "" || slices.ContainsFunc(s.elems, (*shape).sums)
}

// leaves are the host's types behind it, an error's last.
func (tg *Target) zeroLeaves(s *shape, mod string) ([]*core.Term, error) {
	var out []*core.Term
	for _, ty := range s.host() {
		z, err := tg.zeroOf(tg.resolveSet(mod, ty))
		if err != nil {
			return nil, err
		}
		out = append(out, z)
	}
	return out, nil
}

const zeroOfT = "#zero:of"

// PlantZeroOfNoSet wrote the zero of a family's T as it is declared: Go was given `*new(/*T?*/)` beside an error (TestAFamilysZeroIsOfItsSet).
var PlantZeroOfNoSet bool

// zeroOf is the host's zero of a type: a number's, a text's, a truth value's in the language, and any other's as Go writes it.
func (tg *Target) zeroOf(ty string) (*core.Term, error) {
	switch {
	case ty == "bool":
		return core.Bool(false), nil
	case ty == "string":
		return core.Str(""), nil
	}
	if b, err := tg.ResolveBackend(); err != nil || b != "go" {
		return nil, fmt.Errorf("a function that answers a Result to its host is Go's: this target has no zero of %s to give beside an error", core.ShowSet(ty))
	}
	if lo, hi, ok := core.RangeEnds(ty); ok && (lo == nil || lo.Sign() <= 0) && (hi == nil || hi.Sign() >= 0) {
		return core.Int(0), nil
	}
	if _, _, ok := core.RangeEnds(ty); ok {
		return nil, fmt.Errorf("beside an error the host is given 0, which is not in %s", core.ShowSet(ty))
	}
	if !strings.ContainsAny(ty, " .(") && !tg.IsSet(ty) && !PlantZeroOfNoSet { // a family's own T, a bare name and no set yet (`array go/io/fs.DirEntry` is none): the zero is a family too, given T where the family is
		if _, have := tg.Prims.Get(zeroOfT); !have {
			tg.SetPrim(zeroOfT, Prim{Name: zeroOfT, Static: []StaticParam{{Name: "T", SubsetOf: "any"}}, Result: "T", Kind: "expr", Form: "*new(%t1)", Pure: true})
			tg.Names = append(tg.Names, zeroOfT)
		}
		return core.App(core.App(core.Name(zeroOfT), core.Name(ty))), nil
	}
	n := "#zero:" + strings.ReplaceAll(ty, ".", ":")
	if _, have := tg.Prims.Get(n); !have {
		p := Prim{Name: n, Result: ty, Kind: "expr", Form: "*new(" + tg.ty(ty) + ")", Pure: true}
		if imp := hostPackage(ty); imp != "" {
			p.TypeImports = []string{imp}
		}
		tg.SetPrim(n, p)
		tg.Names = append(tg.Names, n)
	}
	return core.App(core.Name(n)), nil
}

// PlantAnswerIsNoObject gives the host a record as it is where a function answers one (TestAnObjectAnswersAnothersObject).
var PlantAnswerIsNoObject bool

// asObject is v where the host wants a value of set: a record of functions there, where set is an interface the program may give as one, is made the host's object of it, and any other value is itself (ADR 0289).
func (tg *Target) asObject(set string, v *core.Term) *core.Term {
	if tg.Objects[set] == nil || PlantAnswerIsNoObject {
		return v
	}
	return core.App(core.Name(core.ObjectPrefix+set), v)
}

// answer is s at v: k of the host's values.
func (tg *Target) answer(s *shape, mod string, v *core.Term, n *int, k func([]*core.Term) *core.Term) (*core.Term, error) {
	fresh := func(what string) string { *n++; return fmt.Sprintf("#%s%d", what, *n) }
	tuple := func(xs []*core.Term) *core.Term {
		if len(xs) == 1 {
			return xs[0]
		}
		return core.Fn([]string{core.TupleBinder}, core.App(core.Name(core.TupleBinder), xs...))
	}
	switch {
	case s.unit:
		return k(nil), nil
	case s.ty != "":
		return k([]*core.Term{tg.asObject(tg.resolveSet(mod, s.ty), v)}), nil
	case s.option != "":
		none, err := tg.absent(tg.resolveSet(mod, s.option))
		if err != nil {
			return nil, err
		}
		e := fresh("e")
		return k([]*core.Term{core.App(core.Name("case"), v,
			core.App(core.Name(core.SomeName()), core.Name(e)), tg.asObject(tg.resolveSet(mod, s.option), core.Name(e)), core.Name(core.NoneName()), none)}), nil
	case s.elems != nil:
		ns := make([]string, len(s.elems))
		for i := range ns {
			ns[i] = fresh("v")
		}
		var all []*core.Term
		var at func(i int) (*core.Term, error)
		at = func(i int) (*core.Term, error) {
			if i == len(ns) {
				return k(all), nil
			}
			var inner error
			t, err := tg.answer(s.elems[i], mod, core.Name(ns[i]), n, func(xs []*core.Term) *core.Term {
				all = append(all, xs...)
				var r *core.Term
				r, inner = at(i + 1)
				return r
			})
			if inner != nil {
				err = inner
			}
			return t, err
		}
		body, err := at(0)
		if err != nil {
			return nil, err
		}
		return core.App(v, core.Fn(ns, body)), nil
	}
	none, err := tg.absent(tg.resolveSet(mod, s.err))
	if err != nil {
		return nil, err
	}
	zeros, err := tg.zeroLeaves(s.payload, mod)
	if err != nil {
		return nil, err
	}
	x, e := fresh("x"), fresh("e")
	ok, err := tg.answer(s.payload, mod, core.Name(x), n, func(xs []*core.Term) *core.Term { return tuple(append(xs, none)) })
	if err != nil {
		return nil, err
	}
	both := core.App(core.Name("case"), v, core.App(core.Name(s.succ), core.Name(x)), ok,
		core.App(core.Name(s.fail), core.Name(e)), tuple(append(zeros, core.Name(e))))
	if len(zeros) == 0 {
		return k([]*core.Term{both}), nil
	}
	ns := make([]string, len(zeros)+1)
	hs := make([]*core.Term, len(ns))
	for i := range ns {
		ns[i] = fresh("h")
		hs[i] = core.Name(ns[i])
	}
	return core.App(both, core.Fn(ns, k(hs))), nil
}
