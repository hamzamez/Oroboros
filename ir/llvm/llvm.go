// Package llvm prints IR_P as LLVM IR (ADR 0080, docs/spec/llvm.md): h_L, a map
// from the IR's text to a module clang compiles. It is the native targets'
// printer.
//
// THE PRINTER STATES THE IR'S PROOFS, AND ONLY THEM (llvm.md §1). LLVM adds no
// check: an instruction with a flag (`nsw`, `nuw`, `inbounds`) is poison outside
// the domain the flag asserts, so each flag is written only where the IR proved
// the operands inside it. The decision's modes and IR_P's types are those
// proofs: an `exact` operation is proven inside the word, a π's type holds on its
// arm (W6, pijustified-2026-11-02), an index is proven in bounds.
//
// A VALUE IS A REGISTER, A JOIN IS A SLOT (llvm.md §7). An operation's result is
// the SSA register %vN, N its IR number; a region's parameters and the results
// of an `if`, `loop`, `build` or `tabulate` are `alloca`s, stored where control
// passes to them and loaded where it arrives. clang's mem2reg makes them φs, the
// front end's idiom: SSA construction is LLVM's (Cytron et al. 1991), and the
// structured regions give it a reducible graph.
package llvm

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// NoFlags prints no flag at all (`-llvm-noflags`), for diagnosing a proof: a
// program whose answer changes with it has a flag its proof does not support.
var NoFlags bool

// plantNuwFault writes `nuw` on every proven add and sub, whatever their
// operands: the fault TestAFlagWithoutItsProofIsCaught plants.
var plantNuwFault bool

// PlantNuwByDoubles compares a subtraction's ends as doubles, as before (TestAFlagIsOfTheEndsThemselves).
var PlantNuwByDoubles bool

// PlantWideLiteralSigned spells U's literal past 2⁶³ as its 64 bits read signed, wrong where it flows into i128
// (cmd/build's TestTheExamplesAnswerAlike).
var PlantWideLiteralSigned bool

// FromFunc prints a lowered and DECIDED function: the step to IR_P, the
// verifier, and the printer.
func FromFunc(tg *emit.Target, f *ir.Func) (string, error) {
	if err := ir.ToP(tg, f); err != nil {
		return "", err
	}
	return Func(tg, f)
}

// Func prints one IR_P function as an LLVM `define`. The module lines its
// templates name go to emit.LLVMImports, which File writes.
func Func(tg *emit.Target, f *ir.Func) (string, error) {
	f = ir.SplitRules(f)
	p := &printer{tg: tg, f: f, pl: plan.New(tg, f), slots: map[ir.V]string{}, names: map[ir.V]string{}, dbl: ir.Doubles(f), wideNow: map[ir.V]bool{}, own: ir.OwnReferences(f)}
	p.adders()
	p.answers()
	out := p.function()
	if p.err != nil {
		return "", fmt.Errorf("%s: %w", f.Name, p.err)
	}
	if len(tg.WindowCalls) > 0 {
		f.Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if r.Stmts[i].Op != ir.OCall {
					continue
				}
				n := r.Stmts[i].Name
				if d, ok := emit.DeclaredName(n); ok {
					n = d
				}
				if slices.Contains(tg.WindowCalls, n) || slices.Contains(tg.ConsoleCalls, n) {
					tg.Printed().LLVMCalls[n] = true
				}
			}
		})
	}
	// A CALLBACK'S WRAPPER (ADR 0133, llvm.md §6c): the function the host
	// calls, at the claim's convention and C's types, printed with the
	// function it calls from the claim the text names
	if f.Callback != "" {
		info, err := ir.CallbackSignature(tg, f.Callback)
		if err != nil {
			return "", fmt.Errorf("%s: %w", f.Name, err)
		}
		w, err := CallbackWrapper(tg, out, f.Name, info)
		if err != nil {
			return "", err
		}
		out += "\n" + w
	}
	return out, nil
}

// PlantConsoleAlways leaves every program the console the build script gives it, as before (TestAWindowsProgramOpensNoConsole).
var PlantConsoleAlways bool

// declaredOnce leaves one declaration of a host's function that the target declares twice, at an address here and at a word there, or with its answer and without: `SendMessageA` with a text and with a number. LLVM takes one of a name, and a call is at the types it is written
// with (clang writes such calls of a C function without a prototype). They are one function to the machine where each place is of one size, and two that are not are left as they are, for LLVM to refuse. What is kept says nothing more of a place than its type, so nothing is
// known of one call by another's.
func declaredOnce(tg *emit.Target, lines []string) []string {
	if PlantDeclaredTwice {
		return lines
	}
	word := "i64"
	if strings.HasPrefix(tg.Triple, "i686") {
		word = "i32"
	}
	type sig struct {
		ret  string
		args string
		at   int
	}
	place := func(ty string) string {
		if ty == "ptr" {
			return word
		}
		return ty
	}
	first := map[string]sig{}
	out := lines[:0:0]
	for _, l := range lines {
		head, rest, ok := strings.Cut(l, "(")
		at := strings.LastIndex(head, "@")
		if !ok || !strings.HasPrefix(l, "declare ") || at < 0 || !strings.HasSuffix(rest, ")") || strings.Contains(rest, "(") {
			out = append(out, l)
			continue
		}
		before := strings.Fields(head[:at])
		x := sig{ret: place(before[len(before)-1]), at: len(out)}
		var args []string
		for _, ty := range strings.Split(strings.TrimSuffix(rest, ")"), ", ") {
			args = append(args, place(ty))
		}
		x.args = strings.Join(before[:len(before)-1], " ") + "(" + strings.Join(args, ", ")
		name := head[at:]
		was, two := first[name]
		switch {
		case !two:
			first[name] = x
		case was.args == x.args && (was.ret == x.ret || x.ret == "void"):
			continue
		case was.args == x.args && was.ret == "void":
			out[was.at], x.at = l, was.at
			first[name] = x
			continue
		}
		out = append(out, l)
	}
	return out
}

// PlantDeclaredTwice writes each as before (TestAFunctionDeclaredAtTwoTypesIsOne).
var PlantDeclaredTwice bool

// Name is a function's LLVM name: its IR name with `-` made `_` (llvm.md §8),
// so a C driver can name it, and quoted where it holds anything else.
func Name(n string) string { return ir.LLVMName(n) }

// File writes a module: the target's triple (ADR 0093 item 5), the module lines
// the functions' templates named, their string literals, the functions, and,
// for an entry point, `main`, which calls it. The entry never returns: the
// driver composes it with Σ_OS's exit (cmd/build), so the process ends by the
// operating system's own call, which the OS layer defines.
func File(tg *emit.Target, funcs map[string]string, entry string) string {
	return FileOf(tg, funcs, entry, nil)
}

// FileOf is File where the functions inner name stay internal in a library too: the program functions its entries call, which
// another library may hold under the same name (an outlined function is named by its text).
func FileOf(tg *emit.Target, funcs map[string]string, entry string, inner map[string]bool) string {
	var b strings.Builder
	b.WriteString("; Code generated by oroboros. DO NOT EDIT.\n\n")
	fmt.Fprintf(&b, "target triple = %q\n\n", tg.Triple)
	lines := make([]string, 0, len(tg.Printed().LLVMImports))
	seen := map[string]bool{}
	for l := range tg.Printed().LLVMImports {
		ls := []string{l}
		if !strings.Contains(l, "define") { // declarations and globals one by one: two templates may declare one
			ls = strings.Split(l, "\n")
		}
		for _, x := range ls {
			if !seen[x] {
				seen[x] = true
				lines = append(lines, x)
			}
		}
	}
	// Declarations and globals first, then helper definitions, each sorted, so
	// the module is a function of the program.
	sort.Slice(lines, func(i, j int) bool {
		di, dj := strings.HasPrefix(lines[i], "define"), strings.HasPrefix(lines[j], "define")
		if di != dj {
			return dj
		}
		return lines[i] < lines[j]
	})
	lines = declaredOnce(tg, lines)
	names := make([]string, 0, len(funcs))
	for n := range funcs {
		names = append(names, n)
	}
	sort.Strings(names)
	// THE GLOBALS NUMBERED BY THE MODULE, NOT BY THE PRINTING: a string's or a
	// numeral's global was numbered as the printer met it, so the module
	// depended on the order its functions were printed in, entry points first
	// in cmd/gen and the text's order (by name) when reprinted from IR_P, and
	// pe on windows, the first program with strings in a kept function,
	// printed two modules (ADR 0038: the printer is a function of the text).
	// Renumbered by first appearance in the module's own order, the functions
	// by name, then the helpers, the file is a function of its functions.
	rename := canonicalGlobals(tg, names, funcs, lines)
	for k, v := range funcs {
		funcs[k] = rename(v)
	}
	for i, l := range lines {
		lines[i] = rename(l)
	}
	strs := make([]string, 0, len(tg.Printed().LLVMStrings))
	for s, name := range tg.Printed().LLVMStrings {
		name = rename(name)
		// A STRING CARRIES A NUL AFTER ITS BYTES (llvm.md §4), outside its length.
		strs = append(strs, fmt.Sprintf("%s = private unnamed_addr constant { i64, [%d x i8] } { i64 %d, [%d x i8] c\"%s\\00\" }, align 8",
			name, len(s)+1, len(s), len(s)+1, cbytes(s)))
	}
	for _, n := range tg.Printed().LLVMNumerals {
		strs = append(strs, rename(n[1]))
	}
	sort.Strings(strs)
	for _, l := range lines {
		if !strings.HasPrefix(l, "define") {
			b.WriteString(l + "\n")
		}
	}
	for _, s := range strs {
		b.WriteString(s + "\n")
	}
	b.WriteString("\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "define") {
			b.WriteString(l + "\n\n")
		}
	}
	for _, n := range names {
		fn := funcs[n]
		// A MODULE WITH NO ENTRY POINT IS A LIBRARY a driver links (the
		// gauntlet's harnesses), so its functions are external; beside an
		// entry point they are internal, which lets LLVM drop and specialize.
		if entry == "" && !inner[n] {
			fn = strings.Replace(fn, "define internal ", "define ", 1)
		}
		b.WriteString(fn)
		b.WriteString("\n")
	}
	if entry != "" {
		// The entry point's value is discarded, as Go's `func main` discards
		// it; its type is read off its own definition.
		rt := "void"
		if def, _, ok := strings.Cut(funcs[entry], " "+Name(entry)+"("); ok {
			rt = strings.TrimPrefix(def, "define internal ")
		}
		call := fmt.Sprintf("call %s %s()", rt, Name(entry))
		if rt != "void" {
			call = "%r = " + call
		}
		fmt.Fprintf(&b, "define void @main() #0 {\nentry:\n  %s\n  unreachable\n}\n\n", call)
	}
	// A WINDOW'S PROGRAM SAYS SO ITSELF (ADR 0264): the linker takes the module's directive over the build script's `-subsystem:console`.
	made := func(ns []string) bool {
		return slices.ContainsFunc(ns, func(n string) bool { return tg.Printed().LLVMCalls[n] })
	}
	if entry != "" && made(tg.WindowCalls) && !made(tg.ConsoleCalls) && !PlantConsoleAlways {
		b.WriteString("!llvm.linker.options = !{!0}\n!0 = !{!\"/SUBSYSTEM:WINDOWS\"}\n")
	}
	// nounwind: nothing of ours unwinds (a crash is Σ_OS's exit or a trap), so
	// no unwind tables. "no-builtins": no loop is rewritten into a call to the C
	// runtime's memset or memcpy, which this target does not link (llvm.md §2).
	// "target-cpu": the CPU the target's triple is taken at (ADR 0142), its
	// model's data, so the module says what it is compiled for.
	if tg.CPU != "" && !PlantCPUUnprinted {
		fmt.Fprintf(&b, "attributes #0 = { nounwind \"no-builtins\" \"target-cpu\"=%q }\n", tg.CPU)
	} else {
		b.WriteString("attributes #0 = { nounwind \"no-builtins\" }\n")
	}
	return b.String()
}

// cbytes is a string's bytes in LLVM's c"…" notation: printable ASCII as
// itself, every other byte, `"` and `\` as \XX.
func cbytes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x20 && c < 0x7f && c != '"' && c != '\\' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "\\%02X", c)
		}
	}
	return b.String()
}

type printer struct {
	// lentRet: printing a lent λ's exits, which drop the buffer's version
	lentRet int // how many lent buffers a λ's exits hand back first
	tg      *emit.Target
	f       *ir.Func
	pl      *plan.Plan
	b       strings.Builder
	choice  map[*ir.Stmt]bool      // chosen's answers
	steered map[ir.V][]func() bool // of a truth value, whether each that reads it goes by it
	asked   map[string]bool        // the questions a branch must be taken by (branched)
	allocas []string
	passes  map[*ir.Region]*ir.Region // a jump that answers its loop's first question, and the arm that is the answer (thread.go)
	entered map[*ir.Region][]ir.V     // such an arm, and its loop's variables
	armOf   map[*ir.Region]string     // an arm's label
	slots   map[ir.V]string           // a joined value's alloca
	names   map[ir.V]string           // a value spelled other than %vN: a new table's pointer
	dbl     map[ir.V]bool             // the values held in the double word, i128 (ADR 0103)
	// wideNow are the values a wide scope holds at the word (scalar.go, ADR 0127)
	wideNow map[ir.V]bool
	// the full adders (ADR 0108, carry.go): a top statement's result → its
	// adder, and the inner sums they absorb
	adder    map[ir.V]*adder
	absorbed map[*ir.Stmt]bool
	// the λs a host applies during a call (fn.go, ADR 0143): each `fn`
	// value's environment E, and its slot where the API has no context word
	envOf, slotOf map[ir.V]string
	defs          map[ir.V]*ir.Stmt // each value's statement, for the row's recognition (row.go)
	own           map[ir.V]bool     // references no host receives (ir.OwnReferences)
	fns           int
	n             int
	err           error
}

func (p *printer) fail(format string, args ...any) {
	if p.err == nil {
		p.err = fmt.Errorf(format, args...)
	}
}

func (p *printer) line(format string, args ...any) {
	p.b.WriteString("  " + fmt.Sprintf(format, args...) + "\n")
}

func (p *printer) label(l string) { p.b.WriteString(l + ":\n") }

// fresh is a name the printer makes. It begins with `.`, which no IR value's
// name (%vN) and no template's (a stem, then `${#}`'s `.N`) does.
func (p *printer) fresh(stem string) string { p.n++; return fmt.Sprintf(".%s%d", stem, p.n) }

// ---------------------------------------------------------------- types

// llty is the LLVM type of a value of IR_P type t (llvm.md §3).
func (p *printer) llty(t string) string {
	if ll := ir.LLVMType(p.tg, t); ll != "" {
		return ll
	}
	p.fail("type %s has no LLVM type on target %s", t, p.tg.Name)
	return "i64"
}

func (p *printer) ty(v ir.V) string {
	if p.s32(v) {
		return "i32" // ρ₃₂ of its range (scalar.go, ADR 0127)
	}
	// A VALUE OF THE DOUBLE WORD is an i128, a join's slot included (ADR 0153):
	// its residue, the loop carrying it as LLVM's own integer
	if p.dbl[v] || p.dbl[p.pl.Res(v)] {
		return "i128"
	}
	return p.llty(p.f.Types[v])
}

// elem is a table's element type in memory: an i8 for a Boolean or a range
// the target holds in a byte, a double, a pointer for a table or a string, and
// the word otherwise (llvm.md §4). It is read off the table's representative.
func (p *printer) elem(tab ir.V) (string, string) {
	t := p.f.Types[p.pl.Res(tab)]
	e := ir.ElemOf(p.tg, t)
	if e == "" {
		p.fail("%s is not a table", t)
		return "i64", ""
	}
	// ONE LAYOUT (ir.ElemBytes): the bytes an element takes, which the table's
	// storage was allocated by.
	if set, w := p.tg.FloatIn(e); w > 0 {
		return p.tg.Memory[set], e // a number of the format, narrowed in memory and exactly (ADR 0291)
	}
	switch ir.ElemBytes(p.tg, t) {
	case 1:
		return "i8", e
	case 2:
		return "i16", e
	case 4:
		return "i32", e
	case 16:
		return "i128", e // the double word's, its residue (ADR 0189)
	}
	return p.llty(e), e
}

// ---------------------------------------------------------------- values

// val is a value's spelling as an operand: its representative's register, a
// literal, or a zero.
func (p *printer) val(v ir.V) string {
	r := p.pl.Res(v)
	if s, ok := p.names[r]; ok {
		return s
	}
	if d := p.pl.Const[r]; d != nil {
		// A NUMERAL IN READ-ONLY DATA (ADR 0157): the constant's global
		if c, ok := ir.ConstValue(d); ok && ir.ElemOf(p.tg, p.f.Types[r]) != "" {
			return p.numeral(c)
		}
		return p.lit(d, p.ty(r))
	}
	if p.pl.Zero[r] {
		switch p.ty(r) {
		case "ptr":
			// THE ZERO OF A TABLE IS THE EMPTY TABLE (Theorem R, data.md §5.5.5): what a constructor writes into a slot its tag
			// does not select. As null it broke tableAttr's theorem: a variant's slot passed to a kept function's parameter,
			// which says nonnull dereferenceable(8), is undefined behaviour, and LLVM deleted the path that passed it
			// (frames-2026-12-16: TinyRetroPad's failed save taken for a written one on i686). The empty table's global is
			// non-null, 8-aligned and holds its length, 0, and the zero byte past it. No path releases an unselected slot,
			// which as null would have been read for its length.
			if t := p.f.Types[r]; !PlantZeroTableNull && !core.IsCell(t) && (t == "string" || ir.ElemOf(p.tg, t) != "") {
				p.tg.Printed().LLVMImports[zeroTable+" = private unnamed_addr constant { i64, [8 x i8] } zeroinitializer, align 8"] = true
				return zeroTable
			}
			return "null"
		case "i1":
			return "false"
		case "double":
			return "0.0"
		}
		return "0"
	}
	return fmt.Sprintf("%%v%d", r)
}

func (p *printer) typed(v ir.V) string { return p.ty(v) + " " + p.val(v) }

func (p *printer) lit(d *core.Term, ty string) string {
	switch d.Kind {
	case core.KBool:
		if d.IsTrue() {
			return "true"
		}
		return "false"
	case core.KStr:
		return p.str(d.Str)
	case core.KDec:
		f, _ := d.Dec.Float64()
		return fmt.Sprintf("0x%016X", math.Float64bits(f))
	case core.KInt:
		if ty == "double" {
			return fmt.Sprintf("0x%016X", math.Float64bits(float64(d.Int)))
		}
		return strconv.FormatInt(d.Int, 10)
	}
	// A LITERAL IS ITS INTEGER'S DECIMAL AT EVERY WIDTH (ADR 0252): LLVM reads 14695981039346656037 at i64 as its 64 bits, so a
	// literal of U spells one way where it is read as a word and where it flows into i128. Spelled signed at i64, 2⁶³ compared
	// in i128 was −2⁶³, and a generator's odd seed past 2⁶³ a negative number (PlantWideLiteralSigned)
	if c, ok := ir.ConstValue(d); ok && (ty == "i128" || c.IsInt64() || ty == "i64" && c.Sign() >= 0 && c.BitLen() <= 64) {
		if PlantWideLiteralSigned && !c.IsInt64() && c.BitLen() <= 64 {
			return strconv.FormatInt(int64(c.Uint64()), 10)
		}
		return c.String()
	}
	p.fail("literal %s has no LLVM spelling", core.ShowTerm(d))
	return "0"
}

// numeral is a constant's numeral as a global of read-only data, K(ℕ*)'s
// table in base 2^dbits with its header last (ADR 0099, 0157), laid out as a
// table is, its length and then its entries, one per distinct value: storage
// no birth makes and no death releases.
func (p *printer) numeral(c *big.Int) string {
	bits := 64
	if b, err := p.tg.DigitBits(); err == nil {
		bits = b
	}
	key := fmt.Sprintf("%d:%s", bits, c)
	if n, ok := p.tg.Printed().LLVMNumerals[key]; ok {
		return n[0]
	}
	t := ir.NumeralOf(c, bits)
	n := fmt.Sprintf("@.num.%d", len(p.tg.Printed().LLVMNumerals))
	es := make([]string, len(t))
	// LAID OUT AS ITS TABLE IS (ElemBytes): a digit of 32 bits is an i32 on the triple
	// whose native word it is, and the constant is read as every numeral
	w := ir.ElemBytes(p.tg, ir.NumeralType(p.tg))
	if PlantNumeralWords {
		w = 8
	}
	et := fmt.Sprintf("i%d", 8*w)
	for i, d := range t {
		es[i] = fmt.Sprintf("%s %d", et, int64(d))
	}
	line := fmt.Sprintf("%s = private unnamed_addr constant { i64, [%d x %s] } { i64 %d, [%d x %s] [%s] }, align 8",
		n, len(t), et, len(t), len(t), et, strings.Join(es, ", "))
	p.tg.Printed().LLVMNumerals[key] = [2]string{n, line}
	return n
}

// PlantNumeralWords lays a constant's digits out as words whatever its table's elements are:
// windows32's is then read half a digit at a time (TestKNStarIsInTheTriplesDigit).
var PlantNumeralWords bool

// globalRef is a string's or a numeral's global, `@.str.N` or `@.num.N`.
var globalRef = regexp.MustCompile(`@\.(str|num)\.([0-9]+)\b`)

// canonicalGlobals is the renaming that numbers each kind of global by its
// first appearance in the functions, by name, then in the helpers' lines,
// a global no one reads numbered after; PlantGlobalsByPrinting keeps the
// printer's numbers.
func canonicalGlobals(tg *emit.Target, names []string, funcs map[string]string, lines []string) func(string) string {
	if PlantGlobalsByPrinting {
		return func(s string) string { return s }
	}
	next := map[string]int{}
	m := map[string]string{}
	see := func(text string) {
		for _, g := range globalRef.FindAllStringSubmatch(text, -1) {
			if _, ok := m[g[0]]; !ok {
				m[g[0]] = fmt.Sprintf("@.%s.%d", g[1], next[g[1]])
				next[g[1]]++
			}
		}
	}
	for _, n := range names {
		see(funcs[n])
	}
	for _, l := range lines {
		see(l)
	}
	var rest []string
	for _, name := range tg.Printed().LLVMStrings {
		rest = append(rest, name)
	}
	for _, n := range tg.Printed().LLVMNumerals {
		rest = append(rest, n[0])
	}
	sort.Slice(rest, func(i, j int) bool {
		a, b := globalRef.FindStringSubmatch(rest[i]), globalRef.FindStringSubmatch(rest[j])
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		x, _ := strconv.Atoi(a[2])
		y, _ := strconv.Atoi(b[2])
		return x < y
	})
	for _, r := range rest {
		see(r)
	}
	return func(s string) string {
		return globalRef.ReplaceAllStringFunc(s, func(g string) string {
			if n, ok := m[g]; ok {
				return n
			}
			return g
		})
	}
}

// PlantGlobalsByPrinting numbers the globals as the printer met them, as
// before: pe on windows is then printed differently from its IR text
// (TestTheModuleIsAFunctionOfItsFunctions).
var PlantGlobalsByPrinting bool

// str is a string literal's global, a table of its UTF-8 bytes, one per
// distinct content in the module.
func (p *printer) str(s string) string {
	if n, ok := p.tg.Printed().LLVMStrings[s]; ok {
		return n
	}
	n := fmt.Sprintf("@.str.%d", len(p.tg.Printed().LLVMStrings))
	p.tg.Printed().LLVMStrings[s] = n
	return n
}

func (p *printer) slot(v ir.V) string {
	if s, ok := p.slots[v]; ok {
		return s
	}
	s := "%" + p.fresh("s")
	p.slots[v] = s
	p.allocas = append(p.allocas, fmt.Sprintf("  %s = alloca %s", s, p.ty(v)))
	return s
}

// load reads each joined value from its slot, where control arrives.
// read is those of an operation's results that code reads, the ones its arms stored (unread).
func (p *printer) read(vs []ir.V) (out []ir.V) {
	for _, v := range vs {
		if p.pl.Read(v) || PlantUnreadResultStored {
			out = append(out, v)
		}
	}
	return out
}

func (p *printer) load(vs []ir.V) {
	for _, v := range vs {
		p.line("%%v%d = load %s, ptr %s", v, p.ty(v), p.slot(v))
	}
}

// ---------------------------------------------------------------- the function

func (p *printer) function() string {
	var params []string
	for _, v := range p.f.Params {
		params = append(params, fmt.Sprintf("%s%s%s %%v%d", p.llty(p.f.Types[v]), p.rangeAttr(p.f.Types[v]), p.tableAttr(p.f.Types[v], true), v))
		// A PARAMETER IN S₃₂ is the word at the boundary and an i32 inside it
		// (ADR 0127): narrowed once, exactly, at entry
		if p.s32(v) {
			n := fmt.Sprintf("%%v%d.n", v)
			p.line("%s = trunc i64 %%v%d to i32", n, v)
			p.names[v] = n
		}
	}
	ret := p.retType()
	if len(p.f.Results) == 1 {
		if a := p.rangeAttr(p.f.Results[0]) + p.tableAttr(p.f.Results[0], false); a != "" {
			ret = a[1:] + " " + ret
		}
	}
	p.region(p.f.Body, exits{ret: true})
	var out strings.Builder
	attrs := "#0"
	if ir.RarelyRun(p.tg, p.f.Name) {
		attrs = "cold noinline #0"
	}
	fmt.Fprintf(&out, "define internal %s %s(%s) %s {\nentry:\n", ret, Name(p.f.Name), strings.Join(params, ", "), attrs)
	for _, a := range p.allocas {
		out.WriteString(a + "\n")
	}
	out.WriteString(p.b.String())
	out.WriteString("}\n")
	return out.String()
}

// rangeAttr is φ's first kind (φ maximal, assessment-2026-11-16 item 5):
// LLVM's `range(i64 a, b)` attribute, the half-open [a, b), on a parameter or
// a result whose IR_P type is a range lo..hi narrower than the word, a = lo and
// b = hi + 1 (wrapping at 2⁶³, so [0, 2⁶³) is `range(i64 0, -2^63)`).
//
// THEOREM (the attribute is the contract). A function the printer prints is a
// kept definition or a library instance (ADR 0101, 0113); its parameters' types
// are its contract's sets S ∩ W, assumed in the body and proven at every call,
// or the call is inlined (P4, ADR 0102), and its result's type is the claim
// ADR 0072 decides at the definition. So every value a parameter or the result
// takes lies in lo..hi: an argument or a return outside it, which `range` makes
// poison, never occurs. ∎ An unsigned word, a Boolean, a pointer or the whole
// word has no attribute: it says nothing a type does not.
func (p *printer) rangeAttr(ty string) string {
	if PlantNoRangeAttr {
		return ""
	}
	lo, hi, ok := core.IntRangeBig(ty)
	if !ok || p.llty(ty) != "i64" || p.tg.ValueType(ty) == core.U64Type {
		return ""
	}
	min := new(big.Int).Lsh(big.NewInt(1), 63)
	min.Neg(min)
	max := new(big.Int).Sub(new(big.Int).Neg(min), big.NewInt(1))
	if lo.Cmp(min) < 0 || hi.Cmp(max) > 0 || (lo.Cmp(min) == 0 && hi.Cmp(max) == 0) {
		return ""
	}
	b := new(big.Int).Add(hi, big.NewInt(1))
	if PlantRangeAttrNarrow {
		b.Sub(b, big.NewInt(1)) // [lo, hi): the set's top end left out
	}
	if b.Cmp(max) > 0 {
		b = min // hi = 2⁶³ − 1: [lo, 2⁶³) wraps to the word's least
	}
	if b.Cmp(lo) == 0 {
		return "" // empty under the fault: LLVM refuses an empty range
	}
	return fmt.Sprintf(" range(i64 %s, %s)", lo, b)
}

// tableAttr is φ's third kind: `nonnull dereferenceable(8) align 8` on a
// parameter or result that is a table or a string.
//
// THEOREM (a table's pointer is a region's). A table or string value is the
// address of one of: a region `region`/`region_raw` answered, which traps on
// null and holds n·w + 8 bytes and the zero byte past them (ADR 0092, 0117),
// 8-aligned by HeapAlloc and VirtualAlloc; a token's region handed to `reuse`,
// the same; or a string literal's global, `{ i64, [n x i8] }` with its NUL,
// `align 8`. Each is non-null, 8-aligned, and holds at least its 8-byte
// length, so `dereferenceable(8)` reads only the length's word. A segment is
// a rule, never a pointer into a region's interior at a boundary (a segment at
// a kept boundary is not built, ADR 0113), and a dead region's token, which
// may be null, is a loop's variable, never a function's parameter; and the zero a constructor writes into a slot its tag
// does not select (Theorem R) is the empty table's global, zeroTable, `align 8`. ∎ A cell,
// a raw `ptr` (a Win32 handle) and anything else take no attribute.
func (p *printer) tableAttr(ty string, param bool) string {
	if PlantNoTableAttr || p.llty(ty) != "ptr" || core.IsCell(ty) {
		return ""
	}
	if ty != "string" && ir.ElemOf(p.tg, ty) == "" {
		return ""
	}
	n := 8
	if PlantTableAttrWide {
		n = 4096 // past every region of a short table: LLVM may load there
	}
	// φ's fourth kind: A LENT BUFFER IS `noalias` (ADR 0018, 0070). R2 hands a
	// buffer to one call once, so no other argument names its region; a table
	// frozen from it is no longer a buffer (R3), and the callee's other
	// pointers are its own allocations. So during the call its region is
	// reached only through this parameter, which is LLVM's noalias.
	// ON A PARAMETER ONLY. On a result noalias says the pointer is fresh, as
	// malloc's is, and a definition that lends a buffer may hand it back (an
	// export returns its lent buffer, smooth_into): the caller's own pointer
	// and the result are then one region, which the flag would deny.
	na := ""
	if strings.HasPrefix(ty, "buffer") && (param || PlantNoaliasResult) && !PlantNoNoalias {
		na = " noalias"
	}
	return fmt.Sprintf("%s nonnull dereferenceable(%d) align 8", na, n)
}

// zeroTable is the empty table's global, the zero of every table and string type (Theorem R).
const zeroTable = "@oro.zerotable"

// PlantZeroTableNull spells a table's zero null, as before frames-2026-12-16: a variant's unselected slot then breaks
// tableAttr's theorem at a kept function's parameter.
var PlantZeroTableNull bool

// PlantNoaliasResult prints noalias on a lent buffer's result too, the bug
// the gauntlet's smooth_into first showed: TestALentBufferIsNoalias must see it.
var PlantNoaliasResult bool

// PlantNoNoalias prints no noalias, the printer before φ's fourth kind.
var PlantNoNoalias bool

// PlantNoTableAttr prints none, the printer before φ's third kind.
var PlantNoTableAttr bool

// PlantTableAttrWide claims 4096 bytes of every table, more than a short
// table's region holds: TestATablesPointerIsARegions must see it printed
// where the premise forbids it.
var PlantTableAttrWide bool

// PlantRangeAttrNarrow prints each range attribute one narrower, [lo, hi),
// so a function called at its set's top end computes with a poison value:
// TestARangeAttributeIsTheContract must see the answer change.
var PlantRangeAttrNarrow bool

// PlantNoRangeAttr prints none, the printer before φ's first kind.
var PlantNoRangeAttr bool

func (p *printer) retType() string {
	switch len(p.f.Results) {
	case 0:
		return "void"
	case 1:
		return p.llty(p.f.Results[0])
	}
	var ts []string
	for _, t := range p.f.Results {
		ts = append(ts, p.llty(t))
	}
	return "{ " + strings.Join(ts, ", ") + " }"
}

func (p *printer) ret(args []ir.V) {
	// A LENT λ'S EXIT hands the buffer's version back first, the caller's
	// table written in place through E (plan.LentFn): it returns the rest
	if p.lentRet > 0 && len(args) >= p.lentRet {
		args = args[p.lentRet:]
	}
	if len(p.f.Results) == 0 { // `()`, which nothing holds
		args = nil
	}
	switch len(args) {
	case 0:
		p.line("ret void")
	case 1:
		p.line("ret %s %s", p.llty(p.f.Results[0]), p.as(args[0], p.llty(p.f.Results[0])))
	default:
		rt := p.retType()
		acc := "undef"
		for i, a := range args {
			r := "%" + p.fresh("r")
			p.line("%s = insertvalue %s %s, %s %s, %d", r, rt, acc, p.llty(p.f.Results[i]), p.as(a, p.llty(p.f.Results[i])), i)
			acc = r
		}
		p.line("ret %s %s", rt, acc)
	}
}

// ---------------------------------------------------------------- control

// target is where a yield, break or continue sends its arguments: the slots
// they are stored into and the block control passes to.
type target struct {
	slots []ir.V
	label string
	ends  bool // it is an operation's results, not a loop's next turn
}

// unread is a result of a choice or a loop that no code reads: what an arm would give it is read by nothing either (plan's CountUses), so it was not printed and is not stored.
// `m[k] == 'none` asks a map's tag, and its payload was stored where nothing had made it.
func (t *target) unread(p *printer, i int) bool {
	return t.ends && !p.pl.Read(t.slots[i]) && !PlantUnreadResultStored
}

// PlantUnreadResultStored stores it (TestAResultNobodyReadsIsNotStored).
var PlantUnreadResultStored bool

// exits is what a region's terminators mean where it stands. A tabulate's
// body yields an element: stored at its index, then on to the next.
type exits struct {
	yield, brk, cont *target
	ret              bool
	tab              *tabulate
}

type tabulate struct {
	tab, idx ir.V
	next     string
}

func (p *printer) send(t *target, args []ir.V) {
	if t == nil {
		p.fail("a terminator with nowhere to go")
		return
	}
	for i, a := range args {
		if t.unread(p, i) {
			continue
		}
		ty := p.ty(t.slots[i])
		p.line("store %s %s, ptr %s", ty, p.asTo(a, ty, t.slots[i]), p.slot(t.slots[i]))
	}
	p.line("br label %%%s", t.label)
}

// PlantUnreadChoicePrinted prints a choice whose value no code reads (TestWhatIsKnownAfterAnArmIsNoCode).
var PlantUnreadChoicePrinted bool

// PlantUnreadReaderPrinted leaves out a choice no code reads and prints what reads it, itself unread: a value used and never defined, which clang refused (TestWhatIsAssumedOfALengthIsNoCode).
var PlantUnreadReaderPrinted bool

func (p *printer) region(r *ir.Region, x exits) {
	for i := range r.Stmts {
		p.stmt(&r.Stmts[i], x)
	}
	switch r.T {
	case ir.TYield:
		switch {
		case x.tab != nil:
			p.store(x.tab.tab, x.tab.idx, r.Args[0])
			p.line("br label %%%s", x.tab.next)
		case x.ret:
			p.ret(r.Args)
		default:
			p.send(x.yield, r.Args)
		}
	case ir.TBreak:
		p.send(x.brk, r.Args)
	case ir.TContinue:
		t := x.cont
		if arm := p.passes[r]; arm != nil && t != nil { // it answers its loop's first question (thread.go)
			t = &target{slots: t.slots, label: p.armOf[arm]}
		}
		p.send(t, r.Args)
	case ir.TBranch:
		if x.cont != nil && p.oneJump(r) {
			p.selects(p.val(r.Cond), r.Then, r.Else, x.cont)
			p.line("br label %%%s", x.cont.label)
			return
		}
		th, el := p.fresh("then"), p.fresh("else")
		p.line("br i1 %s, label %%%s, label %%%s", p.val(r.Cond), th, el)
		p.armOf[r.Then], p.armOf[r.Else] = th, el
		p.arm(r.Then, th, x)
		p.arm(r.Else, el, x)
	case ir.TUnreachable:
		p.line("unreachable")
	default:
		p.fail("terminator %s", r.T)
	}
}

// speculable reports an arm that ends so, computing only
// operations that are pure and have no undefined behaviour, only poison: so
// computing it when it is not taken changes nothing.
func (p *printer) speculable(r *ir.Region, end ir.Term) bool {
	if r.T != end {
		return false
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		switch s.Op {
		case ir.OConst, ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.OAnd, ir.OOr, ir.OXor, ir.ONot,
			ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe:
			if s.Mode == ir.MTrap {
				return false
			}
		case ir.OIf:
			if !p.chosen(s) {
				return false
			}
		case ir.ODiv:
			if !PlantAnyArmComputed {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// chosen is whether an `if` whose value is read is a choice of two values, both computed. A CHOICE IS DATA OR CONTROL BY WHO READS IT: a truth value that only says where to go is made by
// going there, the sooner the better (`c == 32 || c == 9 || …` before a branch: the tokenizer was 1.28 times slower with each comparison made), and a number, or a truth value that
// chooses one, is computed, so that no branch is guessed (three counts of letters: 0.54; choice-2026-12-28). And a question a branch is taken by already is no guess saved (branched).
func (p *printer) chosen(s *ir.Stmt) bool {
	if PlantChoiceBranches {
		return false
	}
	if is, ok := p.choice[s]; ok {
		return is
	}
	is := p.speculable(s.Sub[0], ir.TYield) && p.speculable(s.Sub[1], ir.TYield) && !slices.ContainsFunc(s.Res, p.steers) && !p.branched(s.Args[0])
	if p.choice == nil {
		p.choice = map[*ir.Stmt]bool{}
	}
	p.choice[s] = is
	return is
}

// branched is whether the question v answers is one a branch must be taken by, `if c == 0 { … } else { t[k] := c }` beside `if c == 0 { k } else { k + 1 }`: the choice costs nothing where the
// branch went, and computed it is a wait for c at each round, the JSON tree 1.28 times slower (asked-2026-12-31). A must is an arm that writes, reads a table or calls, so it turns on no other
// choice. PlantAskedComputed.
func (p *printer) branched(v ir.V) bool {
	if p.asked == nil {
		p.asked = map[string]bool{}
		p.f.Walk(func(r *ir.Region) {
			must := func(c ir.V, a, b *ir.Region, t ir.Term) {
				if !p.speculable(a, t) || !p.speculable(b, t) {
					p.asked[p.question(c)] = true
				}
			}
			if r.T == ir.TBranch && !p.oneJump(r) {
				p.asked[p.question(r.Cond)] = true
			}
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ir.OIf {
					must(s.Args[0], s.Sub[0], s.Sub[1], ir.TYield)
				}
			}
		})
	}
	return !PlantAskedComputed && p.asked[p.question(v)]
}

// question is a truth value by what it asks, a comparison by its sides, so that one written twice is one.
func (p *printer) question(v ir.V) string {
	v = p.pl.Res(v)
	d := p.rowDefs()[v]
	if d == nil || !d.Op.IsCmp() || d.Name != "" || len(d.Args) != 2 {
		return fmt.Sprint(v)
	}
	side := func(a ir.V) string {
		a = p.pl.Res(a)
		if c := p.rowDefs()[a]; c != nil && c.Op == ir.OConst {
			if n, ok := ir.ConstValue(c.Lit); ok {
				return "= " + n.String()
			}
		}
		return fmt.Sprint(a)
	}
	return fmt.Sprint(d.Op, " ", side(d.Args[0]), " ", side(d.Args[1]))
}

// PlantAskedComputed computes a choice whose question a branch is taken by (TestAChoiceIsDataOrControl).
var PlantAskedComputed bool

// steers is whether a branch is taken by v: it is the condition of one, or what an `if` answers that one is taken by.
func (p *printer) steers(v ir.V) bool {
	if p.steered == nil {
		p.steered = map[ir.V][]func() bool{}
		at := func(v ir.V, is func() bool) { v = p.pl.Res(v); p.steered[v] = append(p.steered[v], is) }
		p.f.Walk(func(r *ir.Region) {
			if r.T == ir.TBranch {
				at(r.Cond, func() bool { return !p.oneJump(r) })
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != ir.OIf {
					continue
				}
				at(s.Args[0], func() bool { return !p.chosen(s) })
				for _, q := range s.Sub {
					if q.T == ir.TYield {
						for k, a := range q.Args {
							if p.f.Types[s.Res[k]] == "bool" {
								at(a, func() bool { return p.steers(s.Res[k]) })
							}
						}
					}
				}
			}
		})
	}
	return !PlantControlComputed && p.f.Types[v] == "bool" && slices.ContainsFunc(p.steered[p.pl.Res(v)], func(is func() bool) bool { return is() })
}

// PlantChoiceBranches prints each such `if` as a branch, as before; PlantControlComputed computes a truth value that only steers one; PlantAnyArmComputed computes an arm that divides, where
// it is not taken too (TestAChoiceIsDataOrControl).
var PlantChoiceBranches, PlantControlComputed, PlantAnyArmComputed bool

// selects prints a branch both of whose arms go round the loop as ONE back
// edge whose arguments are chosen (ADR 0080 item 2, backend-2026-10-26 §4):
// both arms computed, then a `select` per argument. Sound under poison, since
// `select` takes none from the operand it does not choose (LangRef), and the
// arms have no undefined behaviour to execute (speculable). Measured: the
// sieve's count of unmarked bytes, a branch that mispredicts on the primes'
// pattern, ran at 0.63 of MASM so and at 0.99 as a branch, which clang -O2 did
// not if-convert.
func (p *printer) selects(cond string, then, els *ir.Region, cont *target) {
	for _, arm := range []*ir.Region{then, els} {
		for i := range arm.Stmts {
			p.stmt(&arm.Stmts[i], exits{})
		}
	}
	for i := range then.Args {
		if cont.unread(p, i) {
			continue
		}
		ty := p.ty(cont.slots[i])
		a, b := p.asTo(then.Args[i], ty, cont.slots[i]), p.asTo(els.Args[i], ty, cont.slots[i])
		v := a
		if a != b {
			v = "%" + p.fresh("sel")
			p.line("%s = select i1 %s, %s %s, %s %s", v, cond, ty, a, ty, b)
		}
		p.line("store %s %s, ptr %s", ty, v, p.slot(cont.slots[i]))
	}
}

// inner is the exits of a region an operation owns: its yield goes to the
// operation's results, a break or continue to the enclosing loop.
func inner(x exits, y *target) exits { return exits{yield: y, brk: x.brk, cont: x.cont} }

// ---------------------------------------------------------------- statements

func (p *printer) stmt(s *ir.Stmt, x exits) {
	if !p.pl.Live(s) && !PlantUnreadChoicePrinted && !(PlantUnreadReaderPrinted && s.Op != ir.OIf) {
		return // no code reads it (Live's least fixpoint), so nothing that is printed does: asked of every operation, as the other printers ask, since what one reads may be read by nothing else
	}
	switch s.Op {
	case ir.OConst, ir.OAssume, ir.OZero:
		// A literal is spelled where it is read; an assumption is the analyses'.
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.ODiv, ir.ORem,
		ir.OAnd, ir.OOr, ir.OXor, ir.ONot, ir.OShl, ir.OShr, ir.OMod,
		ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe:
		if p.adder != nil && p.wide(s, func() bool { return p.adderStmt(s) }) {
			return
		}
		if p.readsDouble(s) {
			p.wide(s, func() bool { p.dop(s); return true })
			return
		}
		if p.narrow(s) {
			p.op(s) // at 32 bits: its operands and result are i32 (ADR 0127)
			return
		}
		p.wide(s, func() bool { p.op(s); return true })
	case ir.OCall:
		p.wide(s, func() bool { p.call(s); return true })
	case ir.OFn:
		p.fnOutline(s)
	case ir.OCellSet:
		p.wide(s, func() bool { p.cell(s); return true })
	case ir.OIndex:
		p.index(s)
	case ir.OLen:
		if p.s32(s.Res[0]) {
			// a length in S₃₂ (every one, on a triple whose address space is
			// 2³¹ bytes): the stored i64, truncated exactly
			n := "%" + p.fresh("len")
			p.line("%s = load i64, ptr %s", n, p.val(s.Args[0]))
			p.line("%%v%d = trunc i64 %s to i32", s.Res[0], n)
			return
		}
		p.line("%%v%d = load i64, ptr %s", s.Res[0], p.val(s.Args[0]))
	case ir.OStorage:
		// A table is its region here (llvm.md §4): the identity, as a no-op
		// address the optimizer folds.
		p.line("%%v%d = getelementptr i8, ptr %s, i64 0", s.Res[0], p.val(s.Args[0]))
	case ir.OSet:
		p.store(s.Args[0], s.Args[1], s.Args[2])
	case ir.OIf:
		if p.chosen(s) {
			p.selects(p.val(s.Args[0]), s.Sub[0], s.Sub[1], &target{slots: s.Res, ends: true})
			p.load(p.read(s.Res))
			break
		}
		th, el, join := p.fresh("then"), p.fresh("else"), p.fresh("join")
		p.line("br i1 %s, label %%%s, label %%%s", p.val(s.Args[0]), th, el)
		y := &target{slots: s.Res, label: join, ends: true}
		p.label(th)
		p.region(s.Sub[0], inner(x, y))
		p.label(el)
		p.region(s.Sub[1], inner(x, y))
		p.label(join)
		p.load(p.read(s.Res))
	case ir.OLoop:
		body := s.Sub[0]
		head, exit := p.fresh("head"), p.fresh("exit")
		for i, a := range s.Args {
			ty := p.ty(body.Params[i])
			p.line("store %s %s, ptr %s", ty, p.asTo(a, ty, body.Params[i]), p.slot(body.Params[i]))
		}
		// ALGORITHM M'S ROW, where the machine has BMI2 and ADX, as one asm block that leaves the loop at its end (row.go)
		if r, ok := p.rowOf(s); ok && MachineFacts != "plain" {
			p.rowAsm(s, r, head)
		}
		p.line("br label %%%s", head)
		p.label(head)
		p.load(body.Params)
		p.region(body, exits{brk: &target{slots: s.Res, label: exit, ends: true}, cont: &target{slots: body.Params, label: head}})
		p.label(exit)
		p.load(p.read(s.Res))
	case ir.ONew:
		p.names[s.Res[0]] = p.table(s.Res[0], p.as(s.Args[0], "i64"), s.Store)
	case ir.OFreeze:
		p.pl.Alias[s.Res[0]] = p.pl.Res(s.Args[0])
	case ir.OGlobal:
		// A TABLE OF CONSTANTS IS STATIC DATA (consttables-research): a module constant in the table's layout, its length and
		// then its elements (llvm.md §4), never allocated, never released; the table is its address
		xs, ok := ir.GlobalInts(s)
		if !ok {
			p.fail("(global %s) is not printed on LLVM", s.Name)
			return
		}
		et, _ := p.elem(s.Res[0])
		bits := map[string]uint{"i8": 8, "i16": 16, "i32": 32, "i64": 64}[et]
		if bits == 0 {
			p.fail("a table of constants of elements %s is not printed on LLVM", et)
			return
		}
		el := make([]string, len(xs))
		for i, x := range xs {
			// the element's bits, read signed, which is how LLVM writes a constant of its width
			v := int64(new(big.Int).And(x, new(big.Int).SetUint64(1<<64-1)).Uint64()) << (64 - bits) >> (64 - bits)
			el[i] = fmt.Sprintf("%s %d", et, v)
		}
		n := fmt.Sprintf("@oro%s_%s", s.Name, et)
		p.tg.Printed().LLVMImports[fmt.Sprintf("%s = private unnamed_addr constant { i64, [%d x %s] } { i64 %d, [%d x %s] [%s] }, align 8",
			n, len(xs), et, len(xs), len(xs), et, strings.Join(el, ", "))] = true
		p.names[s.Res[0]] = n
	case ir.OArray:
		t := p.table(s.Res[0], strconv.Itoa(len(s.Args)), s.Store)
		p.names[s.Res[0]] = t
		for i, a := range s.Args {
			p.storeAt(s.Res[0], strconv.Itoa(i), a)
		}
	case ir.OTabulate:
		p.tabulate(s, x)
	case ir.OCellRef, ir.OCellFresh, ir.OCellGet:
		p.wide(s, func() bool { p.cell(s); return true })
	default:
		p.fail("(%s …) is not printed on LLVM", s.Op)
	}
}

// cell prints a cell's statement at the word, in a wide scope (ADR 0127).
func (p *printer) cell(s *ir.Stmt) {
	if p.structCell(s) {
		return
	}
	switch {
	case s.Op == ir.OCellRef && p.own[s.Res[0]]:
		// A REFERENCE NO HOST RECEIVES (ADR 0143), read and written by the
		// function and the λs its calls are given, which reach it through the
		// context word: an alloca in the entry block, written here with the
		// cell's value. Its type is its value's as the IR holds it, not a C
		// type: no C function reads it.
		c := "%" + p.fresh("cell")
		p.allocas = append(p.allocas, fmt.Sprintf("  %s = alloca %s", c, p.ownTy(s.Res[0])))
		p.line("store %s %s, ptr %s", p.ownTy(s.Res[0]), p.val(s.Args[0]), c)
		p.line("%%v%d = getelementptr i8, ptr %s, i64 0", s.Res[0], c)
		return
	case s.Op == ir.OCellGet && p.own[p.pl.Res(s.Args[0])]:
		p.line("%%v%d = load %s, ptr %s", s.Res[0], p.ownTy(p.pl.Res(s.Args[0])), p.val(s.Args[0]))
		return
	case s.Op == ir.OCellSet:
		// A WRITE OF THE CALLER'S CELL from a λ under an `ordered` host (ADR
		// 0143), through the reference E holds
		if !PlantCellSetDropped {
			p.line("store %s %s, ptr %s", p.ownTy(p.pl.Res(s.Args[0])), p.val(s.Args[1]), p.val(s.Args[0]))
		}
		return
	}
	switch s.Op {
	case ir.OCellRef, ir.OCellFresh:
		// A CELL A HOST WRITES IS A SLOT (ADR 0048 item 6, ADR 0112): f : X × T* →
		// R that keeps no address is X × T → R × T, so the reference is the
		// address of a fresh copy, an alloca of the cell's C type in the entry
		// block (Go's variable declared once at the top, for the same reason),
		// written here with the copy's value, or the type's zero.
		ll, cross, _ := p.cellTy(p.f.Types[s.Res[0]])
		c := "%" + p.fresh("cell")
		p.allocas = append(p.allocas, fmt.Sprintf("  %s = alloca %s", c, ll))
		v := zeroOf(ll)
		if s.Op == ir.OCellRef {
			v = p.narrowed(cross, ll, p.val(s.Args[0]))
		}
		p.line("store %s %s, ptr %s", ll, v, c)
		p.line("%%v%d = getelementptr i8, ptr %s, i64 0", s.Res[0], c)
	case ir.OCellGet:
		// WHAT THE HOST WROTE, read back at the cell's C type and embedded in
		// the word by its signedness, as a C result is (ADR 0094).
		ll, cross, signed := p.cellTy(p.f.Types[p.pl.Res(s.Args[0])])
		from := p.val(s.Args[0])
		if PlantCellUnread {
			// the planted fault: a fresh slot holding 0, not the host's
			from = "%" + p.fresh("lost")
			p.allocas = append(p.allocas, fmt.Sprintf("  %s = alloca %s", from, ll))
			p.line("store %s %s, ptr %s", ll, zeroOf(ll), from)
		}
		if cross == "" {
			p.line("%%v%d = load %s, ptr %s", s.Res[0], ll, from)
			return
		}
		r := "%" + p.fresh("c")
		p.line("%s = load %s, ptr %s", r, ll, from)
		p.widened(s.Res[0], cross, ll, signed, r)
	default:
		p.fail("(%s …) is not printed on LLVM", s.Op)
	}
}

// ownTy is how a cell of the program's own holds its value: an integer in the word, and a text, a double or a truth value as itself. PlantOwnCellAWord.
func (p *printer) ownTy(c ir.V) string {
	if ll := p.llty(core.CellElem(p.f.Types[c])); (ll == "ptr" || ll == "double" || ll == "i1") && !PlantOwnCellAWord {
		return ll
	}
	return "i64"
}

// PlantOwnCellAWord holds every cell of the program's own in a word, as before (TestATextIsLeftInACellByACallback).
var PlantOwnCellAWord bool

// PlantCellUnread reads a cell back from a fresh slot holding 0, as if the
// host's write through the reference were lost: TestAnOutParameterIsACell must
// see GetFileSizeEx's size come back 0.
var PlantCellUnread bool

// zeroOf is the zero of a cell's C type.
func zeroOf(ll string) string {
	switch ll {
	case "ptr":
		return "null"
	case "float", "double":
		return "0.0"
	}
	return "0"
}

// narrowed is v at its C type ll: an integer truncated, exactly on its set, a double rounded to the float that it is, and any other as it is.
func (p *printer) narrowed(cross, ll, v string) string {
	op := map[string]string{"trunc": "trunc i64", "float": "fptrunc double"}[cross]
	if op == "" {
		return v
	}
	r := "%" + p.fresh("c")
	p.line("%s = %s %s to %s", r, op, v, ll)
	return r
}

// widened is res, what C gave as r at ll, embedded in what the IR holds: an integer in the word by its sign, a float in its double, exactly.
func (p *printer) widened(res ir.V, cross, ll string, signed bool, r string) {
	op, to := "zext", "i64"
	switch {
	case cross == "float":
		op, to = "fpext", "double"
	case signed:
		op = "sext"
	}
	p.line("%%v%d = %s %s %s to %s", res, op, ll, r, to)
}

// cellTy is a cell's C type (ADR 0094's map on its element's set): its LLVM
// type, how a value crosses, and whether it is signed.
func (p *printer) cellTy(t string) (string, string, bool) {
	ll, cross, signed, ok := p.tg.CType(core.CellElem(t))
	if ll == "ptr" && core.CellElem(t) != "string" { // a handle's: the loader lets no other address be a cell (emit's CType)
		return ll, "", false
	}
	if !ok || ll == "void" || ll == "ptr" {
		p.fail("a cell of %s has no C integer type on target %s (ADR 0112)", core.CellElem(t), p.tg.Name)
		return "i64", "", true
	}
	return ll, cross, signed
}

var bigS128 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))

// unsigned says v is held in the unsigned word: a natural below 2⁶⁴.
func (p *printer) unsigned(v ir.V) bool {
	ty := p.f.Types[v]
	return ty == "u64" || p.tg.ValueType(ty) == core.U64Type
}

// ends are a value's proven ends, exact, from its IR_P type or its literal;
// nil where unbounded.
func (p *printer) ends(v ir.V) (*big.Int, *big.Int) {
	if p.unsigned(v) {
		return big.NewInt(0), new(big.Int).SetUint64(1<<64 - 1)
	}
	if lo, hi, ok := core.IntRangeBig(p.f.Types[v]); ok {
		return lo, hi
	}
	if d := p.pl.Const[p.pl.Res(v)]; d != nil && d.Kind == core.KInt {
		return big.NewInt(d.Int), big.NewInt(d.Int)
	}
	return nil, nil
}

// readsDouble says s is an operation of the double word: it computes an
// intermediate there, or reads one back (ADR 0103).
func (p *printer) readsDouble(s *ir.Stmt) bool {
	if s.Mode == ir.MDouble {
		return true
	}
	for _, a := range s.Args {
		if p.dbl[a] || p.dbl[p.pl.Res(a)] {
			return true
		}
	}
	return false
}

// at128 is a value as an i128 operand.
func (p *printer) at128(v ir.V) string {
	x := p.val(v)
	if p.dbl[v] || p.dbl[p.pl.Res(v)] || !strings.HasPrefix(x, "%") {
		return x // an intermediate, or a literal, the same spelling at i128
	}
	// a natural's zero and sign extensions agree, and `zext` says it is one:
	// the product of two is then one unsigned multiply
	ext := "sext"
	if p.lo(v) >= 0 {
		ext = "zext"
	}
	t := "%" + p.fresh("dw")
	p.line("%s = %s %s %s to i128", t, ext, p.ty(v), x)
	return t
}

// PlantResidueFlagged says of a wrapping operation of the double word that it does not wrap, as before (cmd/gen, TestARowFindsTheWrongAnswers).
var PlantResidueFlagged bool

// wrapped is what ℤ's own sum, difference or product of s's operands is between, nil where they do not say.
func (p *printer) wrapped(s *ir.Stmt) (lo, hi *big.Int) {
	al, ah := p.ends(s.Args[0])
	bl, bh := new(big.Int), new(big.Int)
	if len(s.Args) == 2 {
		bl, bh = p.ends(s.Args[1])
	}
	if al == nil || ah == nil || bl == nil || bh == nil {
		return nil, nil
	}
	op, out := (*big.Int).Add, []*big.Int(nil)
	switch s.Op {
	case ir.OSub:
		op = (*big.Int).Sub
	case ir.OMul:
		op = (*big.Int).Mul
	case ir.ONeg:
		op = func(z, x, _ *big.Int) *big.Int { return z.Neg(x) }
	}
	for _, a := range []*big.Int{al, ah} {
		for _, b := range []*big.Int{bl, bh} {
			out = append(out, op(new(big.Int), a, b))
		}
	}
	return slices.MinFunc(out, (*big.Int).Cmp), slices.MaxFunc(out, (*big.Int).Cmp)
}

// dop prints an operation of the double word (ADR 0103, llvm.md §3c) in
// i128: a word operand extended by its sign, an intermediate kept there, any
// other result truncated back to the word, a comparison an i1. Every
// intermediate is in E = (−2¹²⁶, 2¹²⁶), which the decision proved, so `nsw`
// holds of each, and `nuw` where the operands and the result are ≥ 0; a
// quotient, remainder or shift of a natural is LLVM's unsigned one.
func (p *printer) dop(s *ir.Stmt) {
	args := make([]string, len(s.Args))
	for i, a := range s.Args {
		args[i] = p.at128(a)
	}
	nat := func(v ir.V) bool { return p.lo(v) >= 0 }
	r := "%" + p.fresh("dr")
	if s.Mode == ir.MDouble {
		r = fmt.Sprintf("%%v%d", s.Res[0])
	}
	// THE FLAGS BY THE READING (ADR 0105): `nsw` where the result is inside
	// (−2¹²⁷, 2¹²⁷), an intermediate's by its proven range and a result back in
	// the word always; `nuw` where the operands and the result are naturals
	res := s.Res[0]
	lo, hi := p.ends(res)
	signedOK := s.Mode != ir.MDouble || lo != nil && hi != nil && lo.CmpAbs(bigS128) <= 0 && hi.CmpAbs(bigS128) <= 0
	natRes := s.Mode != ir.MDouble || lo != nil && lo.Sign() >= 0
	// A RESULT IN THE RING IS A RESIDUE, whose own range says nothing of the operation: ((x·y) mod 2⁶⁴ · x) mod 2⁶⁵ of an x of 101 bits multiplies it by a word past 2¹²⁷, and with the flag that is poison
	// (corners-2026-12-25). It is asked of the operands. PlantResidueFlagged.
	if s.Mode == ir.MWrap && !PlantResidueFlagged {
		lo, hi = p.wrapped(s)
		signedOK = lo != nil && lo.Cmp(new(big.Int).Neg(bigS128)) >= 0 && hi.Cmp(bigS128) < 0
		natRes = lo != nil && lo.Sign() >= 0 && hi.BitLen() <= 128
	}
	flags := func(nuw bool) string {
		f := []string{}
		if nuw && natRes || plantNuwFault {
			f = append(f, "nuw")
		}
		if signedOK {
			f = append(f, "nsw")
		}
		return strings.Join(f, " ")
	}
	switch s.Op {
	case ir.OAdd, ir.OMul:
		p.line("%s = %s %s i128 %s, %s", r, map[ir.Op]string{ir.OAdd: "add", ir.OMul: "mul"}[s.Op], flags(nat(s.Args[0]) && nat(s.Args[1])), args[0], args[1])
	case ir.OSub:
		// a − b leaves no unsigned wrap when 0 ≤ b ≤ a
		_, bh := p.ends(s.Args[1])
		al, _ := p.ends(s.Args[0])
		p.line("%s = sub %s i128 %s, %s", r, flags(nat(s.Args[1]) && al != nil && bh != nil && al.Cmp(bh) >= 0), args[0], args[1])
	case ir.ONeg:
		p.line("%s = sub %s i128 0, %s", r, flags(false), args[0])
	case ir.ODiv, ir.ORem:
		if d := p.pl.Const[p.pl.Res(s.Args[1])]; d == nil {
			// BY A WORD: the triple's 2-by-1 division on the dividend's halves,
			// its quotient proven in the word (llvm.md §3c)
			q, ok := p.tg.Prims.Get(ir.TwoByOne)
			if !ok {
				p.fail("a quotient of the double word by a word, and no 2-by-1 division on target %s", p.tg.Name)
				return
			}
			p.imports(q)
			p.divByWord(s, args[0], q.Form, nat(s.Args[0]))
			return
		}
		if c := p.pl.Const[p.pl.Res(s.Args[1])]; c != nil && c.Kind == core.KInt && c.Int&(c.Int-1) != 0 &&
			!nat(s.Args[0]) && !plantDivTI3 {
			p.divMagnitude(s, args[0], c.Int)
			return
		}
		u := map[ir.Op]string{ir.ODiv: "udiv", ir.ORem: "urem"}[s.Op]
		if !nat(s.Args[0]) || !nat(s.Args[1]) {
			u = map[ir.Op]string{ir.ODiv: "sdiv", ir.ORem: "srem"}[s.Op]
		}
		p.line("%s = %s i128 %s, %s", r, u, args[0], args[1])
	case ir.OMod:
		if d := p.pl.Const[p.pl.Res(s.Args[1])]; d == nil {
			q, ok := p.tg.Prims.Get(ir.TwoByOne)
			if !ok {
				p.fail("a residue of the double word by a word, and no 2-by-1 division on target %s", p.tg.Name)
				return
			}
			p.imports(q)
			p.divByWord(s, args[0], q.Form, nat(s.Args[0]))
			return
		}
		if c := p.pl.Const[p.pl.Res(s.Args[1])]; c != nil && c.Kind == core.KInt && c.Int&(c.Int-1) != 0 &&
			!nat(s.Args[0]) && !plantDivTI3 {
			p.divMagnitude(s, args[0], c.Int)
			return
		}
		// the Euclidean residue by a positive constant: urem of a natural, and
		// otherwise srem lifted into [0, m)
		if nat(s.Args[0]) {
			p.line("%s = urem i128 %s, %s", r, args[0], args[1])
			break
		}
		t, n, a := "%"+p.fresh("dm"), "%"+p.fresh("dn"), "%"+p.fresh("da")
		p.line("%s = srem i128 %s, %s", t, args[0], args[1])
		p.line("%s = icmp slt i128 %s, 0", n, t)
		p.line("%s = add nsw i128 %s, %s", a, t, args[1])
		p.line("%s = select i1 %s, i128 %s, i128 %s", r, n, a, t)
	case ir.OAnd:
		p.line("%s = and i128 %s, %s", r, args[0], args[1])
	case ir.OOr:
		p.line("%s = or i128 %s, %s", r, args[0], args[1])
	case ir.OShl:
		// x·2^c by a constant c in [0, 127], the digits' composition among its uses (SelectDouble)
		p.line("%s = shl i128 %s, %s", r, args[0], args[1])
	case ir.OShr:
		sh := "ashr"
		if nat(s.Args[0]) {
			sh = "lshr"
		}
		p.line("%s = %s i128 %s, %s", r, sh, args[0], args[1])
	case ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe:
		pred := map[ir.Op]string{ir.OEq: "eq", ir.ONe: "ne", ir.OLt: "slt", ir.OLe: "sle", ir.OGt: "sgt", ir.OGe: "sge"}[s.Op]
		if nat(s.Args[0]) && nat(s.Args[1]) {
			// naturals, which may pass 2¹²⁷: the unsigned order
			pred = map[ir.Op]string{ir.OEq: "eq", ir.ONe: "ne", ir.OLt: "ult", ir.OLe: "ule", ir.OGt: "ugt", ir.OGe: "uge"}[s.Op]
		}
		p.line("%%v%d = icmp %s i128 %s, %s", s.Res[0], pred, args[0], args[1])
		return
	default:
		p.fail("(%s …) of the double word is not printed on LLVM", s.Op)
		return
	}
	if s.Mode != ir.MDouble {
		p.line("%%v%d = trunc i128 %s to i64", s.Res[0], r)
	}
}

// op is an integer operation, spelled by the target's form for it (plan.Form),
// with the flags the IR proved (llvm.md §5).
func (p *printer) op(s *ir.Stmt) {
	form := p.pl.Form(s)
	f := form[0]
	if s.Mode == ir.MTrap {
		f = form[1]
	}
	if f == "" {
		p.fail("the target has no spelling for (%s %s)", s.Op, s.Mode)
		return
	}
	if s.Mode == ir.MExact && !NoFlags {
		f = p.flags(s, f)
	}
	if !NoFlags {
		f = p.samesign(s, f)
	}
	p.expand(f, "expr", s.Res, s.Args)
}

// samesign is φ's second kind: LLVM's `icmp samesign`, which makes the result
// poison when the operands' signs differ, on a signed order whose operands
// the IR proves on one side of 0, both lo ≥ 0 or both hi < 0. Then a < b is
// the same relation read signed or unsigned, which is what the flag lets LLVM
// use. Ends are the IR_P types' and the literals' (lo, hi): a proven fact, so
// the flag adds no poison. Only the instruction that is the comparison, as
// `flags` does for arithmetic.
func (p *printer) samesign(s *ir.Stmt, f string) string {
	switch s.Op {
	case ir.OLt, ir.OLe, ir.OGt, ir.OGe:
	default:
		return f
	}
	if len(s.Args) != 2 || holes(f)['r'] || p.unsigned(s.Args[0]) || p.unsigned(s.Args[1]) {
		return f
	}
	word, rest, ok := strings.Cut(f, " ")
	if !ok || word != "icmp" || !strings.HasPrefix(rest, "s") {
		return f
	}
	a, b := s.Args[0], s.Args[1]
	nonneg := p.lo(a) >= 0 && p.lo(b) >= 0
	neg := p.hi(a) < 0 && p.hi(b) < 0
	if !(nonneg || neg || PlantSamesignAlways) || PlantNoSamesign {
		return f
	}
	return "icmp samesign " + rest
}

// PlantSamesignAlways writes samesign on every signed comparison, whatever its
// operands' signs: TestSamesignIsProvenOfItsOperands must see an answer change.
var PlantSamesignAlways bool

// PlantNoSamesign writes none, the printer before φ's second kind.
var PlantNoSamesign bool

// flags writes after an instruction's first word the flags the IR proved of
// this operation: `nsw`, the result inside the word, which is what `exact`
// means (ir.Decide); `nuw`, the same of the operands read as unsigned, from
// their proven ranges. `shl` takes them only where the bare instruction is the
// realization the IR chose, its count proven below 64 (ADR 0088). Only for the instruction that IS the operation: a form
// of several instructions (one naming its result) takes none.
func (p *printer) flags(s *ir.Stmt, f string) string {
	if holes(f)['r'] {
		return f
	}
	word, rest, ok := strings.Cut(f, " ")
	if !ok {
		return f
	}
	want := map[ir.Op]string{ir.OAdd: "add", ir.OSub: "sub", ir.OMul: "mul", ir.ONeg: "sub", ir.OShl: "shl"}[s.Op]
	if want == "" || word != want {
		return f
	}
	fl := "nsw"
	if plantNuwFault {
		return word + " nuw nsw " + rest
	}
	switch s.Op {
	case ir.OAdd, ir.OMul:
		if p.lo(s.Args[0]) >= 0 && p.lo(s.Args[1]) >= 0 {
			fl = "nuw nsw"
		}
	case ir.OShl:
		// a·2ᵏ inside the word with a ≥ 0 shifts out no set bit.
		if p.lo(s.Args[0]) >= 0 {
			fl = "nuw nsw"
		}
	case ir.OSub:
		// a − b leaves no unsigned wrap when 0 ≤ b ≤ a.
		// Asked of the ends themselves: two of them past 2⁵³ are one double, and 2⁶² − b had it with b to 2⁶² + 1 (reviewed-2026-12-25). PlantNuwByDoubles.
		lo, _ := p.ends(s.Args[0])
		_, hi := p.ends(s.Args[1])
		if p.lo(s.Args[1]) >= 0 && (lo != nil && hi != nil && lo.Cmp(hi) >= 0 || PlantNuwByDoubles && p.lo(s.Args[0]) >= p.hi(s.Args[1])) {
			fl = "nuw nsw"
		}
	}
	return word + " " + fl + " " + rest
}

// lo and hi are a value's proven ends, from its IR_P type, ±∞ when unbounded.
func (p *printer) lo(v ir.V) float64 {
	if p.unsigned(v) {
		return 0
	}
	if lo, _, ok := core.IntRangeBig(p.f.Types[v]); ok && lo != nil {
		f, _ := new(big.Float).SetInt(lo).Float64()
		return f
	}
	if d := p.pl.Const[p.pl.Res(v)]; d != nil && d.Kind == core.KInt {
		return float64(d.Int)
	}
	return math.Inf(-1)
}

func (p *printer) hi(v ir.V) float64 {
	if _, hi, ok := core.IntRangeBig(p.f.Types[v]); ok && hi != nil {
		f, _ := new(big.Float).SetInt(hi).Float64()
		return f
	}
	if d := p.pl.Const[p.pl.Res(v)]; d != nil && d.Kind == core.KInt {
		return float64(d.Int)
	}
	return math.Inf(1)
}

func (p *printer) call(s *ir.Stmt) {
	// a lending variant is its host's own call (plan.HostCall): its C
	// function's prototype, the lent table reached through E, never passed
	if h := plan.HostCall(p.tg, s); h.Name != s.Name {
		s = &h
	}
	q, ok := p.tg.Prims.Get(s.Name)
	if !ok || (q.Kind != "expr" && q.Kind != "stmt") {
		p.fail("(call %s) has no template on target %s", s.Name, p.tg.Name)
		return
	}
	if q.CSym != "" {
		p.cCall(q, s)
		return
	}
	if q.Form == "" {
		p.fail("(call %s) is realized by a term, which reached the printer unsubstituted (ir.RealizeOps)", s.Name)
		return
	}
	p.imports(q)
	// A PROGRAM FUNCTION WITH NO RESULT (ADR 0113: a kept definition that
	// writes its lent buffer and answers ()): its call is `call void`, which
	// LLVM names nothing, and the unit the IR binds is read by nothing
	if q.Program && q.Result == "" && len(q.Results) == 0 {
		p.lines(p.fill(q.Form, "", s.Args))
		return
	}
	if len(s.Res) > 1 && q.Kind != "stmt" {
		// A HOST OPERATION INTO A PRODUCT B₁ × … × Bₙ answers LLVM's aggregate
		// { ρB₁, …, ρBₙ }, and each result is its projection: extractvalue j,
		// the product's universal property.
		var ts []string
		for _, v := range s.Res {
			ts = append(ts, p.ty(v))
		}
		agg := "%" + p.fresh("agg")
		ty := "{ " + strings.Join(ts, ", ") + " }"
		text := p.fill(q.Form, agg, s.Args)
		if holes(q.Form)['r'] {
			p.lines(text)
		} else {
			p.line("%s = %s", agg, text)
		}
		for j, v := range s.Res {
			p.line("%%v%d = extractvalue %s %s, %d", v, ty, agg, j)
		}
		return
	}
	p.expand(q.Form, q.Kind, s.Res, s.Args)
}

// PlantRowsLengthOfFields gives C the number of a table of structs' fields for how many structs it has (TestATableOfRecordsIsCsArrayOfStructs).
var PlantRowsLengthOfFields bool

// PlantNoTableIsEight gives a host the address 8 for a table there is none of, as before (TestNoTableIsNull).
var PlantNoTableIsEight bool

// cCall prints a C function's call by its prototype (ADR 0094, llvm.md §6a):
// out ∘ F ∘ (in × … × in), each map the C ABI's for the declared set on this
// triple. `trunc` is exact on a narrow integer's set and `sext`/`zext` its
// embedding back; a C string's bytes are at s + 8, NUL-ended (§4).
func (p *printer) cCall(q emit.Prim, s *ir.Stmt) {
	var ops, tys []string
	// in, ADR 0094's argument conversion: a parameter by its C type, a table
	// of bytes decayed to its first element (s + 8, after the length, llvm.md
	// §4), a C string the same address with its NUL past the bytes.
	param := func(i int) string {
		ll, cross, _, _ := p.tg.CType(q.Args[i])
		v := p.val(s.Args[i])
		// A STRUCT BY VALUE (ADR 0129): its fresh copy's bytes as the triple's
		// ABI passes an aggregate, measured against clang. x86-64 (Win64): one
		// of 1, 2, 4 or 8 bytes in a register as the integer of its bytes, any
		// other by the copy's address. i686: the bytes on the stack, `byval`,
		// which is what clang's expansion into i32s and its `byval` both are.
		if containsIdx(q.ByValue, i) && !PlantByValueAsPointer {
			lay, err := p.tg.Layout(core.CellElem(q.Args[i]))
			if err != nil {
				p.fail("%v", err)
				return "ptr " + v
			}
			if p.x86() {
				ty := fmt.Sprintf("ptr byval([%d x i8]) align 4", lay.Size)
				tys = append(tys, ty)
				return ty + " " + v
			}
			switch lay.Size {
			case 1, 2, 4, 8:
				ty := fmt.Sprintf("i%d", 8*lay.Size)
				r := "%" + p.fresh("c")
				p.line("%s = load %s, ptr %s, align 1", r, ty, v)
				tys = append(tys, ty)
				return ty + " " + r
			}
			tys = append(tys, "ptr")
			return "ptr " + v
		}
		switch cross {
		case "trunc", "float":
			v = p.narrowed(cross, ll, v)
		case "cstr", "elems", "table":
			r := "%" + p.fresh("c")
			if containsIdx(q.OptArgs, i) && !PlantNoTableIsEight { // no table is C's NULL, and not the 8 its bytes would begin at
				no, at := "%"+p.fresh("c"), "%"+p.fresh("c")
				p.line("%s = icmp eq ptr %s, null", no, v)
				p.line("%s = getelementptr i8, ptr %s, i64 8", at, v)
				p.line("%s = select i1 %s, ptr null, ptr %s", r, no, at)
			} else {
				p.line("%s = getelementptr inbounds i8, ptr %s, i64 8", r, v)
			}
			v = r
		}
		tys = append(tys, ll)
		return ll + " " + v
	}
	// THE INTEGER CARRYING A POINTER (ADR 0084's P5, ADR 0141): the prototype
	// takes an integer here, SendMessageA's LPARAM, and the member passes a
	// pointer, &x, a struct's copy or a C string's bytes. The pointer is the
	// parameter's own C conversion, then converted to the integer, as C's cast.
	carried := func(c emit.CArg) string {
		v := strings.TrimPrefix(param(c.I), "ptr ")
		tys = tys[:len(tys)-1]
		ll, _, _, _ := p.tg.CType(c.Set)
		r := "%" + p.fresh("c")
		if ll == "ptr" { // the pointer an integer carries (ADR 0200)
			p.line("%s = inttoptr %s to ptr", r, v)
			tys = append(tys, "ptr")
			return "ptr " + r
		}
		p.line("%s = ptrtoint ptr %s to %s", r, v, ll)
		tys = append(tys, ll)
		return ll + " " + r
	}
	if q.CArgs == nil {
		for i := range s.Args {
			ops = append(ops, param(i))
		}
	}
	// THE ARGUMENTS AS TERMS over the parameters: elem(b, lo) is &b[lo], the
	// decayed table offset by lo bytes, `inbounds` because the declaration's
	// `where` states lo <= len(b) (emit.boundsElem), so it lies in the region
	// or one past it; null is C's null pointer.
	fixed := -1 // how many are the prototype's own, where it ends in `...`
	for _, c := range q.CArgs {
		switch c.Kind {
		case emit.CParam:
			if c.Set != "" {
				ops = append(ops, carried(c))
				continue
			}
			ops = append(ops, param(c.I))
		case emit.CElem:
			b := param(c.I)
			r, at := "%"+p.fresh("c"), p.val(s.Args[c.J])
			if n, w := p.tg.CTable(q.Args[c.I]); n*w > 1 { // elements, each of so many bytes, and inside the table
				o := "%" + p.fresh("c")
				p.line("%s = mul nuw nsw i64 %s, %d", o, at, n*w)
				at = o
			}
			p.line("%s = getelementptr inbounds i8, %s, i64 %s", r, b, at)
			ops = append(ops, "ptr "+r)
		case emit.CNull:
			ops, tys = append(ops, "ptr null"), append(tys, "ptr")
		case emit.CMore:
			fixed = len(tys)
		case emit.CConst:
			// a family's member (ADR 0141): the constant, of the prototype's
			// type at its position
			ll, _, _, _ := p.tg.CType(c.Set)
			if PlantFamilyConstWord {
				ll = "i64"
			}
			ops, tys = append(ops, fmt.Sprintf("%s %d", ll, c.Val)), append(tys, ll)
		case emit.CStr:
			// a C string constant's bytes, past its table's length (ADR 0201)
			r := "%" + p.fresh("c")
			p.line("%s = getelementptr inbounds i8, ptr %s, i64 8", r, p.str(c.Str))
			ops, tys = append(ops, "ptr "+r), append(tys, "ptr")
		case emit.CRef:
			// &x: the struct's fresh copy, a reference, by its address (ADR 0130)
			if c.Set != "" {
				ops = append(ops, carried(c))
				continue
			}
			ops = append(ops, param(c.I))
		case emit.CCtx:
			// ctx(f): the callback's environment E, by its address (ADR 0143)
			ops, tys = append(ops, "ptr "+p.envOf[s.Args[c.I]]), append(tys, "ptr")
		case emit.CDiff:
			// hi − lo, a segment's length (ADR 0132), as the C integer of K bits
			r := "%" + p.fresh("c")
			p.line("%s = sub i64 %s, %s", r, p.val(s.Args[c.I]), p.val(s.Args[c.J]))
			ty := fmt.Sprintf("i%d", c.K)
			if c.K < 64 {
				t := "%" + p.fresh("c")
				p.line("%s = trunc i64 %s to %s", t, r, ty)
				r = t
			}
			ops, tys = append(ops, ty+" "+r), append(tys, ty)
		case emit.CLen:
			// len(s): the length the table holds at its address (§4), as the
			// C integer of J bits its `where` bounds it in (ADR 0132)
			r := "%" + p.fresh("c")
			p.line("%s = load i64, ptr %s, align 8", r, p.val(s.Args[c.I]))
			if n, _ := p.tg.CTable(q.Args[c.I]); n > 1 && !PlantRowsLengthOfFields { // the table holds n values an element, side by side
				d := "%" + p.fresh("c")
				p.line("%s = udiv exact i64 %s, %d", d, r, n)
				r = d
			}
			ty := fmt.Sprintf("i%d", c.J)
			if c.J < 64 {
				t := "%" + p.fresh("c")
				p.line("%s = trunc i64 %s to %s", t, r, ty)
				r = t
			}
			ops, tys = append(ops, ty+" "+r), append(tys, ty)
		}
	}
	ret, cross, signed := "void", "", false
	if q.Kind != "stmt" {
		ret, cross, signed, _ = p.tg.CType(q.Result)
	}
	// A STRUCT ANSWERED (ADR 0291), into the caller's cell: of 1, 2, 4 or 8 bytes it is in the registers, as the integer of its bytes, and of any other size C writes it through a hidden first argument, on both triples (measured against clang).
	into := ""
	if q.StructRet {
		at := len(s.Args) - 1
		lay, err := p.tg.Layout(core.CellElem(q.Args[at]))
		if err != nil {
			p.fail("%v", err)
			return
		}
		cell := p.val(s.Args[at])
		if n := lay.Size; (n == 1 || n == 2 || n == 4 || n == 8) && !PlantStructAnsweredByAddress {
			ret, into = fmt.Sprintf("i%d", 8*n), cell
		} else {
			if q.CConv == "stdcall" && p.x86() {
				p.fail("%s answers a struct through a hidden argument, stdcall on i686, whose exported name is not known to count it", core.ShowName(s.Name))
				return
			}
			ty := fmt.Sprintf("ptr sret([%d x i8]) align %d", n, lay.Align)
			ops, tys = append([]string{ty + " " + cell}, ops...), append([]string{ty}, tys...)
			if fixed >= 0 {
				fixed++
			}
		}
	}
	// A FUNCTION OF ANY NUMBER OF ARGUMENTS IS CALLED AT ITS OWN TYPE, `i32 (ptr, i64, ptr, ...)`: the ABI passes what the prototype does not name in another way (Win64 a double in the integer register too), and LLVM
	// does so where the type says it. PlantMoreSaidFixed.
	sort := ret
	if fixed >= 0 && !PlantMoreSaidFixed {
		tys = append(tys[:fixed:fixed], "...")
		sort = fmt.Sprintf("%s (%s)", ret, strings.Join(tys, ", "))
	}
	// WHAT THE PROTOTYPE DOES NOT SAY, THE TRIPLE DOES: a DLL's function is
	// imported on Windows, and `stdcall` is a convention only on i686.
	storage, cc := "", ""
	if strings.Contains(p.tg.Triple, "-windows") {
		storage = "dllimport "
	}
	if q.CConv == "stdcall" && p.x86() {
		cc = "x86_stdcallcc "
	}
	callee := ""
	if q.CAt != nil { // through an address: each word read at its place, the last the function's (com-research §4)
		at := p.val(s.Args[q.COf])
		for _, k := range q.CAt {
			if k != 0 && !PlantTableAtItsStart {
				r := "%" + p.fresh("c")
				p.line("%s = getelementptr ptr, ptr %s, i64 %d", r, at, k)
				at = r
			}
			r := "%" + p.fresh("c")
			p.line("%s = load ptr, ptr %s", r, at)
			at = r
		}
		callee = at
	} else {
		sym := p.tg.CName(q)
		if sym != q.CSym {
			sym = strconv.Quote(sym)
		}
		p.tg.Printed().LLVMImports[fmt.Sprintf("declare %s%s%s @%s(%s)", storage, cc, ret, sym, strings.Join(tys, ", "))] = true
		callee = "@" + sym
	}
	call := fmt.Sprintf("call %s%s %s(%s)", cc, sort, callee, strings.Join(ops, ", "))
	// A CALLBACK WITH NO CONTEXT WORD finds E through its slot (fn.go):
	// written here, and restored after, so a nested call sees its own
	var restore []string
	for _, a := range s.Args {
		if g, ok := p.slotOf[a]; ok {
			old := "%" + p.fresh("old")
			p.line("%s = load ptr, ptr %s", old, g)
			if !PlantSlotUnwritten {
				p.line("store ptr %s, ptr %s", p.envOf[a], g)
			}
			restore = append(restore, fmt.Sprintf("store ptr %s, ptr %s", old, g))
		}
	}
	defer func() {
		for _, r := range restore {
			p.line("%s", r)
		}
	}()
	switch {
	case into != "":
		r := "%" + p.fresh("c")
		p.line("%s = %s", r, call)
		p.line("store %s %s, ptr %s, align 1", ret, r, into)
	case ret == "void" || len(s.Res) == 0:
		p.line("%s", call)
	case cross == "trunc" || cross == "float":
		r := "%" + p.fresh("c")
		p.line("%s = %s", r, call)
		p.widened(s.Res[0], cross, ret, signed, r)
	default:
		p.line("%%v%d = %s", s.Res[0], call)
	}
}

// PlantMoreSaidFixed calls a function of any number of arguments as one of those it is given, as a declaration without the `...` is: a double is read as 0 (TestACFunctionOfAnyNumberOfArguments).
var PlantMoreSaidFixed bool

// PlantTableAtItsStart reads each word of a call's path at its table's start, whatever its place (TestAFunctionIsCalledThroughItsAddress).
var PlantTableAtItsStart bool

// PlantStructAnsweredByAddress has C write every struct it answers through a hidden argument, whatever its size (TestACFunctionAnswersAStruct).
var PlantStructAnsweredByAddress bool

// x86 says that the triple is i686's.
func (p *printer) x86() bool {
	return strings.HasPrefix(p.tg.Triple, "i686-") || strings.HasPrefix(p.tg.Triple, "i386-")
}

func (p *printer) imports(q emit.Prim) {
	if q.Import != "" {
		p.tg.Printed().LLVMImports[q.Import] = true
	}
	for _, x := range q.Externs {
		p.tg.Printed().LLVMImports[x] = true
	}
}

// expand prints one template (llvm.md §6). An expression's template is its
// instruction's right-hand side, unless it names its result, when it is the
// instructions themselves; a statement's is its instructions, and its value is
// its first argument (plan's alias).
func (p *printer) expand(form, kind string, res, args []ir.V) {
	dst := ""
	if kind != "stmt" && len(res) == 1 {
		dst = fmt.Sprintf("%%v%d", res[0])
	}
	text := p.fill(form, dst, args)
	if kind != "stmt" && !holes(form)['r'] {
		if dst == "" {
			p.fail("an expression template with no result")
			return
		}
		p.line("%s = %s", dst, text)
		return
	}
	p.lines(text)
}

// lines prints a filled template of several instructions, a label as a label.
func (p *printer) lines(text string) {
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case strings.HasSuffix(l, ":") && !strings.ContainsAny(l, " ="):
			p.label(strings.TrimSuffix(l, ":"))
		default:
			p.line("%s", l)
		}
	}
}

// holes reports which kinds of hole a template has: 'r' its result.
func holes(form string) map[byte]bool {
	out := map[byte]bool{}
	for i := 0; i+1 < len(form); i++ {
		if form[i] != '%' {
			continue
		}
		i++
		out[form[i]] = true
	}
	return out
}

// fill expands a template's holes (core/jreadtarget.go's numbered holes): `%%`
// a `%`; `%r` the result; `%u` the expansion's number, `.N`; `%N` and `%{N}`
// operand N typed, `i64 %v3`; `%vN` its value alone.
func (p *printer) fill(form, dst string, args []ir.V) string {
	p.n++
	u := fmt.Sprintf(".%d", p.n)
	var b strings.Builder
	operand := func(i int) (int, int, bool) { // the operand number at form[i:], and its length
		if i < len(form) && form[i] == '{' {
			j := strings.IndexByte(form[i:], '}')
			if j < 0 {
				return 0, 0, false
			}
			n, err := strconv.Atoi(form[i+1 : i+j])
			return n, j + 1, err == nil
		}
		if i < len(form) && form[i] >= '1' && form[i] <= '9' {
			return int(form[i] - '0'), 1, true
		}
		return 0, 0, false
	}
	pick := func(n int) (ir.V, bool) {
		if n < 1 || n > len(args) {
			p.fail("template %q names operand %d of %d", form, n, len(args))
			return 0, false
		}
		return args[n-1], true
	}
	next := 0
	for i := 0; i < len(form); i++ {
		if form[i] != '%' || i+1 >= len(form) {
			b.WriteByte(form[i])
			continue
		}
		i++
		switch c := form[i]; {
		case c == '%':
			b.WriteByte('%')
		case c == 'r':
			// `%r0` is `%r` at arity one: a write-borrow's declaration names its
			// result after the handed-back buffer, which is the argument's own
			// storage (ADR 0070), so the call has one result (ADR 0112's ReadFile).
			b.WriteString(dst)
			if i+1 < len(form) && form[i+1] == '0' {
				i++
			}
		case c == 'u':
			b.WriteString(u)
		case c == 's':
			if v, ok := pick(next + 1); ok {
				b.WriteString(p.typed(v))
			}
			next++
		case c == 'v':
			if n, w, ok := operand(i + 1); ok {
				if v, ok := pick(n); ok {
					b.WriteString(p.val(v))
				}
				i += w
			} else {
				p.fail("template %q: %%v names no operand", form)
			}
		default:
			if n, w, ok := operand(i); ok {
				if v, ok := pick(n); ok {
					b.WriteString(p.typed(v))
				}
				i += w - 1
			} else {
				p.fail("template %q: %%%c is not a hole on LLVM", form, c)
			}
		}
	}
	return b.String()
}

// ---------------------------------------------------------------- tables

// table writes the length of a table of n elements for v's type into its
// storage: the value `alloc` answered, an operation of the IR on a target that
// realizes the allocator by a term (ADR 0092, ir/storage.go), or else the
// target's allocator template (emit.FindAlloc), zero on creation either way.
func (p *printer) table(v ir.V, n string, store []ir.V) string {
	if len(store) == 1 {
		t := p.val(store[0])
		p.line("store i64 %s, ptr %s", n, t)
		return t
	}
	q, ok := p.tg.FindAlloc()
	if !ok {
		p.fail("this target declares no allocator, so a table has no memory (docs/spec/tables.md §10)")
		return "null"
	}
	p.imports(q)
	if q.Form == "" {
		p.fail("a table has no storage: the allocator is a term, and ir.Storage gave this one none (ADR 0092)")
		return "null"
	}
	w := ir.ElemBytes(p.tg, p.f.Types[p.pl.Res(v)])
	bytes := "%" + p.fresh("n")
	p.line("%s = mul i64 %s, %d", bytes, n, w)
	total := "%" + p.fresh("n")
	p.line("%s = add i64 %s, 8", total, bytes)
	t := "%" + p.fresh("t")
	for _, l := range strings.Split(p.fillRaw(q.Form, t, "i64 "+total), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case strings.HasSuffix(l, ":") && !strings.ContainsAny(l, " ="):
			p.label(strings.TrimSuffix(l, ":"))
		case !holes(q.Form)['r']:
			p.line("%s = %s", t, l)
		default:
			p.line("%s", l)
		}
	}
	p.line("store i64 %s, ptr %s", n, t)
	return t
}

// fillOps fills a template whose operands are already spelled, typed: `%N`
// operand N, `%vN` its value alone, `%r` the result, `%u` the expansion's
// number.
func (p *printer) fillOps(form, dst string, ops []string) string {
	p.n++
	pairs := []string{"%%", "%", "%r", dst, "%u", fmt.Sprintf(".%d", p.n)}
	for i := len(ops); i >= 1; i-- {
		v := ops[i-1]
		pairs = append(pairs, fmt.Sprintf("%%{%d}", i), v, fmt.Sprintf("%%v%d", i), v[strings.LastIndexByte(v, ' ')+1:], fmt.Sprintf("%%%d", i), v)
	}
	return strings.NewReplacer(pairs...).Replace(form)
}

// fillRaw fills a template whose one operand is already spelled.
func (p *printer) fillRaw(form, dst, op string) string {
	p.n++
	u := fmt.Sprintf(".%d", p.n)
	r := strings.NewReplacer("%%", "%", "%r", dst, "%u", u, "%v1", strings.TrimPrefix(op, "i64 "), "%1", op, "%s", op)
	return r.Replace(form)
}

// elemExt is the extension a narrow element is read by: its carrier's sign.
func (p *printer) elemExt(tab ir.V) string {
	if r, ok := p.tg.ElemRepr(ir.ElemOf(p.tg, p.f.Types[p.pl.Res(tab)])); ok && r.Lo < 0 && !PlantElemUnsigned {
		return "sext"
	}
	return "zext"
}

// PlantElemUnsigned reads every narrow element unsigned: -1 held in an i16 is then 65535
// (TestAnElementIsHeldInItsCarrier).
var PlantElemUnsigned bool

// alignOf is what an access of a table's element states of its address, beside its type's
// own alignment: a double word lies past the length, at a multiple of 8 and not of 16.
func alignOf(et string) string {
	if et == "i128" {
		return ", align 8"
	}
	return ""
}

// addr is the element i's address: past the 8-byte length, then i elements
// of the table's width. `inbounds` is the index's obligation, 0 ≤ i < len t,
// which the IR proved (refinements.md §3a: `-checked` never clears it).
func (p *printer) addr(tab ir.V, i, et string) string {
	d := "%" + p.fresh("d")
	inb := " inbounds"
	if NoFlags {
		inb = ""
	}
	p.line("%s = getelementptr%s i8, ptr %s, i64 8", d, inb, p.val(tab))
	e := "%" + p.fresh("e")
	p.line("%s = getelementptr%s %s, ptr %s, i64 %s", e, inb, et, d, i)
	return e
}

func (p *printer) index(s *ir.Stmt) {
	et, _ := p.elem(s.Args[0])
	e := p.addr(s.Args[0], p.as(s.Args[1], "i64"), et)
	res := fmt.Sprintf("%%v%d", s.Res[0])
	if isFloatMemory(et) {
		f := "%" + p.fresh("f")
		p.line("%s = load %s, ptr %s", f, et, e)
		p.line("%s = fpext %s %s to double", res, et, f)
		return
	}
	if et != "i8" && et != "i16" && et != "i32" {
		if et == "i64" && p.s32(s.Res[0]) {
			// a word element proven in S₃₂, truncated exactly (ADR 0127)
			w := "%" + p.fresh("ld")
			p.line("%s = load i64, ptr %s", w, e)
			p.line("%s = trunc i64 %s to i32", res, w)
			return
		}
		p.line("%s = load %s, ptr %s%s", res, et, e, alignOf(et))
		return
	}
	b := "%" + p.fresh("b")
	ty := p.ty(s.Res[0])
	if ty == et {
		p.line("%s = load %s, ptr %s", res, et, e) // a scalar in S₃₂ of an i32 (ADR 0127)
		return
	}
	p.line("%s = load %s, ptr %s", b, et, e)
	if ty == "i1" {
		p.line("%s = icmp ne i8 %s, 0", res, b)
	} else {
		p.line("%s = %s %s %s to %s", res, p.elemExt(s.Args[0]), et, b, ty)
	}
}

func (p *printer) store(tab, i, v ir.V) { p.storeAt(tab, p.as(i, "i64"), v) }

// storeAt writes one element. A narrow one is narrowed: a Boolean widened to
// its byte, an integer truncated, exactly, since it is proven in the
// element's range.
func (p *printer) storeAt(tab ir.V, i string, v ir.V) {
	et, _ := p.elem(tab)
	e := p.addr(tab, i, et)
	x := p.val(v)
	switch {
	case isFloatMemory(et):
		z := "%" + p.fresh("z")
		p.line("%s = fptrunc double %s to %s", z, x, et)
		x = z
	case et == "i8" || et == "i16" || et == "i32":
		z := "%" + p.fresh("z")
		switch p.ty(v) {
		case "i1":
			p.line("%s = zext i1 %s to i8", z, x)
		case et:
			z = x
		default:
			p.line("%s = trunc %s %s to %s", z, p.ty(v), x, et)
		}
		x = z
	case et == "i64":
		x = p.as(v, "i64") // an i32 element widened by its sign (ADR 0127)
	case et == "i128":
		x = p.at128(v)
	}
	p.line("store %s %s, ptr %s%s", et, x, e, alignOf(et))
}

// isFloatMemory says that a table's elements are doubles held in a narrower format of LLVM's, each a number of it.
func isFloatMemory(et string) bool { return et == "float" || et == "half" || et == "bfloat" }

// tabulate is a rule's table: allocated, then each element stored by a loop
// over its indices, the body's yield its value.
func (p *printer) tabulate(s *ir.Stmt, x exits) {
	res, n, i := s.Res[0], s.Args[0], s.Sub[0].Params[0]
	t := p.table(res, p.as(n, "i64"), s.Store)
	p.names[res] = t
	// THE INDEX is held as its range is (ADR 0127): [0, len) is S₃₂'s on a
	// triple whose address space is 2³¹ bytes
	it := p.ty(i)
	cmpTy := it
	if it == "i32" && (!p.s32(n) || len(s.Sub) > 1 && !p.s32(s.Args[1])) {
		cmpTy = "i64" // n may be 2³¹, which no i32 holds: compared at the word
	}
	bound := p.as(n, cmpTy)
	if len(s.Sub) > 1 { // ITS TWO PARTS, the second from where the first ends (ir.SplitRules)
		first, m := "%"+p.fresh("c"), "%"+p.fresh("m")
		p.line("%s = icmp slt %s %s, %s", first, cmpTy, p.as(s.Args[1], cmpTy), bound)
		p.line("%s = select i1 %s, %s %s, %s %s", m, first, cmpTy, p.as(s.Args[1], cmpTy), cmpTy, bound)
		p.line("store %s 0, ptr %s", it, p.slot(i))
		p.entries(s, 0, it, cmpTy, m, x)
		j := s.Sub[1].Params[0]
		p.line("store %s %%v%d, ptr %s", it, i, p.slot(j))
		p.entries(s, 1, it, cmpTy, bound, x)
		return
	}
	p.line("store %s 0, ptr %s", it, p.slot(i))
	p.entries(s, 0, it, cmpTy, bound, x)
}

// entries is the loop over the indices a rule's part has below bound, from what its index's slot holds.
func (p *printer) entries(s *ir.Stmt, part int, it, cmpTy, bound string, x exits) {
	res, i := s.Res[0], s.Sub[part].Params[0]
	iv := fmt.Sprintf("%%v%d", i)
	head, body, next, done := p.fresh("tab"), p.fresh("tabbody"), p.fresh("tabnext"), p.fresh("tabdone")
	p.line("br label %%%s", head)
	p.label(head)
	p.load([]ir.V{i})
	c := "%" + p.fresh("c")
	if cmpTy != it {
		w := "%" + p.fresh("w")
		p.line("%s = sext i32 %s to i64", w, iv)
		iv = w
	}
	p.line("%s = icmp slt %s %s, %s", c, cmpTy, iv, bound)
	p.line("br i1 %s, label %%%s, label %%%s", c, body, done)
	p.label(body)
	p.region(s.Sub[part], exits{brk: x.brk, cont: x.cont, tab: &tabulate{tab: res, idx: i, next: next}})
	p.label(next)
	k := "%" + p.fresh("k")
	p.line("%s = add nuw nsw %s %%v%d, 1", k, it, i)
	p.line("store %s %s, ptr %s", it, k, p.slot(i))
	p.line("br label %%%s", head)
	p.label(done)
}

// PlantCalleePrintedEach prints a function again for each that calls it, and the program's text says it as often (TestAFunctionIsWrittenOnce).
var PlantCalleePrintedEach bool

// Callees prints the program functions f calls (ADR 0101), each from a clone
// of its built function, so a cached callee is never changed: their LLVM
// definitions by name, and their IR_P functions for the program's text. Those
// in known are printed already, by another function that calls them.
func Callees(tg *emit.Target, f *ir.Func, known map[string]bool) (map[string]string, []*ir.Func, error) {
	codes := map[string]string{}
	var funcs []*ir.Func
	for _, c := range ir.Callees(tg, f) {
		if known[c.Name] && !PlantCalleePrintedEach {
			continue
		}
		cl := c.Clone()
		// numbered as its text is (ADR 0038): printing the text read back writes this code
		ir.Canonicalize(cl)
		code, err := FromFunc(tg, cl)
		if err != nil {
			return nil, nil, err
		}
		codes[cl.Name] = code
		funcs = append(funcs, cl)
	}
	return codes, funcs, nil
}

// CallbackWrapper is the function the host calls for the lifted function
// impl, whose definition def is (llvm.md §6c): at the claim's convention, its
// parameters C's types in C's order, each widened to the IR's type (zext for
// an unsigned C type, sext for a signed one), the call, and the result
// truncated to the C result's type.
func CallbackWrapper(tg *emit.Target, def, impl string, info ir.CallbackInfo) (string, error) {
	line, _, _ := strings.Cut(def, "\n")
	// cut at the function's own name: its result may carry an attribute with
	// parentheses of its own, `range(i64 …) i64 @f(`
	head, params, ok := strings.Cut(line, " "+Name(impl)+"(")
	if !ok || !strings.HasPrefix(head, "define ") {
		return "", fmt.Errorf("callback %s: no definition in %q", impl, line)
	}
	fs := strings.Fields(head)
	ret := fs[len(fs)-1]
	params, _, _ = strings.Cut(params, ") #")
	var tys []string
	depth, start := 0, 0
	for i := 0; i <= len(params); i++ {
		if i < len(params) && params[i] == '(' {
			depth++
		} else if i < len(params) && params[i] == ')' {
			depth--
		}
		if i == len(params) || params[i] == ',' && depth == 0 {
			if p := strings.Fields(params[start:i]); len(p) > 0 {
				tys = append(tys, p[0])
			}
			start = i + 1
		}
	}
	if len(tys) != len(info.CParams) {
		return "", fmt.Errorf("callback %s takes %d parameter(s), and its C signature %d", impl, len(tys), len(info.CParams))
	}
	cc := ""
	if info.Conv == "stdcall" && (strings.HasPrefix(tg.Triple, "i686-") || strings.HasPrefix(tg.Triple, "i386-")) {
		cc = "x86_stdcallcc "
	}
	var b strings.Builder
	var cps []string
	args := make([]string, len(tys))
	for k, c := range info.CParams {
		cps = append(cps, fmt.Sprintf("%s %%a%d", c.LL, k))
	}
	cret := info.CResult.LL
	fmt.Fprintf(&b, "define internal %s%s %s(%s) #0 {\nentry:\n", cc, cret, Name(impl+ir.WrapperSuffix), strings.Join(cps, ", "))
	for k, c := range info.CParams {
		i := info.Order[k]
		v := fmt.Sprintf("%%a%d", k)
		if c.LL != tys[i] {
			op := "zext"
			if c.Signed {
				op = "sext"
			}
			if tys[i] == "double" {
				op = "fpext"
			}
			if c.LL == "ptr" || tys[i] == "ptr" {
				return "", fmt.Errorf("callback %s: parameter %d is %s in C and %s here", impl, i, c.LL, tys[i])
			}
			fmt.Fprintf(&b, "  %%b%d = %s %s %s to %s\n", k, op, c.LL, v, tys[i])
			v = fmt.Sprintf("%%b%d", k)
		}
		args[i] = tys[i] + " " + v
	}
	call := fmt.Sprintf("call %s %s(%s)", ret, Name(impl), strings.Join(args, ", "))
	switch {
	case cret == "void":
		fmt.Fprintf(&b, "  %s\n  ret void\n}\n", call)
	case cret == ret:
		fmt.Fprintf(&b, "  %%r = %s\n  ret %s %%r\n}\n", call, ret)
	default:
		op := "trunc"
		if ret == "double" {
			op = "fptrunc"
		}
		fmt.Fprintf(&b, "  %%r = %s\n  %%c = %s %s %%r to %s\n  ret %s %%c\n}\n", call, op, ret, cret, cret)
	}
	return b.String(), nil
}

// RuntimeEntry is a runtime function's entry at the symbol a code generator
// calls (ADR 0123): `define CC RET @"\01SYM"(…)`, calling the export def
// defines with its arguments. \01 keeps the symbol as written, with no `_`
// prefix or `@n` decoration, as LLVM's own libcalls are named. Only the types
// and names of def's parameters are read, so the entry is the export's
// function at another convention, and LLVM inlines the one into the other.
func RuntimeEntry(def, sym, cc string) (string, error) {
	line, _, _ := strings.Cut(def, "\n")
	head, params, ok := strings.Cut(line, "(")
	if !ok || !strings.HasPrefix(head, "define ") {
		return "", fmt.Errorf("runtime entry %s: no definition in %q", sym, line)
	}
	fs := strings.Fields(head)
	impl, ret := fs[len(fs)-1], fs[len(fs)-2]
	params, _, _ = strings.Cut(params, ") #")
	var tys, names []string
	depth, start := 0, 0
	for i := 0; i <= len(params); i++ {
		if i < len(params) && params[i] == '(' {
			depth++
		} else if i < len(params) && params[i] == ')' {
			depth--
		}
		if i == len(params) || params[i] == ',' && depth == 0 {
			p := strings.Fields(params[start:i])
			start = i + 1
			if len(p) == 0 {
				continue
			}
			tys, names = append(tys, p[0]), append(names, p[len(p)-1])
		}
	}
	args := make([]string, len(tys))
	for i := range tys {
		args[i] = tys[i] + " " + names[i]
	}
	a := strings.Join(args, ", ")
	return fmt.Sprintf("define %s %s @\"\\01%s\"(%s) #0 {\nentry:\n  %%r = call %s %s(%s)\n  ret %s %%r\n}\n",
		cc, ret, sym, a, ret, impl, a, ret), nil
}

// containsIdx reports i in xs.
func containsIdx(xs []int, i int) bool {
	for _, x := range xs {
		if x == i {
			return true
		}
	}
	return false
}

// PlantByValueAsPointer passes a by-value struct as its copy's address, the
// _In_ form: PtInRect then reads the address as its point
// (TestAStructIsPassedByValue).
var PlantByValueAsPointer bool

// PlantCPUUnprinted prints no target's CPU (TestATargetsCPUIsInItsModule).
var PlantCPUUnprinted bool

// PlantFamilyConstWord types a family member's constant as the word, not as the
// prototype's parameter at its position: on i686 the stdcall frame is then
// wider than the callee pops (TestAFamilyIsOneDeclarationPerMember).
var PlantFamilyConstWord bool

// PlantSlotUnwritten leaves a callback's slot as it was before the call, null
// at the first: the λ then loads its captures through a null pointer and the
// program crashes (TestACallbackCapturesItsEnvironmentThroughTheContextWord).
var PlantSlotUnwritten bool

// PlantCellSetDropped prints no store for a λ's write of its caller's cell:
// the caller reads the cell unchanged (TestACellWrittenInACallbackOnEveryTarget).
var PlantCellSetDropped bool

// divMagnitude is x / d, x % d or x mod d of the double word by a constant d
// that is not a power of two, x signed: LLVM's UNSIGNED division of the
// magnitude, the sign put back by truncation and `mod` lifted into [0, d).
// LLVM lowers an unsigned i128 division by a constant to multiplications by
// its reciprocal on x86-64 and expands it inline on i686, with no call, and
// its signed one to __divti3 and __modti3 on x86-64, which no windows program
// links (no C runtime): measured, clang 23, -O2. A quotient of magnitudes
// has no precondition, so the quotient need not be a word's.
func (p *printer) divMagnitude(s *ir.Stmt, x string, d int64) {
	neg, mag, m := "%"+p.fresh("dsg"), "%"+p.fresh("dmag"), "%"+p.fresh("dng")
	p.line("%s = icmp slt i128 %s, 0", neg, x)
	p.line("%s = sub i128 0, %s", m, x)
	p.line("%s = select i1 %s, i128 %s, i128 %s", mag, neg, m, x)
	op := "udiv"
	if s.Op != ir.ODiv {
		op = "urem"
	}
	w, v := "%"+p.fresh("dq"), "%"+p.fresh("dqv")
	p.line("%s = %s i128 %s, %d", w, op, mag, d)
	if s.Mode == ir.MDouble { // a quotient kept in two words: the sign put back on both
		n := "%" + p.fresh("dvn")
		p.line("%s = sub i128 0, %s", n, w)
		p.line("%s = select i1 %s, i128 %s, i128 %s", fmt.Sprintf("%%v%d", s.Res[0]), neg, n, w)
		return
	}
	p.line("%s = trunc i128 %s to i64", v, w)
	res := fmt.Sprintf("%%v%d", s.Res[0])
	n := "%" + p.fresh("dvn")
	p.line("%s = sub i64 0, %s", n, v)
	if s.Op != ir.OMod {
		p.line("%s = select i1 %s, i64 %s, i64 %s", res, neg, n, v)
		return
	}
	// x < 0: x mod d = d − r where r ≠ 0, and 0 where r = 0
	nz, both, lift := "%"+p.fresh("dnz"), "%"+p.fresh("dnb"), "%"+p.fresh("dlf")
	p.line("%s = icmp ne i64 %s, 0", nz, v)
	p.line("%s = and i1 %s, %s", both, neg, nz)
	p.line("%s = sub i64 %d, %s", lift, d, v)
	p.line("%s = select i1 %s, i64 %s, i64 %s", res, both, lift, v)
}

// divByWord is x / w, x % w or x mod w of the double word by a run-time word w ≥ 1 (ir's dividesByWord): the short division of the magnitude's two digits. Where the quotient is a digit, its type or Digit saying so, the
// high digit is below w and one 2-by-1 division is all; else the high digit is divided first, and its remainder is below w. The sign is put back by truncation, `mod` lifted into [0, w).
func (p *printer) divByWord(s *ir.Stmt, x, form string, nat bool) {
	t := func(name string) string { return "%" + p.fresh(name) }
	res, w := fmt.Sprintf("%%v%d", s.Res[0]), p.val(s.Args[1])
	neg, mag := "", x
	if !nat {
		m := t("dng")
		neg, mag = t("dsg"), t("dmag")
		p.line("%s = icmp slt i128 %s, 0", neg, x)
		p.line("%s = sub i128 0, %s", m, x)
		p.line("%s = select i1 %s, i128 %s, i128 %s", mag, neg, m, x)
	}
	lo, h, hi, qr := t("dl"), t("dh"), t("dhi"), t("dqr")
	p.line("%s = trunc i128 %s to i64", lo, mag)
	p.line("%s = lshr i128 %s, 64", h, mag)
	p.line("%s = trunc i128 %s to i64", hi, h)
	top := hi
	if s.Mode == ir.MDouble || s.Op != ir.ODiv && !(s.Digit && nat) {
		hi = t("dhr")
		p.line("%s = urem i64 %s, %s", hi, top, w)
	}
	p.line("%s = %s", qr, p.fillOps(form, qr, []string{"i64 " + lo, "i64 " + hi, p.typed(s.Args[1])}))
	part := map[bool]int{true: 0, false: 1}[s.Op == ir.ODiv]
	if nat && s.Mode != ir.MDouble {
		p.line("%s = extractvalue { i64, i64 } %s, %d", res, qr, part)
		return
	}
	v := t("dqv")
	p.line("%s = extractvalue { i64, i64 } %s, %d", v, qr, part)
	if s.Mode == ir.MDouble {
		th, wh, sh, wl, q := t("dtq"), t("dwh"), t("dsh"), t("dwl"), t("dq")
		p.line("%s = udiv i64 %s, %s", th, top, w)
		p.line("%s = zext i64 %s to i128", wh, th)
		p.line("%s = shl nuw i128 %s, 64", sh, wh)
		p.line("%s = zext i64 %s to i128", wl, v)
		if nat {
			p.line("%s = or disjoint i128 %s, %s", res, sh, wl)
			return
		}
		n := t("dvn")
		p.line("%s = or disjoint i128 %s, %s", q, sh, wl)
		p.line("%s = sub i128 0, %s", n, q)
		p.line("%s = select i1 %s, i128 %s, i128 %s", res, neg, n, q)
		return
	}
	n := t("dvn")
	if s.Op == ir.OMod {
		nz, both := t("dnz"), t("dnb")
		p.line("%s = icmp ne i64 %s, 0", nz, v)
		p.line("%s = and i1 %s, %s", both, neg, nz)
		p.line("%s = sub i64 %s, %s", n, w, v)
		neg = both
	} else {
		p.line("%s = sub i64 0, %s", n, v)
	}
	p.line("%s = select i1 %s, i64 %s, i64 %s", res, neg, n, v)
}

// plantDivTI3 prints a signed quotient of the double word by any constant as
// LLVM's own signed i128 division, as before: by 7 it is __divti3, which
// windows does not link (TestASignedQuotientOfEIsTheMagnitudes).
var plantDivTI3 bool

// PlantDivTI3 sets plantDivTI3, for the tests of other packages.
func PlantDivTI3(on bool) { plantDivTI3 = on }
