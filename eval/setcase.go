package eval

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
)

// A CASE ON A SET IS CHOSEN WHERE A MEMBER IS MADE (core/setcase.go; docs/parts-research.md): there the set is known, by its text, and of the arms one is left, its names the set's parts. What the arm does with every field is
// written out field by field, and what it does with a constructor's holding is a case on the value, an arm for each. The parts are smaller sets than the set, so a definition that calls itself at a part's set ends
// (core.partsOnly); each such member is made where it is called, as any is.

// PlantFirstArmTaken takes the first arm whatever the set, and PlantPartsReversed goes over the fields from the last (TestADefinitionIsByTheCasesOfItsSet).
var PlantFirstArmTaken, PlantPartsReversed bool

// PlantAnyGridHasPlaces takes the sixtieths for numbers with places (TestAnArmOfNumbersWithAPoint).
var PlantAnyGridHasPlaces bool

// casesAt is a member's term with each case on a set its arm. f is whose it is, for a refusal.
func (e *ev) casesAt(f string, t *core.Term, sub func(string, map[string]string) string) *core.Term {
	var walk func(t *core.Term) *core.Term
	walk = func(t *core.Term) *core.Term {
		if t.Kind == core.KApp && t.Kids[0].Kind == core.KName {
			switch t.Kids[0].Name {
			case core.CasesName:
				return walk(e.armFor(f, t, sub))
			case core.InGivenName:
				return e.inGiven(f, e.prog.denotes(t.Kids[1].Kids[1].Str), walk(t.Kids[2]))
			case core.GetPartName: // its label a text by now
				return core.App(core.Name(core.GetName), core.Str(core.Unspell(t.Kids[1].Str)), walk(t.Kids[2]))
			}
		}
		if len(t.Kids) == 0 {
			return t
		}
		c := *t
		c.Kids = make([]*core.Term, len(t.Kids))
		for i, k := range t.Kids {
			c.Kids[i] = walk(k)
		}
		return &c
	}
	return walk(t)
}

// inGiven is x ∈ S of a set of integers by its ends, x computed once.
func (e *ev) inGiven(f, ty string, x *core.Term) *core.Term {
	lo, hi, ok := endsOf(ty)
	if !ok {
		e.refuse("%s: x ∈ %s is asked of a set of integers, a range", core.ShowName(f), core.ShowSet(ty))
	}
	in := core.Bool(true)
	cmp := func(a, b *core.Term) {
		c := core.App(core.Name("<="), a, b)
		if in.Kind == core.KBool {
			in = c
		} else {
			in = core.App(core.Name("if"), in, c, core.Bool(false))
		}
	}
	if lo != nil {
		cmp(core.IntLiteral(lo.String()), core.Name("#x"))
	}
	if hi != nil {
		cmp(core.Name("#x"), core.IntLiteral(hi.String()))
	}
	return core.App(core.Fn([]string{"#x"}, in), x)
}

func setTerm(ty string) *core.Term { return core.Name(core.SetMark + ty) }

// armFor is the body of a case's arm for its set, the first that is of it.
func (e *ev) armFor(f string, t *core.Term, sub func(string, map[string]string) string) *core.Term {
	ty := e.prog.denotes(t.Kids[1].Kids[1].Str)
	for _, a := range t.Kids[2:] {
		kind, body := a.Kids[1].Str, a.Kids[len(a.Kids)-1]
		at := func(tys ...string) *core.Term {
			args := make([]*core.Term, len(tys))
			for i, ty := range tys {
				args[i] = setTerm(ty)
			}
			return core.ArmAt(body, args, sub)
		}
		switch kind {
		case core.ArmElse:
			return body
		case core.ArmIs:
			is, known := e.prog.included(ty, e.prog.denotes(a.Kids[2].Kids[1].Str))
			if !known {
				e.refuse("whether %s ⊆ %s is not known, which this arm of the case on a set asks: inclusion is decided of sets of numbers, of texts and truth values, and of products, records and tables of those", core.ShowSet(ty), core.ShowSet(a.Kids[2].Kids[1].Str))
			}
			if is || PlantFirstArmTaken {
				return body
			}
		case core.ArmTable:
			if el := core.ArrayElem(ty); el != "" {
				return at(el)
			}
		case core.ArmProd:
			if ps := core.ProdTypes(ty); len(ps) == len(body.Params) {
				return at(ps...)
			}
		case core.ArmGrid:
			if d, lo, hi, ok := core.GridRange(ty); ok {
				k, ten := core.PlacesOf(d)
				if a.Kids[2].Str == core.FixedSetName {
					k, ten = 0, true
				}
				if ten || PlantAnyGridHasPlaces {
					n := core.IntLiteral(d.String())
					if a.Kids[2].Str == core.DecSetName {
						n = core.Int(int64(k))
					}
					return core.ArmAt(body, []*core.Term{n, setTerm(fmt.Sprintf("int %s %s", lo, hi))}, sub)
				}
			}
		case core.ArmRecord:
			if ls, ts := core.RecordFields(ty); ls != nil {
				return overFields(body, a.Kids[2].Str, ls, ts, sub)
			}
		case core.ArmOf:
			of, names, _ := core.Applied(a.Kids[2].Kids[1].Str)
			if head, args, ok := core.Applied(ty); ok && head == of && len(args) == len(names) {
				return at(args...)
			}
		case core.ArmTag:
			if s, args := e.prog.sumOf(ty); s != nil {
				head, _, applied := core.Applied(ty)
				if !applied {
					head = ty
				}
				return overTags(body, a.Kids[2].Str, core.WordsOf(head), s, args, sub)
			}
		}
	}
	e.refuse("%s: its `case` on a set has no arm for %s", core.ShowName(f), core.ShowSet(ty))
	return nil
}

// overParts is t with each NAME-form of the arm whose label is l given to of; an arm within that names l again has its own.
func overParts(t *core.Term, l string, names []string, of func(t *core.Term) *core.Term) *core.Term {
	if t.Kind == core.KApp && t.Kids[0].Kind == core.KName {
		if slices.Contains(names, t.Kids[0].Name) && t.Kids[len(t.Kids)-1].Params[0] == l {
			return of(t)
		}
		if t.Kids[0].Name == core.ArmName && len(t.Kids) == 4 && t.Kids[2].Kind == core.KStr && t.Kids[2].Str == l {
			return t
		}
	}
	if len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = overParts(k, l, names, of)
	}
	return &c
}

func overFields(body *core.Term, l string, labels, sets []string, sub func(string, map[string]string) string) *core.Term {
	return overParts(body, l, []string{core.EachPartName, core.RecPartName}, func(t *core.Term) *core.Term {
		var parts []*core.Term
		for i := range labels {
			if PlantPartsReversed {
				i = len(labels) - 1 - i
			}
			parts = append(parts, core.ArmAt(t.Kids[1], []*core.Term{core.Str(core.Spell(labels[i])), setTerm(sets[i])}, sub))
		}
		if t.Kids[0].Name == core.EachPartName {
			return core.App(core.Name("array"), parts...)
		}
		return core.RecordOf(labels, parts)
	})
}

// PlantFirstTagNamed takes any text for the first constructor's name (TestAConstructorIsMadeByItsName).
var PlantFirstTagNamed bool

// overTags writes a case on a value of variant s, one arm to each constructor: that of number i is chosen by the tag i, and what it holds is in its slot (core/sum.go, caseOf). A case on a text has an arm for each constructor too,
// chosen by its name, and the last for a text that is none's: the names differ, so at most one is taken.
func overTags(body *core.Term, c, prefix string, s *core.Sum, args []string, sub func(string, map[string]string) string) *core.Term {
	holds := s.Payloads(args)
	return overParts(body, c, []string{core.TagPartName, core.TagNamedName}, func(t *core.Term) *core.Term {
		named := t.Kids[0].Name == core.TagNamedName
		none, some := t.Kids[len(t.Kids)-2], t.Kids[len(t.Kids)-1]
		params := []string{"#t"}
		var out *core.Term
		if named {
			out = t.Kids[2]
		} else {
			for j := range s.Slots() {
				params = append(params, core.SlotName(j))
			}
		}
		for i := len(s.Variants) - 1; i >= 0; i-- {
			v := s.Variants[i]
			name := core.Str(core.Spell(v.Name))
			f, is := none, []*core.Term{name}
			if held, ok := holds[v.Name]; v.Payload != "" {
				if !ok {
					held = v.Payload // said by the declaration, and by none of its sets
				}
				if f, is = some, append(is, setTerm(held)); !named {
					is = append(is, core.Name(core.SlotName(s.SlotOf(v.Name))))
				}
			}
			arm := theTag(core.ArmAt(f, is, sub), core.Spell(v.Name), prefix+core.TagSym(v.Name))
			by := core.Int(int64(i))
			if named {
				by = name
			}
			if out == nil || named && i == 0 && PlantFirstTagNamed {
				out = arm
				continue
			}
			out = core.App(core.Name("if"), core.App(core.Name("="), core.Name("#t"), by), arm, out)
		}
		if named {
			return core.App(core.Fn(params, out), t.Kids[1])
		}
		return core.App(t.Kids[1], core.Fn(params, out))
	})
}

// theTag is an arm of the constructor named n with each (#thetag n) that constructor.
func theTag(t *core.Term, n, ctor string) *core.Term {
	if t.Kind == core.KApp && t.Kids[0].Kind == core.KName && t.Kids[0].Name == core.TheTagName && t.Kids[1].Kind == core.KStr && t.Kids[1].Str == n {
		return core.Name(ctor)
	}
	if len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = theTag(k, n, ctor)
	}
	return &c
}

// sumOf is the variant a set is, as it is declared, and the sets it is given.
func (pr *Program) sumOf(ty string) (*core.Sum, []string) {
	head, args, applied := core.Applied(ty)
	if !applied {
		head = ty
	}
	s := pr.Sums[head]
	if head == "option" && applied {
		s = core.OptionSum()
	}
	if s == nil || len(s.Params) != len(args) {
		return nil, nil
	}
	return s, args
}
