package emit

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// AN OPTION AT A HOST'S BOUNDARY (ADR 0190 item 2). Option(E) = 1 + E is
// represented in the host's type Ê = E ⊎ {n}, n the point its niche tests for:
//
//	r : Ê → 1 + E    r(v) = none if niche(v), else some(v)
//	s : 1 + E → Ê    s(some(e)) = e, s(none) = 0_E
//
// with r ∘ s = id exactly where the test holds at the zero of the host's type,
// 0_E: Go's nil, null on JavaScript and the JVM, NULL on Windows. The zero is
// already every target's, the value of a slot a tag does not select (ADR 0186),
// so s is no new primitive: its none is `#any`.
//
// A RESULT takes r (retract.go), an ARGUMENT s, and a CALLBACK both, by the
// hom functor, contravariant in the domain: a host parameter of set P₁ × … → R
// is given
//
//	f̂ = s_R ∘ f ∘ (r_P₁ × …) : P̂₁ × … → R̂
//
// a λ, written in the definition over the raw call, so β, the state
// translation and every analysis read it as they read any other.

// PlantAbsentUnchecked accepts a type whose niche is not its zero: r(s(none))
// is then some (TestAnAbsentPointIsTheZero).
var PlantAbsentUnchecked bool

// PlantCallbackUnencoded gives the host the program's function itself, so its
// Option meets the host's value (TestACallbacksOptionIsItsHostsPoint).
var PlantCallbackUnencoded bool

// PlantClaimSetUnread reads a claim's set the reader does not know as none, as
// before absent-2026-11-29: the λ is then checked under no set at all
// (TestACallbacksOptionIsItsHostsPoint).
var PlantClaimSetUnread bool

// absent is s(none) for a host type k: NULL typed at the kind on the LLVM layer,
// the zero of the type elsewhere, where its niche is that zero.
func (tg *Target) absent(k string) (*core.Term, error) {
	null, ok := tg.Prims.Get("llvm.null")
	if !ok && len(tg.Niches["any"]) > 0 {
		null, ok = tg.Prims.Get("js.null") // the point outside every set, written
	}
	if ok {
		nn := "#null:" + strings.ReplaceAll(k, ".", ":")
		if _, have := tg.Prims.Get(nn); !have {
			tg.SetPrim(nn, Prim{Name: nn, Result: k, Kind: "expr", Form: null.Form, Pure: true})
			tg.Names = append(tg.Names, nn)
		}
		return core.App(core.Name(nn)), nil
	}
	tmpl, ok := tg.nicheForm(k)
	if !ok {
		return nil, tg.noNiche(k, "its absent value")
	}
	if !tg.nicheIsZero(tmpl, k) && !PlantAbsentUnchecked {
		return nil, fmt.Errorf("its absent value is the zero of %s (ADR 0190 item 2), and %s's niche, %q, is no test for that zero, "+
			"so a 'none sent there would come back as a 'some", core.ShowSet(k), core.ShowSet(k), tmpl)
	}
	return core.App(core.Name(core.AscribeName), core.Str(k), core.Name(core.AnyName)), nil
}

// nicheIsZero says whether a niche's test holds at the zero its target writes:
// the test is equality with the host's null reference, which a type checker of
// the host admits only at a type whose zero it is, and the type is none of those
// whose zero is a value (0, false, "").
func (tg *Target) nicheIsZero(tmpl, k string) bool {
	switch tg.Types[k] {
	case "int", "long", "boolean", "bool", "string", "String", "double", "float64":
		return false
	}
	switch baseOf(k) {
	case "int", "bool", "string", "f64":
		return false
	}
	switch tmpl {
	case "%s == nil", "%s === null", "%s == null":
		return true
	}
	return false
}

func (tg *Target) nicheForm(e string) (string, bool) {
	if t, ok := tg.Niches[e]; ok {
		return t, true
	}
	if t, ok := tg.Niches[baseOf(e)]; ok {
		return t, true
	}
	// `repr Any niche`: a point outside every set, JavaScript's null
	t, ok := tg.Niches["any"]
	return t, ok
}

func (tg *Target) noNiche(e, what string) error {
	return fmt.Errorf("%s is a %s, which this target declares no niche for: "+
		"write `repr %s niche host expr \"…\"` (spec/errors.md §4.1)", what, core.ShowSet(e), core.ShowSet(e))
}

// PlantNullTableUnread asks a table a host answered of its absence at Any, whose kind it is not, and a program that takes one apart is refused (TestATableThatMayBeAbsentIsTakenApart).
var PlantNullTableUnread bool

// nicheTest registers e's niche test, a primitive, once.
func (tg *Target) nicheTest(e, what string) error {
	tmpl, ok := tg.nicheForm(e)
	if !ok {
		return tg.noNiche(e, what)
	}
	n := nicheName(e)
	if _, have := tg.Prims.Get(n); !have {
		of := e
		if len(tg.Niches[e])+len(tg.Niches[baseOf(e)]) == 0 && (core.ArrayElem(e) == "" || PlantNullTableUnread) { // a table's kind is not Any's: it is tested as the table it may be
			of = "any" // Any's own test, whatever the set: a type parameter's too, at each of its instances
		}
		tg.SetPrim(n, Prim{Name: n, Args: []string{of}, Result: "bool", Kind: "expr", Form: tmpl, Pure: true})
		tg.Names = append(tg.Names, n)
	}
	return nil
}

// claimOptions says whether the claim q has an Option in its domain or result.
func (tg *Target) claimOptions(q string) bool {
	c, ok := tg.Callbacks[q]
	if !ok || c.Raw {
		return false
	}
	for _, t := range append([]string{c.Result}, c.Types...) {
		if core.OptionElem(t) != "" {
			return true
		}
	}
	return tg.answerShape(c) != nil
}

func (tg *Target) optionCallback(p Prim) bool {
	for _, a := range p.Args {
		if q, ok := strings.CutPrefix(a, CallbackPrefix); ok && tg.claimOptions(q) {
			return true
		}
	}
	return false
}

// RawSuffix names a claim at its host's own values, Q#raw.
const RawSuffix = "#raw"

// encodeCallback is f̂ for the function f at the claim q, and the host's own
// claim, q with each Option(E) its E. Lent, f takes the lent buffer last and hands
// its version back first, beside its result (lend.go).
func (tg *Target) encodeCallback(q string, f *core.Term, lent bool) (*core.Term, string, error) {
	c := tg.Callbacks[q]
	rc := c
	rc.Raw = true
	rc.Types = append([]string(nil), c.Types...)
	params := make([]string, len(c.Types))
	call := &core.Term{Kind: core.KApp, Kids: []*core.Term{f}}
	for i, t := range c.Types {
		params[i] = fmt.Sprintf("#p%d", i+1)
		x := core.Name(params[i])
		e := core.OptionElem(t)
		if e == "" {
			call.Kids = append(call.Kids, x)
			continue
		}
		rc.Types[i] = e
		k := tg.resolveSet(c.Mod, e)
		if err := tg.nicheTest(k, fmt.Sprintf("%s's parameter %s", core.ShowSet(q), core.ShowName(c.Params[i]))); err != nil {
			return nil, "", err
		}
		// ONE VALUE, its tag computed (core/outcell.go, optionRetraction): a
		// conditional of two sums would copy f's body once per Option
		tag := core.App(core.Name("if"), core.App(core.Name(nicheName(k)), x), core.Name(core.NoneTag()), core.Name(core.SomeTag()))
		call.Kids = append(call.Kids, core.Fn([]string{core.TupleBinder}, core.App(core.Name(core.TupleBinder), tag, x)))
	}
	body := call
	if sh := tg.answerShape(c); sh != nil && !lent {
		n := 0
		var err error
		if body, err = tg.answer(sh, c.Mod, call, &n, func(xs []*core.Term) *core.Term {
			if len(xs) == 1 {
				return xs[0]
			}
			return core.Fn([]string{core.TupleBinder}, core.App(core.Name(core.TupleBinder), xs...))
		}); err != nil {
			return nil, "", fmt.Errorf("%s's answer: %w", core.ShowSet(q), err)
		}
		rc.Result, rc.Answer = "prod("+strings.Join(sh.host(), ", ")+")", nil
		if h := sh.host(); len(h) == 1 {
			rc.Result = h[0]
		}
		rq := q + RawSuffix
		tg.Callbacks[rq] = rc
		return core.Fn(params, body), rq, nil
	}
	var none *core.Term
	if e := core.OptionElem(c.Result); e != "" {
		k := tg.resolveSet(c.Mod, e)
		var err error
		if none, err = tg.absent(k); err != nil {
			return nil, "", err
		}
		rc.Result = e
	}
	section := func(v *core.Term) *core.Term {
		if none == nil {
			return v
		}
		return core.App(core.Name("case"), v,
			core.App(core.Name(core.SomeName()), core.Name("#e")), tg.asObject(rc.Result, core.Name("#e")),
			core.Name(core.NoneName()), none)
	}
	switch {
	case !lent:
		body = section(call)
	case c.Result != "" && c.Result != core.UnitType:
		params = append(params, "#lp")
		call.Kids = append(call.Kids, core.Name("#lp"))
		body = core.App(call, core.Fn([]string{"#b", "#v"},
			core.Fn([]string{core.TupleBinder}, core.App(core.Name(core.TupleBinder), core.Name("#b"), section(core.Name("#v"))))))
	default: // the buffer alone
		params = append(params, "#lp")
		call.Kids = append(call.Kids, core.Name("#lp"))
	}
	rq := q + RawSuffix
	tg.Callbacks[rq] = rc
	if PlantCallbackUnencoded {
		return f, rq, nil
	}
	return core.Fn(params, body), rq, nil
}
