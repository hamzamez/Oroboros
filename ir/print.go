package ir

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	unicodenorm "golang.org/x/text/unicode/norm"

	"github.com/hamzamez/oroboros/core"
)

// THE CANONICAL PRINTING (spec §10.1). One program has one text:
//   - values are renumbered in DEFINITION ORDER, the order a reader meets their
//     definitions, so the text does not depend on how lowering allocated ids;
//   - one statement per line, regions indented two spaces per level;
//   - globals and functions sorted by name.
// print ∘ read ∘ print = print is pinned by the round-trip test.

// Print is the canonical text of a program.
func Print(p *Program) string {
	var b strings.Builder
	fmt.Fprintf(&b, "(ir %d\n  (target %s)\n  (stage %s)\n  (ops%s)", Version, p.Target, p.Stage, lead(p.Ops()))
	gs := append([]Global(nil), p.Globals...)
	sort.Slice(gs, func(i, j int) bool { return gs[i].Name < gs[j].Name })
	for _, g := range gs {
		fmt.Fprintf(&b, "\n  (global %s %s %s)", g.Name, TypeText(g.Type), litText(g.Lit))
	}
	fs := append([]*Func(nil), p.Funcs...)
	sort.Slice(fs, func(i, j int) bool { return fs[i].Name < fs[j].Name })
	for _, f := range fs {
		b.WriteString("\n")
		b.WriteString(indentLines(funcLines(f, p.Stage), "  "))
	}
	b.WriteString(")\n")
	return b.String()
}

type printer struct {
	f   *Func
	num []int // canonical number of each value, -1 until met
	n   int
}

// number assigns canonical numbers in definition order.
func (pr *printer) number() {
	pr.num = make([]int, pr.f.NV())
	for i := range pr.num {
		pr.num[i] = -1
	}
	def := func(v V) {
		if v >= 0 && int(v) < len(pr.num) && pr.num[v] < 0 {
			pr.num[v] = pr.n
			pr.n++
		}
	}
	var region func(r *Region)
	region = func(r *Region) {
		for _, v := range r.Params {
			def(v)
		}
		for _, pi := range r.Pis {
			def(pi.V)
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def(v)
			}
			for _, s := range r.Stmts[i].Sub {
				region(s)
			}
		}
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	for _, v := range pr.f.Params {
		def(v)
	}
	region(pr.f.Body)
}

func (pr *printer) v(x V) string {
	if x < 0 || int(x) >= len(pr.num) || pr.num[x] < 0 {
		return fmt.Sprintf("%%?%d", x) // an undefined value: the verifier names it (W1, W2)
	}
	return "%" + strconv.Itoa(pr.num[x])
}

func (pr *printer) vs(xs []V) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = pr.v(x)
	}
	return strings.Join(s, " ")
}

func (pr *printer) param(x V) string {
	ty := ""
	if x >= 0 && int(x) < len(pr.f.Types) {
		ty = pr.f.Types[x]
	}
	return "(" + pr.v(x) + " " + TypeText(ty) + ")"
}

// PlantRowsUnprinted leaves a table's columns' sets out of a function's text, as before: its proof was stored under what does not say them, and taken for the same function of wider ones (TestAProofRestsOnItsColumnsSets).
var PlantRowsUnprinted bool

func funcLines(f *Func, stage Stage) []string {
	pr := &printer{f: f}
	pr.number()
	params := make([]string, len(f.Params))
	for i, p := range f.Params {
		params[i] = pr.param(p)
	}
	results := make([]string, len(f.Results))
	for i, r := range f.Results {
		results[i] = TypeText(r)
	}
	head := fmt.Sprintf("(func %s (params%s) (results%s)", primText(f.Name), lead(params), lead(results))
	if f.Callback != "" {
		head += " (callback " + quote(f.Callback) + ")"
	}
	if f.final && !PlantFinalUnprinted { // IR_P already, its facts its caller's (Outline): not finalized again where it is read
		head += " (final)"
	}
	if f.Internal {
		head += " (internal)"
	}
	if f.pure && !PlantPureUnprinted {
		head += " (pure)"
	}
	if said := f.saidLengths(); len(said) > 0 {
		var vs []V
		for v := range said {
			if int(v) < len(pr.num) && pr.num[v] >= 0 {
				vs = append(vs, v)
			}
		}
		sort.Slice(vs, func(i, j int) bool { return pr.num[vs[i]] < pr.num[vs[j]] }) // by the numbers the text has, which are the reader's
		if len(vs) > 0 {
			head += " (long"
			for _, v := range vs {
				if f.Long[v][1] == NoMost {
					head += fmt.Sprintf(" (%s %d)", pr.v(v), f.Long[v][0])
					continue
				}
				head += fmt.Sprintf(" (%s %d %d)", pr.v(v), f.Long[v][0], f.Long[v][1])
			}
			head += ")"
		}
	}
	// THE SETS OF A TABLE'S COLUMNS, `(rows (%0 τ τ))`, in IR_A: its type has them as one, a proof is of each, and what a proof rests on is in the text it is stored under (verdict.go) and is run from (eval's gate).
	if stage == StageA && !PlantRowsUnprinted {
		rows := ""
		for _, v := range f.Params {
			if sets := f.rows[v]; len(sets) > 0 {
				said := make([]string, len(sets))
				for i, s := range sets {
					said[i] = TypeText(s)
				}
				rows += " (" + pr.v(v) + lead(said) + ")"
			}
		}
		if rows != "" {
			head += " (rows" + rows + ")"
		}
	}
	return wrap(head, pr.region(f.Body))
}

// lead joins with a leading space, so an empty list prints as `(params)`.
func lead(xs []string) string {
	if len(xs) == 0 {
		return ""
	}
	return " " + strings.Join(xs, " ")
}

// wrap puts a head line over indented body lines and closes the form on the
// last line.
func wrap(head string, body []string) []string {
	out := []string{head}
	for _, l := range body {
		out = append(out, "  "+l)
	}
	out[len(out)-1] += ")"
	return out
}

func indentLines(ls []string, in string) string {
	return in + strings.Join(ls, "\n"+in)
}

func (pr *printer) region(r *Region) []string {
	var body []string
	if len(r.Params) > 0 {
		ps := make([]string, len(r.Params))
		for i, p := range r.Params {
			ps[i] = pr.param(p)
		}
		body = append(body, "(params "+strings.Join(ps, " ")+")")
	}
	for _, pi := range r.Pis {
		of := pr.v(pi.Of)
		if pi.Len {
			of = "(len " + of + ")"
		}
		body = append(body, fmt.Sprintf("(pi %s %s (%s %s %s))", pr.v(pi.V), TypeText(pr.f.Types[pi.V]), of, pi.Rel, pr.v(pi.Other)))
	}
	for i := range r.Stmts {
		body = append(body, pr.stmt(&r.Stmts[i])...)
	}
	switch r.T {
	case TBranch:
		body = append(body, wrap("(branch "+pr.v(r.Cond), append(pr.region(r.Then), pr.region(r.Else)...))...)
	default:
		body = append(body, "("+r.T.String()+lead([]string{pr.vs(r.Args)})+")")
		if len(r.Args) == 0 {
			body[len(body)-1] = "(" + r.T.String() + ")"
		}
	}
	return wrap("(region", body)
}

func (pr *printer) stmt(s *Stmt) []string {
	op := pr.op(s)
	if len(s.Res) == 0 {
		if len(op) == 1 {
			return []string{"(do " + op[0] + ")"}
		}
		return wrap("(do", op)
	}
	rs := make([]string, len(s.Res))
	for i, v := range s.Res {
		rs[i] = pr.param(v)
	}
	head := "(val " + strings.Join(rs, " ")
	if len(op) == 1 {
		return []string{head + " " + op[0] + ")"}
	}
	return wrap(head, op)
}

// op is an operation's text: one line, or several when it owns regions.
func (pr *printer) op(s *Stmt) []string {
	name := s.Op.String()
	switch s.Op {
	case OConst:
		// a constant of ℤ past int64 is its decimal (ADR 0157): the text's
		// literal, which the reader reads back as the integer
		if s.Lit != nil && s.Lit.Kind == core.KApp {
			if c, ok := ConstValue(s.Lit); ok {
				return []string{"(const " + c.String() + ")"}
			}
		}
		return []string{"(const " + litText(s.Lit) + ")"}
	case OGlobal:
		if s.Lit != nil { // a table of constants, its literal with it (GlobalInts)
			return []string{"(global " + s.Name + " " + litText(s.Lit) + ")"}
		}
		return []string{"(global " + s.Name + ")"}
	case OCall:
		return []string{"(call " + primText(s.Name) + lead([]string{pr.vs(s.Args)}) + ")"}
	case OAdd, OSub, OMul, ONeg, ODiv, ORem, OAnd, OOr, OXor, ONot, OShl, OShr, OMod, OPow:
		m := ""
		if s.Mode == MExact || s.Mode == MTrap || s.Mode == MWrap || s.Mode == MWrapPair || s.Mode == MDouble {
			m = " " + s.Mode.String()
		}
		// THE REALIZATION THE IR CHOSE, where it is not the target's first
		// (ADR 0088, 0225), is the printer's input like the mode:
		// `(and exact via js.and-u32 %1 %2)`.
		if s.Via != "" {
			m += " via " + primText(s.Via)
		}
		if s.Digit {
			m += " digit"
		}
		return []string{"(" + name + m + " " + pr.vs(s.Args) + ")"}
	case OMap:
		rows := make([]string, 0, len(s.Args)/2)
		for j := 0; j+1 < len(s.Args); j += 2 {
			rows = append(rows, "("+pr.v(s.Args[j])+" "+pr.v(s.Args[j+1])+")")
		}
		return []string{"(map" + lead(rows) + ")"}
	case OThe:
		return []string{"(the " + TypeText(s.Type) + " " + pr.vs(s.Args) + ")"}
	case ORequire:
		// a claim, its formula and what it says (claimtext.go), and a require's name, a block's mark (outline.go)
		head := "(require"
		if s.Name != "" {
			head += " name " + quote(s.Name)
		}
		if s.Claim != nil && !PlantClaimUnprinted {
			head += " " + claimText(s.Claim)
		}
		if head != "(require" {
			return []string{strings.TrimSuffix(head+" "+pr.vs(s.Args), " ") + ")"}
		}
	case ORound:
		// A ROUNDING r_S,m (ADR 0086) between lowering and SelectNumbers, IR_A's: its set, its mode and the scope's mark are
		// its meaning, so the text carries them, `(round τ "m" [scoped] %a…)`; they had been dropped, read back as a
		// rounding onto nothing (viagen-2026-12-06), since IR_A was a stage only memory held
		if !PlantRoundUnprinted {
			sc := ""
			if s.Scoped {
				sc = " scoped"
			}
			return []string{"(round " + TypeText(s.Type) + " " + quote(s.Name) + sc + " " + pr.vs(s.Args) + ")"}
		}
	case OCellFresh:
		return []string{"(cell-fresh " + TypeText(s.Type) + ")"}
	case OCellRef:
		if s.Type != "" {
			return []string{"(cell-ref " + TypeText(s.Type) + " " + pr.vs(s.Args) + ")"}
		}
	case OCellGet:
		if s.Lit != nil {
			return []string{"(cell-get " + pr.vs(s.Args) + " " + litText(s.Lit) + ")"}
		}
	case OIf:
		return wrap("(if "+pr.vs(s.Args), append(pr.region(s.Sub[0]), pr.region(s.Sub[1])...))
	case OLoop:
		if s.Halts { // PROVEN TO END, which a printer reads where a λ has the loop (effect.go): what is not said is not known
			return wrap("(loop ends (init"+lead([]string{pr.vs(s.Args)})+")", pr.region(s.Sub[0]))
		}
		return wrap("(loop (init"+lead([]string{pr.vs(s.Args)})+")", pr.region(s.Sub[0]))
	case OTabulate:
		return wrap("("+name+pr.store(s)+" "+pr.vs(s.Args), pr.region(s.Sub[0]))
	case OFn:
		// a λ during a call, (fn τ REGION): its callback type, then its body;
		// a lending variant's, (fn τ %b… REGION), the buffers it is lent first
		head := "(fn " + TypeText(s.Type)
		if len(s.Args) > 0 {
			head += " " + pr.vs(s.Args)
		}
		return wrap(head, pr.region(s.Sub[0]))
	}
	// A TABLE'S STORAGE (ADR 0092) is in the text wherever the reader reads it: an array literal's and a new buffer's, as a
	// build's and a tabulation's above. A new buffer's had been dropped, which no program on the reducer's path met (the
	// evaluator's tables are new buffers, step 5(e2)).
	if (s.Op == OArray || s.Op == ONew && !PlantNewStoreUnprinted) && len(s.Store) > 0 {
		return []string{"(" + name + pr.store(s) + " " + pr.vs(s.Args) + ")"}
	}
	if len(s.Args) == 0 {
		return []string{"(" + name + ")"}
	}
	// A COMPARISON'S REALIZATION, where the IR chose a later one (a sort's,
	// llvm.md §3b), is the printer's input as an operation's is (ADR 0038).
	if s.Op.IsCmp() && s.Via != "" {
		return []string{"(" + name + " via " + primText(s.Via) + " " + pr.vs(s.Args) + ")"}
	}
	return []string{"(" + name + " " + pr.vs(s.Args) + ")"}
}

// store is a table statement's storage, ` store %p`, or nothing (ADR 0092).
func (pr *printer) store(s *Stmt) string {
	if len(s.Store) == 0 {
		return ""
	}
	return " store " + pr.vs(s.Store)
}

// primText is a primitive's name as the reader reads it: the name, or a string
// when the name is one no program can write. The loader makes such names, the
// raw call behind a fallible declaration (`#raw:go/os:Open`) and a niche's test,
// precisely so that a program cannot reach them (emit/retract.go).
func primText(n string) string {
	if strings.ContainsRune(n, '#') || core.IsHostSlot(n) || core.IsTableSlot(n) {
		return quote(n)
	}
	return n
}

// litText is a literal as the language's reader reads it.
func litText(t *core.Term) string {
	switch t.Kind {
	case core.KInt:
		return strconv.FormatInt(t.Int, 10)
	case core.KDec:
		f, _ := t.Dec.Float64()
		if math.IsInf(f, 0) || math.IsNaN(f) {
			return fmt.Sprintf("%v", f) // not a literal the reader has; the verifier refuses none, the round trip would
		}
		s := strconv.FormatFloat(f, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return s
	case core.KBool:
		if t.IsTrue() {
			return "true"
		}
		return "false"
	case core.KStr:
		return quote(t.Str)
	}
	return t.String()
}

// quote writes a string literal in the language's notation (string-literals.md):
// six escapes, each forced, and every other scalar as itself, but in a string that is
// not NFC. The printer is a section of the reader, read ∘ print = id, and the reader
// takes NFC text alone (core-0 §1.1), so a string that is not NFC, "e\u{301}", has
// every scalar past ASCII escaped; one that is NFC stays NFC between its quotes, which
// compose with nothing (readers-2026-12-10: a book file's proven functions did not read
// back). PlantStringUnescaped writes it as itself.
func quote(s string) string {
	escapeAll := !PlantStringUnescaped && !unicodenorm.NFC.IsNormalString(s)
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		if escapeAll && r > 0x7e {
			fmt.Fprintf(&b, `\u{%X}`, r)
			continue
		}
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f || !strconv.IsPrint(r) {
				fmt.Fprintf(&b, `\u{%X}`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Canonicalize renumbers f's values in definition order, the printer's
// numbering, so an id in a verifier's message is the id in the text. Lowering
// ends with it; a renaming changes no meaning (the semantics is invariant under
// α).
func Canonicalize(f *Func) {
	pr := &printer{f: f}
	pr.number()
	m := func(v V) V {
		if v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 {
			return V(pr.num[v])
		}
		return v
	}
	// Fresh slices: lowering may share one slice between two places (a leaf's
	// values are an operation's results), and mapping it in place would rename
	// those values twice.
	ms := func(vs []V) []V {
		if vs == nil {
			return nil
		}
		out := make([]V, len(vs))
		for i, v := range vs {
			out[i] = m(v)
		}
		return out
	}
	types := make([]string, pr.n)
	for v, n := range pr.num {
		if n >= 0 {
			types[n] = f.Types[v]
		}
	}
	f.Params = ms(f.Params)
	f.never = ms(slices.DeleteFunc(slices.Clone(f.never), func(v V) bool { return int(v) >= len(pr.num) || pr.num[v] < 0 }))
	f.Walk(func(r *Region) {
		r.Params = ms(r.Params)
		for i := range r.Pis {
			pi := &r.Pis[i]
			pi.V, pi.Of, pi.Other = m(pi.V), m(pi.Of), m(pi.Other)
		}
		for i := range r.Stmts {
			r.Stmts[i].Args = ms(r.Stmts[i].Args)
			r.Stmts[i].Res = ms(r.Stmts[i].Res)
			r.Stmts[i].Store = ms(r.Stmts[i].Store)
			r.Stmts[i].heads = r.Stmts[i].heads.renamed(func(v V) (V, bool) { return m(v), v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 })
		}
		r.Args = ms(r.Args)
		if r.T == TBranch {
			r.Cond = m(r.Cond)
		}
	})
	for _, ms := range []map[*core.Term][]V{f.marks, f.elemMarks} {
		for t, vs := range ms {
			out := make([]V, len(vs))
			for i, v := range vs {
				out[i] = -1
				if v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 {
					out[i] = V(pr.num[v])
				}
			}
			ms[t] = out
		}
	}
	f.copies = f.copies.renumbered(func(v V) (V, bool) { return m(v), v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 })
	if f.keyStride != nil {
		ks := map[V]int{}
		for v, n := range f.keyStride {
			if v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 {
				ks[V(pr.num[v])] = n
			}
		}
		f.keyStride = ks
	}
	if f.fusedMasks != nil {
		fm := map[V]bool{}
		for v := range f.fusedMasks {
			if v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 {
				fm[V(pr.num[v])] = true
			}
		}
		f.fusedMasks = fm
	}
	if f.Long != nil {
		long := map[V][2]int64{}
		for v, l := range f.Long {
			if v >= 0 && int(v) < len(pr.num) && pr.num[v] >= 0 {
				long[V(pr.num[v])] = l
			}
		}
		f.Long = long
	}
	if f.origin != nil {
		origin := make([]V, pr.n)
		for v, n := range pr.num {
			if n >= 0 {
				origin[n] = -1
				if v < len(f.origin) {
					origin[n] = f.origin[v]
				}
			}
		}
		f.origin = origin
	}
	f.Types = types
	// THE FACTS ARE RENUMBERED WITH THE VALUES: the printer reads them where they are kept (a flag only where the IR proved it), and
	// a fact left at its old number would speak of another value, dropping a flag it proves or claiming one it does not
	if f.facts != nil && !PlantFactsUnrenumbered {
		facts := make([]fact, pr.n)
		for i := range facts {
			facts[i] = topFact
		}
		for v, n := range pr.num {
			if n >= 0 && v < len(f.facts) {
				facts[n] = f.facts[v]
			}
		}
		f.facts = facts
	}
}

// PlantFactsUnrenumbered leaves the facts at the old numbers, as before (TestTheFileIsItsTextsPrint: a callee's flags then are another
// value's).
var PlantFactsUnrenumbered bool

// PlantNewStoreUnprinted drops a new buffer's storage from the text, as before: TestATablesStorageIsInTheText must see it.
var PlantNewStoreUnprinted bool

// PlantPureUnprinted prints no `(pure)` (TestAProgramOfProcessesHasItsBodies).
var PlantPureUnprinted bool

// PlantFinalUnprinted prints no `(final)`, as before: a function outlined with its caller's facts is finalized again where its
// text is read, and refused without them (TestTheFileIsItsTextsPrint, words.oro).
var PlantFinalUnprinted bool

// PlantRoundUnprinted prints a rounding as its operands alone, as the text had: a staged rounding read back onto no set
// (TestARoundingIsReadBackWhole).
var PlantRoundUnprinted bool

// PlantStringUnescaped writes a string that is not NFC as itself (quote).
var PlantStringUnescaped bool
