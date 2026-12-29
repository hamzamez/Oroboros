// Package java prints IR_P as Java: a model of Σ in Java (docs/spec/ir.md §9).
// The decisions are ir/plan's; this is the spelling.
//
// JAVA'S OWN DECISION IS ρ ON SCALARS. The JVM indexes arrays with a 32-bit
// `int`, and the language's `int` is 64-bit here, so a value is held as the
// target's `(int -2³¹ 2³¹−1)` representation, `int`, exactly when its IR_P
// range lies in that set, and as `long` otherwise (native-java-2026-08-25:
// removing the `(int)` cast from an index is worth 1.04–1.45×). The flow
// rule's scalar coercions (spec §4.3) then decide every cast:
//   - widening (int → long) is implicit in Java;
//   - narrowing (long → int, int → byte, …) is a cast, sound because the
//     value lies in the smaller set by its range;
//   - an operation is computed in its RESULT's representation: a `long`
//     result of `int` operands widens an operand first (Java would overflow in
//     32 bits), and an `int` result of `long` operands is cast.
//
// Several results are a record shared by shape (product-2026-08-19); a map is a
// boxed HashMap whose keys are cast to the key's type, since an `int` key boxes
// to `Integer` and finds no `Long`.
package java

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// Func prints one IR_P function as a static method. Imports and records go to
// emit.JavaImports and emit.JavaRecords, which emit.JavaFile reads.
func Func(tg *emit.Target, f *ir.Func) (string, error) {
	p := &printer{tg: tg, f: f, pl: plan.New(tg, f), own: ir.OwnReferences(f)}
	p.int32 = tg.HostType("int -2147483648 2147483647")
	p.word = tg.HostType("int")
	p.dbl = ir.Doubles(f)
	p.highs = p.pl.DoubleHighs(p.dbl)
	p.wide = p.wideByCut()
	p.rename = map[ir.V]string{}
	p.folded = p.fold()
	if err := p.kernel(); err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	out, err := p.function()
	if err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	return out, nil
}

type printer struct {
	// lentRet: printing a lent λ's exits, which drop the buffer's version
	lentRet     int // how many lent buffers a λ's exits hand back first
	tg          *emit.Target
	f           *ir.Func
	pl          *plan.Plan
	b           strings.Builder
	ind         int
	err         error
	tmp         int
	int32, word string // Java's `int` and `long`, read off the target
	yieldTo     []string
	yieldTy     []string
	spare       map[*ir.Stmt]string
	rec         string // the record of a several-results method
	recTys      []string
	// names spells a value other than its name: a λ during a call, its
	// lambda written where it is used, and a captured value's final copy
	// (fnLambda, ADR 0143)
	names map[ir.V]string
	own   map[ir.V]bool // references no host receives (ir.OwnReferences)
	// dbl are the values held in the double word (ADR 0103, double.go), highs
	// those whose high digit some use reads
	dbl, highs map[ir.V]bool
	// wide are the values whose range is `int`'s held in `long` by the cut (narrow.go)
	wide map[ir.V]bool
	// folded are the closed values computed exactly, each written as its literal; rename spells a value by another it is equal
	// to (laws.go: the Go printer's laws, readonce and printerlaws)
	folded map[ir.V]*big.Int
	rename map[ir.V]string
}

type loopCtx struct {
	op     *ir.Stmt
	post   map[int]bool
	result []string
	resTy  []string
	spare  map[int]string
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

// ---------------------------------------------------------------- types (ρ)

// jty is the Java type holding a value of IR type t: a scalar integer by the
// scalar ρ above, a table by ρ_T of its element, anything else as the target
// spells it.
func (p *printer) jty(t string) string {
	if strings.HasPrefix(t, "buffer ") {
		t = "array " + t[len("buffer "):]
	}
	// A MAP'S PRODUCT VALUE (emit/mapprod.go) is the record shared by its
	// components' shape, as several results are.
	if k, v, ok := core.MapTypes(t); ok && core.IsProd(v) {
		return emit.Fill(p.tg.MapType, p.tg.BoxedType(k), p.record(v))
	}
	if ir.DoubleTable(t) {
		return "long[]" // two digits a position (double.go)
	}
	if strings.HasPrefix(t, "array ") || strings.HasPrefix(t, "map ") {
		return p.tg.HostType(t)
	}
	// A CELL A λ WRITES (ADR 0143) is a one-element holder: a Java lambda
	// reads only effectively final locals and writes none (JLS §15.27.2), so
	// the cell is the element of a final array the lambda shares
	if c, ok := strings.CutPrefix(t, "cell "); ok {
		return p.jty(c) + "[]"
	}
	if t == "int" {
		return p.word
	}
	if lo, hi, ok := core.IntRange(t); ok {
		if lo >= math.MinInt32 && hi <= math.MaxInt32 {
			return p.int32
		}
		return p.word
	}
	if _, _, ok := core.IntRangeBig(t); ok {
		return p.tg.HostType(p.tg.ValueType(t))
	}
	return p.tg.HostType(t)
}

func (p *printer) tyOf(v ir.V) string {
	r := p.pl.Res(v)
	if t := p.jty(p.f.Types[r]); t != p.int32 || !p.wide[r] {
		return t
	}
	return p.word
}

// record is a product's record, by its components' Java types, made once per
// program and shared with every other use of that shape.
func (p *printer) record(prod string) string {
	parts := core.ProdTypes(prod)
	tys := make([]string, len(parts))
	for i, c := range parts {
		tys[i] = p.jty(c)
	}
	name := emit.JavaRecordName(tys)
	if _, have := p.tg.Printed().JavaRecords[name]; !have {
		fields := make([]string, len(tys))
		for i, ty := range tys {
			fields[i] = fmt.Sprintf("%s f%d", ty, i)
		}
		p.tg.Printed().JavaRecords[name] = fmt.Sprintf("\tpublic record %s(%s) {}\n", name, strings.Join(fields, ", "))
	}
	return name
}

// rank orders Java's integral types for widening.
func rank(t string) int {
	switch t {
	case "byte":
		return 1
	case "short":
		return 2
	case "int":
		return 3
	case "long":
		return 4
	case "double":
		return 5
	}
	return 0
}

// coerce is a value of Java type from, flowing where to is required: widening
// is implicit, narrowing is a cast (sound by the value's range).
func coerce(expr, from, to string) string {
	rf, rt := rank(from), rank(to)
	if rf == 0 || rt == 0 || rf <= rt {
		return expr
	}
	return "(" + to + ") (" + expr + ")"
}

// entry is a value of a map literal's key or value as the map's Java type to
// holds it: the identity where the representations agree, else the cast, the
// inclusion where it widens and, as coerce's, sound by the value's range where
// it narrows. A type that is no primitive (a string, a record) is its own.
func (p *printer) entry(v ir.V, to string) string {
	from := p.tyOf(v)
	if from == to || rank(from) == 0 || rank(to) == 0 || PlantMapEntryUncast {
		return p.ref(v)
	}
	return "(" + to + ") (" + p.ref(v) + ")"
}

// PlantMapEntryUncast writes a map literal's entries as their own types, as
// before keptnum-2026-11-22: map-static with unknown inputs must not compile.
var PlantMapEntryUncast bool

func zeroOf(ty string) string {
	switch ty {
	case "double":
		return "0.0"
	case "long", "int", "short", "byte":
		return "0"
	case "boolean":
		return "false"
	case "String":
		// a string's zero is "", as a constructor's unselected slot holds it
		// (settleZeros), so an absent key's payload is that slot's (ADR 0186)
		return `""`
	}
	return "null"
}

// ---------------------------------------------------------------- names

func (p *printer) name(v ir.V) string { return fmt.Sprintf("v%d", p.pl.Res(v)) }

func (p *printer) ref(v ir.V) string {
	v = p.pl.Res(v)
	if e, ok := p.rename[v]; ok {
		return e
	}
	if c, ok := p.folded[v]; ok {
		return longLit(c, p.tyOf(v))
	}
	if d := p.pl.Const[v]; d != nil {
		if c, ok := ir.ConstValue(d); ok && ir.IsBigConst(p.tg, p.f, v, d) {
			return p.tg.Printed().JavaBigConst(c.String()) // ADR 0157: the class's constant
		}
		if c := p.pl.IntConst(v); c != nil && d.Kind != core.KInt {
			return longLit(c, p.tyOf(v)) // U's literal past int64, its 64 bits (ADR 0252)
		}
		return lit(d)
	}
	if p.pl.Zero[v] {
		switch t := p.tyOf(v); t {
		case "long", "int", "short", "byte", "char":
			return "0"
		case "double":
			return "0.0"
		case "boolean":
			return "false"
		}
		return "null"
	}
	if n, ok := p.names[v]; ok {
		return n
	}
	return p.name(v)
}

// refAs is a value's reference coerced to a Java type.
func (p *printer) refAs(v ir.V, to string) string { return coerce(p.ref(v), p.tyOf(v), to) }

func lit(d *core.Term) string {
	switch d.Kind {
	case core.KInt:
		if d.Int < math.MinInt32 || d.Int > math.MaxInt32 {
			return strconv.FormatInt(d.Int, 10) + "L"
		}
		return strconv.FormatInt(d.Int, 10)
	case core.KDec:
		f, _ := d.Dec.Float64()
		switch {
		case math.IsInf(f, 1):
			return "Double.POSITIVE_INFINITY"
		case math.IsInf(f, -1):
			return "Double.NEGATIVE_INFINITY"
		case math.IsNaN(f):
			return "Double.NaN"
		}
		s := strconv.FormatFloat(f, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return s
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

// ---------------------------------------------------------------- the method

func (p *printer) function() (string, error) {
	params := make([]string, len(p.f.Params))
	for i, v := range p.f.Params {
		params[i] = p.tyOf(v) + " " + p.name(v)
	}
	ret := "void"
	switch n := len(p.f.Results); {
	case n == 1:
		ret = p.resultTy(p.f.Results[0])
	case n >= 2:
		p.recTys = make([]string, n)
		for i, r := range p.f.Results {
			p.recTys[i] = p.resultTy(r)
		}
		p.rec = emit.JavaRecordName(p.recTys)
		if _, have := p.tg.Printed().JavaRecords[p.rec]; !have {
			fields := make([]string, n)
			for i, ty := range p.recTys {
				fields[i] = fmt.Sprintf("%s f%d", ty, i)
			}
			p.tg.Printed().JavaRecords[p.rec] = fmt.Sprintf("\tpublic record %s(%s) {}\n", p.rec, strings.Join(fields, ", "))
		}
		ret = p.rec
	}
	p.ind = 1
	p.line("public static %s %s(%s) {", ret, emit.JavaMangle(p.f.Name), strings.Join(params, ", "))
	p.ind = 2
	p.region(p.f.Body, nil, true)
	p.ind = 1
	p.line("}")
	return p.b.String(), p.err
}

// resultTy is a result's Java type, ρ of the set its header declares as a parameter's is (ADR 0079, finding 305): a range
// inside `int` an `int`, an undeclared or wider integer the word, a table as its representation.
func (p *printer) resultTy(t string) string {
	if PlantResultWord && (t == "int" || core.ArrayElem(t) == "" && p.tg.ValueType(t) == "int") {
		return p.word
	}
	return p.jty(t)
}

// PlantResultWord types every integer result as the word, as before finding 305.
var PlantResultWord bool

func (p *printer) ret(vs []ir.V) {
	// A LENT λ'S EXIT hands the buffer's version back first, the caller's
	// array written in place (plan.LentFn): the lambda returns what follows
	if p.lentRet > 0 && len(vs) >= p.lentRet {
		vs = vs[p.lentRet:]
	}
	switch {
	case len(vs) == 0, len(p.f.Results) == 1 && p.f.Results[0] == "prod()":
		// no value, or the unit's, which a void method or lambda returns as
		// nothing (a callback its host ignores the value of, ADR 0143)
		p.line("return;")
	case p.rec != "":
		out := make([]string, len(vs))
		for i, v := range vs {
			out[i] = p.refAs(v, p.recTys[i])
		}
		p.line("return new %s(%s);", p.rec, strings.Join(out, ", "))
	default:
		p.line("return %s;", p.refAs(vs[0], p.resultTy(p.f.Results[0])))
	}
}

func (p *printer) region(r *ir.Region, lp *loopCtx, top bool) {
	for i := range r.Stmts {
		p.stmt(&r.Stmts[i])
	}
	switch r.T {
	case ir.TYield:
		if top {
			p.ret(r.Args)
			return
		}
		p.move(p.yieldTo, p.yieldTy, r.Args)
	case ir.TContinue:
		p.again(lp, r.Args)
		p.line("continue;")
	case ir.TBreak:
		if lp != nil {
			p.move(lp.result, lp.resTy, r.Args)
		}
		p.line("break;")
	case ir.TBranch:
		// A boolean coproduct at a tail is its connective (L10), as on Go.
		if e, ok := p.pl.BranchConnective(r, p.ref, p); ok {
			if top && p.rec == "" {
				p.line("return %s;", e)
			} else if !top && len(p.yieldTo) == 1 && p.yieldTo[0] != "" {
				p.line("%s = %s;", p.yieldTo[0], e)
			}
			if top || len(p.yieldTo) == 1 {
				return
			}
		}
		p.line("if (%s) {", p.ref(r.Cond))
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

// move is the parallel move dst ← vs, each value coerced to its destination's
// type, sequentialised by ir/plan.
func (p *printer) move(dst, tys []string, vs []ir.V) {
	var d, src, ts []string
	for j := range dst {
		if j >= len(vs) || dst[j] == "" {
			continue
		}
		d, src, ts = append(d, dst[j]), append(src, p.refAs(vs[j], tys[j])), append(ts, tys[j])
	}
	p.moves(d, src, ts)
}

func (p *printer) moves(dst, src, tys []string) {
	tyOf := map[string]string{}
	for j := range dst {
		if dst[j] != "" {
			tyOf[dst[j]] = tys[j]
		}
	}
	temps := map[string]bool{}
	for _, m := range plan.Moves(dst, src, func() string { t := p.fresh("u"); temps[t] = true; return t }) {
		if temps[m[0]] {
			p.line("final %s %s = %s;", tyOf[m[1]], m[0], m[1])
			tyOf[m[0]] = tyOf[m[1]]
		} else {
			p.line("%s = %s;", m[0], m[1])
		}
	}
}

func (p *printer) again(lp *loopCtx, vs []ir.V) {
	var dst, src, tys []string
	params := lp.op.Sub[0].Params
	for j, v := range vs {
		if lp.post[j] {
			continue
		}
		q := p.name(params[j])
		t := p.tyOf(params[j])
		dst, src, tys = append(dst, q), append(src, p.refAs(v, t)), append(tys, t)
		if sp, ok := lp.spare[j]; ok {
			dst, src, tys = append(dst, sp), append(src, q), append(tys, t)
		}
	}
	p.moves(dst, src, tys)
}

func (p *printer) define(v ir.V, expr string) {
	if !p.pl.Read(v) {
		return
	}
	// A COPY IS A RENAME: a value equal to a variable of its own type is spelled as that variable (in structured SSA a copy is
	// read only where its source still holds the value it took)
	if m := bareName.FindStringSubmatch(expr); m != nil && !PlantCopyBound {
		if src := ir.V(atoiV(m[1])); p.tyOf(src) == p.tyOf(v) || p.typeNamed(m[1], p.tyOf(v)) {
			p.rename[p.pl.Res(v)] = "v" + m[1]
			return
		}
	}
	p.line("final %s %s = %s;", p.tyOf(v), p.name(v), expr)
}

// ---------------------------------------------------------------- statements

// shifted is x, the value a, where it is shifted: a constant held in a long is written one, since a shift has its left operand's width in Java, `1 << 32` being 1 and `-1 >>> 32`, U's 2⁶⁴ − 1, being −1
// (corners-2026-12-25). PlantShiftedLiteralAnInt.
func (p *printer) shifted(a ir.V, x string) string {
	if p.tyOf(a) == "long" && p.constOf(a) != nil && !strings.Contains(x, "L") && !PlantShiftedLiteralAnInt {
		return "((long) " + x + ")"
	}
	return x
}

// PlantShiftedLiteralAnInt writes a constant of a long that is shifted as Java's int, as before (cmd/gen, TestARowFindsTheWrongAnswers).
var PlantShiftedLiteralAnInt bool

// PlantShiftByItsCount takes a shift's width from its count too (TestAShiftHasItsOperandsWidth).
var PlantShiftByItsCount bool

// arith spells an integer operation computed in its result's representation.
func (p *printer) arith(s *ir.Stmt, form string) string {
	res := p.tyOf(s.Res[0])
	args := make([]string, len(s.Args))
	promoted := p.int32
	for i, a := range s.Args {
		args[i] = p.ref(a)
		if i == 1 && (s.Op == ir.OShl || s.Op == ir.OShr) && !PlantShiftByItsCount {
			continue // a shift has its left operand's width in Java, whatever its count's: 1000 >> 32 was 1000 where the count was held in a long (reviewed-2026-12-25)
		}
		if rank(p.tyOf(a)) > rank(promoted) {
			promoted = p.tyOf(a)
		}
		if i == 0 && (s.Op == ir.OShl || s.Op == ir.OShr) {
			args[0] = p.shifted(a, args[0])
		}
	}
	if s.Op.IsCmp() {
		return "(" + emit.Fill(form, args...) + ")"
	}
	if rank(res) > rank(promoted) && len(args) > 0 {
		args[0] = "((" + res + ") " + args[0] + ")" // widen first: Java would overflow in 32 bits
	}
	if s.Op == ir.OShr && rank(promoted) < rank("long") {
		// JAVA MASKS AN int'S SHIFT COUNT BY 31, and the language's `>>` takes a
		// count up to 63 (ADR 0082): the operand is shifted as a long, and the
		// result, which lies between it and its sign, narrowed back.
		args[0] = "((long) " + args[0] + ")"
		promoted = "long"
	}
	e := "(" + emit.Fill(form, args...) + ")"
	return coerce(e, promoted, res)
}

func (p *printer) stmt(s *ir.Stmt) {
	if !p.pl.Live(s) {
		return
	}
	// A CLOSED VALUE IS ITS LITERAL, written where it is read (fold), and its statement is not written: unless the statement does
	// something besides its value. A call with an effect whose value is its argument's (System.out.println(x), which answers x) is
	// aliased to that argument, and where the argument was closed the alias made the call a closed value: `out_println(2^64 - 1)`
	// printed nothing on the JVM. PlantFoldedEffectDropped skips it again (TestAFoldedValuesEffectIsKept).
	if len(s.Res) == 1 && p.folded[p.pl.Res(s.Res[0])] != nil && (PlantFoldedEffectDropped || !(s.Op == ir.OCall && p.pl.CallEffect(s))) {
		return
	}
	if other, ok := p.identity(s); ok {
		p.define(s.Res[0], p.ref(other))
		return
	}
	switch s.Op {
	case ir.OConst, ir.OAssume, ir.OZero:
	case ir.OGlobal:
		// a table of constants: the class's static array, the program's one copy (ir/golang's)
		if xs, ok := ir.GlobalInts(s); ok {
			e := p.elemTy(s.Res[0])
			r, written := p.reading(s.Res[0])
			el := make([]string, len(xs))
			for i, x := range xs {
				t := x.String()
				if e == "long" && (!x.IsInt64() || x.Int64() > 2147483647 || x.Int64() < -2147483648) {
					t += "L"
				}
				if !x.IsInt64() { // the unsigned word, held in a `long` read unsigned: its bits (targets/java/u64.oro)
					t = strconv.FormatInt(int64(x.Uint64()), 10) + "L"
				} else if written && r.Write != "" {
					t = emit.Fill(r.Write, t)
				}
				el[i] = t
			}
			ty := p.tyOf(s.Res[0])
			n := "oro" + s.Name + "_" + ir.Ident(ty)
			p.tg.Printed().JavaTableDecls[fmt.Sprintf("    private static final %s %s = new %s{%s};", ty, n, ty, strings.Join(el, ", "))] = true
			p.define(s.Res[0], n)
			return
		}
		p.define(s.Res[0], emit.JavaMangle(s.Name))
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.ODiv, ir.ORem, ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe,
		ir.OAnd, ir.OOr, ir.OXor, ir.ONot, ir.OShl, ir.OShr, ir.OMod:
		if p.readsDouble(s) {
			p.dop(s)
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
		e := p.arith(s, f)
		if !p.pl.Read(s.Res[0]) {
			p.line("final var %s = %s;", p.fresh("discard"), e) // a trap kept for its effect
			return
		}
		p.define(s.Res[0], e)
	case ir.OCall:
		p.call(s)
	case ir.OIndex:
		// AN ELEMENT HELD UNDER A SECOND READING (ADR 0083) is read through it:
		// a `byte` holding 0..255 is `(b[i] & 0xFF)`, an int.
		if r, ok := p.reading(s.Args[0]); ok && r.Read != "" {
			p.define(s.Res[0], coerce(emit.Fill(r.Read, p.index(s.Args[0], s.Args[1])), "int", p.tyOf(s.Res[0])))
			return
		}
		p.define(s.Res[0], coerce(p.index(s.Args[0], s.Args[1]), p.elemTy(s.Args[0]), p.tyOf(s.Res[0])))
	case ir.OLen:
		p.define(s.Res[0], p.Len(s.Args[0], p.ref(s.Args[0])))
	case ir.OArray:
		e := p.elemTy(s.Res[0])
		out := make([]string, len(s.Args))
		r, written := p.reading(s.Res[0])
		for i, a := range s.Args {
			if written && r.Write != "" {
				out[i] = p.written(r, a) // 200 is no `byte` constant; `(byte) 200` is
				continue
			}
			if d := p.pl.Const[p.pl.Res(a)]; d != nil && d.Kind != core.KApp {
				out[i] = lit(d) // a constant narrows in an array initializer; one past int64 is a term, read as its value (refAs)
			} else {
				out[i] = p.refAs(a, e)
			}
		}
		p.define(s.Res[0], fmt.Sprintf("new %s{%s}", p.tyOf(s.Res[0]), strings.Join(out, ", ")))
	case ir.OMap:
		// A MAP LITERAL IS A FINITE FUNCTION K → V, its carrier Map<Box ρ(K),
		// Box ρ(V)>: each entry is taken into it by the inclusion ρ(a) ↪ ρ(K)
		// first, since Java boxes an int only to Integer (JLS §5.1.7), and
		// Map.entry(1, 10) was a Map.Entry<Integer, Integer>, no member of a
		// Map<Long, Long> (map-static, its inputs unknown)
		kt, vt := p.mapTys(s.Res[0])
		rows := make([]string, 0, len(s.Args)/2)
		for j := 0; j+1 < len(s.Args); j += 2 {
			rows = append(rows, fmt.Sprintf("java.util.Map.entry(%s, %s)", p.entry(s.Args[j], kt), p.entry(s.Args[j+1], vt)))
		}
		// A literal is immutable, which Map.ofEntries gives.
		p.define(s.Res[0], "java.util.Map.ofEntries("+strings.Join(rows, ", ")+")")
	case ir.ORead:
		p.read(s)
	case ir.OKeys:
		if k, _, ok := core.MapTypes(p.f.Types[p.pl.Res(s.Args[0])]); ok && k == "string" {
			p.define(s.Res[0], fmt.Sprintf("%s.keySet().stream().sorted(%s).toArray(String[]::new)", p.ref(s.Args[0]), byCodePoint))
			return
		}
		p.define(s.Res[0], fmt.Sprintf("%s.keySet().stream().sorted().mapToLong(Long::longValue).toArray()", p.ref(s.Args[0])))
	case ir.OSet:
		if r, ok := p.reading(s.Args[0]); ok && r.Write != "" {
			p.line("%s = %s;", p.index(s.Args[0], s.Args[1]), p.written(r, s.Args[2]))
			return
		}
		p.line("%s = %s;", p.index(s.Args[0], s.Args[1]), p.refAs(s.Args[2], p.elemTy(s.Args[0])))
	case ir.OInsert:
		if s.Removes() {
			kt, _ := p.mapTys(s.Args[0])
			p.line("%s.remove((%s) %s);", p.ref(s.Args[0]), kt, p.ref(s.Args[1]))
			return
		}
		if len(s.Args) > 3 {
			// a product's components, as the record the map holds
			_, val, _ := core.MapTypes(p.f.Types[p.pl.Res(s.Args[0])])
			kt, _ := p.mapTys(s.Args[0])
			parts := core.ProdTypes(val)
			vs := make([]string, len(s.Args)-2)
			for j, a := range s.Args[2:] {
				vs[j] = p.refAs(a, p.jty(parts[j]))
			}
			p.line("%s.put((%s) %s, new %s(%s));", p.ref(s.Args[0]), kt, p.ref(s.Args[1]), p.record(val), strings.Join(vs, ", "))
			return
		}
		kt, vt := p.mapTys(s.Args[0])
		p.line("%s.put((%s) %s, (%s) %s);", p.ref(s.Args[0]), kt, p.ref(s.Args[1]), vt, p.ref(s.Args[2]))
	case ir.ORestrict:
		p.pl.Alias[s.Res[0]] = s.Args[0] // a view buys the JVM nothing (L13)
	case ir.OIf:
		p.ifOp(s)
	case ir.OFn:
		p.fnLambda(s)
	case ir.OCellSet:
		// A WRITE OF THE CALLER'S CELL from a λ under an `ordered` host (ADR
		// 0143), into its holder's one element
		p.line("%s[0] = %s;", p.ref(s.Args[0]), p.ref(s.Args[1]))
	case ir.OLoop:
		p.loop(s)
	case ir.ONew:
		p.newBuf(s, s.Res[0])
	case ir.ONewMap:
		p.line("final %s %s = new java.util.HashMap<>((int) %s);", p.tyOf(s.Res[0]), p.name(s.Res[0]), p.ref(s.Args[0]))
	case ir.OCopyMap:
		// a map value into a buffer, its copy (ADR 0216): the host's own copy constructor
		p.line("final %s %s = new java.util.HashMap<>(%s);", p.tyOf(s.Res[0]), p.name(s.Res[0]), p.ref(s.Args[0]))
	case ir.OFreeze:
		p.pl.Alias[s.Res[0]] = p.pl.Res(s.Args[0])
	case ir.OTabulate:
		p.tabulate(s)
	case ir.OCellRef:
		// A REFERENCE NO HOST RECEIVES (ADR 0143), read and written only by the
		// function and the λs its calls are given: a holder of one element,
		// final, so a lambda may capture it, initialized with the cell's value.
		// A static field would serve one thread and race on two, as on Go, so
		// the holder is the frame's (callbacks-written-2026-11-20 measures its price)
		if !p.own[s.Res[0]] {
			p.fail("(%s …): a cell a host writes is not built on this target (spec/local.md §5)", s.Op)
			return
		}
		p.line("final %s %s = { %s };", p.tyOf(s.Res[0]), p.name(s.Res[0]), p.ref(s.Args[0]))
	case ir.OCellGet:
		if !p.own[p.pl.Res(s.Args[0])] {
			p.fail("(%s …): a cell a host writes is not built on this target (spec/local.md §5)", s.Op)
			return
		}
		// the value now, a constant: a later write must not change it
		p.line("final %s %s = %s[0];", p.tyOf(s.Res[0]), p.name(s.Res[0]), p.ref(s.Args[0]))
	case ir.OCellFresh:
		// No host of this target takes a cell (spec/local.md §5): Java and
		// JavaScript have no pointers, and their out-parameters are arrays
		// and objects, already buffers and handles.
		p.fail("(%s …): a cell a host writes is not built on this target (spec/local.md §5)", s.Op)
	case ir.OThe, ir.ORequire:
		p.fail("(%s …) in IR_P", s.Op)
	}
}

// index is `t[i]`, with the index as Java's `int`: a cast where the index is
// held as `long`, sound because an index is below the length.
func (p *printer) index(tab, i ir.V) string {
	return p.ref(tab) + "[" + p.asInt32(i) + "]"
}

// asInt32 is a length or an index as Java's `int`: a cast where it is held as
// `long`. For an index it is sound, since an index is below a length and a
// length below 2³¹ (tables.md §2.3.1). For a build's size it relies on that
// same bound, which nothing yet obliges a size to meet. Both printers wrap
// there, as `(len (build b 4294967297 …))` = 1 shows.
func (p *printer) asInt32(x ir.V) string {
	if p.tyOf(x) != p.int32 {
		return "(int) " + p.ref(x)
	}
	return p.ref(x)
}

// reading is the representation of a table's elements, where the target
// declares one with a reading of its own (ADR 0083).
func (p *printer) reading(tab ir.V) (emit.IntRepr, bool) {
	t := p.f.Types[p.pl.Res(tab)]
	if strings.HasPrefix(t, "buffer ") {
		t = "array " + t[len("buffer "):]
	}
	e := ir.ElemOf(p.tg, t)
	if e == "" {
		return emit.IntRepr{}, false
	}
	return p.tg.ElemRepr(e)
}

// written is a value as stored under a reading: the integer as the host's
// `int`, then the write, `(byte) v`.
func (p *printer) written(r emit.IntRepr, v ir.V) string {
	x := p.refAs(v, "int")
	if d := p.pl.Const[p.pl.Res(v)]; d != nil {
		x = lit(d)
	}
	return emit.Fill(r.Write, x)
}

// elemTy is a table's element's Java type.
func (p *printer) elemTy(tab ir.V) string {
	t := p.f.Types[p.pl.Res(tab)]
	if strings.HasPrefix(t, "buffer ") {
		t = "array " + t[len("buffer "):]
	}
	if ir.DoubleTable(t) {
		return "long"
	}
	if e := ir.ElemOf(p.tg, t); e != "" {
		return p.tg.HostType(e)
	}
	return ""
}

func (p *printer) mapTys(m ir.V) (string, string) {
	if k, v, ok := core.MapTypes(p.f.Types[p.pl.Res(m)]); ok {
		return p.tg.HostType(k), p.tg.HostType(v)
	}
	return p.word, p.word
}

func (p *printer) read(s *ir.Stmt) {
	if len(s.Res) > 2 {
		// A PRODUCT'S SLOTS, each a field of the record, 0 for an absent key,
		// whose payload no program observes.
		_, val, _ := core.MapTypes(p.f.Types[p.pl.Res(s.Args[0])])
		kt, _ := p.mapTys(s.Args[0])
		parts := core.ProdTypes(val)
		box := p.fresh("b")
		p.line("final %s %s = %s.get((%s) %s);", p.record(val), box, p.ref(s.Args[0]), kt, p.ref(s.Args[1]))
		if p.pl.Read(s.Res[0]) {
			p.line("final %s %s = %s == null ? 1 : 0;", p.tyOf(s.Res[0]), p.name(s.Res[0]), box)
		}
		for j, v := range s.Res[1:] {
			if p.pl.Read(v) {
				ft, ty := p.jty(parts[j]), p.tyOf(v)
				p.line("final %s %s = %s == null ? %s : %s;", ty, p.name(v), box, zeroOf(ft), coerce(fmt.Sprintf("%s.f%d()", box, j), ft, ty))
			}
		}
		return
	}
	kt, vt := p.mapTys(s.Args[0])
	_, vName, _ := core.MapTypes(p.f.Types[p.pl.Res(s.Args[0])])
	box := p.fresh("b")
	p.line("final %s %s = %s.get((%s) %s);", p.tg.BoxedType(vName), box, p.ref(s.Args[0]), kt, p.ref(s.Args[1]))
	if p.pl.Read(s.Res[0]) {
		p.line("final %s %s = %s == null ? 1 : 0;", p.tyOf(s.Res[0]), p.name(s.Res[0]), box)
	}
	if p.pl.Read(s.Res[1]) {
		// A PAYLOAD NARROWER THAN THE MAP'S VALUES (its fact is the hull of the
		// inserted values) is unboxed before it is narrowed: `(int)` of a `Long`
		// is not Java, `(int) ((long) b)` is.
		ty, val := p.tyOf(s.Res[1]), box
		if coerce(box, vt, ty) != box {
			val = "(" + vt + ") " + box
		}
		p.line("final %s %s = %s == null ? %s : %s;", ty, p.name(s.Res[1]), box, zeroOf(vt), coerce(val, vt, ty))
	}
}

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
	if q.Import != "" {
		p.tg.Printed().JavaImports[q.Import] = true
	}
	args := make([]string, len(s.Args))
	for i, a := range s.Args {
		args[i] = p.ref(a)
		if i == 0 && (s.Name == "u64<<" || s.Name == "u64>>") {
			args[i] = p.shifted(a, args[i])
		}
		// the zero is written typed, `(Exception) null`, where an overload is
		// chosen by its type (ADR 0190 item 2)
		if v := p.pl.Res(a); p.pl.Zero[v] && args[i] == "null" {
			args[i] = "((" + p.tyOf(v) + ") null)"
		}
		if i < len(q.Args) && p.tg.ValueType(q.Args[i]) == "int" {
			args[i] = coerce(args[i], p.tyOf(a), p.jty(q.Args[i]))
		}
		// A VALUE IN THE UNSIGNED WORD WHERE THE HOST TAKES ANY OBJECT moves to
		// the representation that denotes it as one (ADR 0083): a long boxes as a
		// Long, which reads it signed, so it is the target's `u64-box`.
		if i < len(q.Args) && (q.Args[i] == "any" || q.Args[i] == "Any") && p.f.Types[p.pl.Res(a)] == "u64" {
			if box, ok := p.tg.Prims.Get("u64-box"); ok {
				args[i] = emit.Fill(box.Form, args[i])
			}
		}
	}
	expr := emit.Fill(q.Form, args...)
	switch {
	case q.Kind == "stmt":
		p.line("%s;", expr)
	case len(q.Results) >= 2:
		out := make([]string, len(s.Res))
		for i, v := range s.Res {
			out[i] = p.name(v)
		}
		if emit.MultiPrimDests(q.Form, len(q.Results)) {
			for i, n := range out {
				p.line("%s %s;", p.jty(q.Results[i]), n)
			}
			for _, l := range strings.Split(emit.FillDests(q.Form, out), "\n") {
				if t := strings.TrimSpace(emit.Fill(l, args...)); t != "" {
					p.line("%s", t)
				}
			}
			return
		}
		tmp := p.fresh("res")
		p.line("final var %s = %s;", tmp, expr)
		for i, v := range s.Res {
			if p.pl.Read(v) {
				p.line("final %s %s = %s.f%d();", p.tyOf(v), out[i], tmp, i)
			}
		}
	case emit.MultiPrimDests(q.Form, 1):
		// THE DESTINATION SHAPE AT ONE RESULT: a host that signals failure out
		// of band assigns even a single result from a statement, so it is given
		// a destination to write, as at several (lib/os's WriteFile).
		n := p.name(s.Res[0])
		p.line("%s %s;", p.jty(q.Result), n)
		for _, l := range strings.Split(emit.Fill(emit.FillDests(q.Form, []string{n}), args...), "\n") {
			if t := strings.TrimSpace(l); t != "" {
				p.line("%s", t)
			}
		}
	default:
		e := "(" + expr + ")"
		if p.tg.ValueType(q.Result) == "int" && p.tyOf(s.Res[0]) == p.int32 {
			e = "(" + p.int32 + ") " + e // the host's integer, held as Java's int by its range
		}
		if !p.pl.Read(s.Res[0]) {
			p.line("%s", discard(expr))
			return
		}
		p.define(s.Res[0], e)
	}
}

// ---------------------------------------------------------------- regions

func (p *printer) declare(res []ir.V) ([]string, []string) {
	dst := make([]string, len(res))
	tys := make([]string, len(res))
	for j, v := range res {
		tys[j] = p.tyOf(v)
		if p.pl.Read(v) {
			dst[j] = p.name(v)
			p.line("%s %s = %s;", tys[j], dst[j], zeroOf(tys[j]))
		}
	}
	return dst, tys
}

func (p *printer) with(dst, tys []string, f func()) {
	od, ot := p.yieldTo, p.yieldTy
	p.yieldTo, p.yieldTy = dst, tys
	f()
	p.yieldTo, p.yieldTy = od, ot
}

func (p *printer) ifOp(s *ir.Stmt) {
	if e, ok := p.pl.Connective(s, p.ref, p); ok {
		p.define(s.Res[0], e)
		return
	}
	dst, tys := p.declare(s.Res)
	p.line("if (%s) {", p.ref(s.Args[0]))
	p.ind++
	p.with(dst, tys, func() { p.region(s.Sub[0], nil, false) })
	p.ind--
	p.line("} else {")
	p.ind++
	p.with(dst, tys, func() { p.region(s.Sub[1], nil, false) })
	p.ind--
	p.line("}")
}

// byCodePoint is the order on strings (ADR 0187) as the JVM's comparator, whose own is
// UTF-16's: where two strings first differ, their units in code-point order.
const byCodePoint = "(java.util.Comparator<String>) ((String a$, String b$) -> { int n$ = Math.min(a$.length(), b$.length()); " +
	"for (int i$ = 0; i$ < n$; i$++) { int x$ = a$.charAt(i$), y$ = b$.charAt(i$); if (x$ != y$) { " +
	"x$ = x$ < 0xD800 ? x$ : x$ < 0xE000 ? x$ + 0x2000 : x$ - 0x800; y$ = y$ < 0xD800 ? y$ : y$ < 0xE000 ? y$ + 0x2000 : y$ - 0x800; " +
	"return x$ - y$; } } return a$.length() - b$.length(); })"

// bigZero is the zero of a table of integers of any size (ir/ztable.go): the JVM's fresh
// array of references holds null, and the zero of ℤ is an integer (tables.md §14.3).
const bigZero = "java.math.BigInteger.ZERO"

// newBuf is a buffer's making, a build's or a statement's (spec/eval.md §7).
func (p *printer) newBuf(s *ir.Stmt, buf ir.V) {
	ty := p.tyOf(buf)
	if sp, ok := p.spare[s]; ok {
		// A back-edge build writes into its loop's spare; the zero needs the
		// element's own type, since a constant narrows in an assignment and not
		// in a method call (`Arrays.fill(byteArray, 0)` does not compile).
		zero := "false"
		if e := p.elemTy(buf); ir.ExactElems(p.f.Types[buf]) {
			zero = bigZero
		} else if e != "boolean" {
			zero = "(" + e + ") 0"
		}
		p.line("java.util.Arrays.fill(%s, %s);", sp, zero)
		p.line("final %s %s = %s;", ty, p.name(buf), sp)
	} else {
		size := p.asInt32(s.Args[0])
		p.line("final %s %s = new %s;", ty, p.name(buf), newOf(p.elemTy(buf), size))
		if ir.ExactElems(p.f.Types[buf]) && !ir.PlantZeroFillNil && !ir.FillDead(p.f, s) {
			p.line("java.util.Arrays.fill(%s, %s);", p.name(buf), bigZero)
		}
	}
}

// newOf is an array of n elements: of arrays, `new long[n][]`, the size first (JLS §15.10.1).
func newOf(elem, n string) string {
	at := len(elem)
	for strings.HasSuffix(elem[:at], "[]") {
		at -= 2
	}
	return elem[:at] + "[" + n + "]" + elem[at:]
}

// PlantFillIndexWide stores at a `long`, which Java refuses, as before (TestAnArmOfNumbersWithAPoint).
var PlantFillIndexWide bool

// tabulate fills a table by its rule. The fill index counts to n, which is
// Java's `int` (asInt32).
func (p *printer) tabulate(s *ir.Stmt) {
	t := p.name(s.Res[0])
	n := p.fresh("n")
	i := p.name(s.Sub[0].Params[0])
	e := p.fresh("e")
	elem := p.elemTy(s.Res[0])
	var ety string
	if y := plan.FirstYield(s.Sub[0]); len(y) == 1 {
		ety = p.tyOf(y[0])
	}
	p.line("final int %s = %s;", n, p.asInt32(s.Args[0]))
	p.line("final %s %s = new %s;", p.tyOf(s.Res[0]), t, newOf(elem, n))
	p.line("for (%s %s = 0; %s < %s; %s++) {", p.tyOf(s.Sub[0].Params[0]), i, i, n, i)
	p.ind++
	p.line("%s %s = %s;", ety, e, zeroOf(ety))
	p.with([]string{e}, []string{ety}, func() { p.region(s.Sub[0], nil, false) })
	at := i
	if !PlantFillIndexWide {
		at = p.asInt32(s.Sub[0].Params[0]) // the counter may be held as `long`
	}
	p.line("%s[%s] = %s;", t, at, coerce(e, ety, elem))
	p.ind--
	p.line("}")
}

func (p *printer) loop(s *ir.Stmt) {
	body := s.Sub[0]
	lp := &loopCtx{op: s, post: map[int]bool{}}
	for j, q := range body.Params {
		p.line("%s %s = %s;", p.tyOf(q), p.name(q), p.refAs(s.Args[j], p.tyOf(q)))
	}
	d := p.pl.DecideLoop(s)
	lp.result = make([]string, len(s.Res))
	lp.resTy = make([]string, len(s.Res))
	for j, rv := range s.Res {
		lp.resTy[j] = p.tyOf(rv)
		if k := d.Coalesced[j]; k >= 0 && p.tyOf(body.Params[k]) == p.tyOf(rv) {
			p.pl.Alias[rv] = body.Params[k]
			continue
		}
		if p.pl.Read(rv) {
			lp.result[j] = p.name(rv)
			p.line("%s %s = %s;", lp.resTy[j], lp.result[j], zeroOf(lp.resTy[j]))
		}
	}
	var ups []string
	for j, q := range body.Params {
		if step, ok := d.Post[j]; ok {
			lp.post[j] = true
			// The step is computed in the parameter's own representation: its
			// range, which includes every stepped value, proves no overflow.
			stepTy := p.int32
			if step.Int < math.MinInt32 || step.Int > math.MaxInt32 || p.tyOf(q) == p.word {
				stepTy = p.word
			}
			ups = append(ups, fmt.Sprintf("%s = %s", p.name(q), coerce(fmt.Sprintf("(%s + %s)", p.name(q), lit(step)), stepTy, p.tyOf(q))))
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
			size := sb.Len
			p.line("%s %s = new %s[%d];", p.tyOf(q), sp, p.elemTy(q), size)
		}
	}
	if len(ups) > 0 {
		p.line("for (;; %s) {", strings.Join(ups, ", "))
	} else {
		p.line("for (;;) {")
	}
	p.ind++
	od, ot := p.yieldTo, p.yieldTy
	p.yieldTo, p.yieldTy = nil, nil
	p.region(body, lp, false)
	p.yieldTo, p.yieldTy = od, ot
	p.ind--
	p.line("}")
}

// ---------------------------------------------------------------- the Speller (ir/plan)

func (p *printer) Op(s *ir.Stmt, args []string) string {
	if p.readsDouble(s) {
		return "" // two digits are no one expression: printed as statements (dop)
	}
	f := p.pl.ExprForm(s)
	if f == "" {
		return ""
	}
	if !s.Op.IsCmp() {
		return "" // arithmetic inside an expression tree would lose its coercion
	}
	return "(" + emit.Fill(f, args...) + ")"
}

func (p *printer) Index(s *ir.Stmt, t, i string) string { return "" }

func (p *printer) Len(v ir.V, t string) string {
	if strings.HasPrefix(p.f.Types[p.pl.Res(v)], "map ") {
		return t + ".size()"
	}
	return t + ".length"
}

func (p *printer) Call(s *ir.Stmt, args []string) string { return "" }

func (p *printer) Or(a, b string) string      { return "(" + a + " || " + b + ")" }
func (p *printer) And(a, b string) string     { return "(" + a + " && " + b + ")" }
func (p *printer) Not(c string) string        { return "(!" + c + ")" }
func (p *printer) Cond(c, a, b string) string { return "" }

// FromFunc prints a lowered and DECIDED function (ir.Decide): the step to
// IR_P, the verifier, and the printer. It is what the pipeline calls, so the
// modes the IR decided are the ones printed.
func FromFunc(tg *emit.Target, f *ir.Func) (string, error) {
	if err := ir.ToP(tg, f); err != nil {
		return "", err
	}
	return Func(tg, f)
}

// fnLambda prints a λ the host applies during a call (ADR 0143) as a Java
// lambda written where its one use is (W16), `(v11) -> { … }`, so the host's
// functional interface types it and no interface is named here. Java captures
// only effectively final locals (JLS §15.27.2), and a loop's variable or a
// join's is reassigned, so each value the λ reads from outside is first copied
// to a final local, `final long v3f = v3;`, which the lambda reads.
func (p *printer) fnLambda(s *ir.Stmt) {
	body := s.Sub[0]
	d, _, ok := p.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix))
	if !ok {
		p.fail("%s is no callback type", s.Type)
		return
	}
	if p.names == nil {
		p.names = map[ir.V]string{}
	}
	inner := map[ir.V]string{}
	for k, v := range p.names {
		inner[k] = v
	}
	for _, v := range javaCaptures(p, body) {
		if p.own[p.pl.Res(v)] {
			// a cell's holder is final already, and shared, not copied: the
			// fault gives the lambda a clone, whose writes the caller never sees
			if PlantJavaHolderCopied {
				f := fmt.Sprintf("%sf%d", p.name(v), s.Res[0])
				p.line("final %s %s = %s.clone();", p.tyOf(v), f, p.ref(v))
				inner[v] = f
			}
			continue
		}
		if PlantJavaCaptureUnfinal {
			continue // the λ reads v itself, reassigned or not
		}
		f := fmt.Sprintf("%sf%d", p.name(v), s.Res[0]) // one copy per λ: two may read v in one scope
		p.line("final %s %s = %s;", p.tyOf(v), f, p.ref(v))
		inner[v] = f
	}
	fc := *p.f
	fc.Results = []string{d.Result}
	lent := plan.Lent(s)
	if lent > 0 {
		fc.Results = []string{plan.UnlentResult(d.Result)}
	}
	sub := &printer{tg: p.tg, f: &fc, pl: p.pl, ind: p.ind + 1, int32: p.int32, word: p.word,
		spare: p.spare, names: inner, own: p.own, dbl: p.dbl, highs: p.highs, wide: p.wide, lentRet: lent,
		folded: p.folded, rename: p.rename}
	sub.region(body, nil, true)
	if sub.err != nil {
		p.fail("%v", sub.err)
		return
	}
	ps := body.Params
	if lent > 0 {
		ps = ps[:len(ps)-lent] // the lent buffers: the caller's arrays (plan.Alias)
	}
	params := make([]string, len(ps))
	for j, q := range ps {
		params[j] = p.name(q)
	}
	text := "(" + strings.Join(params, ", ") + ") -> {\n" + sub.b.String() + strings.Repeat("\t", p.ind) + "}"
	p.names[s.Res[0]] = text
}

// javaCaptures are the values r reads and does not define, a constant or a
// zero excepted, which is spelled where it is read.
func javaCaptures(p *printer, r *ir.Region) []ir.V {
	defined := map[ir.V]bool{}
	used := map[ir.V]bool{}
	var walk func(r *ir.Region)
	walk = func(r *ir.Region) {
		for _, v := range r.Params {
			defined[v] = true
		}
		for _, pi := range r.Pis {
			defined[pi.V] = true
			used[pi.Of] = true
			if pi.Other >= 0 {
				used[pi.Other] = true
			}
		}
		for i := range r.Stmts {
			st := &r.Stmts[i]
			for _, v := range st.Res {
				defined[v] = true
			}
			for _, a := range st.Args {
				used[a] = true
			}
			for _, sub := range st.Sub {
				walk(sub)
			}
		}
		for _, a := range r.Args {
			used[a] = true
		}
		if r.T == ir.TBranch {
			used[r.Cond] = true
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	seen := map[ir.V]bool{}
	var out []ir.V
	for v := range used {
		res := p.pl.Res(v)
		if defined[v] || defined[res] || seen[res] || p.pl.Const[res] != nil || p.pl.Zero[res] {
			continue
		}
		seen[res] = true
		out = append(out, res)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// PlantJavaCaptureUnfinal lets a lambda read a captured local as it stands: a
// loop's variable, reassigned, is then refused by javac
// (TestACallbackIsTheHostsOwnClosureOnJavaScriptAndTheJVM).
var PlantJavaCaptureUnfinal bool

// PlantJavaHolderCopied gives a lambda a clone of a cell's holder instead of
// the holder, as a closure copying its environment would: its writes are then
// lost to the caller (TestACellWrittenInACallbackOnEveryTarget).
var PlantJavaHolderCopied bool

// PlantFoldedEffectDropped skips a call with an effect whose value an alias folded, as before.
var PlantFoldedEffectDropped bool

// discard is an unused value kept for its effect, as a statement. Java's ExpressionStatement is an assignment, an increment
// or decrement, a method invocation or an instance creation (JLS §14.8); any other expression is bound in a block of its own,
// `{ var oroD = e; }`, Java having no blank identifier. An unread `os.Args()` printed `oroArgs;`, which javac refuses
// (targetforms-2026-12-11). PlantDiscardBare prints every one alone.
func discard(expr string) string {
	if PlantDiscardBare || statementExpr(expr) {
		return expr + ";"
	}
	return "{ var oroD = " + expr + "; }"
}

// PlantDiscardBare prints an unused value alone whatever it is (TestAnUnusedHostValueIsAStatement).
var PlantDiscardBare bool

// statementExpr decides JLS §14.8's StatementExpression on a template's text: outer parentheses stripped, `new …`, a
// top-level assignment or ++/--, or, with no other top-level operator, a method invocation: a final `)` whose `(` follows a
// name, the head no cast `(T) e`.
func statementExpr(expr string) bool {
	e := strings.TrimSpace(expr)
	for len(e) > 1 && e[0] == '(' && match(e, 0) == len(e)-1 {
		e = strings.TrimSpace(e[1 : len(e)-1])
	}
	if strings.HasPrefix(e, "new ") {
		return true
	}
	ops := topOperators(e)
	if ops.assign {
		return true
	}
	if ops.other || e == "" || e[len(e)-1] != ')' {
		return false
	}
	if e[0] == '(' { // a cast `(T) e`, unless a parenthesized receiver `(…).m(…)`
		if m := match(e, 0); m < 0 || m+1 >= len(e) || e[m+1] != '.' {
			return false
		}
	}
	open := matchBack(e, len(e)-1)
	if open <= 0 {
		return false
	}
	c := e[open-1]
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

type operators struct{ assign, other bool }

// topOperators finds the operators at depth 0, outside brackets and literals: an assignment (`=`, `+=` …), ++ or --, and
// any other binary or conditional operator (`->` a lambda's arrow, counted as other).
func topOperators(e string) operators {
	var o operators
	depth := 0
	for i := 0; i < len(e); i++ {
		c := e[i]
		switch {
		case c == '"' || c == '\'':
			i = skipLiteral(e, i)
			continue
		case c == '(' || c == '[' || c == '{':
			depth++
			continue
		case c == ')' || c == ']' || c == '}':
			depth--
			continue
		}
		if depth != 0 || !strings.ContainsRune("=+-*/%<>&|^?:!~", rune(c)) {
			continue
		}
		two := ""
		if i+1 < len(e) {
			two = e[i : i+2]
		}
		switch {
		case two == "++" || two == "--":
			o.assign = true
			i++
		case two == "==" || two == "!=" || two == "<=" || two == ">=" || two == "->" || two == "&&" || two == "||":
			o.other = true
			i++
		case c == '=':
			o.assign = true
		case two != "" && two[1] == '=' && strings.ContainsRune("+-*/%&|^", rune(c)):
			o.assign = true
			i++
		default:
			o.other = true
		}
	}
	return o
}

// match is the index of the bracket closing e[i], -1 if none.
func match(e string, i int) int {
	depth := 0
	for j := i; j < len(e); j++ {
		switch c := e[j]; {
		case c == '"' || c == '\'':
			j = skipLiteral(e, j)
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// matchBack is the index of the bracket opening e[i], -1 if none: the last bracket whose match is i.
func matchBack(e string, i int) int {
	for j := i - 1; j >= 0; j-- {
		if (e[j] == '(' || e[j] == '[' || e[j] == '{') && match(e, j) == i {
			return j
		}
	}
	return -1
}

// skipLiteral is the index of the quote closing the string or character literal opened at e[i].
func skipLiteral(e string, i int) int {
	q := e[i]
	for j := i + 1; j < len(e); j++ {
		if e[j] == '\\' {
			j++
			continue
		}
		if e[j] == q {
			return j
		}
	}
	return len(e)
}
