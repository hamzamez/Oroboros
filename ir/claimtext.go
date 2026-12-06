package ir

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"oroboros/core"
)

// A CLAIM'S TEXT (ADR 0038, 0203): IR_A's claims are statements, `(require (claim …) %a…)`, and the IR's text is a stage
// whole, Read ∘ Print the identity on it, so the claim's formula and what its refusal says are in the text as they are in
// memory. They had been dropped, a claim read back as `(require)` with no operand (viagen-2026-12-06), since IR_A was a
// stage only memory held.
//
//	claim := (claim [assumed] (of S) (what S) (say S) (refuted S) (parts S…) (saypart S) (falsepart S) PROP)
//	PROP  := true | false | (cmp REL E E) | (bool E) | (and P…) | (or P…) | (not P) | (forall S P P) | (exists S P P)
//	       | (set E S)
//	E     := (const S) | (arg N) | (var S) | (add E E) | (sub E E) | (mul E E) | (div E E) | (rem E E) | (mod E E)
//	       | (len E) | (at E E) | (sym S E…) | (ite P E E)
//
// S is a string; a constant is its decimal in a string, any size.

// PlantClaimUnprinted prints a claim's require as its operands alone, as the text had (TestAClaimIsReadBackWhole).
var PlantClaimUnprinted bool

var exprOps = map[ExprKind]string{EAdd: "add", ESub: "sub", EMul: "mul", EDiv: "div", ERem: "rem", EMod: "mod", EAt: "at"}

func claimText(c *Claim) string {
	var b strings.Builder
	b.WriteString("(claim")
	if c.Assumed {
		b.WriteString(" assumed")
	}
	field := func(name, v string) {
		if v != "" {
			b.WriteString(" (" + name + " " + strconv.Quote(v) + ")")
		}
	}
	field("of", c.Of)
	field("what", c.What)
	field("say", c.Say)
	field("refuted", c.False)
	if len(c.Parts) > 0 {
		b.WriteString(" (parts")
		for _, p := range c.Parts {
			b.WriteString(" " + strconv.Quote(p))
		}
		b.WriteString(")")
	}
	field("saypart", c.SayPart)
	field("falsepart", c.FalsePart)
	b.WriteString(" " + propText(c.P) + ")")
	return b.String()
}

func propText(p *Prop) string {
	if p == nil {
		return "true"
	}
	subs := func(head string) string {
		parts := []string{head}
		for _, s := range p.Subs {
			parts = append(parts, propText(s))
		}
		return "(" + strings.Join(parts, " ") + ")"
	}
	switch p.K {
	case PTrue:
		return "true"
	case PFalse:
		return "false"
	case PCmp:
		return "(cmp " + p.Rel + " " + exprText(p.L) + " " + exprText(p.R) + ")"
	case PBool:
		return "(bool " + exprText(p.L) + ")"
	case PAnd:
		return subs("and")
	case POr:
		return subs("or")
	case PNot:
		return subs("not")
	case PForall:
		return "(forall " + strconv.Quote(p.X) + " " + propText(p.Subs[0]) + " " + propText(p.Subs[1]) + ")"
	case PExists:
		return "(exists " + strconv.Quote(p.X) + " " + propText(p.Subs[0]) + " " + propText(p.Subs[1]) + ")"
	case PSet:
		return "(set " + exprText(p.L) + " " + strconv.Quote(p.X) + ")"
	}
	panic(fmt.Sprintf("a proposition of kind %d has no text", p.K))
}

func exprText(x *Expr) string {
	switch x.K {
	case EConst:
		return "(const " + strconv.Quote(x.N.String()) + ")"
	case EArg:
		return "(arg " + strconv.Itoa(x.I) + ")"
	case EVar:
		return "(var " + strconv.Quote(x.X) + ")"
	case ELen:
		return "(len " + exprText(x.L) + ")"
	case ESym:
		parts := []string{"sym", strconv.Quote(x.X)}
		for _, a := range x.Args {
			parts = append(parts, exprText(a))
		}
		return "(" + strings.Join(parts, " ") + ")"
	case EIte:
		return "(ite " + propText(x.Cond) + " " + exprText(x.L) + " " + exprText(x.R) + ")"
	}
	if op, ok := exprOps[x.K]; ok {
		return "(" + op + " " + exprText(x.L) + " " + exprText(x.R) + ")"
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

func readProp(t *core.Term) (*Prop, error) {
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
			p, err := readProp(a)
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
		l, err := readExpr(args[1])
		if err != nil {
			return nil, err
		}
		r, err := readExpr(args[2])
		if err != nil {
			return nil, err
		}
		return &Prop{K: PCmp, Rel: args[0].Name, L: l, R: r}, nil
	case "bool":
		if len(args) != 1 {
			return nil, fmt.Errorf("(bool E)")
		}
		l, err := readExpr(args[0])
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
		d, err := readProp(args[1])
		if err != nil {
			return nil, err
		}
		b, err := readProp(args[2])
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
		l, err := readExpr(args[0])
		return &Prop{K: PSet, L: l, X: args[1].Str}, err
	}
	return nil, fmt.Errorf("(%s …) is not a proposition", head(t))
}

func readExpr(t *core.Term) (*Expr, error) {
	if t.Kind != core.KApp || len(t.Kids) < 2 {
		return nil, fmt.Errorf("%s is not an expression", t)
	}
	args := t.Kids[1:]
	two := func(k ExprKind) (*Expr, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("(%s E E)", head(t))
		}
		l, err := readExpr(args[0])
		if err != nil {
			return nil, err
		}
		r, err := readExpr(args[1])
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
		l, err := readExpr(args[0])
		return &Expr{K: ELen, L: l}, err
	case "sym":
		if len(args) < 1 || args[0].Kind != core.KStr {
			return nil, fmt.Errorf("(sym S E…)")
		}
		x := &Expr{K: ESym, X: args[0].Str}
		for _, a := range args[1:] {
			e, err := readExpr(a)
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
		c, err := readProp(args[0])
		if err != nil {
			return nil, err
		}
		l, err := readExpr(args[1])
		if err != nil {
			return nil, err
		}
		r, err := readExpr(args[2])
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
