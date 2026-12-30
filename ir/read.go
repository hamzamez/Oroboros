package ir

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// THE READER (spec §2.1, §10). The file is raw s-expressions in the language's
// lexical syntax, read by core.ReadRaw, and every list is dispatched on its
// head. It checks the GRAMMAR only; whether a program is well formed is the
// verifier's question (spec §3), so a planted fault reads and is then refused
// with the rule it breaks.

// Read parses one IR file.
func Read(src string) (*Program, error) {
	ts, err := core.ReadRaw(src)
	if err != nil {
		return nil, err
	}
	if len(ts) != 1 {
		return nil, fmt.Errorf("an IR file is one (ir …) form, found %d forms", len(ts))
	}
	rd := &reader{}
	p, err := rd.program(ts[0])
	if err != nil {
		return nil, err
	}
	return p, nil
}

type reader struct {
	f *Func
}

func head(t *core.Term) string {
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		return t.Kids[0].Name
	}
	return ""
}

func (rd *reader) program(t *core.Term) (*Program, error) {
	if head(t) != "ir" || len(t.Kids) < 2 || t.Kids[1].Kind != core.KInt {
		return nil, fmt.Errorf("an IR file begins (ir VERSION …)")
	}
	if v := t.Kids[1].Int; v != Version {
		return nil, fmt.Errorf("IR version %d; this reader reads version %d", v, Version)
	}
	p := &Program{}
	for _, k := range t.Kids[2:] {
		switch head(k) {
		case "target":
			if len(k.Kids) != 2 || k.Kids[1].Kind != core.KName {
				return nil, fmt.Errorf("(target NAME)")
			}
			p.Target = k.Kids[1].Name
		case "stage":
			if len(k.Kids) != 2 || k.Kids[1].Kind != core.KName {
				return nil, fmt.Errorf("(stage A|P)")
			}
			switch k.Kids[1].Name {
			case "A":
				p.Stage = StageA
			case "P":
				p.Stage = StageP
			default:
				return nil, fmt.Errorf("stage %s: A or P", k.Kids[1].Name)
			}
		case "ops":
			p.Header = []string{}
			for _, o := range k.Kids[1:] {
				if o.Kind != core.KName {
					return nil, fmt.Errorf("(ops …) lists names")
				}
				p.Header = append(p.Header, o.Name)
			}
		case "global":
			if len(k.Kids) != 4 || k.Kids[1].Kind != core.KName {
				return nil, fmt.Errorf("(global NAME τ LITERAL)")
			}
			ty, err := typeOf(k.Kids[2])
			if err != nil {
				return nil, err
			}
			p.Globals = append(p.Globals, Global{Name: k.Kids[1].Name, Type: ty, Lit: k.Kids[3]})
		case "func":
			f, err := rd.function(k)
			if err != nil {
				return nil, err
			}
			p.Funcs = append(p.Funcs, f)
		default:
			return nil, fmt.Errorf("unknown form (%s …) in an IR file", head(k))
		}
	}
	return p, nil
}

func (rd *reader) function(t *core.Term) (*Func, error) {
	// the sets of its tables' columns, `(rows (%N τ τ) …)`, last before the body (print.go)
	var rows []*core.Term
	if n := len(t.Kids); n >= 6 && head(t.Kids[n-2]) == "rows" {
		rows = t.Kids[n-2].Kids[1:]
		t = &core.Term{Kind: t.Kind, Kids: append(append([]*core.Term(nil), t.Kids[:n-2]...), t.Kids[n-1])}
	}
	// the lengths of tables no one statement gives, `(long (%N lo hi) …)`, last before the body (long.go)
	var long []*core.Term
	if n := len(t.Kids); n >= 6 && head(t.Kids[n-2]) == "long" {
		long = t.Kids[n-2].Kids[1:]
		t = &core.Term{Kind: t.Kind, Kids: append(append([]*core.Term(nil), t.Kids[:n-2]...), t.Kids[n-1])}
	}
	// a function whose call does nothing but answer, `(pure)`
	pure := false
	if n := len(t.Kids); n >= 6 && head(t.Kids[n-2]) == "pure" && len(t.Kids[n-2].Kids) == 1 {
		pure = true
		t = &core.Term{Kind: t.Kind, Kids: append(append([]*core.Term(nil), t.Kids[:n-2]...), t.Kids[n-1])}
	}
	// a function its module keeps internal, `(internal)`
	internal := false
	if n := len(t.Kids); n >= 6 && head(t.Kids[n-2]) == "internal" && len(t.Kids[n-2].Kids) == 1 {
		internal = true
		t = &core.Term{Kind: t.Kind, Kids: append(append([]*core.Term(nil), t.Kids[:n-2]...), t.Kids[n-1])}
	}
	// a callback's claim, `(callback "Q")`, between the results and the body
	// a function taken to IR_P with its caller's facts, `(final)` (ToP finalizes it no further, ADR 0038: the text is all a printer has)
	final := false
	if n := len(t.Kids); n >= 6 && head(t.Kids[n-2]) == "final" && len(t.Kids[n-2].Kids) == 1 {
		final = true
		t = &core.Term{Kind: t.Kind, Kids: append(append([]*core.Term(nil), t.Kids[:n-2]...), t.Kids[n-1])}
	}
	callback := ""
	if len(t.Kids) == 6 && head(t.Kids[4]) == "callback" && len(t.Kids[4].Kids) == 2 && t.Kids[4].Kids[1].Kind == core.KStr {
		callback = t.Kids[4].Kids[1].Str
		t = &core.Term{Kind: t.Kind, Kids: append(append([]*core.Term(nil), t.Kids[:4]...), t.Kids[5])}
	}
	if len(t.Kids) == 5 && t.Kids[1].Kind == core.KStr { // a name no program can write, quoted as a call of it is
		t = &core.Term{Kind: t.Kind, Kids: append([]*core.Term{t.Kids[0], core.Name(t.Kids[1].Str)}, t.Kids[2:]...)}
	}
	if len(t.Kids) != 5 || t.Kids[1].Kind != core.KName || head(t.Kids[2]) != "params" || head(t.Kids[3]) != "results" {
		return nil, fmt.Errorf("(func NAME (params …) (results …) [(callback \"Q\")] [(final)] [(internal)] [(pure)] [(long …)] [(rows …)] (region …))")
	}
	f := &Func{Name: t.Kids[1].Name, Callback: callback, Internal: internal, final: final, pure: pure}
	rd.f = f
	for _, pt := range t.Kids[2].Kids[1:] {
		v, err := rd.param(pt)
		if err != nil {
			return nil, err
		}
		f.Params = append(f.Params, v)
	}
	for _, rt := range t.Kids[3].Kids[1:] {
		ty, err := typeOf(rt)
		if err != nil {
			return nil, err
		}
		f.Results = append(f.Results, ty)
	}
	body, err := rd.region(t.Kids[4])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	f.Body = body
	for _, r := range rows {
		if r.Kind != core.KApp || len(r.Kids) < 3 {
			return nil, fmt.Errorf("%s: %s is not a table's columns, (%%N τ τ …)", f.Name, r)
		}
		v, err := rd.value(r.Kids[0])
		if err != nil {
			return nil, err
		}
		if !slices.Contains(f.Params, v) {
			return nil, fmt.Errorf("%s: %s is no parameter, and its columns are said", f.Name, r.Kids[0])
		}
		if f.rows == nil {
			f.rows = map[V][]string{}
		}
		for _, s := range r.Kids[1:] {
			ty, err := typeOf(s)
			if err != nil {
				return nil, err
			}
			f.rows[v] = append(f.rows[v], ty)
		}
	}
	for _, l := range long {
		if l.Kind == core.KApp && len(l.Kids) == 2 && l.Kids[1].Kind == core.KInt && l.Kids[1].Int > 0 { // an unsigned word's least
			v, err := rd.value(l.Kids[0])
			if err != nil {
				return nil, err
			}
			if f.Long == nil {
				f.Long = map[V][2]int64{}
			}
			f.Long[v] = [2]int64{l.Kids[1].Int, NoMost}
			continue
		}
		if l.Kind != core.KApp || len(l.Kids) != 3 || l.Kids[1].Kind != core.KInt || l.Kids[2].Kind != core.KInt || l.Kids[1].Int < 0 || l.Kids[1].Int > l.Kids[2].Int {
			return nil, fmt.Errorf("%s: %s is not a table's length, (%%N lo hi)", f.Name, l)
		}
		v, err := rd.value(l.Kids[0])
		if err != nil {
			return nil, err
		}
		if f.Long == nil {
			f.Long = map[V][2]int64{}
		}
		f.Long[v] = [2]int64{l.Kids[1].Int, l.Kids[2].Int}
	}
	return f, nil
}

// value reads `%N`.
func (rd *reader) value(t *core.Term) (V, error) {
	if t.Kind != core.KName || !strings.HasPrefix(t.Name, "%") {
		return 0, fmt.Errorf("%s is not a value (%%N)", t)
	}
	n, err := strconv.Atoi(t.Name[1:])
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s is not a value (%%N)", t.Name)
	}
	for len(rd.f.Types) <= n {
		rd.f.Types = append(rd.f.Types, "")
	}
	return V(n), nil
}

func (rd *reader) values(ts []*core.Term) ([]V, error) {
	out := make([]V, len(ts))
	for i, t := range ts {
		v, err := rd.value(t)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// param reads `(%N τ)`, a definition with its type.
func (rd *reader) param(t *core.Term) (V, error) {
	if t.Kind != core.KApp || len(t.Kids) != 2 {
		return 0, fmt.Errorf("%s is not (%%N τ)", t)
	}
	v, err := rd.value(t.Kids[0])
	if err != nil {
		return 0, err
	}
	ty, err := typeOf(t.Kids[1])
	if err != nil {
		return 0, err
	}
	rd.f.Types[v] = ty
	return v, nil
}

func (rd *reader) region(t *core.Term) (*Region, error) {
	if head(t) != "region" || len(t.Kids) < 2 {
		return nil, fmt.Errorf("%s is not (region … TERMINATOR)", t)
	}
	r := &Region{}
	kids := t.Kids[1:]
	if head(kids[0]) == "params" {
		for _, pt := range kids[0].Kids[1:] {
			v, err := rd.param(pt)
			if err != nil {
				return nil, err
			}
			r.Params = append(r.Params, v)
		}
		kids = kids[1:]
	}
	if len(kids) == 0 {
		return nil, fmt.Errorf("a region ends in a terminator")
	}
	for _, k := range kids[:len(kids)-1] {
		switch head(k) {
		case "pi":
			pi, err := rd.pi(k)
			if err != nil {
				return nil, err
			}
			r.Pis = append(r.Pis, pi)
		case "val", "do":
			s, err := rd.stmt(k)
			if err != nil {
				return nil, err
			}
			r.Stmts = append(r.Stmts, s)
		default:
			return nil, fmt.Errorf("(%s …) is not a region's statement", head(k))
		}
	}
	last := kids[len(kids)-1]
	switch head(last) {
	case "yield", "break", "continue":
		vs, err := rd.values(last.Kids[1:])
		if err != nil {
			return nil, err
		}
		r.Args = vs
		r.T = map[string]Term{"yield": TYield, "break": TBreak, "continue": TContinue}[head(last)]
	case "unreachable":
		if len(last.Kids) != 1 {
			return nil, fmt.Errorf("(unreachable) takes nothing")
		}
		r.T = TUnreachable
	case "branch":
		if len(last.Kids) != 4 {
			return nil, fmt.Errorf("(branch %%c REGION REGION)")
		}
		c, err := rd.value(last.Kids[1])
		if err != nil {
			return nil, err
		}
		th, err := rd.region(last.Kids[2])
		if err != nil {
			return nil, err
		}
		el, err := rd.region(last.Kids[3])
		if err != nil {
			return nil, err
		}
		r.T, r.Cond, r.Then, r.Else = TBranch, c, th, el
	default:
		return nil, fmt.Errorf("a region ends in yield, break, continue or branch, not (%s …)", head(last))
	}
	return r, nil
}

// pi reads `(pi %N τ (%M REL %K))` or `(pi %N τ ((len %M) REL %K))`.
func (rd *reader) pi(t *core.Term) (Pi, error) {
	bad := fmt.Errorf("(pi %%N τ (%%M REL %%K)), got %s", t)
	if len(t.Kids) != 4 || t.Kids[3].Kind != core.KApp || len(t.Kids[3].Kids) != 3 {
		return Pi{}, bad
	}
	v, err := rd.value(t.Kids[1])
	if err != nil {
		return Pi{}, err
	}
	ty, err := typeOf(t.Kids[2])
	if err != nil {
		return Pi{}, err
	}
	rd.f.Types[v] = ty
	g := t.Kids[3]
	pi := Pi{V: v}
	of := g.Kids[0]
	if head(of) == "len" && len(of.Kids) == 2 {
		pi.Len, of = true, of.Kids[1]
	}
	if pi.Of, err = rd.value(of); err != nil {
		return Pi{}, err
	}
	if g.Kids[1].Kind != core.KName {
		return Pi{}, bad
	}
	pi.Rel = g.Kids[1].Name
	switch pi.Rel {
	case "eq", "ne", "lt", "le", "gt", "ge":
	default:
		return Pi{}, fmt.Errorf("%s is not a relation", pi.Rel)
	}
	if pi.Other, err = rd.value(g.Kids[2]); err != nil {
		return Pi{}, err
	}
	return pi, nil
}

// stmt reads `(val (%N τ)… OP)` or `(do OP)`.
func (rd *reader) stmt(t *core.Term) (Stmt, error) {
	if len(t.Kids) < 2 {
		return Stmt{}, fmt.Errorf("an empty statement")
	}
	var res []V
	if head(t) == "val" {
		for _, pt := range t.Kids[1 : len(t.Kids)-1] {
			v, err := rd.param(pt)
			if err != nil {
				return Stmt{}, err
			}
			res = append(res, v)
		}
		if len(res) == 0 {
			return Stmt{}, fmt.Errorf("(val …) with no result is (do …)")
		}
	} else if len(t.Kids) != 2 {
		return Stmt{}, fmt.Errorf("(do OP)")
	}
	s, err := rd.op(t.Kids[len(t.Kids)-1])
	if err != nil {
		return Stmt{}, err
	}
	s.Res = res
	return s, nil
}

func (rd *reader) op(t *core.Term) (Stmt, error) {
	h := head(t)
	o, ok := OpNamed(h)
	if !ok {
		return Stmt{}, fmt.Errorf("(%s …) is not an operation of Σ", h)
	}
	s := Stmt{Op: o}
	args := t.Kids[1:]
	var err error
	// A TABLE'S STORAGE (ADR 0092): `store %p` after the operation's name.
	if (o == ONew || o == OTabulate || o == OArray) && len(args) >= 2 && args[0].Kind == core.KName && args[0].Name == "store" {
		if s.Store, err = rd.values(args[1:2]); err != nil {
			return s, err
		}
		args = args[2:]
	}
	switch o {
	case OConst:
		if len(args) != 1 {
			return s, fmt.Errorf("(const LITERAL)")
		}
		switch args[0].Kind {
		case core.KInt, core.KDec, core.KBool, core.KStr:
			s.Lit = args[0]
		default:
			// a decimal past int64, read as the reader writes it (bigLiteral),
			// is the constant of ℤ it spells (ADR 0157)
			c, ok := ConstValue(args[0])
			if !ok {
				return s, fmt.Errorf("%s is not a literal", args[0])
			}
			s.Lit = intLit(c)
		}
		return s, nil
	case OGlobal, OCall:
		// A primitive the loader made is named by a string (print.go, primText).
		if len(args) >= 1 && args[0].Kind == core.KStr && o == OCall {
			args = append([]*core.Term{core.Name(args[0].Str)}, args[1:]...)
		}
		if len(args) < 1 || args[0].Kind != core.KName {
			return s, fmt.Errorf("(%s NAME …)", h)
		}
		s.Name = args[0].Name
		if o == OGlobal {
			if len(args) == 2 {
				s.Lit = args[1]
			}
			return s, nil
		}
		s.Args, err = rd.values(args[1:])
		return s, err
	case OAdd, OSub, OMul, ONeg, ODiv, ORem, OAnd, OOr, OXor, ONot, OShl, OShr, OMod, OPow:
		if len(args) > 0 && args[0].Kind == core.KName {
			switch args[0].Name {
			case "exact":
				s.Mode, args = MExact, args[1:]
			case "trap":
				s.Mode, args = MTrap, args[1:]
			case "wrap":
				s.Mode, args = MWrap, args[1:]
			case "wrap64":
				s.Mode, args = MWrapPair, args[1:]
			case "double":
				s.Mode, args = MDouble, args[1:]
			}
		}
		s.Via, args = viaOf(args)
		if len(args) > 0 && args[0].Kind == core.KName && args[0].Name == "digit" {
			s.Digit, args = true, args[1:]
		}
		s.Args, err = rd.values(args)
		return s, err
	case OMap:
		for _, row := range args {
			if row.Kind != core.KApp || len(row.Kids) != 2 {
				return s, fmt.Errorf("a map row is (%%k %%v)")
			}
			kv, err := rd.values(row.Kids)
			if err != nil {
				return s, err
			}
			s.Args = append(s.Args, kv...)
		}
		return s, nil
	case OCellRef:
		// a struct's, (cell-ref τ %leaf…) (llvm.md §6b), or a scalar's below
		if len(args) >= 2 && args[0].Kind == core.KName && !strings.HasPrefix(args[0].Name, "%") {
			if s.Type, err = typeOf(args[0]); err != nil {
				return s, err
			}
			s.Args, err = rd.values(args[1:])
			return s, err
		}
		s.Args, err = rd.values(args)
		return s, err
	case OCellGet:
		if len(args) == 2 && args[1].Kind == core.KInt {
			s.Lit = args[1]
			s.Args, err = rd.values(args[:1])
			return s, err
		}
		s.Args, err = rd.values(args)
		return s, err
	case OCellFresh:
		if len(args) != 1 {
			return s, fmt.Errorf("(cell-fresh τ)")
		}
		s.Type, err = typeOf(args[0])
		return s, err
	case ORequire:
		if len(args) > 1 && args[0].Kind == core.KName && args[0].Name == "name" && args[1].Kind == core.KStr {
			s.Name, args = args[1].Str, args[2:] // a block's mark (outline.go)
		}
		if len(args) > 0 && head(args[0]) == "claim" { // a claim's (claimtext.go)
			if s.Claim, err = readClaim(args[0]); err != nil {
				return s, err
			}
			args = args[1:]
		}
		s.Args, err = rd.values(args)
		return s, err
	case ORound:
		// (round τ "m" [scoped] %a…), print.go's; a bare (round %a…) is read as before, onto no set
		if len(args) >= 3 && !(args[0].Kind == core.KName && strings.HasPrefix(args[0].Name, "%")) && args[1].Kind == core.KStr {
			if s.Type, err = typeOf(args[0]); err != nil {
				return s, err
			}
			s.Name, args = args[1].Str, args[2:]
			if len(args) > 0 && args[0].Kind == core.KName && args[0].Name == "scoped" {
				s.Scoped, args = true, args[1:]
			}
		}
		s.Args, err = rd.values(args)
		return s, err
	case OThe:
		if len(args) != 2 && len(args) != 4 { // a claimed binder's has its two ends (eval's endsOf)
			return s, fmt.Errorf("(the τ %%a) or (the τ %%a %%lo %%hi)")
		}
		if s.Type, err = typeOf(args[0]); err != nil {
			return s, err
		}
		s.Args, err = rd.values(args[1:])
		return s, err
	case OIf:
		if len(args) != 3 {
			return s, fmt.Errorf("(if %%c REGION REGION)")
		}
		if s.Args, err = rd.values(args[:1]); err != nil {
			return s, err
		}
		for _, a := range args[1:] {
			r, err := rd.region(a)
			if err != nil {
				return s, err
			}
			s.Sub = append(s.Sub, r)
		}
		return s, nil
	case OLoop:
		if len(args) > 0 && args[0].Kind == core.KName && args[0].Name == "ends" {
			s.Halts, s.HaltsAsked, args = true, true, args[1:]
		}
		if len(args) != 2 || head(args[0]) != "init" {
			return s, fmt.Errorf("(loop (init …) REGION)")
		}
		if s.Args, err = rd.values(args[0].Kids[1:]); err != nil {
			return s, err
		}
		r, err := rd.region(args[1])
		if err != nil {
			return s, err
		}
		s.Sub = []*Region{r}
		return s, nil
	case OFn:
		if len(args) < 2 {
			return s, fmt.Errorf("(fn τ REGION) or (fn τ %%b… REGION)")
		}
		if s.Type, err = typeOf(args[0]); err != nil {
			return s, err
		}
		if len(args) > 2 {
			// a lending variant's λ: the buffers it is lent (emit/lend.go)
			if s.Args, err = rd.values(args[1 : len(args)-1]); err != nil {
				return s, err
			}
		}
		r, err := rd.region(args[len(args)-1])
		if err != nil {
			return s, err
		}
		s.Sub = []*Region{r}
		return s, nil
	case OTabulate:
		if len(args) != 2 {
			return s, fmt.Errorf("(%s %%n REGION)", h)
		}
		if s.Args, err = rd.values(args[:1]); err != nil {
			return s, err
		}
		r, err := rd.region(args[1])
		if err != nil {
			return s, err
		}
		s.Sub = []*Region{r}
		return s, nil
	}
	if o.IsCmp() {
		s.Via, args = viaOf(args)
	}
	s.Args, err = rd.values(args)
	return s, err
}

// viaOf takes `via P` off a statement's arguments: the realization chosen for this instance, written as primText writes a
// primitive, so a name no program can write is a string (`via "go.f<="`, realizego-2026-12-11).
func viaOf(args []*core.Term) (string, []*core.Term) {
	if len(args) < 2 || args[0].Kind != core.KName || args[0].Name != "via" {
		return "", args
	}
	switch p := args[1]; {
	case p.Kind == core.KName:
		return p.Name, args[2:]
	case p.Kind == core.KStr && !PlantViaUnquoted:
		return p.Str, args[2:]
	}
	return "", args
}

// PlantViaUnquoted reads a chosen realization's name only unquoted, so a double's `<=` on Go does not read back
// (TestAChosenRealizationReadsBack).
var PlantViaUnquoted bool
