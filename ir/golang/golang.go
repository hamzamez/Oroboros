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
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// Func prints one IR_P function. Imports are registered in emit.Imports, which
// emit.File reads, exactly as the term backend does.
func Func(tg *emit.Target, f *ir.Func) (string, error) {
	p := &printer{tg: tg, f: f, imps: map[string]bool{}, tyImps: map[string]string{}, rename: map[ir.V]string{}}
	p.pl = plan.New(tg, f)
	p.dbl = ir.Doubles(f)
	p.highs = p.pl.DoubleHighs(p.dbl)
	p.lows = p.pl.DoubleLows(p.dbl, p.highs)
	p.defs = map[ir.V]*ir.Stmt{}
	f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				p.defs[v] = &r.Stmts[i]
			}
		}
	})
	p.folded = p.fold()
	p.inline, p.pending = p.readOnce(), map[ir.V]string{}
	p.words = p.pl.Words(tg, p.inline, !PlantStaticWord)
	// THE DOUBLE WORD IS ITS THEORY'S KERNEL HERE (double.go): anything else of E is ir.ExpandDouble's, never printed
	if err := p.kernel(); err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	out, err := p.function()
	if err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, err)
	}
	p.typePackages(out + p.helpers) // a helper names packages as the function does
	for imp := range p.imps {
		tg.Printed().Imports[imp] = true
	}
	return out, nil
}

// importsOf registers what a primitive's template names: its packages, and an
// instance's type arguments' packages (spec/typevalues.md §5).
func (p *printer) importsOf(q emit.Prim) {
	if strings.HasPrefix(q.Import, "var ") { // a kept function's state, the package's own variable (emit's registerGoSlotLeaf)
		p.tg.Printed().GoTableDecls[p.ofUnit(q.Import)] = true
		if strings.HasSuffix(q.Import, emit.GoMutex) { // named by the declaration alone, which the program's text is not
			p.tg.Printed().Imports["sync"] = true
		}
	} else if q.Import != "" {
		p.imps[q.Import] = true
	}
	for _, imp := range q.Externs {
		if name := emit.GoHelper(imp); name != "" { // a function of the program's own, once whoever calls it
			p.tg.Printed().GoTableDecls[p.helped(imp, name)] = true
			p.helpers += imp + "\n"
			continue
		}
		p.imps[imp] = true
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
	named := qualifiers(out)
	if !PlantTypePackageUnimported {
		for n := range named {
			if p.tyImps[n] != "" {
				p.imps[p.tyImps[n]] = true
			}
		}
	}
	// AN IMPORT IS WHAT THE TEXT NAMES (goimport-2026-12-22). A declaration says the package its operation is of, and a method's or a field's text names none: `${self}.Width` of an image.Config that image/png answered was written with an import of image, which Go refuses. So what is said is
	// where the package is found, and the text is asked whether it is wanted. A path of the standard library's, whose name its path gives; another's name may be any, and its import stands.
	for imp := range p.imps {
		if first, _, _ := strings.Cut(imp, "/"); strings.Contains(first, ".") || PlantImportUnnamed {
			continue
		}
		if !named[emit.GoPackageName(imp)] && !named[p.tg.GoMark(imp)] {
			delete(p.imps, imp)
		}
	}
}

// PlantImportUnnamed imports what a declaration says whether the text names it or not, as before (TestAnImportIsWhatTheTextNames).
var PlantImportUnnamed bool

// qualifiers are the names a text of Go's has before a dot and after none: a package's among them wherever it is used.
func qualifiers(text string) map[string]bool {
	var s scanner.Scanner
	fset := token.NewFileSet()
	src := []byte(text)
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, func(token.Position, string) {}, 0)
	out := map[string]bool{}
	last, before := "", token.ILLEGAL
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		if tok == token.PERIOD && last != "" {
			out[last] = true
		}
		if last = ""; tok == token.IDENT && before != token.PERIOD {
			last = lit
		}
		before = tok
	}
}

// PlantTypePackageUnimported imports no package for a type alone, as before:
// a λ over fs.DirEntry does not compile (TestAVisitorsWalk).
var PlantTypePackageUnimported bool

type printer struct {
	kept    map[ir.V]bool          // the functions the host keeps
	objects map[*ir.Stmt][]*object // the program's own objects, by the call each is given to (object.go)
	method  map[ir.V]*object       // and by its functions
	cellIn  map[ir.V]*object       // and by the cells that lie in it
	types   string                 // their types' text
	helpers string                 // the text of the helpers its templates bring
	tyImps  map[string]string      // a package's name in the text to its path, of each type spelled
	// lentRet: printing a lent λ's exits, which drop the buffer's version
	lentRet int  // how many lent buffers a λ's exits hand back first
	unitRet bool // a λ's result is (), which Go's func has none of: its exits return nothing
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
	retEach []string // and each of several, "" where it is the host's already
	answers bool     // the func being printed has a result, so every path of it ends in a terminating statement (region)
	rename  map[ir.V]string
	spare   map[*ir.Stmt]string // a back-edge build that writes into its loop's spare (reuse)
	words   map[ir.V]*ir.Stmt   // a table literal written only as a variadic call's list
	// dbl are the values held in the double word (ADR 0103, double.go), highs
	// and lows those whose high and low digits some use reads
	dbl, highs, lows map[ir.V]bool
	// inline are the values written where they are read (readOnce), pending their expressions until then
	inline  map[ir.V]bool
	pending map[ir.V]string
	// folded are the closed values computed exactly, each printed as its literal (fold)
	folded map[ir.V]*big.Int
	defs   map[ir.V]*ir.Stmt // each value's statement
	// along are the reads and stores of elements along a row, each by its place in the row's slice (rowread.go), and rowN how many rows are named
	along  map[*ir.Stmt]string
	rowN   int
	labels int // how many loops have one (switch.go)
}

// ---------------------------------------------------------------- types

// hostTy is how Go holds a VALUE of type t: a scalar in the type that holds
// its value, not its narrowest storage (elemwidth-2026-08-27); a table in
// ρ_T of its element.
func (p *printer) hostTy(t string) string {
	for _, n := range emit.TypeNames(t) {
		if imp := emit.HostPackage(n); imp != "" {
			if q := p.tg.Types[n]; strings.Contains(q, ".") {
				p.tyImps[p.tg.GoMark(imp)] = imp
			}
		}
	}
	// A VALUE HELD EXACTLY names the host's big integer's package in its type,
	// `*big.Int`, though no operation on it may: `any(n ∈ Int) (Int) { n }`
	// computes nothing and still needs math/big (the book's chapter 6, ADR
	// 0147). The package is the inclusion's, `big-of`, as the target states it.
	if t == core.BigType || p.tg.ValueType(t) == core.BigType {
		if q, ok := p.tg.Prims.Get("big-of"); ok {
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
		return p.hostType(t)
	}
	if _, _, ok := core.IntRangeBig(t); ok {
		return p.tg.HostType(p.tg.ValueType(t))
	}
	if t == "any" || t == "" {
		return "any"
	}
	return p.hostType(t)
}

// hostType is the target's spelling of t, each package in it a reference to its path (emit.GoMark).
func (p *printer) hostType(t string) string {
	var paths []string
	for _, n := range emit.TypeNames(t) {
		if imp := emit.HostPackage(n); imp != "" && strings.Contains(p.tg.Types[n], ".") {
			paths = append(paths, imp)
		}
	}
	return p.references(p.tg.HostType(t), paths)
}

// form is a host operation's template, each package in it a reference to its path.
func (p *printer) form(q emit.Prim) string {
	if strings.HasPrefix(q.Import, "var ") {
		return p.ofUnit(q.Form)
	}
	text := q.Form
	var paths []string
	for _, imp := range q.Externs {
		if name := emit.GoHelper(imp); name != "" {
			text = p.helped(text, name)
			continue
		}
		paths = append(paths, imp)
	}
	paths = append(paths, q.TypeImports...)
	if q.Import != "" {
		paths = append(paths, q.Import)
	}
	return p.references(text, paths)
}

// helped names a helper of a template's by its program, two of which may be of one package.
func (p *printer) helped(text, name string) string {
	of := "oro" + p.tg.Printed().GoUnit + name
	if token.IsExported(name) { // an object's type (emit/object.go)
		return regexp.MustCompile(`\b`+name+`\b`).ReplaceAllLiteralString(text, of)
	}
	return strings.NewReplacer(name+"(", of+"(", name+"_", of+"_").Replace(text) // and what else its text declares, `micros_began`
}

// ofUnit names a declaration of the package's by its program.
func (p *printer) ofUnit(text string) string {
	return strings.ReplaceAll(text, emit.GoUnitHole, "oro"+p.tg.Printed().GoUnit)
}

func (p *printer) references(text string, paths []string) string {
	out, ok := p.tg.GoReferences(text, paths)
	if !ok {
		p.fail("%s names two packages of one name, %s, and does not say which each is", text, strings.Join(paths, " and "))
	}
	return out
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
		return p.hostType(e), false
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
		return p.cvt(v, h, x)
	case h == p.tg.HostType("u64") && !p.isU(v) && p.pl.Const[p.pl.Res(v)] == nil && !PlantUElemUnconverted:
		return p.cvt(v, h, x)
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
	if e, ok := p.pending[v]; ok {
		return e
	}
	if c, ok := p.folded[v]; ok {
		if p.typeOf(v) == "uint64" {
			return "uint64(" + c.String() + ")"
		}
		if c.Sign() < 0 {
			return "(" + c.String() + ")"
		}
		return c.String()
	}
	if d := p.pl.Const[v]; d != nil {
		if c, ok := ir.ConstValue(d); ok && ir.IsBigConst(p.tg, p.f, v, d) {
			// ADR 0157: the host's constant, made once; a *big.Int is mutable,
			// so a terminator, which moves its value (the frame rule, ADR 0101),
			// moves a copy, and an operation borrows the constant itself
			if p.moving && !ir.PlantSharedConstantMoved {
				return "new(big.Int).Set(" + p.tg.Printed().GoBigConst(c.String()) + ")"
			}
			return p.tg.Printed().GoBigConst(c.String())
		}
		if c := p.pl.IntConst(v); c != nil && d.Kind != core.KInt {
			return "uint64(" + c.String() + ")" // U's literal past int64 (ADR 0252)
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
	p.findObjects()
	p.kept = ir.KeptFns(p.tg, p.f)
	p.copies(p.f.Body)
	p.answers = len(p.f.Results) > 0
	p.region(p.f.Body, nil, true)
	p.ind--
	p.line("}")
	return unreadSaid(p.b.String()) + p.types, p.err
}

// copies declares the cells' copies and the objects of a function's body at its top. Those of a function in it whose calls may overlap are that function's own, one a call: declared at the top of the
// function around it, a handler's `var` lent to a host's function was one variable of every request, and two at once counted in one place (objects-2026-12-24, wrong-answers.md). PlantCopiesShared.
func (p *printer) copies(r *ir.Region) {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, o := range p.objects[s] {
			p.line("var %s %s", o.v, o.typ)
		}
		if (s.Op == ir.OCellRef || s.Op == ir.OCellFresh) && p.pl.Live(s) && p.pl.Uses[p.pl.Res(s.Res[0])] > 0 && p.cellIn[s.Res[0]] == nil { // else a field of its object
			p.line("var %sc %s", p.name(s.Res[0]), p.hostTy(core.CellElem(p.f.Types[s.Res[0]])))
		}
		if s.Op == ir.OFn && p.ownsCopies(s) {
			continue
		}
		for _, sub := range s.Sub {
			p.copies(sub)
		}
	}
	if r.T == ir.TBranch {
		p.copies(r.Then)
		p.copies(r.Else)
	}
}

// ownsCopies says a function's calls may be two at once, of it or of another made where it is.
func (p *printer) ownsCopies(s *ir.Stmt) bool {
	if PlantCopiesShared {
		return false
	}
	_, cs, ok := p.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix))
	return !ok || p.kept[s.Res[0]] || !cs.InOrder()
}

// PlantCopiesShared declares every copy at the function's top, as before (TestAHandlersCellIsItsOwn).
var PlantCopiesShared bool

// loopCtx is what a loop's body needs at its exits.
type loopCtx struct {
	op     *ir.Stmt
	post   map[int]bool
	result []string       // where each result is written, "" when it is coalesced or unread
	spare  map[int]string // parameter j alternates with this spare (buffer reuse)
	// inSwitch while an arm of a switch in the body prints, and named where a `break` said the loop (switch.go)
	inSwitch, named bool
	label           int
}

// PlantEndUnsaid ends a path that never returns with the call alone, as before (TestAPathThatNeverReturnsEndsItsFunc: Go refuses the func, "missing return").
var PlantEndUnsaid bool

// lastLine is the last line written.
func lastLine(s string) string {
	s = strings.TrimRight(s, "\n")
	return strings.TrimSpace(s[strings.LastIndexByte(s, '\n')+1:])
}

// region prints r's statements and terminator. A PATH THAT NEVER RETURNS ENDS IN A TERMINATING STATEMENT where the func has a result: Go's specification ("Terminating statements") knows
// of the calls only the built-in panic, and `os.Exit(3)` at the end of a func that answers an int is refused, "missing return". The panic after it is never reached. top: the function's body, whose
// yield returns.
func (p *printer) region(r *ir.Region, lp *loopCtx, top bool) {
	for i := 0; i < len(r.Stmts); i++ {
		if last, ok := p.copied(r, i); ok { // copies.go
			i = last
			continue
		}
		p.stmt(&r.Stmts[i])
	}
	p.moving = r.T == ir.TYield || r.T == ir.TContinue || r.T == ir.TBreak
	defer func() { p.moving = false }()
	switch r.T {
	case ir.TYield:
		if top {
			args := r.Args
			if p.unitRet {
				p.line("return")
				return
			}
			// A LENT λ'S EXIT hands the buffer's version back first, the
			// caller's slice written in place (plan.LentFn): it returns the rest
			if p.lentRet > 0 && len(args) >= p.lentRet {
				args = args[p.lentRet:]
				if len(args) == 0 {
					p.line("return")
					return
				}
			}
			if len(p.retEach) > 0 && len(args) == len(p.retEach) {
				rs := p.refs(args)
				for i, c := range p.retEach {
					if c != "" {
						rs[i] = c + "(" + rs[i] + ")"
					}
				}
				p.line("return %s", strings.Join(rs, ", "))
				return
			}
			if p.retConv != "" && len(args) == 1 {
				p.line("return %s(%s)", p.retConv, p.ref(args[0]))
				return
			}
			if p.lentRet > 0 {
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
			p.assign(lp.result, r.Args)
			if lp.inSwitch && !PlantSwitchTakesTheBreak {
				lp.named = true
				p.line("break %s", p.labelOf(lp))
				return
			}
		}
		p.line("break")
	case ir.TUnreachable:
		if top && p.answers && !PlantEndUnsaid && !strings.HasPrefix(lastLine(p.b.String()), "panic(") {
			p.line("panic(\"unreachable\")")
		}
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
		if x, arms, rest, ok := p.chain(r); ok {
			p.switched(x, arms, rest, lp, top)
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

// define binds a value to an expression.
func (p *printer) define(v ir.V, expr string) {
	if p.pl.Uses[p.pl.Res(v)] == 0 {
		return
	}
	if p.inline[p.pl.Res(v)] {
		p.pending[p.pl.Res(v)] = expr // β for let: written where it is read
		return
	}
	// A COPY IS A RENAMING: a value that is another variable is that variable, which nothing reassigns while this one is read
	// (a loop's variables move at its `continue`, a join's in its arms)
	if bareName.MatchString(expr) && !PlantCopyBound {
		p.rename[p.pl.Res(v)] = strings.TrimSuffix(strings.TrimPrefix(expr, "("), ")")
		return
	}
	p.line("%s := %s", p.name(v), expr)
}

// bareName is a variable's name alone: a value's (v12, its digits v12h and v12l) or a parameter's.
var bareName = regexp.MustCompile(`^\(?v[0-9]+[hl]?\)?$`)

// PlantChainPastAVariable skips a variable a conversion bound (TestGuardsOverTheIntegers).
var PlantChainPastAVariable bool

// PlantCopyBound binds a copy of a variable to a variable of its own, as before (TestAValueReadOnceIsWrittenAtItsRead).
var PlantCopyBound bool

// fold computes the closed values exactly, by what each operation means on the IR: + − · in ℤ (an exact one proven in its word,
// a wrapping one the residue map of ℤ's, ADR 0082), U's `u64+ u64- u64*` and the rows' conversions `u64-of`, `int-of-u64` the
// residue map, each result reduced into its Go type's row, U's [0, 2⁶⁴) or S's [−2⁶³, 2⁶³). A closed value is then one literal,
// which Go reads as the same integer, where its chain of statements (a constant of U past S is a Horner spine on the IR, 2⁶⁴ − 1
// three statements) was variables Go's inliner counted. Shifts and the Boolean operations are not folded; their closed values
// stay variables (readOnce).
func (p *printer) fold() map[ir.V]*big.Int {
	if PlantNoFold {
		return map[ir.V]*big.Int{}
	}
	b64 := new(big.Int).Lsh(big.NewInt(1), 64)
	t63 := new(big.Int).Lsh(big.NewInt(1), 63)
	// Go's residues: uint64's [0, 2⁶⁴), int's [−2⁶³, 2⁶³)
	return p.pl.Fold(func(v ir.V, x *big.Int) (*big.Int, bool) {
		switch p.typeOf(v) {
		case "uint64":
			return x.Mod(x, b64), true
		case p.tg.HostType("int"):
			x.Mod(x.Add(x, t63), b64)
			return x.Sub(x, t63), true
		}
		return nil, false
	}, nil)
}

// PlantNoFold leaves every closed value to its statements, as before: Go's inliner counts them (TestAValueReadOnceIsWrittenAtItsRead).
var PlantNoFold bool

// identity is the other operand where s is a monoid's operation with its identity element: x + 0, 0 + x, x − 0, x | 0, x ⊕ 0,
// x · 1, and x & m with m all ones in x's row (U's 2⁶⁴ − 1, S's −1). Each is that operand's integer exactly, in either mode,
// a residue of x being x. Go's compiler applies the same laws, after its inliner has counted the operation.
//
// A SHIFT BY ZERO IS THE IDENTITY: a shift is the action of (ℕ, +) on a word, x·2ᵏ and ⌊x/2ᵏ⌋, and the action of 0 is the identity,
// x·2⁰ = x = ⌊x/2⁰⌋, on the IR's shifts and on U's `u64<<` and `u64>>`; the count's type is the count's own, so only the shifted
// operand's is the result's (the book's wide sum read back its high digit as `(v17 >> 0)`, B11).
func (p *printer) identity(s *ir.Stmt) (ir.V, bool) {
	if PlantNoIdentity || PlantShiftByZeroKept && (s.Op == ir.OShl || s.Op == ir.OShr || s.Name == "u64<<" || s.Name == "u64>>") {
		return 0, false
	}
	// all ones in Go's types: uint64's 2⁶⁴ − 1, int's −1
	ones := func(v ir.V) *big.Int {
		if p.typeOf(v) == "uint64" {
			return new(big.Int).SetUint64(1<<64 - 1)
		}
		return big.NewInt(-1)
	}
	same := func(a, res ir.V) bool { return p.typeOf(a) == p.typeOf(res) }
	return plan.Identity(s, p.constOf, same, ones, !PlantUnsignedNoLaw)
}

// constOf is v's integer where it is a constant or a folded value.
func (p *printer) constOf(v ir.V) *big.Int {
	v = p.pl.Res(v)
	if x, ok := p.folded[v]; ok {
		return x
	}
	return p.pl.IntConst(v)
}

// PlantUnsignedNoLaw keeps the unsigned word's operations from the identity laws, as before: `v & uint64(18446744073709551615)` (TestAnUnsignedWordsLaws).
var PlantUnsignedNoLaw bool

// PlantNoIdentity prints an operation with its identity element as written (TestAValueReadOnceIsWrittenAtItsRead).
var PlantNoIdentity bool

// PlantShiftByZeroKept prints a shift by zero as written (TestAPrintersLawsAreItsAlgebras).
var PlantShiftByZeroKept bool

// cvt is x, the value v, converted into the Go integer type to. Go converts a variable by its residue and a constant exactly,
// refusing one outside the type, so a constant (or a folded value) is written as its residue in to, computed here, which is what
// the IR means by the conversion (ADR 0082: wrapping is the residue map).
func (p *printer) cvt(v ir.V, to, x string) string {
	c := p.constOf(v)
	w, signed, ok := goIntType(p, to)
	// only where x is v's own reference: a caller's own variable holding it (a rule's element) is a variable, read as one
	if c == nil || !ok || x != p.ref(v) || PlantConstantConvertedExactly {
		return to + "(" + x + ")"
	}
	return to + "(" + residue(c, w, signed).String() + ")"
}

// residue is c's in a word of w bits.
func residue(c *big.Int, w int, signed bool) *big.Int {
	r := new(big.Int).Mod(c, new(big.Int).Lsh(big.NewInt(1), uint(w)))
	if signed && r.Bit(w-1) == 1 {
		r.Sub(r, new(big.Int).Lsh(big.NewInt(1), uint(w)))
	}
	return r
}

// goIntType is a Go integer type's width and signedness.
func goIntType(p *printer, t string) (int, bool, bool) {
	switch t {
	case "uint8", "byte":
		return 8, false, true
	case "int8":
		return 8, true, true
	case "uint16":
		return 16, false, true
	case "int16":
		return 16, true, true
	case "uint32":
		return 32, false, true
	case "int32", "rune":
		return 32, true, true
	case "uint64", "uint":
		return 64, false, true
	case "int64", "int":
		return 64, true, true
	}
	return 0, false, false
}

// PlantConstantConvertedExactly writes a constant's conversion as Go's, exact and refused outside the type
// (TestAValueReadOnceIsWrittenAtItsRead's differential programs).
var PlantConstantConvertedExactly bool

// PlantShiftConstantUntyped leaves a constant shifted by a count not constant untyped, its type the context's
// (TestAValueReadOnceIsWrittenAtItsRead).
var PlantShiftConstantUntyped bool

// convSource is the first source of a chain of the rows' conversions ending at s (u64-of, int-of-u64), where s is one and its
// source is itself one (else s prints as it is).
func (p *printer) convSource(s *ir.Stmt) (ir.V, bool) {
	conv := func(s *ir.Stmt) bool {
		return s != nil && s.Op == ir.OCall && (s.Name == "u64-of" || s.Name == "int-of-u64") && len(s.Args) == 1 && len(s.Res) == 1
	}
	if !conv(s) || PlantConversionsChained {
		return 0, false
	}
	src, steps := s.Args[0], 0
	for {
		d := p.defs[p.pl.Res(src)]
		if !conv(d) || p.pl.Const[p.pl.Res(src)] != nil || p.folded[p.pl.Res(src)] != nil {
			break
		}
		src, steps = d.Args[0], steps+1
	}
	t := p.typeOf(src)
	if steps == 0 && t != p.typeOf(s.Res[0]) || t != "uint64" && t != p.tg.HostType("int") {
		return 0, false
	}
	return src, true
}

// rowConv says s is one of the rows' conversions, u64-of or int-of-u64, of a value.
func (p *printer) rowConv(s *ir.Stmt) bool {
	return s.Op == ir.OCall && (s.Name == "u64-of" || s.Name == "int-of-u64") && len(s.Args) == 1 && len(s.Res) == 1 &&
		(p.typeOf(s.Args[0]) == "uint64" || p.typeOf(s.Args[0]) == p.tg.HostType("int")) &&
		(p.typeOf(s.Res[0]) == "uint64" || p.typeOf(s.Res[0]) == p.tg.HostType("int"))
}

// PlantConversionsChained prints each of the rows' conversions as written, a round trip U → S → U included
// (TestAValueReadOnceIsWrittenAtItsRead).
var PlantConversionsChained bool

// readOnce is the plan's inlinable values (plan.Inlinable: read once, in its own region, no store crossed), less two that Go
// would read otherwise than the IR means. A closed one, its leaves constants, is a Go constant expression, exact and checked
// against its type when Go compiles it: `int(…)` of a residue past 2^63, or a wrapping operation's overflow, would not compile.
// A wrapping operation is the ring's, and Go's constant arithmetic is ℤ's. Each stays a variable, as before.
func (p *printer) readOnce() map[ir.V]bool {
	if PlantNoReadOnce {
		return nil
	}
	in := p.pl.Inlinable()
	closed := map[ir.V]bool{}
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 {
				continue
			}
			// closed: every argument a constant; a host's call of none too, its form possibly a constant (a host that lies
			// about its result, chapter 20's `liar.small()`, is `int(1000)`)
			c := len(s.Sub) == 0 && (len(s.Args) > 0 || s.Op == ir.OCall)
			for _, a := range s.Args {
				a = p.pl.Res(a)
				c = c && (p.pl.Const[a] != nil || closed[a])
			}
			v := p.pl.Res(s.Res[0])
			if c {
				closed[v] = true
			}
			if c || s.Mode == ir.MWrap || s.Mode == ir.MWrapPair || p.readsDouble(s) {
				delete(in, v)
			}
		}
	})
	return in
}

// PlantNoReadOnce binds every value, as before: Go's inliner then counts each binding (TestAValueReadOnceIsWrittenAtItsRead).
var PlantNoReadOnce bool

// ---------------------------------------------------------------- statements

func (p *printer) stmt(s *ir.Stmt) {
	if !p.pl.Live(s) {
		return
	}
	if len(s.Res) == 1 && p.folded[s.Res[0]] != nil {
		return // a closed value, its literal written where it is read (fold)
	}
	switch s.Op {
	case ir.OConst, ir.OZero:
		// inline at every read
	case ir.OGlobal:
		// A TABLE OF CONSTANTS IS STATIC DATA (consttables-research): a package-level array, the program's one copy, which
		// nothing writes (a table is a value; a buffer made of one is a copy)
		if xs, ok := ir.GlobalInts(s); ok {
			if p.words[s.Res[0]] != nil {
				return // printed as the variadic call's arguments, as OArray's
			}
			ty := p.typeOf(s.Res[0])
			el := p.staticInts(s, xs)
			n := "oro" + p.tg.Printed().GoUnit + s.Name + "_" + ir.Ident(ty) // the program's, in a package of several (p.tg.Printed().GoUnit)
			// AN ARRAY, read as the slice of all of it: a slice's address and length are variables, which Go loads at each read and proves nothing of; an array's are constants, so a place shown to be below 145 is asked of a
			// table of 145 no more (switched-2026-12-31)
			p.tg.Printed().GoTableDecls[fmt.Sprintf("var %s = [%d]%s{%s}", n, len(el), strings.TrimPrefix(ty, "[]"), strings.Join(el, ", "))] = true
			p.define(s.Res[0], n+"[:]")
			return
		}
		p.define(s.Res[0], emit.ExportName(s.Name))
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.ODiv, ir.ORem, ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe,
		ir.OAnd, ir.OOr, ir.OXor, ir.ONot, ir.OShl, ir.OShr, ir.OMod:
		if p.readsDouble(s) {
			p.dop(s)
			return
		}
		// AN OPERATION WITH ITS IDENTITY ELEMENT IS ITS OTHER OPERAND (identity)
		if other, ok := p.identity(s); ok {
			p.define(s.Res[0], p.ref(other))
			return
		}
		// A CLOSED SHIFT IN THE RING IS ITS RESIDUE, computed here: Go's constants are ℤ's, and `562949953421312 << 32` is no int (corners-2026-12-25). PlantConstantConvertedExactly.
		if s.Op == ir.OShl && s.Mode == ir.MWrap && p.constOf(s.Args[0]) != nil && !PlantConstantConvertedExactly {
			if k := p.constOf(s.Args[1]); k != nil && k.Sign() >= 0 && k.BitLen() < 8 {
				if w, signed, ok := goIntType(p, p.typeOf(s.Res[0])); ok {
					p.define(s.Res[0], p.typeOf(s.Res[0])+"("+residue(new(big.Int).Lsh(p.constOf(s.Args[0]), uint(k.Int64())), w, signed).String()+")")
					return
				}
			}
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
		args := p.refs(s.Args)
		// A CONSTANT SHIFTED BY A COUNT NOT CONSTANT takes its type from the context in Go (the spec's shift rule): written
		// where it is read, inside byte(…), 3735928559 >> k would be a byte's. It takes the shift's own type
		if (s.Op == ir.OShl || s.Op == ir.OShr) && len(args) == 2 && p.constOf(s.Args[0]) != nil && p.constOf(s.Args[1]) == nil &&
			!PlantShiftConstantUntyped {
			args[0] = p.typeOf(s.Res[0]) + "(" + args[0] + ")"
		}
		expr := "(" + emit.Fill(f, args...) + ")"
		if p.pl.Uses[p.pl.Res(s.Res[0])] == 0 {
			p.line("_ = %s", expr) // a trap kept for its effect
			return
		}
		p.define(s.Res[0], expr)
	case ir.OCall:
		if other, ok := p.identity(s); ok {
			p.define(s.Res[0], p.ref(other))
			return
		}
		if (s.Name == "u64-of" || s.Name == "int-of-u64") && len(s.Args) == 1 && len(s.Res) == 1 && p.constOf(s.Args[0]) != nil {
			p.define(s.Res[0], p.cvt(s.Args[0], p.typeOf(s.Res[0]), p.ref(s.Args[0])))
			return
		}
		if src, ok := p.convSource(s); ok || p.rowConv(s) {
			// A CHAIN OF THE ROWS' CONVERSIONS IS ITS LAST APPLIED TO ITS FIRST SOURCE: each is the residue map mod 2⁶⁴ onto a
			// system of representatives, U's or S's, and r_A ∘ r_B = r_A; where the source is in the result's row, the identity
			if !ok {
				src = s.Args[0]
			}
			// and a source that is an expression, not a variable, was written where the conversion between bound it: the chain starts at that variable, or the expression is
			// copied and the variable read by nothing, which Go refuses (guards-2026-12-13). PlantChainPastAVariable.
			if _, pend := p.pending[p.pl.Res(src)]; pend && !PlantChainPastAVariable {
				if _, pend := p.pending[p.pl.Res(s.Args[0])]; !pend {
					src = s.Args[0]
				}
			}
			e := p.typeOf(s.Res[0]) + "(" + p.ref(src) + ")"
			if p.typeOf(src) == p.typeOf(s.Res[0]) {
				e = p.ref(src)
			}
			// AND A CONVERSION IS THE SAME 64 BITS READ AGAIN, written at each read and never bound, so a chain that skips it
			// leaves no variable unread; only where its source is a variable or a constant, so no expression is copied
			if _, pend := p.pending[p.pl.Res(src)]; !pend && !PlantConversionsChained {
				p.pending[p.pl.Res(s.Res[0])] = e
				return
			}
			p.define(s.Res[0], e)
			return
		}
		p.call(s)
	case ir.OIndex:
		p.define(s.Res[0], p.outOf(s.Args[0], s.Res[0], p.place(s)))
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
			return // printed as the variadic call's arguments (plan.Words)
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
		p.line("%s = %s", p.place(s), p.into(s.Args[0], s.Args[2], p.ref(s.Args[2])))
	case ir.OInsert:
		if s.Removes() {
			p.line("delete(%s, %s)", p.ref(s.Args[0]), p.ref(s.Args[1]))
			return
		}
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
		if p.method[s.Res[0]] == nil { // a method is written where its object is given
			p.fnLit(s)
		}
	case ir.ONew:
		p.newBuf(s, s.Res[0])
	case ir.ONewMap:
		p.line("%s := make(%s, %s)", p.name(s.Res[0]), p.typeOf(s.Res[0]), p.mapHint(s.Args[0]))
	case ir.OCopyMap:
		// a map value into a buffer, its copy (ADR 0216): the host's own clone
		p.imps["maps"] = true
		p.line("%s := maps.Clone(%s)", p.name(s.Res[0]), p.ref(s.Args[0]))
	case ir.OFreeze:
		p.pl.Alias[s.Res[0]] = p.pl.Res(s.Args[0])
	case ir.OTabulate:
		p.tabulate(s)
	case ir.ORestrict:
		// Go's slice expression is the restriction (L13): the same array, a
		// shorter view, which is what lets the host's prover share one bound.
		p.define(s.Res[0], fmt.Sprintf("%s[:%s]", p.ref(s.Args[0]), p.ref(s.Args[1])))
	case ir.OAssume:
		// An assumption: its caller guarantees it (ADR 0028). Nothing to run.
	case ir.OThe, ir.ORequire:
		p.fail("(%s …) in IR_P", s.Op)
	case ir.OCellRef:
		// THE ADDRESS OF A FRESH COPY (spec/local.md §5), as hand-written Go
		// takes &age: Go moves the copy to the heap when the address escapes.
		if p.cellIn[s.Res[0]] != nil {
			p.line("%s = %s", at(p.ref(s.Res[0])), p.ref(s.Args[0]))
			return
		}
		c := p.name(s.Res[0]) + "c" // declared at the function's top (function)
		p.line("%s = %s", c, p.ref(s.Args[0]))
		p.define(s.Res[0], "&"+c)
	case ir.OCellFresh:
		// A FRESH CELL HOLDS ITS TYPE'S ZERO at each call: the copy declared at
		// the top is reset here, Go's `new(T)` without its allocation.
		if p.cellIn[s.Res[0]] != nil {
			p.line("%s = %s", at(p.ref(s.Res[0])), goZero(p.hostTy(s.Type)))
			return
		}
		c := p.name(s.Res[0]) + "c"
		p.line("%s = %s", c, goZero(p.hostTy(s.Type)))
		p.define(s.Res[0], "&"+c)
	case ir.OCellGet:
		p.define(s.Res[0], at(p.ref(s.Args[0])))
	case ir.OCellSet:
		// A WRITE THROUGH THE REFERENCE (ADR 0143): a λ during a call writing
		// the caller's cell, which Go's closure reaches through the pointer
		p.line("%s = %s", at(p.ref(s.Args[0])), p.ref(s.Args[1]))
	}
}

// elements are a table literal's elements, each in the table's storage type.
func (p *printer) elements(s *ir.Stmt) []string {
	if xs, ok := ir.GlobalInts(s); ok {
		return p.staticInts(s, xs)
	}
	elems := p.refs(s.Args)
	for j, a := range s.Args {
		if p.pl.Const[p.pl.Res(a)] == nil {
			elems[j] = p.into(s.Res[0], a, elems[j])
		}
	}
	return elems
}

// staticInts are static data's integers as Go writes them: untyped constants, but where Go's `any` is their type, whose int holds none past the signed word.
func (p *printer) staticInts(s *ir.Stmt, xs []*big.Int) []string {
	el := make([]string, len(xs))
	boxed := p.typeOf(s.Res[0]) == "[]any"
	for i, x := range xs {
		if el[i] = x.String(); boxed && !x.IsInt64() && !PlantStaticWord {
			el[i] = "uint64(" + el[i] + ")"
		}
	}
	return el
}

// PlantStaticWord writes a variadic call's constants as a static table of Go's any, each untyped, as before (TestAWordOfConstantsIsTheCallsArguments).
var PlantStaticWord bool

func (p *printer) call(s *ir.Stmt) {
	at0 := s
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
	for _, o := range p.objects[at0] { // written here, and not by the clause
		q.Externs = slices.DeleteFunc(slices.Clone(q.Externs), func(c string) bool { return c == o.made.Clause })
	}
	p.importsOf(q)
	for _, o := range p.objects[at0] {
		q.Form = p.objectAt(o, q.Form)
	}
	written := p.form(q)
	expr := emit.Fill(written, p.callRefs(s.Args)...)
	// GO'S OWN VARIADIC CALL for a list written at the call (plan.Words):
	// the elements in the spread's place, `f(x, a, b)` for `f(x, []T{a, b}...)`.
	if q.Variadic && len(s.Args) > 0 && p.words[s.Args[len(s.Args)-1]] != nil {
		lit := p.words[s.Args[len(s.Args)-1]]
		form, refs := plan.Listed(q, written, p.refs(s.Args[:len(s.Args)-1]), p.elements(lit))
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
			p.line("%s", discard(expr, len(s.Res)))
			return
		}
		p.line("%s := %s", strings.Join(recv, ", "), expr)
		for _, c := range conv {
			p.line("%s", c)
		}
	case len(s.Res) == 1 && isArrayN(q):
		// A RESULT IN Arrayₙ IS RECEIVED AND SLICED (fixedtable-research.md): the declaration states its set, `ensure len(r) ==
		// n`, and the host fixes its type, Go's `[n]E` (sha512.Sum512) or a slice of length n. d = `v[:]` converts either to the
		// table, the slicing of an array and the identity on a slice, as `int(vh)` converts an integer component (hosttype);
		// received first since Go slices only an addressable array and a call's result is none.
		if p.pl.Uses[p.pl.Res(s.Res[0])] == 0 {
			p.line("_ = %s", expr)
			return
		}
		h := p.name(s.Res[0]) + "h"
		p.line("%s := %s", h, expr)
		p.define(s.Res[0], h+"[:]")
	default:
		// AN UNUSED RESULT IS THE CALL ALONE, as written: stripping the wrapper
		// below kept `int(` of a scalar one and lost its `)` (ADR 0070's write-
		// borrows were the first unused integer results to reach here).
		if p.pl.Uses[p.pl.Res(s.Res[0])] == 0 {
			p.line("%s", discard(expr, 1))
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

// isArrayN is a declaration whose single result it states in Arrayₙ, the tables of one constant length.
func isArrayN(q emit.Prim) bool {
	_, ok := q.ResultLength()
	return ok && q.Kind != "stmt"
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
		if p.pl.Uses[p.pl.Res(v)] == 0 || p.pl.Res(v) != v {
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

// mostHint is the entries a map is made for where its capacity is a constant above it.
const mostHint = 256

// mapHint is the size Go's map is made for. A CAPACITY IS A CLAIM ON len, AND A CLAIM CHOOSES NO SIZE (ADR 0215): map(2^20) of the
// 300 hours of a log made a million entries' room, 12 ms, twice. What is known of the contents is that they are no more. Room for c entries costs what c
// entries do, so one computed while the program runs costs no more than what it was computed of, `map(len(a))`; a constant is paid for by nothing, and
// the host grows past a small one itself, at most 2 to 4 times the cost of a map that fills (byhour-2026-12-20). PlantMapHintIsItsClaim.
func (p *printer) mapHint(c ir.V) string {
	if k := p.pl.IntConst(c); k != nil && k.Cmp(big.NewInt(mostHint)) > 0 && !PlantMapHintIsItsClaim {
		return strconv.Itoa(mostHint)
	}
	return p.ref(c)
}

// PlantMapHintIsItsClaim makes Go's map for its whole capacity, as before (TestAMapIsMadeForAFew).
var PlantMapHintIsItsClaim bool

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

// PlantNilUntyped begins a loop's variable at `v := nil`, as before (TestALoopsVariableBeginsAtNil).
var PlantNilUntyped bool

// loop prints the Elgot iterate as `for`, deciding soleExit and PostVars.
func (p *printer) loop(s *ir.Stmt) {
	body := s.Sub[0]
	lp := &loopCtx{op: s, post: map[int]bool{}}
	for j, q := range body.Params {
		if p.pl.Res(q) != q { // one variable with what it starts as (plan's grown)
			continue
		}
		init := p.ref(s.Args[j])
		// U's literal past int64 is written with its type already (ADR 0252)
		typed := strings.HasPrefix(init, "uint64(") && p.typeOf(q) == "uint64"
		// a variable of a type above what it starts with, `r` an io.Reader that starts a *strings.Reader (types.md §3.2)
		above := p.f.Types[q] != p.f.Types[s.Args[j]] && p.tg.Subsumes(p.f.Types[s.Args[j]], p.f.Types[q]) && p.typeOf(q) != p.typeOf(s.Args[j])
		if p.f.Types[q] != "" && !typed && (above || init == "nil" && !PlantNilUntyped || p.pl.Const[p.pl.Res(s.Args[j])] != nil || strings.HasPrefix(p.typeOf(q), "int")) {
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
		if p.pl.Res(rv) != rv {
			continue
		}
		if k := d.Coalesced[j]; k >= 0 {
			p.pl.Alias[rv] = body.Params[k]
			continue
		}
		if p.pl.Uses[p.pl.Res(rv)] > 0 {
			lp.result[j] = p.name(rv)
			p.line("var %s %s", lp.result[j], p.typeOf(rv))
		}
	}
	// PostVars: the stepped parameters, in the post clause.
	var postL, postR []string
	for j, q := range body.Params {
		if step, ok := d.Post[j]; ok {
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
		p.line("%s := make(%s, %d)", sp, p.typeOf(q), size)
	}
	p.rows(s, lp.post, func(j int) bool { return d.Post[j] != nil && d.Post[j].Kind == core.KInt && d.Post[j].Int == 1 })
	at := p.b.Len()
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
	p.labelled(lp, at)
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
	return "(" + emit.Fill(f, args...) + ")"
}

// place is where a read or a store of an element is: in its row, where the loop has one (rowread.go).
func (p *printer) place(s *ir.Stmt) string {
	if row := p.along[s]; row != "" {
		return row
	}
	return p.ref(s.Args[0]) + "[" + p.ref(s.Args[1]) + "]"
}

func (p *printer) Index(s *ir.Stmt, t, i string) string {
	if row := p.along[s]; row != "" {
		return p.outOf(s.Args[0], s.Res[0], row)
	}
	return p.outOf(s.Args[0], s.Res[0], t+"["+i+"]")
}

func (p *printer) Len(v ir.V, t string) string {
	return "len(" + t + ")"
}

// PlantArrayInAnArm writes a call answering `[n]E` inside `&&` as it is, an array where a slice is wanted, so the program does not build (TestAFixedTableInAnArm).
var PlantArrayInAnArm bool

func (p *printer) Call(s *ir.Stmt, args []string) string {
	q := p.tg.Prims.At(s.Name)
	if isArrayN(q) && !PlantArrayInAnArm {
		return "" // received and sliced, in a statement: Go slices no call's result (call)
	}
	p.importsOf(q)
	e := "(" + emit.Fill(p.form(q), args...) + ")"
	if scalarRange(q.Result) {
		e = p.tg.HostType("int") + e
	}
	return e
}

func (p *printer) Or(a, b string) string  { return "(" + a + " || " + b + ")" }
func (p *printer) And(a, b string) string { return "(" + a + " && " + b + ")" }

// Folded says v is a closed value the printer writes as its literal (fold): to an expression tree it is a constant (plan.Folder).
func (p *printer) Folded(v ir.V) bool {
	_, ok := p.folded[p.pl.Res(v)]
	return ok && !PlantFoldedArmExpanded
}

// PlantFoldedArmExpanded spells a folded value in an arm's expression from its definition, where its parts are Go constants that overflow: 2^64 − 1 of a word's digits was `uint64(… + 9223372036854775808)`, which Go
// refuses (TestAConstantOfTwoWordsAnswers). The rule was deleted as dead on 2026-12-19, for the corpus has only parentheses of it, and the night's run put it back (yield-2026-12-20).
var PlantFoldedArmExpanded bool

func (p *printer) Not(c string) string { return "(!" + c + ")" }

// Cond: Go has no conditional expression.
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

// fnLit prints a λ the host applies during a call (ADR 0143) as Go's own
// closure, bound to its value: `v10 := func(v11h int32) bool { … }`. Its
// parameters take the host's types, the claim's sets' representations (the
// target's `repr`, narrowest first, as a table's element is), each converted
// to ours on entry; its result is converted back at each return. Its free
// values are the enclosing function's variables, which Go's closure reads in
// place; Go keeps a closure the callee does not let escape on the stack.
func (p *printer) fnLit(s *ir.Stmt) {
	p.function_(s, nil, func(params, result string) string {
		return fmt.Sprintf("%s := func(%s) %s {", p.name(s.Res[0]), params, result)
	})
}

// function_ prints it under the head given its parameters and its result.
// given are the host's number types of its parameters where its set's is another ("" where not): a method's are its interface's.
func (p *printer) function_(s *ir.Stmt, given []string, head func(params, result string) string) {
	body := s.Sub[0]
	d, _, ok := p.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix))
	if !ok || len(d.Params) != len(body.Params) {
		p.fail("%s is no callback type of %d parameter(s)", s.Type, len(body.Params))
		return
	}
	lent := plan.Lent(s)
	ps := body.Params
	if lent > 0 {
		// the lent buffers: the caller's slices, closed over (plan.Alias)
		ps = ps[:len(ps)-lent]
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
		if j < len(given) && given[j] != "" {
			h, narrow = given[j], true
		}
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
	var each []string // several values, each converted to its host type at a return
	if ts := emit.AnswerSets(d.Result); len(ts) > 1 {
		rs := make([]string, len(ts))
		each = make([]string, len(ts))
		for i, t := range ts {
			h, narrow := host(t)
			if rs[i] = h; narrow {
				each[i] = h
			}
		}
		rt = "(" + strings.Join(rs, ", ") + ")"
	}
	// A λ THAT ANSWERS NOTHING, () its result, is a Go func with no result, whose exits return nothing: lent or not. Only a lent
	// one's had been, and flag.VisitAll's λ printed `func(…) /*prod()?*/ { …; return 0 }` (programnames-2026-12-21).
	// PlantUnitCallbackValued.
	unit := d.Result == core.UnitType && (lent > 0 || !PlantUnitCallbackValued)
	if unit {
		rt = "" // a callback whose host ignores its value
	}
	// WHAT A KEPT λ CAPTURES IS THE VALUE AT THE CALL, and Go's captures the variable: a loop's moves on with the loop, and an expression
	// not yet written would be computed when the host calls (ADR 0193). Each is held first.
	was := p.rename
	if ir.KeptFns(p.tg, p.f)[s.Res[0]] && !PlantKeptCapturesVariable {
		loops := map[ir.V]bool{}
		for _, v := range plan.LoopVarsIn(p.f, p.pl, body) {
			loops[v] = true
		}
		held := map[ir.V]string{}
		for v, n := range p.rename {
			held[v] = n
		}
		for _, v := range plan.Captured(p.pl, body) {
			if _, late := p.pending[v]; !late && !loops[v] {
				continue
			}
			k := fmt.Sprintf("k%d_%d", s.Res[0], v)
			p.line("%s := %s", k, p.ref(v))
			held[v] = k
		}
		p.rename = held
	}
	defer func() { p.rename = was }()
	p.line("%s", head(strings.Join(params, ", "), rt))
	p.ind++
	for _, c := range convs {
		p.line("%s", c)
	}
	if p.ownsCopies(s) {
		p.copies(body)
	}
	saved, savedTo, savedLent, savedUnit, savedEach, savedAnswers := p.retConv, p.yieldTo, p.lentRet, p.unitRet, p.retEach, p.answers
	p.retConv, p.yieldTo, p.lentRet, p.unitRet, p.retEach, p.answers = "", nil, lent, unit && lent == 0, each, rt != ""
	if narrow {
		p.retConv = rt
	}
	p.region(body, nil, true)
	p.retConv, p.yieldTo, p.lentRet, p.unitRet, p.retEach, p.answers = saved, savedTo, savedLent, savedUnit, savedEach, savedAnswers
	p.ind--
	p.line("}")
}

// discard is an unused value of n results kept for its effect, as a statement. Go's ExpressionStmt is a call or a receive
// (the spec's "Expression statements"), parenthesized or not, and not of a built-in that may not stand there (len, cap,
// append …): those are the expression alone; any other expression is assigned to the blank identifier, `_ = e`, one blank
// a result. An unread `os.Args()` printed `os.Args`, which Go refuses (targetforms-2026-12-11). PlantDiscardBare prints
// every one alone, as before.
func discard(expr string, n int) string {
	if PlantDiscardBare || statementExpr(expr) {
		return expr
	}
	return strings.TrimSuffix(strings.Repeat("_, ", max(n, 1)), ", ") + " = " + expr
}

// PlantUnitCallbackValued prints a λ that answers () and is lent nothing with the unit's type and value, as before
// (TestGosCallbacksThatAnswerNothing).
var PlantUnitCallbackValued bool

// PlantDiscardBare prints an unused value alone whatever it is (TestAnUnusedHostValueIsAStatement).
var PlantDiscardBare bool

func statementExpr(expr string) bool {
	e, err := parser.ParseExpr(expr)
	if err != nil {
		return true // not Go's to judge here: kept as written
	}
	for {
		pe, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = pe.X
	}
	switch x := e.(type) {
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok && notStatementBuiltin[id.Name] {
			return false
		}
		return true
	case *ast.UnaryExpr:
		return x.Op == token.ARROW
	}
	return false
}

// notStatementBuiltin are the built-ins Go does not permit in statement context (the spec's "Expression statements").
var notStatementBuiltin = map[string]bool{"append": true, "cap": true, "complex": true, "imag": true, "len": true,
	"make": true, "max": true, "min": true, "new": true, "real": true}

// PlantKeptCapturesVariable lets a kept λ capture a loop's variable, whose value has moved on when the host calls it (TestAFunctionGoKeeps).
var PlantKeptCapturesVariable bool
