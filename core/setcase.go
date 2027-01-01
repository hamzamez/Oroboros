package core

import (
	"fmt"
	"maps"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A DEFINITION BY THE CASES OF ITS SET (docs/parts-research.md, ADR 0317). `case S { Int -> …; Array(T) -> …; A × B -> …; record { l ∈ T } -> …; 'c(T) -> … }` in a definition over the set S has an arm for each
// way a set is made. S is given while compiling (family.go), so one arm is the body: a fold over the tree a set is (Hinze 2000, polytypic programming). An arm that is a set, `0..255 -> …`, is S ⊆ 0..255 (ADR 0314).
//
// The tree is applications and λs, which every walker has: (#cases (#setof "S") (#arm "KIND" F) …), F the λ of what the arm's pattern names, each a set. Of a record's arm, whose l and T are of each field in turn,
// nothing is bound but in what goes over the fields: `array { e : l }` is (#eachpart λ(l, T). e), `record { l : e }` (#recpart λ(l, T). e), and x.l there (#getpart l x). Of a variant's, `case x { 'c -> d; 'c(y) -> e }`
// is (#tagpart x d λ(c, T, y). e), d under λ(c); and of a text, `case w { 'c -> d; 'c(U) -> e; else -> f }`, where w names the constructor and none need be named, (#tagnamed w f d λ(c, U). e): so a value is made, as the first takes one apart.
// `'c` in what an arm gives is the constructor itself, (#thetag c). The arm is chosen, and these are written out, where the member is made (eval/setcase.go).
const (
	CasesName    = "#cases"
	ArmName      = "#arm"
	EachPartName = "#eachpart"
	RecPartName  = "#recpart"
	GetPartName  = "#getpart"
	TagPartName  = "#tagpart"
	TagNamedName = "#tagnamed"
	TheTagName   = "#thetag"
	InGivenName  = "#ingiven" // e ∈ S, S a set the definition is given
)

// The kinds of an arm.
const (
	ArmElse   = "else"
	ArmIs     = "is" // its set is beside it
	ArmTable  = "table"
	ArmProd   = "product"
	ArmRecord = "record"
	ArmTag    = "tag"
	ArmOf     = "of"   // a variant of sets, `Option(T)`, its text beside it
	ArmGrid   = "grid" // the numbers with k places, `D(k, T)`, or with the denominator d, `fixed(d, T)`, the former's name beside it: k is a whole number and T a range
)

// part is what a label of an arm's pattern names with it: its set, and whether it is a tag.
type part struct {
	set string
	tag bool
}

// setCase reads the arms of a case on the set s, its word and name read.
func (p *parser) setCase(s string) (Tail, error) {
	line := p.toks[max(p.i-1, 0)].line
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	out := &Apply{Fn: &Var{Name: CasesName}, Args: []Expr{setAsValue(p.set(&Var{Name: s}))}}
	for last := false; ; {
		p.endOfStatement()
		if p.accept("}") {
			break
		}
		if last {
			return nil, p.errorf("an arm after `else`, which takes every set there is")
		}
		arm, err := p.setArm()
		if err != nil {
			return nil, err
		}
		last = arm.Args[0].(*Lit).T.Str == ArmElse
		out.Args = append(out.Args, arm)
	}
	p.close()
	if len(out.Args) == 1 {
		return nil, p.errorf("a `case` has at least one arm, `SET -> VALUE`: with none it has no value")
	}
	markLine(out, line)
	return out, nil
}

func setAsValue(s Expr) Expr { return &Apply{Fn: &Var{Name: SetOfName}, Args: []Expr{s}} }

// setArm is one arm: its pattern, what it names, and its value with those names bound.
func (p *parser) setArm() (*Apply, error) {
	line := p.peek().line
	arm := func(kind string, more ...Expr) *Apply {
		return &Apply{Fn: &Var{Name: ArmName}, Args: append([]Expr{&Lit{T: Str(kind)}}, more...)}
	}
	if p.accept("else") {
		b, err := p.setArmBody(nil, nil)
		return arm(ArmElse, b), err
	}
	x, err := p.expr()
	if err != nil {
		return nil, err
	}
	if a, ok := x.(*Apply); ok {
		if v, ok := a.Fn.(*Var); ok {
			names, all := []string{}, len(a.Args) > 0
			for _, k := range a.Args {
				n, free := p.freeSet(k)
				names, all = append(names, n), all && free
			}
			switch {
			case v.Tag:
				if !all || len(names) != 1 || strings.Contains(v.Name, ".") {
					return nil, p.errorf("a variant's arm is `'c(T)`, c its constructor's name and T what that holds, each in turn; one constructor alone is asked of the value, `case x { … }`")
				}
				b, err := p.setArmBody(nil, map[string]part{v.Name: {names[0], true}})
				return arm(ArmTag, &Lit{T: Str(v.Name)}, b), err
			case all && p.setName(v.Name) == "array" && len(names) == 1:
				b, err := p.setArmBody(names, nil)
				return arm(ArmTable, b), err
			case all && v.Name == "×":
				if err := distinct(names, "case", line); err != nil {
					return nil, err
				}
				b, err := p.setArmBody(names, nil)
				return arm(ArmProd, b), err
			case all && (v.Name == DecSetName || v.Name == FixedSetName) && len(names) == 2:
				if err := distinct(names, "case", line); err != nil {
					return nil, err
				}
				p.ownName(names[0])
				b, err := p.setArmBody(names[1:], nil)
				if err != nil {
					return nil, err
				}
				l := b.(*Lam)
				return arm(ArmGrid, &Lit{T: Str(v.Name)}, &Lam{Params: names, Body: l.Body}), nil
			case all && isWord(v.Name) && p.setFns[v.Name].params == nil:
				if err := distinct(names, "case", line); err != nil {
					return nil, err
				}
				b, err := p.setArmBody(names, nil)
				return arm(ArmOf, setAsValue(&Apply{Fn: &Var{Name: p.setName(v.Name)}, Args: a.Args}), b), err
			case v.Name == RecSetName && len(a.Args) == 2:
				if n, free := p.freeSet(a.Args[1]); free {
					l := a.Args[0].(*Lit).T.Str
					b, err := p.setArmBody(nil, map[string]part{l: {n, false}})
					return arm(ArmRecord, &Lit{T: Str(l)}, b), err
				}
			}
		}
	}
	if n, free := p.freeSet(x); free {
		return nil, p.errorf("%s is no set here: an arm of a `case` on a set is a set, `Int`, or how one is made, `Array(T)`, `A × B`, `record { l ∈ T }`, `'c(T)`", Spell(n))
	}
	s := p.set(x)
	if err := p.nestedSep(s, false); err != nil {
		return nil, err
	}
	b, err := p.setArmBody(nil, nil)
	return arm(ArmIs, setAsValue(s), b), err
}

// freeSet is whether x is a plain name that names no set here, and so one an arm's pattern gives.
func (p *parser) freeSet(x Expr) (string, bool) {
	v, ok := x.(*Var)
	if !ok || v.Tag || strings.Contains(v.Name, ".") || v.Name == NatSet || p.overSets[v.Name] {
		return "", false
	}
	_, def := p.setDefs[v.Name]
	return v.Name, !def && p.setName(v.Name) == v.Name && LangSetWord(v.Name) == ""
}

// setArmBody reads `-> VALUE`, with sets and labels in scope, and is the λ of the sets.
func (p *parser) setArmBody(sets []string, labels map[string]part) (Expr, error) {
	if err := p.expect("->"); err != nil {
		return nil, err
	}
	defer p.underItsNames()()
	over, ls := p.overSets, p.labels
	defer func() { p.overSets, p.labels = over, ls }()
	p.overSets = maps.Clone(over)
	for _, n := range sets {
		p.ownName(n)
		p.overSets[n] = true
	}
	if labels != nil {
		p.labels = maps.Clone(ls)
		if p.labels == nil {
			p.labels = map[string]part{}
		}
		for l, q := range labels {
			p.ownName(q.set)
			p.overSets[q.set] = true
			p.labels[l] = q
		}
	}
	b, err := p.tail()
	if err != nil {
		return nil, err
	}
	e, ok := b.(Expr)
	if !ok {
		return nil, p.errorf("an arm of a `case` on a set is a value, and does not jump")
	}
	for l, q := range labels {
		if l = Spell(l); !PlantPartNamedAnywhere {
			namesOutside(e, l, func(n string) {
				if err != nil || n != l && n != q.set {
				} else if q.tag {
					err = p.errorf("%s is said here of no constructor: it stands in a `case x { '%s -> …; '%s(y) -> … }`, whose arm is of each in turn", n, l, l)
				} else {
					err = p.errorf("%s is said here of no field: what goes over the fields is `array { e : %s }`, e of each, or `record { %s : e }`", n, l, l)
				}
			})
		}
	}
	if err != nil {
		return nil, err
	}
	if len(sets) > 0 {
		e = &Lam{Params: sets, Body: e}
	}
	return e, nil
}

// PlantPartNamedAnywhere lets a field's name stand where no field is meant, which nothing binds (TestADefinitionIsByTheCasesOfItsSet).
var PlantPartNamedAnywhere bool

// overParts reads the end of `array { e : l }` and of `record { l : e }`, l a label of the arm it stands in: e is of each field.
func (p *parser) overParts(name, l string, e Expr) Expr {
	return &Apply{Fn: &Var{Name: name}, Args: []Expr{&Lam{Params: []string{l, p.labels[l].set}, Body: e}}}
}

// aLabel is whether n is a record's label in the arm being read.
func (p *parser) aLabel(n string) bool {
	q, ok := p.labels[n]
	return ok && !q.tag
}

// tagCase reads the arms of a `case` on a value whose constructors are the label c's of the arm it stands in, its `{` next: `{ 'c -> d; 'c(y) -> e }`, d of a constructor that holds nothing. With an `else` it is of a text, which names a constructor or
// none, and there is no value yet: what stands in `'c(U)` is the set the constructor holds. ok is false where it is no such case.
func (p *parser) tagCase(scrut Expr) (out Expr, ok bool, err error) {
	t := p.peekN(1)
	q, is := p.labels[Unspell(t.text)]
	if t.kind != tTag || !is || !q.tag {
		return nil, false, nil
	}
	c := Unspell(t.text)
	named := p.elseInside()
	p.next()
	p.open(false)
	over := p.overSets
	defer func() { p.overSets = over }()
	var none, held, other Expr
	for {
		p.endOfStatement()
		if p.accept("}") {
			break
		}
		if other != nil {
			return nil, true, p.errorf("an arm after `else`, which takes every text there is")
		}
		if named && p.accept("else") {
			if err := p.expect("->"); err != nil {
				return nil, true, err
			}
			if other, err = p.expr(); err != nil {
				return nil, true, err
			}
			continue
		}
		if p.peek().kind != tTag || Unspell(p.peek().text) != c {
			return nil, true, p.errorf("this case has two arms, of any constructor '%s of the set: `'%s -> …` where it holds nothing and `'%s(y) -> …`", c, c, c)
		}
		p.next()
		y := ""
		if p.accept("(") {
			var err error
			if y, err = p.nameBound("what a constructor holds"); err != nil {
				return nil, true, err
			}
			if err := p.expect(")"); err != nil {
				return nil, true, err
			}
			if named {
				if _, free := p.freeSet(&Var{Name: y}); !free && y != q.set {
					return nil, true, p.errorf("%s is a set already: in a `case` of a text, `'%s(U) -> …` names the set the constructor holds, by a name of its own", Spell(y), c)
				}
				p.overSets = maps.Clone(over)
				p.overSets[y] = true
			}
		}
		if err := p.expect("->"); err != nil {
			return nil, true, err
		}
		e, err := p.expr()
		if err != nil {
			return nil, true, err
		}
		p.overSets = over
		if y == "" && none == nil {
			none = &Lam{Params: []string{c}, Body: e}
		} else if y != "" && held == nil {
			held = &Lam{Params: []string{c, q.set, y}, Body: e}
			if named {
				held = &Lam{Params: []string{c, y}, Body: e}
			}
		} else {
			return nil, true, p.errorf("two arms of one shape: `'%s -> …` is of a constructor that holds nothing, `'%s(y) -> …` of one that holds y", c, c)
		}
	}
	p.close()
	if none == nil || held == nil {
		return nil, true, p.errorf("this case has two arms, `'%s -> …` for a constructor that holds nothing and `'%s(y) -> …` for one that holds something", c, c)
	}
	if named {
		return &Apply{Fn: &Var{Name: TagNamedName}, Args: []Expr{scrut, other, none, held}}, true, nil
	}
	return &Apply{Fn: &Var{Name: TagPartName}, Args: []Expr{scrut, none, held}}, true, nil
}

// elseInside is whether the block that comes has an arm `else` of its own.
func (p *parser) elseInside() bool {
	depth := 0
	for i := p.i; i < len(p.toks); i++ {
		switch t := p.toks[i]; {
		case t.kind == tString:
		case t.text == "{" || t.text == "(" || t.text == "[":
			depth++
		case t.text == "}" || t.text == ")" || t.text == "]":
			if depth--; depth == 0 {
				return false
			}
		case t.text == "else" && depth == 1 && i+1 < len(p.toks) && p.toks[i+1].text == "->":
			return true
		}
	}
	return false
}

// SetsAt is a term with each name of sets the set it is, in what the term holds as text and as a name. A λ of an arm that binds one of the names again has its own.
func SetsAt(t *Term, sets map[string]string, sub func(ty string, sets map[string]string) string) *Term {
	return setsIn(t, func(ty string) string { return sub(ty, sets) })
}

// ArmAt is an arm's λ opened: its set parameters the sets given, a label's a text.
func ArmAt(f *Term, args []*Term, sub func(ty string, sets map[string]string) string) *Term {
	if f.Kind != KFn {
		return f
	}
	sets := map[string]string{}
	for i, a := range args {
		if ty, ok := SetNamed(a.Name); ok && a.Kind == KName {
			sets[f.Params[i]] = ty
		}
	}
	return SetsAt(f.OpenWith(args), sets, sub)
}

// GivenSet is D's spelling of a parameter that is a set, as `_` is of one whose set is not stated.
const GivenSet = "#aset"

// byItsCases is whether the body that comes is by the cases of its parameter n as a set: a `case n {` in it whose first arm is a set's, `Int`, `Array(T)`, `record`, `()`. A header that names n as a set says so already; this is
// for one that does not, `fn fits(S, b ∈ Bytes) (Bool)`. No arm of a case on a value begins so.
func (p *parser) byItsCases(n string) bool {
	if !p.is("{") {
		return false
	}
	depth := 0
	for i := p.i; i < len(p.toks); i++ {
		switch t := p.toks[i]; {
		case t.text == "{" && t.kind != tString:
			depth++
		case t.text == "}" && t.kind != tString:
			if depth--; depth == 0 {
				return false
			}
		case t.kind == tIdent && t.text == "case" && i+3 < len(p.toks) && p.toks[i+1].kind == tIdent && p.toks[i+1].text == n && p.toks[i+2].text == "{":
			a := p.toks[i+3]
			if a.text == "record" || a.text == "(" && i+4 < len(p.toks) && p.toks[i+4].text == ")" {
				return true
			}
			if r, _ := utf8.DecodeRuneInString(a.text); a.kind == tIdent && unicode.IsUpper(r) {
				return true
			}
		}
	}
	return false
}

// caseOnSet are the names of a case on a set, which nothing binds and no program writes.
var caseOnSet = map[string]bool{CasesName: true, ArmName: true, EachPartName: true, RecPartName: true, GetPartName: true, TagPartName: true, TagNamedName: true, TheTagName: true, InGivenName: true}

// RecordOf is a record of the labels, in their order, its parts evaluated in it too (recordFormer).
func RecordOf(labels []string, parts []*Term) *Term {
	ps, args := make([]string, len(parts)), []*Term{Name(RecName), Str(strings.Join(labels, " "))}
	for i := range parts {
		ps[i] = fmt.Sprintf("#rc%d", i)
		args = append(args, Name(ps[i]))
	}
	return App(Fn(ps, App(args[0], args[1:]...)), parts...)
}

// PartsOnly is whether every call of itself in a definition is at a part of its set, as an arm of its case on a set names it: such a one is no recursion of the program's and no function of the logic's. The set is a finite tree,
// a part's smaller, so the members it needs are finitely many, and none calls itself. PlantAnyCallOfItself takes any call for one (TestADefinitionCallsItselfAtAPart).
func PartsOnly(name string, def *Term) bool {
	if def == nil {
		return false
	}
	found, ok := false, true
	var walk func(t *Term, parts [][]bool, called bool)
	walk = func(t *Term, parts [][]bool, called bool) {
		switch {
		case t.Kind == KName && t.Name == name:
			found = true
			ok = ok && (called || PlantAnyCallOfItself)
			return
		case t.Kind == KFn:
			walk(t.Kids[0], append(append([][]bool{}, parts...), make([]bool, len(t.Params))), false)
			return
		case t.Kind != KApp:
			return
		}
		part := false
		for _, k := range t.Kids[1:] {
			if k.Kind == KBound && k.Depth < len(parts) {
				part = part || parts[len(parts)-1-k.Depth][k.Index]
			}
		}
		walk(t.Kids[0], parts, part)
		for i, k := range t.Kids[1:] {
			is := []bool(nil) // which of an arm's λ's names are sets
			if k.Kind == KFn && t.Kids[0].Kind == KName {
				is = make([]bool, len(k.Params))
				switch n := t.Kids[0].Name; {
				case n == ArmName:
					for j := range is {
						is[j] = true
					}
				case n == EachPartName || n == RecPartName || n == TagPartName && i == 2 || n == TagNamedName && i == 3:
					is[1] = true
				default:
					is = nil
				}
			}
			if is != nil {
				walk(k.Kids[0], append(append([][]bool{}, parts...), is), false)
			} else {
				walk(k, parts, false)
			}
		}
	}
	walk(def, nil, false)
	return found && ok
}

// PlantAnyCallOfItself: see PartsOnly.
var PlantAnyCallOfItself bool
