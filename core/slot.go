package core

import (
	"fmt"
	"sort"
	"strings"
)

// A CELL A CALLBACK CAPTURES IS ITS SLOT (ADR 0133 items 4–6, callbacks.md
// §7). The window procedure's state is a cell of the scope that installs it,
// captured by the λ at the class's field. The host calls the λ from inside its
// own calls, re-entrantly, so the state must be what the last activation left
// at every host call in the scope, inside the λ as outside it: Theorem T's
// lending, which is, observably, C's one global read and written in place
// (callbacks-research §3.3). So the cell's storage is that global: a static
// slot, one per captured cell, every read of the cell a load of it and every
// write a store, in program order. No host call need be classified (1.3, option
// 3): any host call may run the λ, and the next read sees what it wrote.
//
// The loader rewrites, before the state translation, so nothing below it sees
// such a cell:
//
//	(#cell e (fn (x) b))   ↦ ((fn (#_) b′) (#sset N e))
//	(set x v)              ↦ (#sset N v)          x read, x.l read: (#sget N), its projection
//	x at a cell parameter  ↦ (#sref N)
//
// and in a definition with a cell parameter p, `fn step(s ∈ S inout, …)` (1.4b):
//
//	p read                 ↦ (#deref p)           (set p v) ↦ (#setref p v)
//
// which β meets with p := (#sref N): (#deref (#sref N)) is (#sget N), and
// (#setref (#sref N) v) is (#sset N v). The reducer expands (#sget N) into the
// record of its leaves' loads and (#sset N v) into each leaf's store, its
// value claimed in the leaf's set (ADR 0048's claim, as a scalar cell's is at a
// host's cell). The slot's set is the cell parameter's set S, so a read is
// known in S and a write is proven in S.

// The slot forms' heads, and CbFnName, a λ at a callback's field marked as
// one: the host applies it, never the program, so it is a value however
// impure its body (pureTerm), substituted where its binder is used once.
const (
	CbFnName   = "#cbfn"
	SGetName   = "#sget"
	SSetName   = "#sset"
	SRefName   = "#sref"
	DerefPName = "#deref-p"
	SetRefName = "#setref"
)

// SlotLeafName is the primitive reading (get) or writing (set) leaf k of slot
// n, `n~k~get` and `n~k~set`.
func SlotLeafName(n string, k int, op string) string { return fmt.Sprintf("%s~%d~%s", n, k, op) }

// PlantSlotUnshared gives the λ at the field a slot of its own, apart from the
// scope's, both starting at the initial value: the state the procedure writes
// is then not the one the scope reads after a host call, the stale state
// Theorem T excludes (TestAWindowProcedureHasAState).
var PlantSlotUnshared bool

// slotCells rewrites p's captured cells and cell parameters (above), and
// records each slot's set in p.Slots.
func slotCells(p *Program) error {
	// THE CELL PARAMETERS of the program's own definitions
	cellParams := map[string][]int{}
	orig := map[string]*Term{}
	places := map[string]map[string]bool{}
	for _, q := range p.Order {
		sig := p.Sigs[q]
		if sig == nil || p.Defs[q] == nil || p.Defs[q].Kind != KFn {
			continue
		}
		var at []int
		for i, sp := range sig.Params {
			if IsCell(sp.Type) {
				at = append(at, i)
			}
		}
		if len(at) == 0 {
			continue
		}
		cellParams[q] = at
		d := p.Defs[q]
		if len(d.Params) != len(sig.Params) {
			return fmt.Errorf("%s: a definition with a cell parameter states every parameter", q)
		}
		names := map[string]bool{}
		for _, i := range at {
			names[d.Params[i]] = true
		}
		orig[q] = d
		places[q] = names
	}
	for _, q := range p.Order {
		if d := orig[q]; d != nil {
			p.Defs[q] = Fn(d.Params, rewriteCellParams(d.Body(), places[q], cellParams))
		}
	}
	// WHAT A MODE ASKS OF A CALL, before any rewriting, whatever representation
	// the cell then takes (a slot, or a value variant)
	if err := modesKept(p, orig, cellParams); err != nil {
		return err
	}
	if p.Slots == nil {
		p.Slots = map[string]string{}
	}
	for _, q := range p.Order {
		if p.Defs[q] == nil {
			continue
		}
		n := 0
		t, err := slotScopes(p, q, p.Defs[q], cellParams, &n)
		if err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
		p.Defs[q] = t
	}
	// A SLOT AT A CELL PARAMETER is a static value (slotVariant)
	slotted := map[string]string{}
	for _, q := range append([]string(nil), p.Order...) {
		if p.Defs[q] != nil && !PlantSlotInlined {
			p.Defs[q] = slotCalls(p, p.Defs[q], cellParams, slotted)
		}
	}
	// AN ORDINARY CELL AT A CELL PARAMETER (ADR 0133 item 6): the call is the
	// state-passing translation's, f : S × X → S × R. The definition's value
	// variant takes the cell's value, holds it in a local cell, and returns
	// that cell's last value beside its result; the call writes it back.
	variants := map[string]string{}
	for _, q := range append([]string(nil), p.Order...) {
		if p.Defs[q] == nil {
			continue
		}
		t, err := cellCalls(p, p.Defs[q], map[string]bool{}, cellParams, orig, variants)
		if err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
		p.Defs[q] = t
	}
	return nil
}

// modesKept decides what a definition's modes ask of the program's calls. A mode
// is a claim on a call's place, read where the call is written, so
//
//	M1  a definition with a cell or a lent parameter is named only as a call's
//	    head: bound, or handed to a definition, its call has no head to read the
//	    mode from, and its write goes to a copy nobody reads;
//	M2  a cell parameter takes a cell in scope, a block's or the definition's own,
//	    and a lent one no parameter of a λ handed to a definition, a value;
//	M3  a call is lent a place once (lentOnce), and no λ of its arguments uses a
//	    place it is lent: the λ has the place and the call owns it.
//
// The terms are closed, so two occurrences of one index at one depth are one
// binder, whatever its name.
func modesKept(p *Program, orig map[string]*Term, cells map[string][]int) error {
	moded := map[string]string{}
	lent := map[string][]int{}
	for _, q := range p.Order {
		if sig := p.Sigs[q]; sig != nil && p.Defs[q] != nil && p.Defs[q].Kind == KFn {
			for i, sp := range sig.Params {
				switch {
				case IsCell(sp.Type):
					moded[q] = "inout"
				case IsBuffer(sp.Type):
					lent[q] = append(lent[q], i)
					if moded[q] == "" {
						moded[q] = "linear"
					}
				}
			}
		}
	}
	for _, q := range p.Order {
		d := p.Defs[q]
		if d == nil {
			continue
		}
		if w := orig[q]; w != nil {
			d = w // as written: a cell parameter's reads are not references yet
		}
		// each binder's parameters that are places; nil a λ's handed to a
		// definition, whose parameters are values
		var frames []map[int]bool
		var walk func(t *Term, head bool) error
		under := func(lam *Term, places map[int]bool) error {
			frames = append(frames, places)
			err := walk(lam.Kids[0], false)
			frames = frames[:len(frames)-1]
			return err
		}
		walk = func(t *Term, head bool) error {
			if t == nil {
				return nil
			}
			if t.Kind == KName && !head && moded[t.Name] != "" && !PlantModedValue {
				return fmt.Errorf("%s takes a place (`%s`), and a mode is read at a call: it is called by its name, "+
					"and not bound to another or handed on, where its write would reach nothing (spec/local.md §5)",
					ShowName(t.Name), moded[t.Name])
			}
			if t.Kind == KFn {
				return under(t, map[int]bool{})
			}
			if t.Kind != KApp {
				return nil
			}
			if t.Kids[0].Kind == KName && !PlantLentTakesValue {
				for _, i := range lent[t.Kids[0].Name] {
					if i+1 < len(t.Kids) && t.Kids[i+1].Kind == KBound {
						if n := len(frames) - 1 - t.Kids[i+1].Depth; n >= 0 && frames[n] == nil {
							return fmt.Errorf("%s's parameter %d is `linear` and takes a buffer in scope; a λ's parameter "+
								"is a value, and a write to it would reach nothing (spec/local.md §2.1)",
								ShowName(t.Kids[0].Name), i+1)
						}
					}
				}
			}
			if t.Kids[0].Kind == KName {
				if at := cells[t.Kids[0].Name]; len(at) > 0 {
					is := map[int]bool{}
					for _, i := range at {
						is[i] = true
						if i+1 >= len(t.Kids) || PlantCellTakesValue {
							continue
						}
						a := t.Kids[i+1]
						if n := len(frames) - 1 - a.Depth; a.Kind != KBound || n < 0 || !frames[n][a.Index] {
							return fmt.Errorf("%s's parameter %d is `inout` and takes a cell in scope; a value there is "+
								"a copy, and a write to it would reach nothing (spec/local.md §5)",
								ShowName(t.Kids[0].Name), i+1)
						}
					}
					if err := lentOnce(t, func(i int) bool { return is[i] }); err != nil {
						return err
					}
				}
			}
			scope := isCellScope(t)
			handed := t.Kids[0].Kind == KBound || t.Kids[0].Kind == KFn || t.Kids[0].Kind == KName && p.Defs[t.Kids[0].Name] != nil
			for i, k := range t.Kids {
				var err error
				if handed && i > 0 && k.Kind == KFn {
					err = under(k, nil)
				} else if scope && i == 2 {
					err = under(k, map[int]bool{0: true})
				} else {
					err = walk(k, i == 0)
				}
				if err != nil {
					return err
				}
			}
			return nil
		}
		var err error
		if d.Kind == KFn {
			own := map[int]bool{}
			if sig := p.Sigs[q]; sig != nil && len(sig.Params) == len(d.Params) {
				for i, sp := range sig.Params {
					own[i] = IsCell(sp.Type) || IsBuffer(sp.Type)
				}
			}
			err = under(d, own)
		} else {
			err = walk(d, false)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	return nil
}

// usesBound reports an occurrence in t of the binder at depth and index.
func usesBound(t *Term, depth, index int) bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case KBound:
		return t.Depth == depth && t.Index == index
	case KFn:
		return usesBound(t.Kids[0], depth+1, index)
	}
	for _, k := range t.Kids {
		if usesBound(k, depth, index) {
			return true
		}
	}
	return false
}

// lentOnce refuses a call that lends one cell at two of its cell parameters:
// the call owns each place it is lent separately, c ↦ v ∗ c ↦ v, which is
// false (Reynolds 2002), R2 for a buffer (ADR 0052). Each cell is a fresh copy
// handed back (ADR 0048), so a second copy's write would be lost.
func lentOnce(call *Term, cell func(int) bool) error {
	if PlantCellLentTwice {
		return nil
	}
	seen := map[string]int{}
	for i, a := range call.Kids[1:] {
		if !cell(i) || a.Kind != KName && a.Kind != KBound {
			continue
		}
		for j, f := range call.Kids[1:] {
			if f.Kind == KFn && !PlantCellLentOverLambda &&
				(a.Kind == KBound && usesBound(f, a.Depth, a.Index) || a.Kind == KName && mentionsName(f, a.Name)) {
				return fmt.Errorf("R2: the cell lent to %s as argument %d is used by the λ that is its argument %d: what a "+
					"call is lent it owns until it returns (spec/local.md §5, ADR 0191)", ShowName(call.Kids[0].Name), i+1, j+1)
			}
		}
		key := fmt.Sprint(a.Kind, a.Name, a.Depth, a.Index)
		if j, two := seen[key]; two {
			what := "one cell"
			if a.Kind == KName {
				what = "the cell " + ShowName(a.Name)
			}
			return fmt.Errorf("R2: %s is lent to one call twice, as arguments %d and %d of %s (a call is lent a "+
				"place once; spec/local.md §5, ADR 0052)", what, j+1, i+1, ShowName(call.Kids[0].Name))
		}
		seen[key] = i
	}
	return nil
}

// PlantCellLentTwice lets one cell be lent to one call twice: the call then
// has two copies of it, and all but the last write back is lost
// (TestACellIsLentToACallOnce).
var PlantCellLentTwice bool

// PlantCellLentOverLambda lets a λ use a cell the same call is lent (M3's second
// half off): the two writes are to two copies, and one is lost
// (TestAModeIsKept).
var PlantCellLentOverLambda bool

// PlantModedValue lets a definition with a mode be bound or handed on (M1 off),
// and PlantCellTakesValue and PlantLentTakesValue let a cell or a lent parameter
// take a value (M2 off): the write is lost (TestAModeIsKept).
var PlantModedValue, PlantCellTakesValue, PlantLentTakesValue bool

// ValueVariantSuffix names a definition's value variant, `f~cellv`.
const ValueVariantSuffix = "~cellv"

// PlantCellWriteBackDropped forgets to write the variant's last value back
// into the caller's cell: a callee's write is then lost
// (TestADefinitionsCellParameterIsTheCallersCell).
var PlantCellWriteBackDropped bool

// cellCalls rewrites each call f(…, x, …) whose argument at a cell parameter
// is a cell x in scope to the value variant's, ((f~cellv … x …) (fn (#r #v…)
// (seq (set x #v) … #r))), and makes the variant.
func cellCalls(p *Program, t *Term, cells map[string]bool, cellParams map[string][]int, orig map[string]*Term, variants map[string]string) (*Term, error) {
	if t == nil || len(t.Kids) == 0 {
		return t, nil
	}
	if isCellScope(t) && t.Kids[0].Name == CellName {
		init, err := cellCalls(p, t.Kids[1], cells, cellParams, orig, variants)
		if err != nil {
			return nil, err
		}
		lam := t.Kids[2]
		inner := map[string]bool{lam.Params[0]: true}
		for k, v := range cells {
			inner[k] = v
		}
		b, err := cellCalls(p, lam.Body(), inner, cellParams, orig, variants)
		if err != nil {
			return nil, err
		}
		return &Term{Kind: KApp, Kids: []*Term{t.Kids[0], init, Fn(lam.Params, b)}}, nil
	}
	if t.Kind == KFn {
		inner := map[string]bool{}
		for k, v := range cells {
			inner[k] = v
		}
		for _, x := range t.Params {
			delete(inner, x)
		}
		b, err := cellCalls(p, t.Body(), inner, cellParams, orig, variants)
		if err != nil {
			return nil, err
		}
		return Fn(t.Params, b), nil
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		x, err := cellCalls(p, k, cells, cellParams, orig, variants)
		if err != nil {
			return nil, err
		}
		kids[i] = x
	}
	// A CALL OF SEVERAL RESULTS TAKEN APART, ((f … s …) (fn (x̄) b)): the write-back
	// is before b, so the variant's continuation ends in b and not in the product,
	// (E e) k = E (e k), the commuting conversion of an elimination
	if t.Kind == KApp && len(kids) == 2 && kids[1].Kind == KFn && t.Kids[0].Kind == KApp && len(t.Kids[0].Kids) > 0 &&
		t.Kids[0].Kids[0].Kind == KName && len(cellParams[t.Kids[0].Kids[0].Name]) > 0 && !PlantCellProductOutside {
		ends := func(c *Term) *Term {
			if c.Kind == KApp && len(c.Kids) == 2 && c.Kids[1].Kind == KFn && len(c.Kids[1].Params) > 1 && c.Kids[1].Params[0] == "#cr" {
				return App(c.Kids[0], Fn(c.Kids[1].Params, intoTail(c.Kids[1].Body(), kids[1])))
			}
			return nil
		}
		c := kids[0]
		if c.Kind == KApp && len(c.Kids) == 2 && c.Kids[0].Kind == KFn && len(c.Kids[0].Params) == 1 && c.Kids[0].Params[0] == "#pr" {
			if b := ends(c.Kids[0].Body()); b != nil {
				return App(Fn(c.Kids[0].Params, b), c.Kids[1]), nil
			}
		} else if b := ends(c); b != nil {
			return b, nil
		}
	}
	if t.Kind != KApp || kids[0].Kind != KName {
		return &Term{Kind: t.Kind, Kids: kids}, nil
	}
	f := kids[0].Name
	at, ok := cellParams[f]
	if !ok {
		return &Term{Kind: KApp, Kids: kids}, nil
	}
	var passed []string
	for _, i := range at {
		if i+1 < len(kids) && kids[i+1].Kind == KName && cells[kids[i+1].Name] {
			passed = append(passed, kids[i+1].Name)
		} else {
			passed = nil
			break
		}
	}
	if len(passed) == 0 {
		return &Term{Kind: KApp, Kids: kids}, nil
	}
	v, err := valueVariant(p, f, at, orig, variants)
	if err != nil {
		return nil, err
	}
	ps := []string{"#cr"}
	for i := range passed {
		ps = append(ps, fmt.Sprintf("#cv%d", i))
	}
	var body *Term = Name("#cr")
	for i := len(passed) - 1; i >= 0; i-- {
		if PlantCellWriteBackDropped {
			continue
		}
		body = App(Fn([]string{"#_"}, body), App(Name("set"), Name(passed[i]), Name(ps[i+1])))
	}
	call := App(Name(v), kids[1:]...)
	if isBorrowScope(p.Defs[v].Body()) {
		// the buffers it hands back are the state translation's, beside one value,
		// so the product is bound whole and then taken apart
		return App(Fn([]string{"#pr"}, App(Name("#pr"), Fn(ps, body))), call), nil
	}
	return App(call, Fn(ps, body)), nil
}

// A DEFINITION LENT A SLOT, SPECIALIZED TO IT. A slot is one for the whole run (core/kept.go, Theorem 1), so its reference is a
// static value, and f(…, (#sref N), …) is f's residual at it, f_N(…): partial evaluation in its one argument that is static
// (Jones, Gomard and Sestoft 1993). f_N has no cell parameter, its body reads and writes N by the slot's own operations, and it
// is a definition like any other, decided once and kept as a function (ADR 0113), where f, whose place is unknown, is inlined at
// every call. One f_N for each f and N, so there are finitely many.
func slotCalls(p *Program, t *Term, cellParams map[string][]int, made map[string]string) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = slotCalls(p, k, cellParams, made)
	}
	if c.Kind != KApp || c.Kids[0].Kind != KName {
		return &c
	}
	f := c.Kids[0].Name
	at := cellParams[f]
	if len(at) == 0 {
		return &c
	}
	var slots []string
	isAt := map[int]bool{}
	for _, i := range at {
		if i+1 >= len(c.Kids) || !isSRef(c.Kids[i+1]) {
			return &c
		}
		slots, isAt[i] = append(slots, c.Kids[i+1].Kids[1].Str), true
	}
	v := slotVariant(p, f, isAt, slots, cellParams, made)
	if v == "" {
		return &c
	}
	args := []*Term{Name(v)}
	for i, a := range c.Kids[1:] {
		if !isAt[i] {
			args = append(args, a)
		}
	}
	return &Term{Kind: KApp, Kids: args}
}

// slotVariant is f at its slots, made once: "" where a claim of f's reads the place, which a header's formula does by its name.
func slotVariant(p *Program, f string, isAt map[int]bool, slots []string, cellParams map[string][]int, made map[string]string) string {
	key := f + "|" + strings.Join(slots, "|")
	if v, ok := made[key]; ok {
		return v
	}
	d, sig := p.Defs[f], p.Sigs[f]
	if d == nil || sig == nil || d.Kind != KFn || len(d.Params) != len(sig.Params) {
		return ""
	}
	v := fmt.Sprintf("%s~at%d", f, len(made)+1)
	vs := *sig
	vs.Params = nil
	var params []string
	body, k := d.Body(), 0
	for i, x := range d.Params {
		if !isAt[i] {
			params, vs.Params = append(params, x), append(vs.Params, sig.Params[i])
			continue
		}
		if sig.Where != nil && mentionsPlace(sig.Where, x) {
			return ""
		}
		if mentionsPlace(sig.Ensures, x) {
			return ""
		}
		body = substFree(body, x, App(Name(SRefName), Str(slots[k])))
		k++
	}
	made[key] = v
	p.Sigs[v] = &vs
	p.Order = append(p.Order, v)
	p.Defs[v] = Fn(params, slotCalls(p, body, cellParams, made))
	return v
}

// mentionsPlace says a formula names x or a component of it.
func mentionsPlace(t *Term, x string) bool {
	if t == nil {
		return false
	}
	if t.Kind == KName && (t.Name == x || strings.HasPrefix(t.Name, x+".")) {
		return true
	}
	for _, k := range t.Kids {
		if mentionsPlace(k, x) {
			return true
		}
	}
	return false
}

// PlantSlotInlined specializes no definition to the slot it is lent, as before: each is inlined at every call
// (TestAWindowKeepsATable).
var PlantSlotInlined bool

// intoTail is a write-back's body, ((fn (#_) … #cr) (set x #v)), with the result taken
// apart by k at its end.
func intoTail(t, k *Term) *Term {
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KFn {
		return App(Fn(t.Kids[0].Params, intoTail(t.Kids[0].Body(), k)), t.Kids[1])
	}
	return App(t, k)
}

// PlantVariantHidesLent leaves the scope of a buffer inside a value variant, where the
// state translation does not read it: a definition lent a cell and a buffer is refused
// (TestARecordIsAResultBesideOthers).
var PlantVariantHidesLent bool

// PlantCellProductOutside leaves a cell's write-back inside the product a call answers,
// as before: a definition that writes a place and answers several results is refused
// where it is called (TestARecordIsAResultBesideOthers).
var PlantCellProductOutside bool

// valueVariant is f's value variant, made once: each cell parameter s a
// value s#in held in a local cell s, and the result the tuple of f's result
// and each s's last value, claimed in its set.
func valueVariant(p *Program, f string, at []int, orig map[string]*Term, variants map[string]string) (string, error) {
	if v, ok := variants[f]; ok {
		return v, nil
	}
	d, sig := orig[f], p.Sigs[f]
	if d == nil || sig == nil {
		return "", fmt.Errorf("%s has a cell parameter and no definition of the program's", f)
	}
	v := f + ValueVariantSuffix
	params := append([]string(nil), d.Params...)
	vs := *sig
	vs.Params = append([]SigParam(nil), sig.Params...)
	vs.Result, vs.Results, vs.Unstated = "any", nil, true
	vs.Ensures = nil
	rest := []*Term{Name("#cr")}
	for _, i := range at {
		s := d.Params[i]
		set := CellElem(sig.Params[i].Type)
		params[i] = s + "#in"
		vs.Params[i] = SigParam{Name: params[i], Type: set}
		rest = append(rest, cellClaim(f, i, s, set))
	}
	// THE BUFFERS IT BORROWS ARE THE VARIANT'S, their scope outermost, where the state
	// translation reads what a definition borrows (BorrowsOf)
	d0 := d.Body()
	var lent *Term
	if isBorrowScope(d0) && !PlantVariantHidesLent {
		lent, d0 = d0, d0.Kids[len(d0.Kids)-1].Body()
	}
	body := App(Fn([]string{"#cr"}, tupleOf(rest)), d0)
	for k := len(at) - 1; k >= 0; k-- {
		s := d.Params[at[k]]
		body = App(Name(CellName), Name(s+"#in"), Fn([]string{s}, body))
	}
	if lent != nil {
		n := len(lent.Kids) - 1
		body = &Term{Kind: KApp, Kids: append(append([]*Term(nil), lent.Kids[:n]...), Fn(lent.Kids[n].Params, body))}
	}
	if vs.Where != nil {
		ren := map[string]*Term{}
		for _, i := range at {
			ren[d.Params[i]] = Name(d.Params[i] + "#in")
		}
		vs.Where = substNames(vs.Where, ren)
	}
	p.Defs[v] = Fn(params, body)
	p.Sigs[v] = &vs
	p.Order = append(p.Order, v)
	variants[f] = v
	return v, nil
}

// substNames replaces each free name of ren in t.
func substNames(t *Term, ren map[string]*Term) *Term {
	if t == nil {
		return nil
	}
	for n, v := range ren {
		t = substFree(t, n, v)
	}
	return t
}

// PlantPlaceReadWhereLent reads a cell parameter where a definition lends it on, as before: the callee is given a value
// and the program refused (TestTinyRetroPadFindsAndReplaces).
var PlantPlaceReadWhereLent bool

// rewriteCellParams is a body with each cell parameter's reads and writes made
// a reference's: p ↦ (#deref p), p.l ↦ (#get "l" (#deref p)), (set p v) ↦
// (#setref p v).
func rewriteCellParams(t *Term, ps map[string]bool, cells map[string][]int) *Term {
	switch t.Kind {
	case KName:
		if ps[t.Name] {
			return App(Name(DerefPName), t)
		}
		if i := strings.Index(t.Name, "."); i > 0 && ps[t.Name[:i]] {
			r := App(Name(DerefPName), Name(t.Name[:i]))
			for _, l := range strings.Split(t.Name[i+1:], ".") {
				r = App(Name(GetName), Str(l), r)
			}
			return r
		}
		return t
	case KFn:
		inner := map[string]bool{}
		for k, v := range ps {
			inner[k] = v
		}
		for _, x := range t.Params {
			delete(inner, x)
		}
		return Fn(t.Params, rewriteCellParams(t.Body(), inner, cells))
	case KApp:
		if headIs(t, "set") && len(t.Kids) == 3 && t.Kids[1].Kind == KName && ps[t.Kids[1].Name] {
			return App(Name(SetRefName), t.Kids[1], rewriteCellParams(t.Kids[2], ps, cells))
		}
		if headIs(t, SAddrName) && len(t.Kids) == 2 && t.Kids[1].Kind == KName && ps[t.Kids[1].Name] {
			return t
		}
		kids := make([]*Term, len(t.Kids))
		at := map[int]bool{}
		if t.Kids[0].Kind == KName && !PlantPlaceReadWhereLent {
			for _, i := range cells[t.Kids[0].Name] {
				at[i+1] = true
			}
		}
		for i, k := range t.Kids {
			if at[i] && k.Kind == KName && ps[k.Name] {
				kids[i] = k // lent on: the place itself, and not what it holds
				continue
			}
			kids[i] = rewriteCellParams(k, ps, cells)
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	return t
}

// slotScopes finds each cell scope of t whose cell a λ at a record's field
// captures, and makes the cell a slot.
func slotScopes(p *Program, q string, t *Term, cellParams map[string][]int, n *int) (*Term, error) {
	if t == nil || len(t.Kids) == 0 {
		return t, nil
	}
	if t.Kind == KFn {
		b, err := slotScopes(p, q, t.Body(), cellParams, n)
		if err != nil {
			return nil, err
		}
		return Fn(t.Params, b), nil
	}
	if isCellScope(t) && t.Kids[0].Name == CellName {
		lam := t.Kids[2]
		x := lam.Params[0]
		body := lam.Body()
		ctype := p.hostCells[q+"\x00"+x]
		if capturedAtField(body, x) || p.keptCells[q+"\x00"+x] {
			set, err := ctype, error(nil)
			if ctype == "" {
				set, err = slotSet(p, body, x, cellParams)
			} else if !passedAtNone(p, body, x, cellParams) {
				set, err = slotSet(p, body, x, cellParams)
				if err == nil && set != ctype {
					err = fmt.Errorf("the cell %s is a struct a host keeps, %s, and is passed to a cell parameter of %s: "+
						"one state has one set", Spell(x), ShowSet(ctype), ShowSet(set))
				}
			}
			if err != nil {
				return nil, err
			}
			*n++
			name := fmt.Sprintf("%s~slot%d", strings.NewReplacer("/", "_", ".", "_", "-", "_").Replace(q), *n)
			if ctype != "" {
				name, err = p.hostSlotName(name, ctype, x, t.Kids[1])
			} else {
				name, err = p.slotName(name, set, x, t.Kids[1])
			}
			if err != nil {
				return nil, err
			}
			p.Slots[name] = set
			body = fieldLambdas(body, x, func(l *Term) *Term { return App(Name(CbFnName), l) })
			outer := name
			if PlantSlotUnshared {
				outer = name + "x"
				p.Slots[outer] = set
				body = fieldLambdas(body, x, func(l *Term) *Term { return slotRewrite(l, x, name, cellParams) })
			}
			b := slotRewrite(body, x, outer, cellParams)
			b, err = slotScopes(p, q, b, cellParams, n)
			if err != nil {
				return nil, err
			}
			init, err := slotScopes(p, q, t.Kids[1], cellParams, n)
			if err != nil {
				return nil, err
			}
			if PlantSlotUnshared {
				b = App(Fn([]string{"#_"}, b), App(Name(SSetName), Str(outer), App(Name(SGetName), Str(name))))
			}
			if IsTableSlot(name) {
				init = allocFields(init)
			}
			set0 := App(Fn([]string{"#_"}, b), App(Name(SSetName), Str(name), init))
			if ctype != "" {
				// the struct's own constants first: its size, its buffers' addresses and lengths
				return App(Fn([]string{"#_"}, set0), App(Name(HostSlotName(name, "init")))), nil
			}
			return set0, nil
		}
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		x, err := slotScopes(p, q, k, cellParams, n)
		if err != nil {
			return nil, err
		}
		kids[i] = x
	}
	return &Term{Kind: t.Kind, Kids: kids}, nil
}

// recordComponents is the index of a record value's first component in t's
// kids, ok false where t is none: a record value, (#rec L e…), or the reader's
// builder, ((fn (#rc…) (#rec L #rc…)) e…), whose arguments are the components.
func recordComponents(t *Term) (int, bool) {
	if t.Kind != KApp || len(t.Kids) < 2 {
		return 0, false
	}
	if t.Kids[0].Kind == KName && t.Kids[0].Name == RecName && len(t.Kids) > 2 {
		return 2, true
	}
	if f := t.Kids[0]; f.Kind == KFn && len(f.Params) == len(t.Kids)-1 {
		if b := f.Kids[0]; b.Kind == KApp && len(b.Kids) > 0 && b.Kids[0].Kind == KName && b.Kids[0].Name == RecName {
			return 1, true
		}
	}
	return 0, false
}

// capturedAtField says x occurs free in a λ that is a component of a record
// value: the λ at a callback's field (ADR 0133 item 4).
func capturedAtField(t *Term, x string) bool {
	if at, ok := recordComponents(t); ok {
		for _, c := range t.Kids[at:] {
			if c.Kind == KFn && mentionsFree(c, x) || isCbFn(c) && mentionsFree(c.Kids[1], x) {
				return true
			}
		}
	}
	if t.Kind == KFn {
		for _, p := range t.Params {
			if p == x {
				return false
			}
		}
		return capturedAtField(t.Body(), x)
	}
	for _, k := range t.Kids {
		if capturedAtField(k, x) {
			return true
		}
	}
	return false
}

// PlantCbFnMarkedTwice marks a λ once for each cell it captures, as before: a window procedure over two cells is
// refused as no λ (TestAStructTheHostKeeps).
var PlantCbFnMarkedTwice bool

// fieldLambdas is t with each λ at a record's field that mentions x, marked
// or not, rewritten by f.
func fieldLambdas(t *Term, x string, f func(*Term) *Term) *Term {
	if at, ok := recordComponents(t); ok {
		kids := append([]*Term(nil), t.Kids...)
		for i, c := range kids[at:] {
			switch {
			case c.Kind == KFn && mentionsFree(c, x):
				kids[i+at] = f(c)
			case isCbFn(c) && mentionsFree(c.Kids[1], x):
				// one mark, however many cells the λ captures
				if kids[i+at] = f(c.Kids[1]); !isCbFn(kids[i+at]) || PlantCbFnMarkedTwice {
					kids[i+at] = App(Name(CbFnName), kids[i+at])
				}
			default:
				kids[i+at] = fieldLambdas(c, x, f)
			}
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	if t.Kind == KFn {
		return Fn(t.Params, fieldLambdas(t.Body(), x, f))
	}
	if len(t.Kids) == 0 {
		return t
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = fieldLambdas(k, x, f)
	}
	return &Term{Kind: t.Kind, Kids: kids}
}

// mentionsFree says the λ's body names x, or x.l, free.
func mentionsFree(lam *Term, x string) bool {
	for _, p := range lam.Params {
		if p == x {
			return false
		}
	}
	found := false
	var walk func(t *Term)
	walk = func(t *Term) {
		if found {
			return
		}
		switch t.Kind {
		case KName:
			if t.Name == x || strings.HasPrefix(t.Name, x+".") {
				found = true
			}
		case KFn:
			for _, p := range t.Params {
				if p == x {
					return
				}
			}
			walk(t.Body())
		default:
			for _, k := range t.Kids {
				walk(k)
			}
		}
	}
	walk(lam.Body())
	return found
}

// slotSet is the set of the cell parameters x is passed at: the slot's set,
// one for every such parameter, or a refusal naming the step's form.
func slotSet(p *Program, t *Term, x string, cellParams map[string][]int) (string, error) {
	sets := map[string]bool{}
	var walk func(t *Term)
	walk = func(t *Term) {
		if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName {
			if at, ok := cellParams[resolveDefName(p, t.Kids[0].Name)]; ok {
				sig := p.Sigs[resolveDefName(p, t.Kids[0].Name)]
				for _, i := range at {
					if i+1 < len(t.Kids) && t.Kids[i+1].Kind == KName && t.Kids[i+1].Name == x {
						sets[CellElem(sig.Params[i].Type)] = true
					}
				}
			}
		}
		if t.Kind == KFn {
			walk(t.Body())
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(t)
	if len(sets) == 0 {
		return "", fmt.Errorf("the cell %s, which a function the host keeps captures, is passed to no cell "+
			"parameter, so its set is not stated: pass it to the step, `fn step(s ∈ S inout, …)`, whose S is the "+
			"state's set (ADR 0133 item 6)", Spell(x))
	}
	if len(sets) > 1 {
		var ss []string
		for s := range sets {
			ss = append(ss, ShowSet(s))
		}
		sort.Strings(ss)
		return "", fmt.Errorf("the cell %s is passed to cell parameters of different sets, %s: one state has one set",
			Spell(x), strings.Join(ss, " and "))
	}
	for s := range sets {
		return s, nil
	}
	return "", nil
}

// resolveDefName is a call's head as the program's definitions name it.
func resolveDefName(p *Program, n string) string {
	if _, ok := p.Defs[n]; ok {
		return n
	}
	return n
}

// slotRewrite is the scope's body with x made slot n: a write a store, a read
// a load, the cell at a cell parameter its reference.
func slotRewrite(t *Term, x, n string, cellParams map[string][]int) *Term {
	switch t.Kind {
	case KName:
		if t.Name == x {
			return App(Name(SGetName), Str(n))
		}
		if strings.HasPrefix(t.Name, x+".") {
			r := App(Name(SGetName), Str(n))
			for _, l := range strings.Split(t.Name[len(x)+1:], ".") {
				r = App(Name(GetName), Str(l), r)
			}
			return r
		}
		return t
	case KFn:
		for _, p := range t.Params {
			if p == x {
				return t
			}
		}
		return Fn(t.Params, slotRewrite(t.Body(), x, n, cellParams))
	case KApp:
		if headIs(t, "set") && len(t.Kids) == 3 && t.Kids[1].Kind == KName && t.Kids[1].Name == x {
			return App(Name(SSetName), Str(n), slotRewrite(t.Kids[2], x, n, cellParams))
		}
		if headIs(t, SAddrName) && len(t.Kids) == 2 && t.Kids[1].Kind == KName && t.Kids[1].Name == x {
			return App(Name(SAddrName), App(Name(SRefName), Str(n)))
		}
		kids := make([]*Term, len(t.Kids))
		kids[0] = slotRewrite(t.Kids[0], x, n, cellParams)
		at := map[int]bool{}
		if t.Kids[0].Kind == KName {
			for _, i := range cellParams[t.Kids[0].Name] {
				at[i] = true
			}
		}
		for i, k := range t.Kids[1:] {
			if at[i] && k.Kind == KName && k.Name == x {
				kids[i+1] = App(Name(SRefName), Str(n))
				continue
			}
			kids[i+1] = slotRewrite(k, x, n, cellParams)
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	return t
}

// slotStep is the reducer's rule for the slot forms (above), ok false where
// none applies: kept out of normalizeStep, whose frame every step stacks.
//
//go:noinline
func (e *Env) slotStep(op *Term, args []*Term) (*Term, bool, error) {
	switch op.Name {
	case SAddrName:
		if len(args) == 1 && isSRef(args[0]) {
			return App(Name(HostSlotName(args[0].Kids[1].Str, "addr"))), true, nil
		}
		if len(args) == 1 && args[0].Kind != KName && args[0].Kind != KBound {
			return nil, true, fmt.Errorf("a host keeps the address of the struct it is given here, and %s is a value "+
				"(ADR 0191): it takes a cell of the entry point's own block", ShowTerm(args[0]))
		}
	case DerefPName:
		if len(args) == 1 && isSRef(args[0]) {
			return App(Name(SGetName), args[0].Kids[1]), true, nil
		}
		if len(args) == 1 && args[0].Kind != KName && args[0].Kind != KBound {
			return nil, true, fmt.Errorf("a definition's cell parameter takes a cell in scope, or a callback's "+
				"captured cell (ADR 0133 item 6); %s is a value, and a write to it would reach nothing",
				ShowTerm(args[0]))
		}
	case SetRefName:
		if len(args) == 2 && isSRef(args[0]) {
			return App(Name(SSetName), args[0].Kids[1], args[1]), true, nil
		}
		if len(args) == 2 && args[0].Kind != KName && args[0].Kind != KBound {
			return nil, true, fmt.Errorf("a definition's cell parameter takes a cell in scope (ADR 0133 item 6); "+
				"%s is a value", ShowTerm(args[0]))
		}
	case SGetName:
		if len(args) >= 1 && args[0].Kind == KStr {
			ty, ok := e.Slots[args[0].Str]
			if !ok {
				return nil, true, fmt.Errorf("slot %s has no set", args[0].Str)
			}
			if IsRecord(ty) {
				path := ""
				if len(args) == 2 {
					path = args[1].Str
				}
				return hostSlotRead(args[0].Str, ty, path), true, nil
			}
			return hostLeafRead(args[0].Str, 0, ty), true, nil
		}
	case SSetName:
		if len(args) == 2 && args[0].Kind == KStr {
			n := args[0].Str
			ty, ok := e.Slots[n]
			if !ok {
				return nil, true, fmt.Errorf("slot %s has no set", n)
			}
			if IsRecord(ty) {
				return hostSlotWrite(n, ty, args[1]), true, nil
			}
			// let t = v in its store, claimed in its set
			return App(Fn([]string{"#sv"}, App(Fn([]string{"#_"}, tupleOf(nil)), hostLeafWrite(n, 0, leaf{ty: ty}, Name("#sv")))), args[1]), true, nil
		}
	}
	return nil, false, nil
}

// isCbFn says t is a λ marked as a callback's, (#cbfn λ).
func isCbFn(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == CbFnName && t.Kids[1].Kind == KFn
}

func isSRef(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == SRefName && t.Kids[1].Kind == KStr
}

// cellClaim is cell s's last value claimed in its set, where a definition lent it hands it
// back: a range's mark, and of a set that is no range what a call owes of an argument
// (ADR 0154, 0170), its sort the type checker's and a table's elements the formula's.
func cellClaim(f string, i int, s, set string) *Term {
	if IsRecord(set) && !PlantRecordClaimedWhole {
		// a claim on a product is one on each component
		var of func(set string, v *Term, name string) *Term
		of = func(set string, v *Term, name string) *Term {
			if !IsRecord(set) {
				return cellLeafClaim(f, i, name, set, v)
			}
			labels, types := RecordFields(set)
			kids := []*Term{Name(RecName), Str(strings.Join(labels, " "))}
			for j, l := range labels {
				kids = append(kids, of(types[j], App(Name(GetName), Str(l), v), name+"."+l))
			}
			return &Term{Kind: KApp, Kids: kids}
		}
		return of(set, Name(s), s)
	}
	return cellLeafClaim(f, i, s, set, Name(s))
}

// PlantRecordClaimedWhole claims a lent record whole, as before: a tuple no range bounds, so a
// definition that writes a component with a value it computes is refused (TestAComponentsWriteIsItsOwn).
var PlantRecordClaimedWhole bool

func cellLeafClaim(f string, i int, s, set string, v *Term) *Term {
	if _, _, isRange := IntRangeBig(set); isRange || set == "int" || IsRecord(set) || PlantCellClaimIsARange {
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(ClaimDef), Str(s), Str(set), v}}
	}
	claim := App(Name(SortClaimName), Str(set), Name("#cc"), Str(fmt.Sprint(i+1)))
	return App(Fn([]string{"#cc"}, App(Name(RequireWhereName), Str(f), claim, Name("#cc"))), v)
}

// PlantCellClaimIsARange marks every lent cell's value as a range's, as before: a String's,
// a Bool's or a table's is decided by nothing and the call refused (TestALentCellOfAnySet).
var PlantCellClaimIsARange bool

// slotClaim is v claimed in the leaf's set, decided where it is written.
func slotClaim(name, ty string, v *Term) *Term {
	// a set that is no range is the type checker's to decide, as a call's argument's is
	if _, _, isRange := IntRangeBig(ty); !isRange && ty != "int" && !PlantCellClaimIsARange {
		claim := App(Name(SortClaimName), Str(ty), Name("#cc"), Str("1"))
		return App(Fn([]string{"#cc"}, App(Name(RequireWhereName), Str(name), claim, Name("#cc"))), v)
	}
	return &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(ClaimDef), Str(name), Str(ty), v}}
}

// SlotLeaves are slot n's leaves' sets, canonical order: what each leaf's
// primitive reads and writes.
func SlotLeaves(ty string) []string {
	if !IsRecord(ty) {
		return []string{ty}
	}
	return RecordLeafTypes(ty)
}

// CellParamsAsRefs is t with a cell parameter's read and write, (#deref-p p) and
// (#setref p v), spelled as the reference's: what a definition decided on its body
// alone is lowered from, its parameter a cell no scope holds.
func CellParamsAsRefs(t *Term) *Term {
	if t == nil || PlantCellParamUnlowered {
		return t
	}
	if t.Kind == KName {
		switch t.Name {
		case DerefPName:
			return Name(DerefName)
		case SetRefName:
			return Name(StoreRefName)
		}
		return t
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = CellParamsAsRefs(k)
	}
	return &out
}

// PlantCellParamUnlowered leaves a cell parameter's operations unread where a
// definition's claim is decided, as before: one that writes a place and declares what
// it returns is refused in the compiler's words (TestARecordIsAResultBesideOthers).
var PlantCellParamUnlowered bool
