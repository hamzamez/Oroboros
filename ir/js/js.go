// Package js prints IR_P as JavaScript: a model of Σ in JavaScript
// (docs/spec/ir.md §9). The decisions are ir/plan's; this is the spelling.
//
// What is JavaScript's own, each measured on V8 (native-js-2026-08-20,
// multiresult-2026-08-22, maps-2026-08-30):
//   - a loop in the function's tail RETURNS from its exits instead of
//     assigning a result and breaking (1.31×): L2, the join's continuation is
//     the function's return;
//   - several results are an OBJECT {f0, f1}, not an array (1.62× when the
//     caller reads a field, equal when it destructures);
//   - a table is `new Array(n).fill(0)`, PACKED (a sparse array is a
//     dictionary on V8); a map is a plain object;
//   - JavaScript has no tuple assignment (the comma operator is not one, which
//     the term backend was caught by), so the back edge is ir/plan's parallel
//     move, sequentialised with one temporary per cycle;
//   - an `if` whose arms are expression trees is a conditional expression.
//
// A number is a double and the word is ±(2⁵³−1), so an integer needs no
// conversion; ℤ's division is the target's `idiv`, never `/` (IntegerDivision).
package js

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// Func prints one IR_P function. Imports go to emit.JSImports, which the file
// writer reads, as the term backend does.

// PlantMapKeyNamed writes a map literal's key as it is printed elsewhere (TestAMapLiteralsKeyIsItsValue).
var PlantMapKeyNamed bool

func Func(tg *emit.Target, f *ir.Func) (string, error) {
	p := &printer{tg: tg, f: f, pl: plan.New(tg, f), pending: map[ir.V]string{}, own: ir.OwnReferences(f), defs: map[ir.V]*ir.Stmt{}}
	f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				p.defs[v] = &r.Stmts[i]
			}
		}
	})
	p.folded = p.fold()
	p.sized = p.sizes()
	p.inline = p.pl.Inlinable()
	if !PlantListSpread {
		p.words = p.pl.Words(tg, p.inline, true)
	}
	out, err := p.function()
	if err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	return out, nil
}

type printer struct {
	// lentRet: printing a lent λ's exits, which drop the buffer's version
	lentRet int // how many lent buffers a λ's exits hand back first
	tg      *emit.Target
	f       *ir.Func
	pl      *plan.Plan
	b       strings.Builder
	ind     int
	err     error
	tmp     int
	yieldTo []string
	spare   map[*ir.Stmt]string
	tailOp  *ir.Stmt // the loop whose exits return: the function's tail

	words   map[ir.V]*ir.Stmt // a table written only as a list a call spreads (plan.Words)
	inline  map[ir.V]bool     // values written at their use (ir/plan Inlinable)
	pending map[ir.V]string   // their expressions, until the use reads them
	own     map[ir.V]bool     // references no host receives (ir.OwnReferences)
	held    map[ir.V]string   // a kept λ's captured variables, each held where it was made

	defs   map[ir.V]*ir.Stmt // each value's statement
	folded map[ir.V]*big.Int // the closed values, each written as its literal (laws.go)
	sized  map[ir.V]bool     // the maps that carry their length beside them (sizes)
	object map[ir.V]ir.V     // which of them a value is
}

// loopCtx is what a loop's body needs at its exits.
type loopCtx struct {
	op     *ir.Stmt
	post   map[int]bool
	result []string
	spare  map[int]string
	tail   bool // its breaks return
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

func (p *printer) fresh(stem string) string {
	p.tmp++
	return fmt.Sprintf("%s%d", stem, p.tmp)
}

// ---------------------------------------------------------------- names

func (p *printer) name(v ir.V) string {
	if c, ok := p.held[p.pl.Res(v)]; ok {
		return c // the value a kept λ captured, of a variable that moves on
	}
	return fmt.Sprintf("v%d", p.pl.Res(v))
}

func (p *printer) ref(v ir.V) string {
	v = p.pl.Res(v)
	if e, ok := p.pending[v]; ok {
		// Not consumed: the value is read once in the PROGRAM, but a printer
		// may spell a read more than once while it tries alternatives (the
		// connective, then the ternary); only one spelling is kept.
		return e
	}
	if c, ok := p.folded[v]; ok {
		return literal(c)
	}
	if d := p.pl.Const[v]; d != nil {
		if c, ok := ir.ConstValue(d); ok && ir.IsBigConst(p.tg, p.f, v, d) {
			return c.String() + "n" // ADR 0157: the BigInt literal
		}
		return lit(d)
	}
	if p.pl.Zero[v] {
		return "null" // a non-scalar's zero: no case reads it
	}
	return p.name(v)
}

func (p *printer) refs(vs []ir.V) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = p.ref(v)
	}
	return out
}

func lit(d *core.Term) string {
	switch d.Kind {
	case core.KInt:
		return strconv.FormatInt(d.Int, 10)
	case core.KDec:
		f, _ := d.Dec.Float64()
		switch {
		case math.IsInf(f, 1):
			return "Infinity"
		case math.IsInf(f, -1):
			return "-Infinity"
		case math.IsNaN(f):
			return "NaN"
		}
		return strconv.FormatFloat(f, 'g', -1, 64)
	case core.KBool:
		if d.IsTrue() {
			return "true"
		}
		return "false"
	case core.KStr:
		return emit.UTF16StringLit(d.Str)
	}
	return d.String()
}

// keyedByStrings says m is a map whose key is a string, which this host holds in a Map. A
// string is any name, and an object answers for its prototype's (`toString`) and loses
// `__proto__`; an object with no prototype would do, and is 1.4× faster at a lookup, and
// counts its keys by listing them, where a program asks `len` at each insert its capacity
// bounds (ADR 0121). An integer's map is the plain object (maps.md §8.2).
func (p *printer) keyedByStrings(m ir.V) bool {
	k, _, ok := core.MapTypes(p.f.Types[p.pl.Res(m)])
	return ok && k == "string" && !PlantStringKeysInherit
}

// PlantStringKeysInherit makes a string-keyed map a plain object, which answers for
// `toString` (TestAMapOfEveryKeyWithAnEquality).
var PlantStringKeysInherit bool

// lookup is a map's value at a key, undefined where the key is absent.
func (p *printer) lookup(v ir.V, m, k string) string {
	if p.keyedByStrings(v) {
		return m + ".get(" + k + ")"
	}
	return m + "[" + k + "]"
}

// byCodePoint is the order on strings (ADR 0187) as JavaScript's comparator: where two
// strings first differ, their units in code-point order, a surrogate, which is a scalar past
// U+FFFF, after every other unit.
const byCodePoint = "(a, b) => { const n = Math.min(a.length, b.length); for (let i = 0; i < n; i++) { " +
	"const x = a.charCodeAt(i), y = b.charCodeAt(i); if (x !== y) { const f = c => c < 0xD800 ? c : c < 0xE000 ? c + 0x2000 : c - 0x800; " +
	"return f(x) - f(y); } } return a.length - b.length; }"

func (p *printer) isMap(v ir.V) bool { return strings.HasPrefix(p.f.Types[p.pl.Res(v)], "map ") }

// ---------------------------------------------------------------- the function

func (p *printer) function() (string, error) {
	params := make([]string, len(p.f.Params))
	for i, v := range p.f.Params {
		params[i] = p.name(v)
	}
	p.tailOp = p.tailLoop()
	async := "" // one that waits gives the page back meanwhile, and answers a promise (ir/timers.go)
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OCall && strings.HasPrefix(p.tg.Prims.At(s.Name).Form, "await ") {
				async = "async "
			}
		}
	})
	p.line("export %sfunction %s(%s) {", async, emit.JSMangle(p.f.Name), strings.Join(params, ", "))
	p.ind++
	p.region(p.f.Body, nil, true)
	p.ind--
	p.line("}")
	return p.b.String(), p.err
}

// tailLoop is the loop, if any, whose results the function returns directly:
// the body's last statement, yielded as it is. Its exits return (L2).
func (p *printer) tailLoop() *ir.Stmt {
	r := p.f.Body
	if r.T != ir.TYield || len(r.Stmts) == 0 {
		return nil
	}
	s := &r.Stmts[len(r.Stmts)-1]
	if s.Op != ir.OLoop || len(s.Res) != len(r.Args) {
		return nil
	}
	for j, a := range r.Args {
		if a != s.Res[j] {
			return nil
		}
	}
	return s
}

// ret is the return of the function's results.
func (p *printer) ret(vs []ir.V) {
	// A LENT λ'S EXIT hands the buffer's version back first, which is the
	// caller's variable written in place: the arrow returns what follows it
	if p.lentRet > 0 && len(vs) >= p.lentRet {
		vs = vs[p.lentRet:]
	}
	if len(vs) == 1 && len(p.f.Results) == 1 && p.f.Results[0] == "prod()" {
		p.line("return;") // the unit's value: a callback whose host ignores it
		return
	}
	switch len(vs) {
	case 0:
		p.line("return;")
	case 1:
		p.line("return %s;", p.ref(vs[0]))
	default:
		fields := make([]string, len(vs))
		for i, v := range vs {
			fields[i] = fmt.Sprintf("f%d: %s", i, p.ref(v))
		}
		// An OBJECT, not an array (multiresult-2026-08-22).
		p.line("return {%s};", strings.Join(fields, ", "))
	}
}

func (p *printer) region(r *ir.Region, lp *loopCtx, top bool) {
	for i := range r.Stmts {
		p.stmt(&r.Stmts[i])
	}
	switch r.T {
	case ir.TYield:
		if top {
			if p.tailOp != nil && r == p.f.Body {
				return // the tail loop returned from every exit
			}
			p.ret(r.Args)
			return
		}
		p.move(p.yieldTo, r.Args)
	case ir.TContinue:
		p.again(lp, r.Args)
		p.line("continue;")
	case ir.TBreak:
		if lp != nil && lp.tail {
			p.ret(r.Args)
			return
		}
		if lp != nil {
			p.move(lp.result, r.Args)
		}
		p.line("break;")
	case ir.TBranch:
		p.line("if (%s) {", p.ref(r.Cond))
		p.ind++
		p.region(r.Then, lp, top)
		p.ind--
		if plan.Terminates(r.Then, top) || lp != nil && lp.tail && returns(r.Then) {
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

// returns: every leaf of r leaves by a break of a tail loop, which returns.
func returns(r *ir.Region) bool {
	switch r.T {
	case ir.TBreak, ir.TContinue, ir.TUnreachable:
		return true
	case ir.TBranch:
		return returns(r.Then) && returns(r.Else)
	}
	return false
}

// move is a parallel move dst ← vs, sequentialised by ir/plan.
func (p *printer) move(dst []string, vs []ir.V) {
	src := make([]string, len(dst))
	d := make([]string, len(dst))
	for j := range dst {
		if j < len(vs) {
			d[j], src[j] = dst[j], p.ref(vs[j])
		}
	}
	p.moves(d, src)
}

func (p *printer) moves(dst, src []string) {
	temps := map[string]bool{}
	for _, m := range plan.Moves(dst, src, func() string { t := p.fresh("u"); temps[t] = true; return t }) {
		if temps[m[0]] {
			p.line("const %s = %s;", m[0], m[1])
		} else {
			p.line("%s = %s;", m[0], m[1])
		}
	}
}

// again is the back edge: the parameters' parallel move, minus what the post
// clause updates, plus the swap of each reused buffer with its spare.
func (p *printer) again(lp *loopCtx, vs []ir.V) {
	var dst, src []string
	for j, v := range vs {
		if lp.post[j] {
			continue
		}
		q := p.name(lp.op.Sub[0].Params[j])
		dst, src = append(dst, q), append(src, p.ref(v))
		if sp, ok := lp.spare[j]; ok {
			dst, src = append(dst, sp), append(src, q) // the spare takes the old buffer
		}
	}
	p.moves(dst, src)
}

func (p *printer) define(v ir.V, expr string) {
	if !p.pl.Read(v) {
		return
	}
	if p.inline[v] {
		p.pending[v] = expr // β: written where it is read
		return
	}
	p.line("const %s = %s;", p.name(v), expr)
}

// ---------------------------------------------------------------- statements

func (p *printer) stmt(s *ir.Stmt) {
	if !p.pl.Live(s) {
		return
	}
	if len(s.Res) == 1 && p.folded[s.Res[0]] != nil {
		return // a closed value, its literal written where it is read (laws.go)
	}
	switch s.Op {
	case ir.OConst, ir.OAssume, ir.OZero:
	case ir.OGlobal:
		// a table of constants: a module constant, the program's one copy (ir/golang's)
		if xs, ok := ir.GlobalInts(s); ok {
			if p.words[s.Res[0]] != nil { // a list, written at its call
				return
			}
			el := numerals(xs)
			text, tag := "["+strings.Join(el, ", ")+"]", "a"
			if ta := p.typed(s.Res[0]); ta != "" {
				text, tag = ta+".of("+strings.Join(el, ", ")+")", ir.Ident(ta)
			}
			n := "oro" + s.Name + "_" + tag
			p.tg.Printed().JSGlobals[fmt.Sprintf("const %s = %s;", n, text)] = true
			p.define(s.Res[0], n)
			return
		}
		p.define(s.Res[0], emit.JSMangle(s.Name))
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.ODiv, ir.ORem, ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe,
		ir.OAnd, ir.OOr, ir.OXor, ir.ONot, ir.OShl, ir.OShr, ir.OMod:
		// AN OPERATION WITH ITS IDENTITY OR ABSORBING ELEMENT IS THAT OPERAND (laws.go)
		if other, ok := p.identity(s); ok {
			p.define(s.Res[0], p.ref(other))
			return
		}
		form := p.pl.Form(s)
		f := form[0]
		if s.Mode == ir.MTrap {
			f = form[1]
		}
		if f == "" {
			p.fail("the target has no spelling for (%s %s)", s.Op, s.Mode)
			return
		}
		expr := "(" + emit.Fill(f, p.refs(s.Args)...) + ")"
		if !p.pl.Read(s.Res[0]) {
			p.line("%s;", expr) // a trap kept for its effect
			return
		}
		p.define(s.Res[0], expr)
	case ir.OCall:
		p.call(s)
	case ir.OIndex:
		p.define(s.Res[0], fmt.Sprintf("%s[%s]", p.ref(s.Args[0]), p.ref(s.Args[1])))
	case ir.OLen:
		p.define(s.Res[0], p.Len(s.Args[0], p.ref(s.Args[0])))
	case ir.OArray:
		if p.words[s.Res[0]] != nil {
			return // written as the call's arguments
		}
		if ta := p.typed(s.Res[0]); ta != "" {
			p.define(s.Res[0], ta+".of("+strings.Join(p.refs(s.Args), ", ")+")")
			return
		}
		p.define(s.Res[0], "["+strings.Join(p.refs(s.Args), ", ")+"]")
	case ir.OMap:
		rows := make([]string, 0, len(s.Args)/2)
		if p.keyedByStrings(s.Res[0]) {
			for j := 0; j+1 < len(s.Args); j += 2 {
				rows = append(rows, "["+p.ref(s.Args[j])+", "+p.ref(s.Args[j+1])+"]")
			}
			p.define(s.Res[0], "new Map(["+strings.Join(rows, ", ")+"])")
			return
		}
		for j := 0; j+1 < len(s.Args); j += 2 {
			// A KEY IS WHAT IT IS, AND NOT ITS NAME: `{v0: 20}` has the key "v0", and `{-1: 10}` is no JavaScript, so a key that is not a numeral written out is computed,
			// `{[v0]: 20}`. `map { n : 20 }` read at n was 'none (guards-2026-12-13). PlantMapKeyNamed.
			k := p.ref(s.Args[j])
			if strings.Trim(k, "0123456789") != "" && !PlantMapKeyNamed {
				k = "[" + k + "]"
			}
			rows = append(rows, k+": "+p.ref(s.Args[j+1]))
		}
		p.define(s.Res[0], "{"+strings.Join(rows, ", ")+"}")
	case ir.ORead:
		// A plain object's absent key is `undefined`, which no value of the
		// language is, so `=== undefined` decides the domain exactly
		// (maps-2026-08-30).
		m, k := p.ref(s.Args[0]), p.ref(s.Args[1])
		tag, pay := s.Res[0], s.Res[1]
		if len(s.Res) > 2 {
			// A PRODUCT'S SLOTS (emit/mapprod.go), an array's elements. An
			// absent key's slots are `undefined` by `?.`, a payload no program
			// observes (maps.md §5.3), and never a TypeError.
			rec := p.fresh("r")
			p.line("const %s = %s;", rec, p.lookup(s.Args[0], m, k))
			if p.pl.Read(tag) {
				p.line("const %s = %s === undefined ? 1 : 0;", p.name(tag), rec)
			}
			for j, v := range s.Res[1:] {
				if p.pl.Read(v) && !PlantAbsentUndefined {
					p.line("const %s = %s?.[%d] ?? %s;", p.name(v), rec, j, p.zeroOf(v))
				} else if p.pl.Read(v) {
					p.line("const %s = %s?.[%d];", p.name(v), rec, j)
				}
			}
			return
		}
		// AN ABSENT KEY'S PAYLOAD IS THE ZERO of its type (data.md §5.5.5),
		// as a constructor writes into an unselected slot: the option's
		// representation is then the injective section, and its equality
		// componentwise (ADR 0186). `undefined` had been the payload, which
		// no program observed until equality did.
		pn := p.name(pay)
		if !p.pl.Read(pay) {
			pn = p.fresh("p")
		}
		if p.pl.Read(pay) && !PlantAbsentUndefined {
			raw := p.fresh("r")
			p.line("const %s = %s;", raw, p.lookup(s.Args[0], m, k))
			if p.pl.Read(tag) {
				p.line("const %s = %s === undefined ? 1 : 0;", p.name(tag), raw)
			}
			p.line("const %s = %s ?? %s;", pn, raw, p.zeroOf(pay))
			return
		}
		p.line("const %s = %s;", pn, p.lookup(s.Args[0], m, k))
		if p.pl.Read(tag) {
			p.line("const %s = %s === undefined ? 1 : 0;", p.name(tag), pn)
		}
	case ir.OKeys:
		// Object keys are STRINGS, and `sort` without a comparator is
		// lexicographic: both would be wrong answers (maps.md §7).
		if p.keyedByStrings(s.Args[0]) {
			p.define(s.Res[0], fmt.Sprintf("[...%s.keys()].sort(%s)", p.ref(s.Args[0]), byCodePoint))
			return
		}
		p.define(s.Res[0], fmt.Sprintf("Object.keys(%s).map(Number).sort((a, b) => a - b)", p.ref(s.Args[0])))
	case ir.OSet, ir.OInsert:
		if n := p.sizeOf(s.Args[0]); s.Op == ir.OInsert && n != "" {
			m := p.name(s.Args[0])
			p.line("{")
			p.ind++
			p.line("const $k = %s;", p.ref(s.Args[1]))
			if s.Removes() {
				p.line("if (%s[$k] !== undefined) { %s--; delete %s[$k]; }", m, n, m)
				p.ind--
				p.line("}")
				break
			}
			p.line("if (%s[$k] === undefined) %s++;", m, n)
			if v := strings.Join(p.refs(s.Args[2:]), ", "); len(s.Args) > 3 {
				p.line("%s[$k] = [%s];", m, v)
			} else {
				p.line("%s[$k] = %s;", m, v)
			}
			p.ind--
			p.line("}")
			break
		}
		if s.Removes() {
			if p.keyedByStrings(s.Args[0]) {
				p.line("%s.delete(%s);", p.ref(s.Args[0]), p.ref(s.Args[1]))
				break
			}
			p.line("delete %s[%s];", p.ref(s.Args[0]), p.ref(s.Args[1]))
			break
		}
		if s.Op == ir.OInsert && len(s.Args) > 3 {
			// a product's components, as the array the map holds
			if p.keyedByStrings(s.Args[0]) {
				p.line("%s.set(%s, [%s]);", p.ref(s.Args[0]), p.ref(s.Args[1]), strings.Join(p.refs(s.Args[2:]), ", "))
				break
			}
			p.line("%s[%s] = [%s];", p.ref(s.Args[0]), p.ref(s.Args[1]), strings.Join(p.refs(s.Args[2:]), ", "))
			break
		}
		if s.Op == ir.OInsert && p.keyedByStrings(s.Args[0]) {
			p.line("%s.set(%s, %s);", p.ref(s.Args[0]), p.ref(s.Args[1]), p.ref(s.Args[2]))
			break
		}
		p.line("%s[%s] = %s;", p.ref(s.Args[0]), p.ref(s.Args[1]), p.ref(s.Args[2]))
	case ir.ORestrict:
		// A view buys V8 nothing: the restriction is its table (L13 holds of
		// the table itself on every index below n).
		p.pl.Alias[s.Res[0]] = s.Args[0]
	case ir.OIf:
		p.ifOp(s)
	case ir.OFn:
		p.fnLit(s)
	case ir.OCellSet:
		// A WRITE OF THE CALLER'S CELL from a λ under an `ordered` host (ADR
		// 0143): the reference is the variable itself, which the arrow closes
		// over, so the write is an assignment to it
		if PlantCellWriteLocal {
			p.line("{ let %s = %s; }", p.name(s.Args[0]), p.ref(s.Args[1]))
			return
		}
		p.line("%s = %s;", p.name(s.Args[0]), p.ref(s.Args[1]))
	case ir.OLoop:
		p.loop(s)
	case ir.ONew:
		if sp, ok := p.spare[s]; ok {
			p.line("%s.fill(%s);", sp, p.zeroElem(s.Res[0]))
			p.line("const %s = %s;", p.name(s.Res[0]), sp)
		} else {
			p.line("const %s = %s;", p.name(s.Res[0]), p.newTable(s.Res[0], p.ref(s.Args[0])))
		}
	case ir.ONewMap:
		if p.keyedByStrings(s.Res[0]) {
			p.line("const %s = new Map();", p.name(s.Res[0]))
		} else {
			p.line("const %s = {};", p.name(s.Res[0]))
			if p.sized[s.Res[0]] {
				p.line("let %s_size = 0;", p.name(s.Res[0]))
			}
		}
	case ir.OCopyMap:
		// a map value into a buffer, its copy (ADR 0216), made as its source was: a Map's constructor, or the object's own
		// properties into a fresh one
		if p.keyedByStrings(s.Res[0]) {
			p.line("const %s = new Map(%s);", p.name(s.Res[0]), p.ref(s.Args[0]))
		} else {
			p.line("const %s = Object.assign({}, %s);", p.name(s.Res[0]), p.ref(s.Args[0]))
		}
	case ir.OFreeze:
		p.pl.Alias[s.Res[0]] = p.pl.Res(s.Args[0])
	case ir.OTabulate:
		p.tabulate(s)
	case ir.OCellRef:
		// A REFERENCE NO HOST RECEIVES (ADR 0143) is read and written only by
		// the function and the λs its calls are given: a variable of its own,
		// initialized with the cell's value, which an arrow function captures
		// by reference (ECMA-262's closures), so no holder is needed
		if !p.own[s.Res[0]] {
			p.fail("(%s …): a cell a host writes is not built on this target (spec/local.md §5)", s.Op)
			return
		}
		p.line("let %s = %s;", p.name(s.Res[0]), p.ref(s.Args[0]))
	case ir.OCellGet:
		if !p.own[p.pl.Res(s.Args[0])] {
			p.fail("(%s …): a cell a host writes is not built on this target (spec/local.md §5)", s.Op)
			return
		}
		// the value now, a constant: a later write must not change it
		p.line("const %s = %s;", p.name(s.Res[0]), p.name(s.Args[0]))
	case ir.OCellFresh:
		// No host of this target takes a cell (spec/local.md §5): Java and
		// JavaScript have no pointers, and their out-parameters are arrays
		// and objects, already buffers and handles.
		p.fail("(%s …): a cell a host writes is not built on this target (spec/local.md §5)", s.Op)
	case ir.OThe, ir.ORequire:
		p.fail("(%s …) in IR_P", s.Op)
	}
}

// elements are a list's as they are written.
func (p *printer) elements(s *ir.Stmt) []string {
	if xs, ok := ir.GlobalInts(s); ok {
		return numerals(xs)
	}
	return p.refs(s.Args)
}

func numerals(xs []*big.Int) []string {
	el := make([]string, len(xs))
	for i, x := range xs {
		el[i] = x.String()
	}
	return el
}

// PlantListSpread writes a list given at a call as a table and spreads it, `console.log(...[a, b])`, as before (TestAListIsTheCallsArguments).
var PlantListSpread bool

// imports has the file say what an operation needs: a module, or a name of the page's own, `let …`. The call written inside an expression took every one for a module, and the page did not load
// (the codecs' finding 4). PlantLetIsAModule.
func (p *printer) imports(what string) {
	if strings.HasPrefix(what, "let ") && !PlantLetIsAModule {
		p.tg.Printed().JSGlobals[what] = true
	} else if what != "" {
		p.tg.Printed().JSImports[what] = true
	}
}

// PlantLetIsAModule writes a page's own name among the modules (TestATextIsReadInsideAnExpression).
var PlantLetIsAModule bool

func (p *printer) call(s *ir.Stmt) {
	// a lending variant is its host's own call (plan.HostCall)
	if h := plan.HostCall(p.tg, s); h.Name != s.Name {
		s = &h
	}
	q, ok := p.tg.Prims.Get(s.Name)
	if !ok {
		p.fail("%s is not a primitive of target %s", s.Name, p.tg.Name)
		return
	}
	if strings.HasPrefix(s.Name, emit.HandedBack) { // the host reads what it lent when the function returns
		return
	}
	p.imports(q.Import)
	args := p.refs(s.Args)
	if n := len(s.Args) - 1; q.Variadic && n >= 0 && p.words[s.Args[n]] != nil {
		q.Form, args = plan.Listed(q, q.Form, args[:n], p.elements(p.words[s.Args[n]]))
	}
	switch {
	case q.Kind == "stmt":
		p.line("%s;", emit.Fill(q.Form, args...))
	case len(q.Results) >= 2:
		out := make([]string, len(s.Res))
		for i, v := range s.Res {
			out[i] = p.name(v)
		}
		if emit.MultiPrimDests(q.Form, len(q.Results)) {
			// The template assigns into destinations: a host that signals
			// failure out of band, whose `catch` arm writes them.
			p.line("let %s;", strings.Join(out, ", "))
			for _, l := range strings.Split(emit.Fill(emit.FillDests(q.Form, out), args...), "\n") {
				if t := strings.TrimSpace(l); t != "" {
					p.line("%s", t)
				}
			}
			return
		}
		fields := make([]string, len(out))
		for i, n := range out {
			fields[i] = fmt.Sprintf("f%d: %s", i, n)
		}
		p.line("const {%s} = %s;", strings.Join(fields, ", "), emit.Fill(q.Form, args...))
	case emit.MultiPrimDests(q.Form, 1):
		// THE DESTINATION SHAPE AT ONE RESULT, as at several: a `try` is a
		// statement, so a single result is given a destination too (lib/os's
		// WriteFile).
		n := p.name(s.Res[0])
		p.line("let %s;", n)
		for _, l := range strings.Split(emit.Fill(emit.FillDests(q.Form, []string{n}), args...), "\n") {
			if t := strings.TrimSpace(l); t != "" {
				p.line("%s", t)
			}
		}
	default:
		expr := "(" + emit.Fill(q.Form, args...) + ")"
		if !p.pl.Read(s.Res[0]) {
			p.line("%s;", expr)
			return
		}
		p.define(s.Res[0], expr)
	}
}

// ---------------------------------------------------------------- regions

func (p *printer) declare(res []ir.V) []string {
	dst := make([]string, len(res))
	for j, v := range res {
		if p.pl.Read(v) {
			dst[j] = p.name(v)
			p.line("let %s;", dst[j])
		}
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
	// A conditional EXPRESSION when both arms are expression trees: the
	// coproduct as a value, with no temporary (the term backend's emitIf).
	if len(s.Res) == 1 {
		if a, ok := p.pl.ExprOf(s.Sub[0], p.ref, p); ok {
			if b, ok := p.pl.ExprOf(s.Sub[1], p.ref, p); ok {
				p.define(s.Res[0], fmt.Sprintf("(%s ? %s : %s)", p.ref(s.Args[0]), a, b))
				return
			}
		}
	}
	dst := p.declare(s.Res)
	p.line("if (%s) {", p.ref(s.Args[0]))
	p.ind++
	p.with(dst, func() { p.region(s.Sub[0], nil, false) })
	p.ind--
	p.line("} else {")
	p.ind++
	p.with(dst, func() { p.region(s.Sub[1], nil, false) })
	p.ind--
	p.line("}")
}

// typed is the typed array a table's elements are held in, where the target
// declares one for its element set (ADR 0083: `repr 0..255 host "Uint8Array"`),
// or "": a typed array holds its elements unboxed, one to four bytes each, where
// an Array of integers past int31 holds doubles.
func (p *printer) typed(v ir.V) string {
	t := p.f.Types[p.pl.Res(v)]
	if strings.HasPrefix(t, "buffer ") {
		t = "array " + t[len("buffer "):]
	}
	e := ir.ElemOf(p.tg, t)
	if e == "" {
		return ""
	}
	if r, ok := p.tg.ElemRepr(e); ok {
		return r.Spell
	}
	return ""
}

// zeroElem is the zero a table begins with: of integers of any size (ir/ztable.go), BigInt's.
func (p *printer) zeroElem(v ir.V) string {
	if ir.ExactElems(p.f.Types[p.pl.Res(v)]) && !ir.PlantZeroFillNil {
		return "0n"
	}
	return "0"
}

// newTable is a fresh table of n zeros: a typed array where the element set has
// one, which is zero on creation, and a PACKED Array otherwise.
func (p *printer) newTable(v ir.V, n string) string {
	if ta := p.typed(v); ta != "" {
		return "new " + ta + "(" + n + ")"
	}
	return "new Array(" + n + ").fill(" + p.zeroElem(v) + ")"
}

func (p *printer) tabulate(s *ir.Stmt) {
	t := p.name(s.Res[0])
	n := p.fresh("n")
	i := p.name(s.Sub[0].Params[0])
	e := p.fresh("e")
	p.line("const %s = %s;", n, p.ref(s.Args[0]))
	p.line("const %s = %s;", t, p.newTable(s.Res[0], n))
	p.line("for (let %s = 0; %s < %s; %s++) {", i, i, n, i)
	p.ind++
	p.line("let %s;", e)
	p.with([]string{e}, func() { p.region(s.Sub[0], nil, false) })
	p.line("%s[%s] = %s;", t, i, e)
	p.ind--
	p.line("}")
}

func (p *printer) loop(s *ir.Stmt) {
	body := s.Sub[0]
	lp := &loopCtx{op: s, post: map[int]bool{}, tail: s == p.tailOp}
	for j, q := range body.Params {
		p.line("let %s = %s;", p.name(q), p.ref(s.Args[j]))
	}
	d := p.pl.DecideLoop(s)
	lp.result = make([]string, len(s.Res))
	if !lp.tail {
		for j, rv := range s.Res {
			if k := d.Coalesced[j]; k >= 0 {
				p.pl.Alias[rv] = body.Params[k]
				continue
			}
			if p.pl.Read(rv) {
				lp.result[j] = p.name(rv)
				p.line("let %s;", lp.result[j])
			}
		}
	}
	var ups []string
	for j, q := range body.Params {
		if step, ok := d.Post[j]; ok {
			lp.post[j] = true
			// Sequential in the post clause is sound: PostVars steps each
			// parameter by a literal, reading no other parameter.
			ups = append(ups, fmt.Sprintf("%s = (%s + %s)", p.name(q), p.name(q), lit(step)))
		}
	}
	for j, q := range body.Params {
		if sb, ok := d.Spare[j]; ok {
			if lp.spare == nil {
				lp.spare = map[int]string{}
			}
			sp := fmt.Sprintf("sp%d", p.pl.Res(q))
			lp.spare[j] = sp
			if p.spare == nil {
				p.spare = map[*ir.Stmt]string{}
			}
			p.spare[sb.Build] = sp
			p.line("let %s = %s;", sp, p.newTable(q, fmt.Sprint(sb.Len)))
		}
	}
	if len(ups) > 0 {
		p.line("for (;; %s) {", strings.Join(ups, ", "))
	} else {
		p.line("for (;;) {")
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
	if other, ok := p.identity(s); ok {
		for j, a := range s.Args {
			if a == other {
				return args[j]
			}
		}
	}
	f := p.pl.ExprForm(s)
	if f == "" {
		return ""
	}
	return "(" + emit.Fill(f, args...) + ")"
}

// sizes are the maps whose length is kept beside them. |dom m| of a plain object is a listing of its keys, so asked at each insert it is |dom m| of them each time: 30,000 inserts under `len(m) < 40000` took 13 s, where a Map, which has its
// length, took 7 ms (the browser review of 2026-12-24, 3.1). A Map would do, and is two to three times slower at keys near each other, a tally's. So the length is derived with the map (Paige and Koenig 1982): |dom ∅| = 0 and
// |dom(m ∪ {k ↦ v})| = |dom m| + [k ∉ dom m]. It is done for a map this function makes and alone writes, whose length a loop asks: once, at the end, the listing is less than a question at each insert. PlantLengthListed.
func (p *printer) sizes() map[ir.V]bool {
	o := objects{of: map[ir.V]ir.V{}, made: map[ir.V]int{}, asked: map[ir.V]int{}, level: map[ir.V]int{}, not: map[ir.V]bool{}}
	for _, v := range p.f.Params {
		o.not[v] = true
	}
	o.region(p.f.Body, 1, nil)
	p.object = o.of
	out := map[ir.V]bool{}
	for m, d := range o.made {
		if !o.lambda && !o.not[m] && o.asked[m] > d && !PlantLengthListed && !p.keyedByStrings(m) {
			out[m] = true
		}
	}
	return out
}

// objects says which value is the map another is, through the inserts, the refinements and the loops it goes round: what a loop's variable begins as is the variable, where what each `continue` gives it is that map again. Where two maps meet,
// in one variable or one result, neither is kept a length of.
type objects struct {
	of          map[ir.V]ir.V
	made, asked map[ir.V]int // how many loops about where it is made, and about the innermost question of its length
	level       map[ir.V]int // how many regions about where it is made: its length is a variable of that block, so of a map handed out of it there is none outside
	in          int
	not         map[ir.V]bool
	lambda      bool
}

func (o *objects) root(v ir.V) ir.V {
	for {
		w, ok := o.of[v]
		if !ok {
			return v
		}
		v = w
	}
}

func (o *objects) meet(v, w ir.V) {
	if a, b := o.root(v), o.root(w); a != b {
		o.not[a], o.not[b] = true, true
	}
}

// is says that v is w, or that they are two where v was said to be another
func (o *objects) is(v, w ir.V) {
	if _, said := o.of[v]; said {
		o.meet(v, w)
	} else if r := o.root(w); r != v {
		o.of[v] = r
	}
}

func (o *objects) region(r *ir.Region, depth int, exit func(t ir.Term, args []ir.V)) {
	if r == nil {
		return
	}
	o.in++
	defer func() { o.in-- }()
	here := o.in
	for _, pi := range r.Pis {
		o.is(pi.V, pi.Of)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		result := func(_ ir.Term, args []ir.V) {
			for k, a := range args {
				if k < len(s.Res) {
					if m := o.root(a); o.level[m] > here && !PlantLengthOutOfItsBlock {
						continue // outside, its keys are listed
					}
					o.is(s.Res[k], a)
				}
			}
		}
		switch s.Op {
		case ir.ONewMap:
			o.made[s.Res[0]], o.level[s.Res[0]] = depth, here
		case ir.OInsert, ir.OFreeze:
			o.is(s.Res[0], s.Args[0])
			for _, a := range s.Args[1:] {
				o.not[o.root(a)] = true // a map in a map
			}
		case ir.OLen:
			m := o.root(s.Args[0])
			o.asked[m] = max(o.asked[m], depth)
		case ir.OCall, ir.OSet, ir.OArray, ir.OMap, ir.OStorage:
			for _, a := range s.Args {
				o.not[o.root(a)] = true
			}
		case ir.OLoop:
			for k, v := range s.Sub[0].Params {
				if k < len(s.Args) {
					o.is(v, s.Args[k])
				}
			}
			o.region(s.Sub[0], depth+1, func(t ir.Term, args []ir.V) {
				if t != ir.TContinue {
					result(t, args)
					return
				}
				for k, a := range args {
					if k < len(s.Sub[0].Params) {
						o.meet(s.Sub[0].Params[k], a)
					}
				}
			})
		case ir.OFn:
			o.lambda = true
		default:
			d := depth
			if s.Op == ir.OTabulate {
				d++
			}
			for _, sub := range s.Sub {
				o.region(sub, d, func(t ir.Term, args []ir.V) {
					if t == ir.TYield {
						result(t, args)
					} else if exit != nil {
						exit(t, args)
					}
				})
			}
		}
	}
	if r.T == ir.TBranch {
		o.region(r.Then, depth, exit)
		o.region(r.Else, depth, exit)
	} else if exit != nil {
		exit(r.T, r.Args)
	}
}

// sizeOf is the variable that holds the length of the map v is, or "".
func (p *printer) sizeOf(v ir.V) string {
	for w, ok := p.object[v]; ok; w, ok = p.object[v] {
		v = w
	}
	if !p.sized[v] {
		return ""
	}
	return p.name(v) + "_size"
}

// PlantLengthListed lists a map's keys wherever its length is asked (TestAMapsLengthIsKeptBesideIt).
var PlantLengthListed bool

// PlantLengthOutOfItsBlock keeps the length of a map handed out of the block it is made in, a variable no longer there (TestAMapsLengthIsKeptBesideIt).
var PlantLengthOutOfItsBlock bool

func (p *printer) Index(s *ir.Stmt, t, i string) string { return t + "[" + i + "]" }

// Len is a table's `.length`, and a map's |dom m|: a plain object has no
// length, and `{}.length` is `undefined` (maps.md §8.2).
func (p *printer) Len(v ir.V, t string) string {
	if p.isMap(v) {
		if p.keyedByStrings(v) {
			return t + ".size"
		}
		if n := p.sizeOf(v); n != "" {
			return n
		}
		return "Object.keys(" + t + ").length"
	}
	return t + ".length"
}

func (p *printer) Call(s *ir.Stmt, args []string) string {
	q := p.tg.Prims.At(s.Name)
	p.imports(q.Import)
	return "(" + emit.Fill(q.Form, args...) + ")"
}

func (p *printer) Or(a, b string) string  { return "(" + a + " || " + b + ")" }
func (p *printer) And(a, b string) string { return "(" + a + " && " + b + ")" }
func (p *printer) Not(c string) string    { return "(!" + c + ")" }

// Cond is JavaScript's conditional expression: the coproduct as a value.
func (p *printer) Cond(c, a, b string) string { return "(" + c + " ? " + a + " : " + b + ")" }

// FromFunc prints a lowered and DECIDED function (ir.Decide): the step to
// IR_P, the verifier, and the printer. It is what the pipeline calls, so the
// modes the IR decided are the ones printed.
func FromFunc(tg *emit.Target, f *ir.Func) (string, error) {
	if err := ir.ToP(tg, f); err != nil {
		return "", err
	}
	return Func(tg, f)
}

// fnLit prints a λ the host applies during a call (ADR 0143) as an arrow
// function bound to its value, `const v10 = (v11) => { … };`: its parameters
// the claim's, numbers here as ours are, its free values the enclosing
// function's variables, which the arrow reads in place.
func (p *printer) fnLit(s *ir.Stmt) {
	body := s.Sub[0]
	ps := body.Params
	lent := plan.Lent(s)
	if lent > 0 {
		ps = ps[:len(ps)-lent] // the lent buffer: the caller's variable (plan.Alias)
	}
	params := make([]string, len(ps))
	for j, q := range ps {
		params[j] = p.name(q)
	}
	// WHAT A KEPT λ CAPTURES IS THE VALUE AT THE CALL (core/kept.go), and an arrow
	// captures the variable: a loop's moves on with the loop, so each is held
	saved := p.held
	if ir.KeptFns(p.tg, p.f)[s.Res[0]] && !PlantKeptCapturesVariable {
		p.held = map[ir.V]string{}
		for k, v := range saved {
			p.held[k] = v
		}
		for _, v := range plan.LoopVarsIn(p.f, p.pl, body) {
			c := p.fresh("k")
			p.line("const %s = %s;", c, p.name(v))
			p.held[v] = c
		}
	}
	defer func() { p.held = saved }()
	p.line("const %s = (%s) => {", p.name(s.Res[0]), strings.Join(params, ", "))
	p.ind++
	savedTo, savedTail, savedF, savedLent := p.yieldTo, p.tailOp, p.f, p.lentRet
	p.yieldTo, p.tailOp = nil, nil
	// the λ's own exits return from the arrow: a function of one result
	fc := *p.f
	fc.Body = body
	if d, _, ok := p.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix)); ok {
		fc.Results = []string{d.Result}
		if lent > 0 {
			fc.Results = []string{plan.UnlentResult(d.Result)}
		}
	}
	p.f = &fc
	p.lentRet = lent
	p.region(body, nil, true)
	p.yieldTo, p.tailOp, p.f, p.lentRet = savedTo, savedTail, savedF, savedLent
	p.ind--
	p.line("};")
}

// PlantKeptCapturesVariable lets a kept λ capture a loop's variable, whose value has
// moved on when the host calls it (TestAKeptFunctionsStateIsTheEntryPoints).
var PlantKeptCapturesVariable bool

// PlantCellWriteLocal writes a callback's cell into a variable of the arrow's
// own, shadowing the caller's, as a closure that copied its environment would:
// the caller then reads the cell unchanged (TestACellWrittenInACallbackOnEveryTarget).
var PlantCellWriteLocal bool

// zeroOf is the zero of v's type as this host spells it, what a constructor
// writes into an unselected slot (lower.go's settleZeros): 0, false, "", and
// null for a table or a map.
func (p *printer) zeroOf(v ir.V) string {
	switch t := p.f.Types[p.pl.Res(v)]; {
	case t == "bool":
		return "false"
	case t == "string":
		return `""`
	case t == "f64" || p.tg.IsHostDouble(t):
		return "0"
	case t == "int" || strings.HasPrefix(t, "int ") || t == "u64":
		return "0"
	}
	return "null"
}

// PlantAbsentUndefined leaves an absent key's payload `undefined`, and a read
// 'none differs from a constructed one (TestEqualityIsTheDiagonal).
var PlantAbsentUndefined bool
