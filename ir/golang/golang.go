// Package golang prints IR_P as Go: a model of Σ in Go (docs/spec/ir.md §9).
//
// A printer spells; it computes no fact. Its input is an IR_P function and the
// target's declarations, and every decision below is either a spelling of an
// operation or one of the measured rules of spec §9.4, stated on the IR:
//
//   - soleExit (coalescing): a loop result every break passes as the same
//     parameter IS that parameter, so no temporary defeats escape analysis;
//   - PostVars: a parameter every continue advances by one literal step moves
//     to the `for` post clause (the body is rewritten, f† is kept: L4);
//   - connectives: (if c true E) is `c || E`, (if c E false) is `c && E`, when
//     E is an expression tree (L10, and L6 for the short circuit);
//   - element widths: a table is stored in ρ_T of its IR_P type, which
//     Theorem D′ made uniform over its class; a narrow element widens on a read
//     and narrows on a store.
//
// Values print as `vN`, literals inline, π-parameters as their source (L9),
// and a pure value no one reads is not printed (L7, total in IR_P).
package golang

import (
	"fmt"
	"go/scanner"
	"go/token"
	"math"
	"strconv"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
	"oroboros/ir/plan"
)

// Func prints one IR_P function. Imports are registered in emit.Imports, which
// emit.File reads, exactly as the term backend does.
func Func(tg *emit.Target, f *ir.Func) (string, error) {
	p := &printer{tg: tg, f: f, imps: map[string]bool{}, tyImps: map[string]string{}, rename: map[ir.V]string{}}
	p.pl = plan.New(tg, f)
	p.words = variadicWords(tg, f, p.pl)
	p.dbl = ir.Doubles(f)
	p.highs = p.pl.DoubleHighs(p.dbl)
	p.lows = p.pl.DoubleLows(p.dbl, p.highs)
	out, err := p.function()
	if err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	p.typePackages(out)
	for imp := range p.imps {
		emit.Imports[imp] = true
	}
	return out, nil
}

// importsOf registers what a primitive's template names: its package, and an
// instance's type arguments' packages (spec/typevalues.md §5).
func (p *printer) importsOf(q emit.Prim) {
	if q.Import != "" {
		p.imps[q.Import] = true
	}
	for _, imp := range q.TypeImports {
		p.imps[imp] = true
	}
}

// typePackages imports the package of each host type the text names: a λ's
// parameter and a variable's declaration spell a type, fs.DirEntry, whatever
// operations the program calls on it, and a method's template names no package.
// Whether the text names it is read off its tokens, since Go refuses an import
// nothing uses as it refuses a name nothing imports.
func (p *printer) typePackages(out string) {
	if len(p.tyImps) == 0 || PlantTypePackageUnimported {
		return
	}
	var s scanner.Scanner
	fset := token.NewFileSet()
	src := []byte(out)
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, func(token.Position, string) {}, 0)
	last := ""
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return
		}
		if tok == token.PERIOD && p.tyImps[last] != "" {
			p.imps[p.tyImps[last]] = true
		}
		if last = ""; tok == token.IDENT {
			last = lit
		}
	}
}

// PlantTypePackageUnimported imports no package for a type alone, as before:
// a λ over fs.DirEntry does not compile (TestAVisitorsWalk).
var PlantTypePackageUnimported bool

type printer struct {
	tyImps map[string]string // a package's name in the text to its path, of each type spelled
	// lentRet: printing a lent λ's exits, which drop the buffer's version
	lentRet bool
	tg      *emit.Target
	f       *ir.Func
	pl      *plan.Plan // the host-independent decisions (ir/plan)
	b       strings.Builder
	ind     int
	imps    map[string]bool
	// moving is set while a terminator prints: its values are moved, and a
	// shared constant moves as a copy (ref)
	moving bool
	err    error

	yieldTo []string
	// retConv converts a callback's result to its host type at each return
	// (fnLit): a narrow integer, `int32(v)`. Empty elsewhere.
	retConv string
	rename  map[ir.V]string
	spare   map[*ir.Stmt]string // a back-edge build that writes into its loop's spare (reuse)
	words   map[ir.V]*ir.Stmt   // a table literal written only as a variadic call's list
	// dbl are the values held in the double word (ADR 0103, double.go), highs
	// and lows those whose high and low digits some use reads
	dbl, highs, lows map[ir.V]bool
	dblJoin          map[string][2]bool // an `if`'s result of the double word, the digits its uses read (declare)
}

// variadicWords are the table literals a variadic call's list reads and
// nothing else does (spec/variadic.md §4). Go's spec builds a variadic call's
// slice from its arguments, so `f(a, b)` and `f([]T{a, b}...)` pass one value,
// and such a table is printed as Go's own call, at the call: the literal is
// pure and its elements are defined before it, so moving it to its one reader
// moves no effect.
func variadicWords(tg *emit.Target, f *ir.Func, pl *plan.Plan) map[ir.V]*ir.Stmt {
	lits := map[ir.V]*ir.Stmt{}
	f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OArray {
				lits[s.Res[0]] = s
			}
		}
	})
	out := map[ir.V]*ir.Stmt{}
	f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ir.OCall || !tg.Prims[s.Name].Variadic || len(s.Args) == 0 {
				continue
			}
			w := s.Args[len(s.Args)-1]
			if lit := lits[w]; lit != nil && pl.Uses[pl.Res(w)] == 1 {
				out[w] = lit
			}
		}
	})
	return out
}

// ---------------------------------------------------------------- types

// hostTy is how Go holds a VALUE of type t: a scalar in the type that holds
// its value, not its narrowest storage (elemwidth-2026-08-27); a table in
// ρ_T of its element.
func (p *printer) hostTy(t string) string {
	for _, n := range emit.TypeNames(t) {
		if imp := emit.HostPackage(n); imp != "" {
			if q := p.tg.Types[n]; strings.Contains(q, ".") {
				p.tyImps[strings.TrimLeft(q[:strings.Index(q, ".")], "*[]")] = imp
			}
		}
	}
	// A VALUE HELD EXACTLY names the host's big integer's package in its type,
	// `*big.Int`, though no operation on it may: `any(n ∈ Int) (Int) { n }`
	// computes nothing and still needs math/big (the book's chapter 6, ADR
	// 0147). The package is the inclusion's, `big-of`, as the target states it.
	if t == core.BigType || p.tg.ValueType(t) == core.BigType {
		if q, ok := p.tg.Prims["big-of"]; ok {
			p.importsOf(q)
		}
	}
	if strings.HasPrefix(t, "buffer ") {
		t = "array " + t[len("buffer "):] // a buffer is the table it is (ADR 0020)
	}
	if ir.DoubleTable(t) {
		return "[]uint64" // two digits a position (double.go)
	}
	if strings.HasPrefix(t, "array ") {
		return p.tg.HostType(t)
	}
	if _, _, ok := core.IntRangeBig(t); ok {
		return p.tg.HostType(p.tg.ValueType(t))
	}
	if t == "any" || t == "" {
		return "any"
	}
	// A MAP'S PRODUCT VALUE (emit/mapprod.go) is a struct, its fields the
	// components in order: what a hand-written map of records holds.
	if parts := core.ProdTypes(t); len(parts) >= 2 {
		fields := make([]string, len(parts))
		for j, c := range parts {
			fields[j] = fmt.Sprintf("c%d %s", j, p.hostTy(c))
		}
		return "struct{ " + strings.Join(fields, "; ") + " }"
	}
	if k, v, ok := core.MapTypes(t); ok && core.IsProd(v) {
		return "map[" + p.hostTy(k) + "]" + p.hostTy(v)
	}
	return p.tg.HostType(t)
}

func (p *printer) typeOf(v ir.V) string { return p.hostTy(p.f.Types[v]) }

// storage is a table value's element storage, and whether it is narrower than
// the word, so a read widens and a store narrows.
func (p *printer) storage(tab ir.V) (string, bool) {
	t := p.f.Types[p.pl.Res(tab)]
	if strings.HasPrefix(t, "buffer ") {
		t = "array " + t[len("buffer "):]
	}
	e := ir.ElemOf(p.tg, t)
	if e == "" {
		return "", false
	}
	if _, _, ok := core.IntRangeBig(e); !ok {
		return p.tg.HostType(e), false
	}
	h := p.tg.HostType(e)
	return h, h != p.tg.HostType("int")
}

// A TABLE'S ELEMENT AND A SCALAR ARE EACH ρ OF THEIR SETS (ADR 0083, Theorem
// D′): a narrow element (`byte`) and the word's `int`, or U's `uint64` and the
// word's `int`, are two carriers of one integer, and each end of the table
// converts between them: a store into the element's carrier, a read into the
// value's. The class's hull proves every element in both where the carriers
// differ, so the conversion is the identity on the integer (r_U and r_S agree
// on S ∩ U). Constants are Go's untyped and need none.
func (p *printer) into(tab, v ir.V, x string) string {
	h, narrow := p.storage(tab)
	switch {
	case narrow:
		return h + "(" + x + ")"
	case h == p.tg.HostType("u64") && !p.isU(v) && p.pl.Const[p.pl.Res(v)] == nil && !PlantUElemUnconverted:
		return h + "(" + x + ")"
	}
	return x
}

func (p *printer) outOf(tab, res ir.V, read string) string {
	h, narrow := p.storage(tab)
	// into the value's own carrier: a digit of E read from a table of U is U's (the double word's stride), any other value
	// the word's
	if h == p.tg.HostType("u64") && p.isU(res) {
		return read
	}
	if narrow || h == p.tg.HostType("u64") && !p.isU(res) && !PlantUElemUnconverted {
		return p.tg.HostType("int") + "(" + read + ")"
	}
	return read
}

// isU reports whether a value is held in U, Go's `uint64`.
func (p *printer) isU(v ir.V) bool {
	t := p.f.Types[p.pl.Res(v)]
	return t == "u64" || p.tg.ValueType(t) == core.U64Type
}

// PlantUElemUnconverted drops the conversions at a U table's ends, and Go
// refuses an `int` stored into, or read from, a `[]uint64`.
var PlantUElemUnconverted bool

// ---------------------------------------------------------------- names

func (p *printer) name(v ir.V) string { return fmt.Sprintf("v%d", p.pl.Res(v)) }

func (p *printer) ref(v ir.V) string {
	v = p.pl.Res(v)
	if s, ok := p.rename[v]; ok {
		return s
	}
	if d := p.pl.Const[v]; d != nil {
		if c, ok := ir.ConstValue(d); ok && ir.IsBigConst(p.tg, p.f, v, d) {
			// ADR 0157: the host's constant, made once; a *big.Int is mutable,
			// so a terminator, which moves its value (the frame rule, ADR 0101),
			// moves a copy, and an operation borrows the constant itself
			if p.moving && !ir.PlantSharedConstantMoved {
				return "new(big.Int).Set(" + emit.GoBigConst(c.String()) + ")"
			}
			return emit.GoBigConst(c.String())
		}
		return p.lit(d)
	}
	if p.pl.Zero[v] {
		return goZero(p.typeOf(v))
	}
	return p.name(v)
}

// goZero is Go's zero value of a type, spelled as a programmer would: nil for
// the reference kinds and an error, and `*new(T)` for anything else, which is
// T's zero by the language's definition.
func goZero(t string) string {
	switch {
	case t == "string":
		return `""`
	case t == "bool":
		return "false"
	case t == "error" || t == "any" || strings.HasPrefix(t, "[]") || strings.HasPrefix(t, "map[") ||
		strings.HasPrefix(t, "*") || strings.HasPrefix(t, "func") || strings.HasPrefix(t, "chan") ||
		strings.HasPrefix(t, "interface"):
		return "nil"
	case strings.HasPrefix(t, "int") || strings.HasPrefix(t, "uint") || strings.HasPrefix(t, "float") ||
		t == "byte" || t == "rune":
		return "0"
	}
	return "*new(" + t + ")"
}

// callRefs are a call's arguments. THE ZERO IS WRITTEN TYPED there (ADR 0190
// item 2): `error(nil)`, since a template may put it where Go has no type to
// read an untyped nil at, `nil == nil` or `x := nil`.
func (p *printer) callRefs(vs []ir.V) []string {
	out := p.refs(vs)
	for i, v := range vs {
		if v = p.pl.Res(v); p.pl.Zero[v] && out[i] == "nil" && !PlantZeroUntyped {
			if t := p.typeOf(v); strings.HasPrefix(t, "*") || strings.HasPrefix(t, "func") || strings.HasPrefix(t, "chan") {
				out[i] = "(" + t + ")(nil)"
			} else {
				out[i] = t + "(nil)"
			}
		}
	}
	return out
}

// PlantZeroUntyped writes a call's zero as a bare nil, as before: Go refuses
// `nil == nil` (TestAnAbsentPointIsTheZero).
var PlantZeroUntyped bool

func (p *printer) refs(vs []ir.V) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = p.ref(v)
	}
	return out
}

func (p *printer) lit(d *core.Term) string {
	switch d.Kind {
	case core.KInt:
		return strconv.FormatInt(d.Int, 10)
	case core.KDec:
		f, _ := d.Dec.Float64()
		if math.IsInf(f, 1) {
			p.imps["math"] = true
			return "math.Inf(1)"
		}
		if math.IsInf(f, -1) {
			p.imps["math"] = true
			return "math.Inf(-1)"
		}
		s := strconv.FormatFloat(f, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eEn") {
			s += ".0"
		}
		return s
	case core.KBool:
		if d.IsTrue() {
			return "true"
		}
		return "false"
	case core.KStr:
		// ASCII only, escapes for the rest (string-literals.md §6.1): the
		// obligation every host's rendering meets, checked over every scalar
		// in emit/strlit_test.go. strconv.Quote passes printable non-ASCII
		// through raw, which this printer did from step 2 until irstep4a.
		return emit.GoStringLit(d.Str)
	}
	return d.String()
}

func (p *printer) line(format string, args ...any) {
	if format == "}" {
		plan.DropEmptyElse(&p.b, p.ind)
	}
	p.b.WriteString(strings.Repeat("\t", p.ind))
	fmt.Fprintf(&p.b, format, args...)
	p.b.WriteString("\n")
}

func (p *printer) fail(format string, args ...any) {
	if p.err == nil {
		p.err = fmt.Errorf(format, args...)
	}
}

// ---------------------------------------------------------------- the function

func (p *printer) function() (string, error) {
	params := make([]string, len(p.f.Params))
	for i, v := range p.f.Params {
		params[i] = p.name(v) + " " + p.typeOf(v)
	}
	ret := ""
	switch len(p.f.Results) {
	case 0:
	case 1:
		ret = " " + p.hostTy(p.f.Results[0])
	default:
		rs := make([]string, len(p.f.Results))
		for i, r := range p.f.Results {
			rs[i] = p.hostTy(r)
		}
		ret = " (" + strings.Join(rs, ", ") + ")"
	}
	p.line("func %s(%s)%s {", emit.ExportName(p.f.Name), strings.Join(params, ", "), ret)
	p.ind++
	for _, v := range p.f.Params {
		if p.pl.Uses[v] == 0 {
			p.line("_ = %s", p.name(v))
		}
	}
	// A CELL'S COPY IS DECLARED ONCE, at the top, as a programmer declares
	// the variable whose address a loop passes (spec/local.md §5): the copy
	// lives from its reference to its read, and the host keeps no address, so
	// one variable per call site is the same function. Declared where it is
	// used, Go moved a fresh copy to the heap on every iteration: one
	// allocation per call more than hand-written Go (outcells-2026-10-09).
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; (s.Op == ir.OCellRef || s.Op == ir.OCellFresh) && p.pl.Live(s) &&
				p.pl.Uses[p.pl.Res(s.Res[0])] > 0 {
				p.line("var %sc %s", p.name(s.Res[0]), p.hostTy(core.CellElem(p.f.Types[s.Res[0]])))
			}
		}
	})
	p.region(p.f.Body, nil, true)
	p.ind--
	p.line("}")
	return p.b.String(), p.err
}

// loopCtx is what a loop's body needs at its exits.
type loopCtx struct {
	op     *ir.Stmt
	post   map[int]bool
	result []string       // where each result is written, "" when it is coalesced or unread
	spare  map[int]string // parameter j alternates with this spare (buffer reuse)
}

// region prints r's statements and terminator. top: the function's body, whose
// yield returns.
func (p *printer) region(r *ir.Region, lp *loopCtx, top bool) {
	for i := range r.Stmts {
		p.stmt(&r.Stmts[i])
	}
	p.moving = r.T == ir.TYield || r.T == ir.TContinue || r.T == ir.TBreak
	defer func() { p.moving = false }()
	switch r.T {
	case ir.TYield:
		if top {
			args := r.Args
			// A LENT λ'S EXIT hands the buffer's version back first, the
			// caller's slice written in place (plan.LentFn): it returns the rest
			if p.lentRet && len(args) > 0 {
				args = args[1:]
				if len(args) == 0 {
					p.line("return")
					return
				}
			}
			if p.retConv != "" && len(args) == 1 {
				p.line("return %s(%s)", p.retConv, p.ref(args[0]))
				return
			}
			if p.lentRet {
				p.line("return %s", strings.Join(p.refs(args), ", "))
				return
			}
			if p.retConv != "" && len(r.Args) == 1 {
				p.line("return %s(%s)", p.retConv, p.ref(r.Args[0]))
				return
			}
			p.line("return %s", strings.Join(p.refs(r.Args), ", "))
			return
		}
		p.assign(p.yieldTo, r.Args)
	case ir.TContinue:
		p.again(lp, r.Args)
		p.line("continue")
	case ir.TBreak:
		if lp != nil {
			p.assignDigits(lp.result, lp.op.Res, r.Args)
			p.assign(lp.result, p.notDbl(lp.op.Res, r.Args))
		}
		p.line("break")
	case ir.TBranch:
		// A boolean coproduct at a tail is its connective (L10): the shape
		// case-of-case leaves when the continuation is copied into both arms.
		if e, ok := p.pl.BranchConnective(r, p.ref, p); ok {
			if top {
				p.line("return %s", e)
			} else if len(p.yieldTo) == 1 && p.yieldTo[0] != "" {
				p.line("%s = %s", p.yieldTo[0], e)
			}
			return
		}
		p.line("if %s {", p.ref(r.Cond))
		p.ind++
		p.region(r.Then, lp, top)
		p.ind--
		if plan.Terminates(r.Then, top) {
			p.line("}")
			p.region(r.Else, lp, top)
			return
		}
		p.line("} else {")
		p.ind++
		p.region(r.Else, lp, top)
		p.ind--
		p.line("}")
	}
}

// assign is a parallel copy (spec §9.3): Go's tuple assignment, with copies of a
// value onto its own name omitted.
func (p *printer) assign(dst []string, vs []ir.V) {
	var lhs, rhs []string
	for j, v := range vs {
		if j < len(dst) && dst[j] != "" && v >= 0 {
			if need, ok := p.dblJoin[dst[j]]; ok {
				h, l := p.halves(v)
				if need[0] {
					lhs, rhs = append(lhs, dst[j]+"h"), append(rhs, h)
				}
				if need[1] {
					lhs, rhs = append(lhs, dst[j]+"l"), append(rhs, l)
				}
				continue
			}
		}
		if v >= 0 && j < len(dst) && dst[j] != "" && dst[j] != p.ref(v) {
			lhs, rhs = append(lhs, dst[j]), append(rhs, p.ref(v))
		}
	}
	if len(lhs) > 0 {
		p.line("%s = %s", strings.Join(lhs, ", "), strings.Join(rhs, ", "))
	}
}

func (p *printer) again(lp *loopCtx, vs []ir.V) {
	var lhs, rhs []string
	for j, v := range vs {
		if lp.post[j] {
			continue
		}
		if pq := lp.op.Sub[0].Params[j]; p.isDbl(pq) {
			h, l := p.halves(v)
			n := p.name(pq)
			lhs, rhs = append(lhs, n+"h", n+"l"), append(rhs, h, l)
			continue
		}
		q := p.name(lp.op.Sub[0].Params[j])
		if s := p.ref(v); s != q {
			lhs, rhs = append(lhs, q), append(rhs, s)
		}
		if sp, ok := lp.spare[j]; ok {
			// The swap: the buffer just read becomes the spare the next
			// iteration writes. A parallel assignment, so it reads the old q.
			lhs, rhs = append(lhs, sp), append(rhs, q)
		}
	}
	if len(lhs) > 0 {
		p.line("%s = %s", strings.Join(lhs, ", "), strings.Join(rhs, ", "))
	}
}

// assignDigits assigns each double-word join of into, named in dst, both
// digits of its value (ADR 0153); notDbl is vs with those positions left out,
// for assign.
func (p *printer) assignDigits(dst []string, into, vs []ir.V) {
	var lhs, rhs []string
	for j, v := range vs {
		if j < len(dst) && j < len(into) && dst[j] != "" && p.isDbl(into[j]) {
			h, l := p.halves(v)
			lhs, rhs = append(lhs, dst[j]+"h", dst[j]+"l"), append(rhs, h, l)
		}
	}
	if len(lhs) > 0 {
		p.line("%s = %s", strings.Join(lhs, ", "), strings.Join(rhs, ", "))
	}
}

func (p *printer) notDbl(into, vs []ir.V) []ir.V {
	out := append([]ir.V(nil), vs...)
	for j := range out {
		if j < len(into) && p.isDbl(into[j]) {
			out[j] = -1
		}
	}
	return out
}

// define binds a value to an expression.
func (p *printer) define(v ir.V, expr string) {
	if p.pl.Uses[p.pl.Res(v)] == 0 {
		return
	}
	p.line("%s := %s", p.name(v), expr)
}

// ---------------------------------------------------------------- statements

func (p *printer) stmt(s *ir.Stmt) {
	if !p.pl.Live(s) {
		return
	}
	switch s.Op {
	case ir.OConst, ir.OZero:
		// inline at every read
	case ir.OGlobal:
		// A TABLE OF CONSTANTS IS STATIC DATA (consttables-research): a package-level slice, the program's one copy, which
		// nothing writes (a table is a value; a buffer made of one is a copy)
		if xs, ok := ir.GlobalInts(s); ok {
			ty := p.typeOf(s.Res[0])
			el := make([]string, len(xs))
			for i, x := range xs {
				el[i] = strconv.FormatInt(x, 10)
			}
			n := "oro" + s.Name + "_" + ir.Ident(ty)
			emit.GoTableDecls[fmt.Sprintf("var %s = %s{%s}", n, ty, strings.Join(el, ", "))] = true
			p.define(s.Res[0], n)
			return
		}
		p.define(s.Res[0], emit.ExportName(s.Name))
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.ODiv, ir.ORem, ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe,
		ir.OAnd, ir.OOr, ir.OXor, ir.ONot, ir.OShl, ir.OShr, ir.OMod:
		if p.readsDouble(s) {
			p.dop(s)
			return
		}
		form := p.pl.Form(s)
		f := form[0]
		if s.Mode == ir.MTrap {
			if form[1] == "" {
				p.fail("the target has no checked form for %s", s.Op)
				return
			}
			f = form[1]
		}
		if f == "" {
			p.fail("the target has no spelling for %s", s.Op)
			return
		}
		expr := "(" + emit.Fill(f, p.refs(s.Args)...) + ")"
		if p.pl.Uses[p.pl.Res(s.Res[0])] == 0 {
			p.line("_ = %s", expr) // a trap kept for its effect
			return
		}
		p.define(s.Res[0], expr)
	case ir.OCall:
		p.call(s)
	case ir.OIndex:
		if p.dblTab(s.Args[0]) {
			p.dblRead(s)
			return
		}
		p.define(s.Res[0], p.outOf(s.Args[0], s.Res[0], fmt.Sprintf("%s[%s]", p.ref(s.Args[0]), p.ref(s.Args[1]))))
	case ir.OLen:
		p.define(s.Res[0], p.Len(s.Args[0], p.ref(s.Args[0])))
	case ir.OArray:
		// AN ELEMENT IS STORED IN THE TABLE'S STORAGE TYPE, as a store's is
		// (OSet): a variable is converted to a narrow element, and a constant,
		// untyped in Go, needs nothing. A literal of variables in a narrow range
		// was emitted unconverted and Go refused it; it had been unreachable,
		// because a literal's length was not known to the refiner, which
		// refused the program first (sumrep-2026-10-06).
		if p.words[s.Res[0]] != nil {
			return // printed as the variadic call's arguments (variadicWords)
		}
		if p.dblTab(s.Res[0]) {
			p.define(s.Res[0], "[]uint64{"+strings.Join(p.digits(s.Args), ", ")+"}")
			return
		}
		p.define(s.Res[0], fmt.Sprintf("%s{%s}", p.typeOf(s.Res[0]), strings.Join(p.elements(s), ", ")))
	case ir.OMap:
		rows := make([]string, 0, len(s.Args)/2)
		for j := 0; j+1 < len(s.Args); j += 2 {
			rows = append(rows, p.ref(s.Args[j])+": "+p.ref(s.Args[j+1]))
		}
		p.define(s.Res[0], fmt.Sprintf("%s{%s}", p.typeOf(s.Res[0]), strings.Join(rows, ", ")))
	case ir.ORead:
		p.read(s)
	case ir.OKeys:
		p.keys(s)
	case ir.OSet:
		if p.dblTab(s.Args[0]) {
			t, i := p.ref(s.Args[0]), p.ref(s.Args[1])
			d := p.digits(s.Args[2:])
			p.line("%s[2*%s], %s[2*%s+1] = %s, %s", t, i, t, i, d[0], d[1])
			return
		}
		p.line("%s[%s] = %s", p.ref(s.Args[0]), p.ref(s.Args[1]), p.into(s.Args[0], s.Args[2], p.ref(s.Args[2])))
	case ir.OInsert:
		if len(s.Args) > 3 {
			// a product's components, as the struct the map holds
			_, val, _ := core.MapTypes(p.f.Types[p.pl.Res(s.Args[0])])
			p.line("%s[%s] = %s{%s}", p.ref(s.Args[0]), p.ref(s.Args[1]), p.hostTy(val), strings.Join(p.refs(s.Args[2:]), ", "))
			return
		}
		p.line("%s[%s] = %s", p.ref(s.Args[0]), p.ref(s.Args[1]), p.ref(s.Args[2]))
	case ir.OIf:
		p.ifOp(s)
	case ir.OLoop:
		p.loop(s)
	case ir.OFn:
		p.fnLit(s)
	case ir.OBuild, ir.OBuildMap:
		p.build(s)
	case ir.ONew:
		p.newBuf(s, s.Res[0])
	case ir.ONewMap:
		p.line("%s := make(%s, %s)", p.name(s.Res[0]), p.typeOf(s.Res[0]), p.ref(s.Args[0]))
	case ir.OFreeze:
		p.pl.Alias[s.Res[0]] = p.pl.Res(s.Args[0])
	case ir.OTabulate:
		p.tabulate(s)
	case ir.ORestrict:
		// Go's slice expression is the restriction (L13): the same array, a
		// shorter view, which is what lets the host's prover share one bound.
		if p.dblTab(s.Args[0]) {
			p.define(s.Res[0], fmt.Sprintf("%s[:2*%s]", p.ref(s.Args[0]), p.ref(s.Args[1])))
			return
		}
		p.define(s.Res[0], fmt.Sprintf("%s[:%s]", p.ref(s.Args[0]), p.ref(s.Args[1])))
	case ir.OAssume:
		// An assumption: its caller guarantees it (ADR 0028). Nothing to run.
	case ir.OThe, ir.ORequire:
		p.fail("(%s …) in IR_P", s.Op)
	case ir.OCellRef:
		// THE ADDRESS OF A FRESH COPY (spec/local.md §5), as hand-written Go
		// takes &age: Go moves the copy to the heap when the address escapes.
		c := p.name(s.Res[0]) + "c" // declared at the function's top (function)
		p.line("%s = %s", c, p.ref(s.Args[0]))
		p.define(s.Res[0], "&"+c)
	case ir.OCellFresh:
		// A FRESH CELL HOLDS ITS TYPE'S ZERO at each call: the copy declared at
		// the top is reset here, Go's `new(T)` without its allocation.
		c := p.name(s.Res[0]) + "c"
		p.line("%s = %s", c, goZero(p.hostTy(s.Type)))
		p.define(s.Res[0], "&"+c)
	case ir.OCellGet:
		p.define(s.Res[0], "*"+p.ref(s.Args[0]))
	case ir.OCellSet:
		// A WRITE THROUGH THE REFERENCE (ADR 0143): a λ during a call writing
		// the caller's cell, which Go's closure reaches through the pointer
		p.line("*%s = %s", p.ref(s.Args[0]), p.ref(s.Args[1]))
	}
}

// elements are a table literal's elements, each in the table's storage type.
func (p *printer) elements(s *ir.Stmt) []string {
	elems := p.refs(s.Args)
	for j, a := range s.Args {
		if p.pl.Const[p.pl.Res(a)] == nil {
			elems[j] = p.into(s.Res[0], a, elems[j])
		}
	}
	return elems
}

func (p *printer) call(s *ir.Stmt) {
	// a lending variant is its host's own call (plan.HostCall)
	if h := plan.HostCall(p.tg, s); h.Name != s.Name {
		s = &h
	}
	q, ok := p.tg.Prims[s.Name]
	if !ok {
		p.fail("%s is not a primitive of target %s", s.Name, p.tg.Name)
		return
	}
	p.importsOf(q)
	expr := emit.Fill(q.Form, p.callRefs(s.Args)...)
	// GO'S OWN VARIADIC CALL for a list written at the call (variadicWords):
	// the elements in the spread's place, `f(x, a, b)` for `f(x, []T{a, b}...)`.
	if q.Variadic && len(s.Args) > 0 && p.words[s.Args[len(s.Args)-1]] != nil {
		lit := p.words[s.Args[len(s.Args)-1]]
		refs := p.refs(s.Args[:len(s.Args)-1])
		form := q.Form
		if elems := p.elements(lit); len(elems) > 0 {
			form = strings.Replace(form, "%s...", "%s", 1)
			refs = append(refs, strings.Join(elems, ", "))
		} else if strings.Contains(form, ", %s...") {
			form = strings.Replace(form, ", %s...", "", 1)
		} else {
			form = strings.Replace(form, "%s...", "", 1)
		}
		expr = emit.Fill(form, refs...)
	}
	switch {
	case q.Kind == "stmt":
		p.line("%s", expr)
	case len(q.Results) >= 2:
		recv := make([]string, len(s.Res))
		var conv []string
		used := false
		for i, v := range s.Res {
			if p.pl.Uses[p.pl.Res(v)] == 0 {
				recv[i] = "_"
				continue
			}
			used = true
			recv[i] = p.name(v)
			// EACH COMPONENT IS RECEIVED IN THE HOST'S TYPE AND CONVERTED TO ITS
			// CARRIER (ADR 0083: a representation is (H, d), and the declaration
			// fixes H at the call while ρ chose the carrier): the conversion d is
			// the identity on the integers both hold, written after the call,
			// since Go converts no component of a call returning several. A range
			// in the signed word goes to `int`; one in U to `uint64`, which Go's
			// `uint` results need (math/bits' Add, Mul: coercions-2026-11-27)
			if i < len(q.Results) && scalarRange(q.Results[i]) {
				h := p.name(v) + "h"
				recv[i] = h
				conv = append(conv, fmt.Sprintf("%s := %s(%s)", p.name(v), p.tg.HostType("int"), h))
			} else if i < len(q.Results) && unsignedRange(q.Results[i]) && !PlantUintUnconverted {
				h := p.name(v) + "h"
				recv[i] = h
				conv = append(conv, fmt.Sprintf("%s := uint64(%s)", p.name(v), h))
			}
		}
		if !used {
			p.line("%s", expr)
			return
		}
		p.line("%s := %s", strings.Join(recv, ", "), expr)
		for _, c := range conv {
			p.line("%s", c)
		}
	default:
		// AN UNUSED RESULT IS THE CALL ALONE, as written: stripping the wrapper
		// below kept `int(` of a scalar one and lost its `)` (ADR 0070's write-
		// borrows were the first unused integer results to reach here).
		if p.pl.Uses[p.pl.Res(s.Res[0])] == 0 {
			p.line("%s", expr)
			return
		}
		if scalarRange(q.Result) {
			// Received into the language's integer, as a several-result call is.
			expr = p.tg.HostType("int") + "(" + expr + ")"
		} else {
			expr = "(" + expr + ")"
		}
		p.define(s.Res[0], expr)
	}
}

// unsignedRange is a range in U = [0, 2⁶⁴) and past the signed word, held in
// `uint64` (ADR 0026 (10)).
func unsignedRange(ty string) bool {
	lo, hi, ok := core.IntRangeBig(ty)
	return ok && lo.Sign() >= 0 && !hi.IsInt64() && hi.BitLen() <= 64
}

// PlantUintUnconverted receives a U component in the host's own type, as
// before: `bits.Mul(x, y)`'s `uint` results reach a `uint64` and Go refuses
// the program (TestAHostIntegerTypeIsARepresentation).
var PlantUintUnconverted bool

func scalarRange(ty string) bool {
	_, _, ok := core.IntRange(ty)
	return ok
}

// read is `((m k) (fn (#t #p) …))`: Go's comma-ok, with the tag as an integer
// the program tests (maps.md).
func (p *printer) read(s *ir.Stmt) {
	if len(s.Res) > 2 {
		p.readSlots(s)
		return
	}
	tag, pay := s.Res[0], s.Res[1]
	pn := p.name(pay)
	if p.pl.Uses[p.pl.Res(pay)] == 0 {
		pn = "_"
	}
	ok := fmt.Sprintf("ok%d", tag)
	if p.pl.Uses[p.pl.Res(tag)] == 0 {
		if pn == "_" {
			return
		}
		p.line("%s := %s[%s]", pn, p.ref(s.Args[0]), p.ref(s.Args[1]))
		return
	}
	p.line("%s, %s := %s[%s]", pn, ok, p.ref(s.Args[0]), p.ref(s.Args[1]))
	p.line("%s := 1", p.name(tag))
	p.line("if %s {", ok)
	p.line("\t%s = 0", p.name(tag))
	p.line("}")
}

// readSlots reads a map whose value is a product: the struct, then each slot
// a field of it. An absent key's struct is the zero struct, whose fields no
// program observes (maps.md §5.3).
func (p *printer) readSlots(s *ir.Stmt) {
	tag := s.Res[0]
	used := false
	for _, v := range s.Res[1:] {
		if p.pl.Uses[p.pl.Res(v)] > 0 {
			used = true
		}
	}
	rec := "_"
	if used {
		rec = fmt.Sprintf("r%d", tag)
	}
	if p.pl.Uses[p.pl.Res(tag)] == 0 {
		if !used {
			return
		}
		p.line("%s := %s[%s]", rec, p.ref(s.Args[0]), p.ref(s.Args[1]))
	} else {
		ok := fmt.Sprintf("ok%d", tag)
		p.line("%s, %s := %s[%s]", rec, ok, p.ref(s.Args[0]), p.ref(s.Args[1]))
		p.line("%s := 1", p.name(tag))
		p.line("if %s {", ok)
		p.line("\t%s = 0", p.name(tag))
		p.line("}")
	}
	for j, v := range s.Res[1:] {
		if p.pl.Uses[p.pl.Res(v)] > 0 {
			p.line("%s := %s.c%d", p.name(v), rec, j)
		}
	}
}

// keys is the map's keys in ascending order (maps.md §7): the host's sort,
// because Go randomises its own iteration order.
func (p *printer) keys(s *ir.Stmt) {
	m := p.ref(s.Args[0])
	out := p.name(s.Res[0])
	p.line("%s := make(%s, 0, len(%s))", out, p.typeOf(s.Res[0]), m)
	p.line("for k := range %s {", m)
	p.line("\t%s = append(%s, k)", out, out)
	p.line("}")
	p.line("sort.Slice(%s, func(i, j int) bool { return %s[i] < %s[j] })", out, out, out)
	p.imps["sort"] = true
}

// ---------------------------------------------------------------- regions

func (p *printer) declare(res []ir.V) []string {
	dst := make([]string, len(res))
	for j, v := range res {
		if p.pl.Uses[p.pl.Res(v)] == 0 {
			continue
		}
		// AN `if`'S RESULT OF THE DOUBLE WORD (eshapes-research §1): the digits its uses read, Go refusing a variable unread
		if p.isDbl(v) {
			r := p.pl.Res(v)
			n := p.name(v)
			need := [2]bool{p.highs[r], p.lows[r]}
			if !need[0] && !need[1] {
				continue
			}
			if p.dblJoin == nil {
				p.dblJoin = map[string][2]bool{}
			}
			p.dblJoin[n] = need
			if need[0] {
				p.line("var %sh uint64", n)
			}
			if need[1] {
				p.line("var %sl uint64", n)
			}
			dst[j] = n
			continue
		}
		dst[j] = p.name(v)
		p.line("var %s %s", dst[j], p.typeOf(v))
	}
	return dst
}

func (p *printer) with(dst []string, f func()) {
	old := p.yieldTo
	p.yieldTo = dst
	f()
	p.yieldTo = old
}

func (p *printer) ifOp(s *ir.Stmt) {
	if e, ok := p.pl.Connective(s, p.ref, p); ok {
		p.define(s.Res[0], e)
		return
	}
	dst := p.declare(s.Res)
	p.line("if %s {", p.ref(s.Args[0]))
	p.ind++
	p.with(dst, func() { p.region(s.Sub[0], nil, false) })
	p.ind--
	p.line("} else {")
	p.ind++
	p.with(dst, func() { p.region(s.Sub[1], nil, false) })
	p.ind--
	p.line("}")
}

func (p *printer) build(s *ir.Stmt) {
	buf := s.Sub[0].Params[0]
	if sp, ok := p.spare[s]; ok {
		// A back-edge build writes into its loop's spare, cleared because a
		// build zero-fills (tables.md §14.3) and the program may rely on it.
		p.line("clear(%s)", sp)
		p.line("%s := %s", p.name(buf), sp)
	} else {
		p.make(s, buf)
	}
	p.zeros(s, buf)
	p.buildBody(s, buf)
}

// newBuf is a buffer's statement (spec/eval.md §7).
func (p *printer) newBuf(s *ir.Stmt, buf ir.V) {
	if sp, ok := p.spare[s]; ok {
		p.line("clear(%s)", sp)
		p.line("%s := %s", p.name(buf), sp)
	} else {
		p.make(s, buf)
	}
	p.zeros(s, buf)
}

func (p *printer) make(s *ir.Stmt, buf ir.V) {
	size := p.ref(s.Args[0])
	if p.dblTab(buf) {
		size = "2*" + size
	}
	p.line("%s := make(%s, %s)", p.name(buf), p.typeOf(buf), size)
}

// zeros: THE ZERO OF ℤ IS AN INTEGER (tables.md §14.3): a table of integers of any size
// (ztable.go) begins with it at every index, one object, since nothing writes into an
// element, and this table's own, since one of them may leave by a result
func (p *printer) zeros(s *ir.Stmt, buf ir.V) {
	if ir.ExactElems(p.f.Types[buf]) && !ir.PlantZeroFillNil && !ir.FillDead(p.f, s) {
		z, i := fmt.Sprintf("z%d", buf), fmt.Sprintf("i%d", buf)
		p.imps["math/big"] = true
		p.line("%s := new(big.Int)", z)
		p.line("for %s := range %s {", i, p.name(buf))
		p.ind++
		p.line("%s[%s] = %s", p.name(buf), i, z)
		p.ind--
		p.line("}")
	}
}

func (p *printer) buildBody(s *ir.Stmt, buf ir.V) {
	body := s.Sub[0]
	// A build whose every yield is its own buffer IS that buffer (ADR 0031's
	// freeze copies nothing).
	if len(s.Res) == 1 && p.pl.YieldsOnly(body, buf) {
		p.pl.Alias[s.Res[0]] = buf
		p.with(nil, func() { p.region(body, nil, false) })
		return
	}
	dst := p.declare(s.Res)
	p.with(dst, func() { p.region(body, nil, false) })
}

// tabulate is `alloc (table n f)`: allocate, then store the rule at every
// index (L11).
func (p *printer) tabulate(s *ir.Stmt) {
	t := p.name(s.Res[0])
	n := fmt.Sprintf("n%d", s.Res[0])
	i := p.name(s.Sub[0].Params[0])
	p.line("var %s %s = %s", n, p.tg.HostType("int"), p.ref(s.Args[0]))
	p.line("%s := make(%s, %s)", t, p.typeOf(s.Res[0]), n)
	p.line("for %s := 0; %s < %s; %s++ {", i, i, n, i)
	p.ind++
	e := fmt.Sprintf("e%d", s.Res[0])
	var ety string
	if y := plan.FirstYield(s.Sub[0]); len(y) == 1 {
		ety = p.typeOf(y[0])
	}
	p.line("var %s %s", e, ety)
	p.with([]string{e}, func() { p.region(s.Sub[0], nil, false) })
	x := e
	if y := plan.FirstYield(s.Sub[0]); len(y) == 1 {
		x = p.into(s.Res[0], y[0], e)
	} else if h, narrow := p.storage(s.Res[0]); narrow {
		x = h + "(" + e + ")"
	}
	p.line("%s[%s] = %s", t, i, x)
	p.ind--
	p.line("}")
}

// loop prints the Elgot iterate as `for`, deciding soleExit and PostVars.
func (p *printer) loop(s *ir.Stmt) {
	body := s.Sub[0]
	lp := &loopCtx{op: s, post: map[int]bool{}}
	for j, q := range body.Params {
		// A VARIABLE OF THE DOUBLE WORD is its two digits (ADR 0153), each a
		// uint64 set from its initial value's
		if p.isDbl(q) {
			h, l := p.halves(s.Args[j])
			n := p.name(q)
			p.line("var %sh, %sl uint64 = %s, %s", n, n, h, l)
			p.line("_, _ = %sh, %sl", n, n)
			continue
		}
		init := p.ref(s.Args[j])
		if p.f.Types[q] != "" && (p.pl.Const[p.pl.Res(s.Args[j])] != nil || strings.HasPrefix(p.typeOf(q), "int")) {
			p.line("var %s %s = %s", p.name(q), p.typeOf(q), init)
		} else {
			p.line("%s := %s", p.name(q), init)
		}
		if p.pl.Uses[p.pl.Res(q)] == 0 {
			p.line("_ = %s", p.name(q))
		}
	}
	d := p.pl.DecideLoop(s)
	// soleExit: a result that IS a parameter is that parameter.
	lp.result = make([]string, len(s.Res))
	for j, rv := range s.Res {
		if k := d.Coalesced[j]; k >= 0 {
			p.pl.Alias[rv] = body.Params[k]
			continue
		}
		if p.pl.Uses[p.pl.Res(rv)] > 0 {
			lp.result[j] = p.name(rv)
			if p.isDbl(rv) {
				p.line("var %sh, %sl uint64", lp.result[j], lp.result[j])
				continue
			}
			p.line("var %s %s", lp.result[j], p.typeOf(rv))
		}
	}
	// PostVars: the stepped parameters, in the post clause.
	var postL, postR []string
	for j, q := range body.Params {
		if step, ok := d.Post[j]; ok && !p.isDbl(q) {
			lp.post[j] = true
			postL = append(postL, p.name(q))
			postR = append(postR, fmt.Sprintf("(%s + %s)", p.name(q), p.lit(step)))
		}
	}
	// Buffer reuse: a spare per alternating parameter, allocated once.
	for j, q := range body.Params {
		sb, ok := d.Spare[j]
		if !ok {
			continue
		}
		if lp.spare == nil {
			lp.spare = map[int]string{}
		}
		sp := fmt.Sprintf("sp%d", p.pl.Res(q))
		lp.spare[j] = sp
		if p.spare == nil {
			p.spare = map[*ir.Stmt]string{}
		}
		p.spare[sb.Build] = sp
		size := sb.Len
		if p.dblTab(q) {
			size *= 2
		}
		p.line("%s := make(%s, %d)", sp, p.typeOf(q), size)
	}
	if len(postL) > 0 {
		p.line("for ; ; %s = %s {", strings.Join(postL, ", "), strings.Join(postR, ", "))
	} else {
		p.line("for {")
	}
	p.ind++
	old := p.yieldTo
	p.yieldTo = nil
	p.region(body, lp, false)
	p.yieldTo = old
	p.ind--
	p.line("}")
}

// ---------------------------------------------------------------- the Speller (ir/plan)

func (p *printer) Op(s *ir.Stmt, args []string) string {
	if p.readsDouble(s) {
		return "" // two digits are no one expression: printed as statements (dop)
	}
	f := p.pl.Spell[s.Op][0]
	if f == "" {
		return ""
	}
	return "(" + emit.Fill(f, args...) + ")"
}

func (p *printer) Index(s *ir.Stmt, t, i string) string {
	return p.outOf(s.Args[0], s.Res[0], t+"["+i+"]")
}

func (p *printer) Len(v ir.V, t string) string {
	if p.dblTab(v) {
		return "(len(" + t + ") / 2)"
	}
	return "len(" + t + ")"
}

func (p *printer) Call(s *ir.Stmt, args []string) string {
	q := p.tg.Prims[s.Name]
	p.importsOf(q)
	e := "(" + emit.Fill(q.Form, args...) + ")"
	if scalarRange(q.Result) {
		e = p.tg.HostType("int") + e
	}
	return e
}

func (p *printer) Or(a, b string) string  { return "(" + a + " || " + b + ")" }
func (p *printer) And(a, b string) string { return "(" + a + " && " + b + ")" }
func (p *printer) Not(c string) string    { return "(!" + c + ")" }

// Cond: Go has no conditional expression.
func (p *printer) Cond(c, a, b string) string { return "" }

// FromResidual is the IR's whole path to Go for one definition: lower (L),
// finalize (IR_A → IR_P), verify, print (docs/spec/ir.md §7–§9).
func FromResidual(tg *emit.Target, name string, sig *core.Sig, nf *core.Term) (string, error) {
	nf, err := ir.DecideMarks(tg, name, sig, nf, nil)
	if err != nil {
		return "", err
	}
	f, err := ir.Lower(tg, name, sig, nf, ir.Options{Decided: true})
	if err != nil {
		return "", err
	}
	if _, err := ir.SelectNumbers(tg, f); err != nil {
		return "", err
	}
	return FromFunc(tg, f)
}

// FromFunc prints a lowered and DECIDED function (ir.Decide): the step to
// IR_P, the verifier, and the printer. It is what the pipeline calls, so the
// modes the IR decided are the ones printed.
func FromFunc(tg *emit.Target, f *ir.Func) (string, error) {
	if err := ir.ToP(tg, f); err != nil {
		return "", err
	}
	return Func(tg, f)
}

// fnLit prints a λ the host applies during a call (ADR 0143) as Go's own
// closure, bound to its value: `v10 := func(v11h int32) bool { … }`. Its
// parameters take the host's types, the claim's sets' representations (the
// target's `repr`, narrowest first, as a table's element is), each converted
// to ours on entry; its result is converted back at each return. Its free
// values are the enclosing function's variables, which Go's closure reads in
// place; Go keeps a closure the callee does not let escape on the stack.
func (p *printer) fnLit(s *ir.Stmt) {
	body := s.Sub[0]
	d, _, ok := p.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix))
	if !ok || len(d.Params) != len(body.Params) {
		p.fail("%s is no callback type of %d parameter(s)", s.Type, len(body.Params))
		return
	}
	lent := plan.LentFn(s)
	ps := body.Params
	if lent {
		// the lent buffer: the caller's slice, closed over (plan.Alias)
		ps = ps[:len(ps)-1]
		d.Result = plan.UnlentResult(d.Result)
	}
	host := func(set string) (string, bool) {
		if _, _, ok := core.IntRangeBig(set); ok {
			h := p.tg.HostType(set)
			return h, h != p.tg.HostType("int")
		}
		return p.hostTy(set), false
	}
	params := make([]string, len(ps))
	var convs []string
	for j, q := range ps {
		h, narrow := host(d.Params[j])
		if p.pl.Uses[p.pl.Res(q)] == 0 {
			params[j] = "_ " + h // a parameter the λ ignores: Go refuses an unused variable
			continue
		}
		if narrow {
			params[j] = p.name(q) + "h " + h
			convs = append(convs, fmt.Sprintf("%s := %s(%sh)", p.name(q), p.tg.HostType("int"), p.name(q)))
		} else {
			params[j] = p.name(q) + " " + h
		}
	}
	rt, narrow := host(d.Result)
	if lent && d.Result == core.UnitType {
		rt = "" // a callback whose host ignores its value
	}
	p.line("%s := func(%s) %s {", p.name(s.Res[0]), strings.Join(params, ", "), rt)
	p.ind++
	for _, c := range convs {
		p.line("%s", c)
	}
	saved, savedTo, savedLent := p.retConv, p.yieldTo, p.lentRet
	p.retConv, p.yieldTo, p.lentRet = "", nil, lent
	if narrow {
		p.retConv = rt
	}
	p.region(body, nil, true)
	p.retConv, p.yieldTo, p.lentRet = saved, savedTo, savedLent
	p.ind--
	p.line("}")
}
