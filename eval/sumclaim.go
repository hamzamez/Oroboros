package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A VARIANT'S CLAIM IS ITS PAYLOADS', each under its tag (ADR 0042, 0165, 0197; specj-2026-12-12). S = Σ_c A_c is held as its tag and
// one slot per payload type, and
//
//	v ∈ S   ⇔   ∧_j (tag(v) ∈ C_j ⇒ slot_j(v) ∈ A_j)        C_j the constructors whose payload slot j holds
//
// an unselected slot saying nothing: no program reads it. One formula, by recursion on the set, for a parameter's claim at a call, a
// result's at its definition and a component of either. Before, `Option` alone was owed at a call, by a rule of its own, so
// `t[g(result.'ok(n))]` at g(r ∈ result.Result(0..3, Int)) read past t's end; a variant inside a product or a variant was owed nowhere;
// and a result's slots were claimed whatever the tag, so 'none was no element of Option(1..9).

// variant is a variant's set taken apart: its slots' sets, and each slot's constructors, a tag and its name.
type variant struct {
	slots []string
	of    [][]ctor
	// unit says of each slot that its payload is the unit's, whose slot is an integer's, 0 (data.md §3.6)
	unit []bool
}

type ctor struct {
	tag  int64
	name string
}

// variant is the variant a set is, ok false for any other set.
func (pr *Program) variant(ty string) (variant, bool) {
	head, args, applied := core.Applied(ty)
	if !applied {
		head = ty
	}
	s := pr.Sums[head]
	if head == "option" && applied {
		s = core.OptionSum()
	}
	if s == nil || len(s.Params) != len(args) {
		return variant{}, false
	}
	v := variant{slots: s.SlotTypes(args)}
	v.of, v.unit = make([][]ctor, len(v.slots)), make([]bool, len(v.slots))
	sets := s.Payloads(args)
	for i, c := range s.Variants {
		if j := s.SlotOf(c.Name); j >= 0 && (sets[c.Name] == core.UnitType || c.Payload == core.UnitType) {
			v.unit[j] = true
		}
		if j := s.SlotOf(c.Name); j >= 0 {
			v.of[j] = append(v.of[j], ctor{int64(i), c.Name})
		}
	}
	return v, true
}

// PlantVariantSaysNothing claims nothing of a variant but an option at a call, as before (TestAVariantsClaimIsItsPayloads).
var PlantVariantSaysNothing bool

// selects is tag ∈ C_j, a formula.
func (e *ev) selects(tag Val, cs []ctor) *ir.Prop {
	if t, ok := intOf(tag); ok {
		for _, c := range cs {
			if t.IsInt64() && t.Int64() == c.tag {
				return ir.True
			}
		}
		return ir.Neg(ir.True)
	}
	var ps []*ir.Prop
	for _, c := range cs {
		ps = append(ps, ir.Cmp("eq", e.termOf(tag), ir.Const(c.tag)))
	}
	return ir.Any(ps...)
}

// inVariant is v ∈ S as a formula.
func (e *ev) inVariant(v Val, vr variant) *ir.Prop {
	t, ok := e.read(v).(tup)
	if !ok || len(t.vs) != len(vr.slots)+1 {
		panic(undecided{"a variant is " + kind(v)})
	}
	var ps []*ir.Prop
	for j, ty := range vr.slots {
		if len(vr.of[j]) == 0 || !e.prog.saysOf(ty) {
			continue
		}
		sel := e.selects(t.vs[0], vr.of[j])
		if sel.K == ir.PFalse {
			continue
		}
		p := e.read(t.vs[j+1])
		if _, none := p.(absent); none { // no constructor that fills it was met, so it is selected on no path
			ps = append(ps, ir.Neg(sel))
			continue
		}
		ps = append(ps, ir.Any(ir.Neg(sel), e.inSet(p, ty)))
	}
	return ir.All(ps...)
}

// payloads owes a variant's payloads' sets at a call or at a binder: where the tag is known, its payload's as any argument's set is,
// the payload then in it; where it is known only at run time, the formula, and the payload as it came.
func (e *ev) payloads(w tup, vr variant, def, param string) Val {
	out := append([]Val(nil), w.vs...)
	tag, known := intOf(w.vs[0])
	if PlantVariantSaysNothing && !(len(vr.slots) == 1 && len(vr.of[0]) == 1 && vr.of[0][0].name == "some") {
		return w // an option alone was owed
	}
	for j, ty := range vr.slots {
		if len(vr.of[j]) > 0 && e.on.no != 0 {
			e.partAt(param)
			if _, none := e.read(w.vs[j+1]).(absent); none || known && !slices.ContainsFunc(vr.of[j], func(c ctor) bool { return tag.IsInt64() && tag.Int64() == c.tag }) {
				e.nothingIn("'" + vr.of[j][0].name)
			}
		}
		if known {
			for _, c := range vr.of[j] {
				if tag.IsInt64() && tag.Int64() == c.tag {
					if len(vr.unit) > j && vr.unit[j] {
						ty = core.UnitType // its slot is a word, and what is given is (): 'some(()) was no Option(())
					}
					at := param + "'" + c.name // said as the old compiler said it: `o'some`
					was := e.into("'" + vr.of[j][0].name)
					e.on.root = at
					out[j+1] = e.intoSet(w.vs[j+1], ty, def, at)
					e.on = was
				}
			}
			continue
		}
		if PlantVariantSaysNothing && core.ArrayElem(ty) != "" {
			continue
		}
		if len(vr.of[j]) == 0 {
			continue
		}
		// WHAT KIND A SLOT HOLDS DOES NOT WAIT FOR THE TAG: a slot is written by its own constructors alone, so a text in Option(Int)'s is no Option(Int)
		// whichever arm made it. It was asked where the tag is known and nowhere else (payloadparts-2026-12-23). PlantJoinedPayloadsKind.
		if _, none := e.read(w.vs[j+1]).(absent); !none && !PlantJoinedPayloadsKind {
			at := core.ShowParam(def, param+"'"+vr.of[j][0].name)
			if def == core.ClaimDef {
				at = "the claim " + param + "'" + vr.of[j][0].name
			}
			if len(vr.unit) > j && vr.unit[j] {
				ty = core.UnitType
			}
			e.partAt(param + "'" + vr.of[j][0].name)
			e.ofKind(w.vs[j+1], ty, at)
		}
		if !e.prog.saysOf(ty) {
			continue
		}
		one := variant{slots: make([]string, len(vr.slots)), of: make([][]ctor, len(vr.slots))}
		one.slots[j], one.of[j] = ty, vr.of[j]
		at := param + "'" + vr.of[j][0].name
		p, args, why := e.formula(func() Val { return prop{e.inVariant(w, one)} })
		if p == nil {
			e.refuse("%s in %s is not decided: %s", core.ShowParam(def, at), core.ShowSet(ty), why)
		}
		said := fmt.Sprintf("%s is in %s", core.ShowParam(def, at), core.ShowSet(ty))
		say, false_ := said+", which is not proven here", said+", and is given a value outside it"
		if def == core.ClaimDef {
			said = "the claim " + strings.Trim(at, "`") + " ∈ " + core.ShowSet(ty)
			say, false_ = said+" is not proven: "+e.what(p, args)+" does not follow", said+" is false"
		}
		e.partAt(at)
		was := e.deep
		e.deep = true
		e.requireSaying(p, args, def, e.what(p, args)+" at "+at, say, false_)
		e.deep = was
	}
	return w.with(out)
}

// PlantJoinedPayloadsKind asks a payload's kind only where the tag is known while compiling (TestAPayloadOfSeveralPartsIsTheVariantsParameter).
var PlantJoinedPayloadsKind bool

// armSaid is a value in a message of what a choice or a body gives: a variant's by its set, a product's by its size, any other's set.
func (e *ev) armSaid(x Val) string {
	if t, ok := e.read(x).(tup); ok {
		return e.tupleSaid(t)
	}
	if r, ok := e.read(x).(rec); ok { // `a record and another a record` said nothing of what differs
		said := make([]string, len(r.vs))
		for i, v := range r.vs {
			said[i] = r.labels[i] + " ∈ " + e.armSaid(v)
		}
		return "record { " + strings.Join(said, ", ") + " }"
	}
	return e.hostSetOfVal(x)
}

// denotes is the set a set's name is on the target (ADR 0073), at any depth: `windef.POINT` its record, `Array(minwindef.BYTE)` a table of
// 0..255. A name of a range alone was read so, and a record's was read as written, a set of which nothing was claimed: g(p ∈ windef.POINT)
// took x = 2^33 (specj-2026-12-12). A cell of a C struct keeps its name, which is its layout's. PlantSetNameUnfolded.
func (pr *Program) denotes(ty string) string {
	if PlantSetNameUnfolded || ty == "" || core.IsCell(ty) {
		return ty
	}
	if u, ok := pr.unfolded[ty]; ok {
		return u
	}
	u := pr.Target.UnfoldType("", ty)
	if u == "" || PlantCompositeNameKept && !strings.HasPrefix(u, "int") {
		u = ty
	}
	if pr.unfolded == nil {
		pr.unfolded = map[string]string{}
	}
	pr.unfolded[ty] = u
	return u
}

// PlantCompositeNameKept reads a name of a record, a table or an option as written, as before (TestANamedCompositeIsItsSet).
var PlantCompositeNameKept bool
