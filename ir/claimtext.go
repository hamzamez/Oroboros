package ir

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A CLAIM'S TEXT (ADR 0038, 0203): IR_A's claims are statements, `(require (claim …) %a…)`, and the IR's text is a stage
// whole, Read ∘ Print the identity on it, so the claim's formula and what its refusal says are in the text as they are in
// memory. They had been dropped, a claim read back as `(require)` with no operand (viagen-2026-12-06), since IR_A was a
// stage only memory held.
//
//	claim := (claim [assumed [theorem]] (of S) (what S) (say S) (refuted S) (parts S…) (saypart S) (falsepart S) PROP)
//	PROP  := true | false | (cmp REL E E) | (bool E) | (and P…) | (or P…) | (not P) | (forall S P P) | (exists S P P)
//	       | (set E S)
//	E     := (const S) | (arg N) | (var S) | (add E E) | (sub E E) | (mul E E) | (div E E) | (rem E E) | (mod E E)
//	       | (len E) | (at E E) | (sym S E…) | (ite P E E)
//	       | (spec S (params S…) P [(of P [P])] E E…), a spec applied, where its arguments are in their sets, what is so of its value, and of what is asked for that, and its equation the first E, in
//	         which (sym S E…) is the spec
//
// S is a string; a constant is its decimal in a string, any size.

// PlantSpecsLawsUnwritten writes that a spec's values lie in its set and not of what functions (TestASpecsSetIsReadBack).
var PlantSpecsLawsUnwritten bool

// PlantSpecUnprinted writes a spec's application as a symbol's, its equation lost (TestWhatIsProvenOfASpecIsTrue).
var PlantSpecUnprinted bool

// PlantClaimUnprinted prints a claim's require as its operands alone, as the text had (TestAClaimIsReadBackWhole).
var PlantClaimUnprinted bool

var exprOps = map[ExprKind]string{EAdd: "add", ESub: "sub", EMul: "mul", EDiv: "div", ERem: "rem", EMod: "mod", EAt: "at"}

func claimText(c *Claim) string {
	var b strings.Builder
	b.WriteString("(claim")
	if c.Assumed {
		b.WriteString(" assumed")
	}
	if c.Theorem {
		b.WriteString(" theorem")
	}
	field := func(name, v string) {
		if v != "" {
			b.WriteString(" (" + name + " " + quote(v) + ")")
		}
	}
	field("of", c.Of)
	field("what", c.What)
	field("say", c.Say)
	field("refuted", c.False)
	if len(c.Parts) > 0 {
		b.WriteString(" (parts")
		for _, p := range c.Parts {
			b.WriteString(" " + quote(p))
		}
		b.WriteString(")")
	}
	field("saypart", c.SayPart)
	field("falsepart", c.FalsePart)
	b.WriteString(" " + propText(c.P) + ")")
	return b.String()
}

// Same is whether two claims, each over its statement's operands, say one thing: one formula, owed by both or believed by both.
func (c *Claim) Same(d *Claim) bool {
	if c == nil || d == nil {
		return c == d
	}
	return c.Assumed == d.Assumed && propText(c.P) == propText(d.P)
}

func propText(p *Prop) string { return specsOpen{}.prop(p) }

// specsOpen are the specs whose equation is being written: an application inside one names it, and one outside carries it.
type specsOpen []*Spec

func (o specsOpen) prop(p *Prop) string {
	if p == nil {
		return "true"
	}
	subs := func(head string) string {
		parts := []string{head}
		for _, s := range p.Subs {
			parts = append(parts, o.prop(s))
		}
		return "(" + strings.Join(parts, " ") + ")"
	}
	switch p.K {
	case PTrue:
		return "true"
	case PFalse:
		return "false"
	case PCmp:
		return "(cmp " + p.Rel + " " + o.expr(p.L) + " " + o.expr(p.R) + ")"
	case PBool:
		return "(bool " + o.expr(p.L) + ")"
	case PAnd:
		return subs("and")
	case POr:
		return subs("or")
	case PNot:
		return subs("not")
	case PForall:
		return "(forall " + quote(p.X) + " " + o.prop(p.Subs[0]) + " " + o.prop(p.Subs[1]) + ")"
	case PExists:
		return "(exists " + quote(p.X) + " " + o.prop(p.Subs[0]) + " " + o.prop(p.Subs[1]) + ")"
	case PSet:
		return "(set " + o.expr(p.L) + " " + quote(p.X) + ")"
	}
	panic(fmt.Sprintf("a proposition of kind %d has no text", p.K))
}

func (o specsOpen) expr(x *Expr) string {
	switch x.K {
	case EConst:
		return "(const " + quote(x.N.String()) + ")"
	case EArg:
		return "(arg " + strconv.Itoa(x.I) + ")"
	case EVar:
		return "(var " + quote(x.X) + ")"
	case ELen:
		return "(len " + o.expr(x.L) + ")"
	case ESym:
		parts := []string{"sym", quote(x.X)}
		if x.Spec != nil && !slices.Contains(o, x.Spec) && !PlantSpecUnprinted {
			ps := make([]string, len(x.Spec.Params))
			for i, p := range x.Spec.Params {
				ps[i] = quote(p)
			}
			parts = []string{"spec", quote(x.X), "(params " + strings.Join(ps, " ") + ")", append(slices.Clip(o), x.Spec).prop(x.Spec.In), append(slices.Clip(o), x.Spec).expr(x.Spec.Body)}
			if x.Spec.Of != nil {
				of := append(slices.Clip(o), x.Spec)
				said := "(of " + of.prop(x.Spec.Of)
				if x.Spec.Laws != nil && !PlantSpecsLawsUnwritten {
					said += " " + of.prop(x.Spec.Laws)
				}
				parts = slices.Insert(parts, 4, said+")")
			}
		}
		for _, a := range x.Args {
			parts = append(parts, o.expr(a))
		}
		return "(" + strings.Join(parts, " ") + ")"
	case EIte:
		return "(ite " + o.prop(x.Cond) + " " + o.expr(x.L) + " " + o.expr(x.R) + ")"
	}
	if op, ok := exprOps[x.K]; ok {
		return "(" + op + " " + o.expr(x.L) + " " + o.expr(x.R) + ")"
	}
	panic(fmt.Sprintf("an expression of kind %d has no text", x.K))
}

// readClaim reads claimText's form.
func readClaim(t *core.Term) (*Claim, error) {
	if head(t) != "claim" || len(t.Kids) < 2 {
		return nil, fmt.Errorf("(claim … PROP)")
	}
	c := &Claim{}
	kids := t.Kids[1:]
	for len(kids) > 1 {
		k := kids[0]
		kids = kids[1:]
		if k.Kind == core.KName && k.Name == "assumed" {
			c.Assumed = true
			continue
		}
		if k.Kind == core.KName && k.Name == "theorem" {
			c.Theorem = true
			continue
		}
		strs, err := strArgs(k)
		if err != nil {
			return nil, err
		}
		one := func(dst *string) error {
			if len(strs) != 1 {
				return fmt.Errorf("(%s S)", head(k))
			}
			*dst = strs[0]
			return nil
		}
		switch head(k) {
		case "of":
			err = one(&c.Of)
		case "what":
			err = one(&c.What)
		case "say":
			err = one(&c.Say)
		case "refuted":
			err = one(&c.False)
		case "parts":
			c.Parts = strs
		case "saypart":
			err = one(&c.SayPart)
		case "falsepart":
			err = one(&c.FalsePart)
		default:
			err = fmt.Errorf("(%s …) is not a claim's field", head(k))
		}
		if err != nil {
			return nil, err
		}
	}
	p, err := readProp(kids[0])
	if err != nil {
		return nil, err
	}
	c.P = p
	return c, nil
}

func strArgs(t *core.Term) ([]string, error) {
	if t.Kind != core.KApp {
		return nil, fmt.Errorf("%s is not a claim's field", t)
	}
	var out []string
	for _, k := range t.Kids[1:] {
		if k.Kind != core.KStr {
			return nil, fmt.Errorf("(%s …) takes strings", head(t))
		}
		out = append(out, k.Str)
	}
	return out, nil
}

func readProp(t *core.Term) (*Prop, error) { return specsRead{}.prop(t) }

// specsRead are the specs whose equation is being read, by name.
type specsRead map[string]*Spec

func (o specsRead) prop(t *core.Term) (*Prop, error) {
	if t.Kind == core.KName {
		switch t.Name {
		case "true":
			return True, nil
		case "false":
			return False, nil
		}
	}
	if t.Kind == core.KBool {
		if t.Int == 1 {
			return True, nil
		}
		return False, nil
	}
	if t.Kind != core.KApp {
		return nil, fmt.Errorf("%s is not a proposition", t)
	}
	args := t.Kids[1:]
	subs := func() ([]*Prop, error) {
		var out []*Prop
		for _, a := range args {
			p, err := o.prop(a)
			if err != nil {
				return nil, err
			}
			out = append(out, p)
		}
		return out, nil
	}
	switch h := head(t); h {
	case "cmp":
		if len(args) != 3 || args[0].Kind != core.KName {
			return nil, fmt.Errorf("(cmp REL E E)")
		}
		l, err := o.expr(args[1])
		if err != nil {
			return nil, err
		}
		r, err := o.expr(args[2])
		if err != nil {
			return nil, err
		}
		return &Prop{K: PCmp, Rel: args[0].Name, L: l, R: r}, nil
	case "bool":
		if len(args) != 1 {
			return nil, fmt.Errorf("(bool E)")
		}
		l, err := o.expr(args[0])
		return &Prop{K: PBool, L: l}, err
	case "and", "or", "not":
		ss, err := subs()
		if err != nil {
			return nil, err
		}
		k := map[string]PropKind{"and": PAnd, "or": POr, "not": PNot}[h]
		if k == PNot && len(ss) != 1 {
			return nil, fmt.Errorf("(not P)")
		}
		return &Prop{K: k, Subs: ss}, nil
	case "forall", "exists":
		if len(args) != 3 || args[0].Kind != core.KStr {
			return nil, fmt.Errorf("(%s S P P)", h)
		}
		d, err := o.prop(args[1])
		if err != nil {
			return nil, err
		}
		b, err := o.prop(args[2])
		if err != nil {
			return nil, err
		}
		k := PForall
		if h == "exists" {
			k = PExists
		}
		return &Prop{K: k, X: args[0].Str, Subs: []*Prop{d, b}}, nil
	case "set":
		if len(args) != 2 || args[1].Kind != core.KStr {
			return nil, fmt.Errorf("(set E S)")
		}
		l, err := o.expr(args[0])
		return &Prop{K: PSet, L: l, X: args[1].Str}, err
	}
	return nil, fmt.Errorf("(%s …) is not a proposition", head(t))
}

func (o specsRead) expr(t *core.Term) (*Expr, error) {
	if t.Kind != core.KApp || len(t.Kids) < 2 {
		return nil, fmt.Errorf("%s is not an expression", t)
	}
	args := t.Kids[1:]
	two := func(k ExprKind) (*Expr, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("(%s E E)", head(t))
		}
		l, err := o.expr(args[0])
		if err != nil {
			return nil, err
		}
		r, err := o.expr(args[1])
		return &Expr{K: k, L: l, R: r}, err
	}
	switch h := head(t); h {
	case "const":
		if len(args) != 1 || args[0].Kind != core.KStr {
			return nil, fmt.Errorf("(const S)")
		}
		n, ok := new(big.Int).SetString(args[0].Str, 10)
		if !ok {
			return nil, fmt.Errorf("%q is not an integer", args[0].Str)
		}
		return &Expr{K: EConst, N: n}, nil
	case "arg":
		if len(args) != 1 || args[0].Kind != core.KInt {
			return nil, fmt.Errorf("(arg N)")
		}
		return &Expr{K: EArg, I: int(args[0].Int)}, nil
	case "var":
		if len(args) != 1 || args[0].Kind != core.KStr {
			return nil, fmt.Errorf("(var S)")
		}
		return &Expr{K: EVar, X: args[0].Str}, nil
	case "len":
		if len(args) != 1 {
			return nil, fmt.Errorf("(len E)")
		}
		l, err := o.expr(args[0])
		return &Expr{K: ELen, L: l}, err
	case "spec": // an application with its equation, in which the name alone is the spec again
		if len(args) < 4 || args[0].Kind != core.KStr {
			return nil, fmt.Errorf("(spec S (params S…) PROP E E…)")
		}
		ps, err := strArgs(args[1])
		if err != nil || head(args[1]) != "params" {
			return nil, fmt.Errorf("(params S…)")
		}
		sp := &Spec{Name: args[0].Str, Params: ps}
		in := specsRead{}
		for n, q := range o {
			in[n] = q
		}
		in[sp.Name] = sp
		if sp.In, err = in.prop(args[2]); err != nil {
			return nil, err
		}
		if head(args[3]) == "of" && len(args) > 4 && (len(args[3].Kids) == 2 || len(args[3].Kids) == 3) { // the set its values lie in, and what it asks of its functions
			if sp.Of, err = in.prop(args[3].Kids[1]); err != nil {
				return nil, err
			}
			if len(args[3].Kids) == 3 {
				if sp.Laws, err = in.prop(args[3].Kids[2]); err != nil {
					return nil, err
				}
			}
			args = slices.Delete(slices.Clone(args), 3, 4)
		}
		if sp.Body, err = in.expr(args[3]); err != nil {
			return nil, err
		}
		x := &Expr{K: ESym, X: sp.Name, Spec: sp}
		for _, a := range args[4:] {
			e, err := o.expr(a)
			if err != nil {
				return nil, err
			}
			x.Args = append(x.Args, e)
		}
		return x, nil
	case "sym":
		if len(args) < 1 || args[0].Kind != core.KStr {
			return nil, fmt.Errorf("(sym S E…)")
		}
		x := &Expr{K: ESym, X: args[0].Str, Spec: o[args[0].Str]}
		for _, a := range args[1:] {
			e, err := o.expr(a)
			if err != nil {
				return nil, err
			}
			x.Args = append(x.Args, e)
		}
		return x, nil
	case "ite":
		if len(args) != 3 {
			return nil, fmt.Errorf("(ite P E E)")
		}
		c, err := o.prop(args[0])
		if err != nil {
			return nil, err
		}
		l, err := o.expr(args[1])
		if err != nil {
			return nil, err
		}
		r, err := o.expr(args[2])
		return &Expr{K: EIte, Cond: c, L: l, R: r}, err
	default:
		for k, op := range exprOps {
			if op == h {
				return two(k)
			}
		}
	}
	return nil, fmt.Errorf("(%s …) is not an expression", head(t))
}
