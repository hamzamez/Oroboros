package llvm

import (
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/ir"
)

// ALGORITHM M'S ROW AS TWO CARRY CHAINS (rowasm-research, hamza's Q1 in kernels-research §6, ADR 0249).
//
// The row d ← a·y + w on the digits [0, n), from a carry k₀, is the loop
//
//	loop (i, k, d):  i < n ->  t = a[ao + i] * y + w[wo + i] + k  (the double word);  d[do + i] := t & (B − 1);
//	                           continue(i + 1, t >> 64, d)
//	                 else   ->  (its exit, printed as written)
//
// a fold whose state is one word k ∈ [0, B), since t ≤ B² − 1 where the digits, y and k are in [0, B). w is
//
//   - d itself, read where it is written: the product's row, o += y·a·B^j;
//   - d with both digits complemented, x̄ = B − 1 − x: o −= y·a·B^j, since the low digits of o − y·a are the complement of those of ō + y·a,
//     and the last carry is what the next digit of o loses. It is Algorithm D's row;
//   - another table, or its digits' complements: s + a·y and the difference a·y − s, the ring's multiply-accumulate by a word;
//   - nothing: the product by a word, a·y.
//
// With aᵢ·y = H·B + L the digit is (L + H' + c) + wᵢ + e, two full adders (ADR 0108's φ, twice) whose carries c and e are CF's and OF's:
// MULX, ADCX and ADOX, which LLVM never selects (kernels-research §7). Where IR_P's text is that loop and nothing more, its digits words
// of tables of 64-bit elements on x86_64, the printer runs the row as one inline assembly block before the loop's head, on a machine whose
// CPUID says BMI2 and ADX, and stores the loop's state at its end (i = n, k the last carry): the loop's own test then takes its exit. On
// any other machine the loop runs as printed. The two compute one function: kᵢ = H_{i−1} + cᵢ + eᵢ by induction, each
// ⌊(the row so far) / B^i⌋ (TestTheRowIsTwoCarryChains).

// row is a recognized row: the loop's index, carry and destination by their places among its parameters, and what it reads from outside.
type row struct {
	ii, ki, oi    int  // i, k and d
	a, ao, oo, y  ir.V // the factor's table and its offset, the destination's offset, the factor y
	w, wo         ir.V // the addend's table and its offset where it is another table
	addend        int
	negIn, negOut bool // the addend's digits, and the destination's, taken through their complements
	bound         ir.V // n: i < n
}

const (
	addNone  = iota // a·y
	addSelf         // the destination's own digit
	addOther        // another table's
)

// PlantRowAsmSignUnread takes a row whose digits, factor or carry may be negative: MULX multiplies naturals, and a row of signed digits
// answers wrong (cmd/build's TestTheRowIsTwoCarryChains).
var PlantRowAsmSignUnread bool

// PlantRowAsmChainsCut prints the asm row with its counter compared, which clobbers CF and OF: the chains cut each turn, as
// rowbound's first form was.
var PlantRowAsmChainsCut bool

var twoTo64m1 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))

// rowOf recognizes loop s as the row.
func (p *printer) rowOf(s *ir.Stmt) (row, bool) {
	var r row
	if len(p.tg.Triple) < 6 || p.tg.Triple[:6] != "x86_64" || len(s.Sub) != 1 {
		return r, false
	}
	body := s.Sub[0]
	if body.T != ir.TBranch || len(body.Params) != len(s.Args) {
		return r, false
	}
	defs := p.rowDefs()
	param := map[ir.V]int{}
	for i, v := range body.Params {
		param[v] = i
	}
	// the test i < n, or i >= n with its arms the other way, in the body's statements, n from outside
	c := defs[body.Cond]
	if c == nil || (c.Op != ir.OLt && c.Op != ir.OGe) || len(c.Args) != 2 {
		return r, false
	}
	ii, isParam := param[c.Args[0]]
	if !isParam || p.inside(s, c.Args[1]) {
		return r, false
	}
	r.ii, r.bound = ii, c.Args[1]
	arm := body.Then // the continuing arm: i < n holds there
	if c.Op == ir.OGe {
		arm = body.Else
	}
	if arm.T != ir.TContinue || len(arm.Args) != len(body.Params) {
		return r, false
	}
	// what a value of the arm is, through its πs
	src := func(v ir.V) ir.V {
		for range 8 {
			found := false
			for _, pi := range arm.Pis {
				if pi.V == v {
					v, found = pi.Of, true
				}
			}
			if !found {
				return v
			}
		}
		return v
	}
	def := func(v ir.V) *ir.Stmt { return defs[v] }
	isI := func(v ir.V) bool { return src(v) == body.Params[r.ii] }
	// i + 1
	inc := def(arm.Args[r.ii])
	if inc == nil || inc.Op != ir.OAdd || len(inc.Args) != 2 || !isI(inc.Args[0]) || !p.isConst(inc.Args[1], 1) {
		return r, false
	}
	// the carry: t >> 64, t = s1 + k (the double word), s1 = a[ao + i] * y + o[oo + i]
	ki, oi := -1, -1
	for j := range body.Params {
		if j == r.ii {
			continue
		}
		d := def(arm.Args[j])
		switch {
		case d != nil && d.Op == ir.OShr && len(d.Args) == 2 && p.isConst(d.Args[1], 64):
			ki = j
		case d != nil && d.Op == ir.OSet:
			oi = j
		}
	}
	if ki < 0 || oi < 0 || len(body.Params) != 3 {
		return r, false
	}
	r.ki, r.oi = ki, oi
	t := def(arm.Args[ki]).Args[0]
	set := def(arm.Args[oi])
	ts := def(t)
	if ts == nil || ts.Op != ir.OAdd || len(ts.Args) != 2 {
		return r, false
	}
	s1 := ts.Args[0]
	if src(ts.Args[1]) != body.Params[ki] {
		if src(ts.Args[0]) != body.Params[ki] {
			return r, false
		}
		s1 = ts.Args[1]
	}
	// s1 is a[ao + i] * y, or that and the addend's digit
	prod := def(s1)
	var addend *ir.Stmt
	if prod != nil && prod.Op == ir.OAdd && len(prod.Args) == 2 {
		prod, addend = def(prod.Args[0]), def(prod.Args[1])
		if prod == nil || prod.Op != ir.OMul {
			prod, addend = addend, prod
		}
		if x := p.complemented(defs, addend); x != nil {
			addend, r.negIn = x, true
		}
		if addend == nil || addend.Op != ir.OIndex {
			return r, false
		}
	}
	if prod == nil || prod.Op != ir.OMul || len(prod.Args) != 2 {
		return r, false
	}
	// the destination is the buffer the loop carries, written at do + i with t & (B − 1) or its complement
	oo, ok := p.offset(def, isI, set.Args[1])
	if !ok || p.inside(s, oo) || src(set.Args[0]) != body.Params[oi] {
		return r, false
	}
	low := def(set.Args[2])
	if x := p.complemented(defs, low); x != nil {
		low, r.negOut = x, true
	}
	if low == nil || low.Op != ir.OAnd || len(low.Args) != 2 || low.Args[0] != t || !p.equalsConst(low.Args[1], twoTo64m1) {
		return r, false
	}
	naturals := []ir.V{body.Params[ki]}
	if addend != nil {
		wo, ok := p.offset(def, isI, addend.Args[1])
		if !ok || p.inside(s, wo) {
			return r, false
		}
		switch {
		case src(addend.Args[0]) == body.Params[oi] && wo == oo:
			r.addend = addSelf
		case !p.inside(s, addend.Args[0]):
			r.addend, r.w, r.wo = addOther, addend.Args[0], wo
			if et, _ := p.elem(r.w); et != "i64" {
				return r, false
			}
		default:
			return r, false
		}
		naturals = append(naturals, addend.Res[0])
	}
	// a[ao + i] * y, a and y from outside
	x, y := def(prod.Args[0]), prod.Args[1]
	if x == nil || x.Op != ir.OIndex {
		x, y = def(prod.Args[1]), prod.Args[0]
	}
	if x == nil || x.Op != ir.OIndex || p.inside(s, x.Args[0]) || p.inside(s, y) {
		return r, false
	}
	ao, ok := p.offset(def, isI, x.Args[1]) // a is no version of the destination, which is inside
	if !ok || p.inside(s, ao) {
		return r, false
	}
	// tables of 64-bit words
	if et, _ := p.elem(x.Args[0]); et != "i64" {
		return r, false
	}
	if et, _ := p.elem(s.Args[oi]); et != "i64" {
		return r, false
	}
	// NATURALS, each proven: the theorem's digits are in [0, B), and the kernel multiplies and carries so
	for _, v := range append(naturals, x.Res[0], y) {
		if p.lo(v) < 0 && !PlantRowAsmSignUnread {
			return r, false
		}
	}
	// AND NOTHING MORE: the block stands for every turn of the loop, so a statement that does anything but the row's arithmetic, its reads
	// and its one store, a print at each digit, would be lost
	for _, b := range []*ir.Region{body, arm} {
		for i := range b.Stmts {
			if q := &b.Stmts[i]; q != set && !rowPure(q) && !PlantRowAsmEffectDropped {
				return r, false
			}
		}
	}
	r.a, r.ao, r.oo, r.y = x.Args[0], ao, oo, y
	return r, true
}

// rowPure says s is arithmetic or a read that the row's own block may stand for: no call but the rows' conversions and U's xor, no region,
// no store, and no check that stops the program (-checked).
func rowPure(s *ir.Stmt) bool {
	if len(s.Sub) > 0 || s.Mode == ir.MTrap {
		return false
	}
	switch s.Op {
	case ir.OCall:
		return s.Name == "u64-of" || s.Name == "int-of-u64" || s.Name == "u64^"
	case ir.OConst, ir.OAdd, ir.OMul, ir.OShr, ir.OAnd, ir.OIndex, ir.OLt, ir.OGe, ir.OThe, ir.OLen:
		return true
	}
	return false
}

// PlantRowAsmEffectDropped takes a loop that does more than the row, whose other work the block then skips
// (TestTheRowIsTwoCarryChains).
var PlantRowAsmEffectDropped bool

// complemented is the digit s complements, s = x ⊕ (B − 1) on the unsigned word, nil where it is none.
func (p *printer) complemented(defs map[ir.V]*ir.Stmt, s *ir.Stmt) *ir.Stmt {
	if s == nil || s.Op != ir.OCall || s.Name != "u64^" || len(s.Args) != 2 {
		return nil
	}
	for j := range 2 {
		if p.equalsConst(s.Args[j], twoTo64m1) {
			return defs[s.Args[1-j]]
		}
	}
	return nil
}

// PlantRowAsmComplementDropped runs a conjugate row as the plain one, o += y·a for o −= y·a (TestTheRowIsTwoCarryChains).
var PlantRowAsmComplementDropped bool

// offset reads e as off + i, i the loop's index (either order), answering off; e = i alone is offset 0, written -1.
func (p *printer) offset(def func(ir.V) *ir.Stmt, isI func(ir.V) bool, e ir.V) (ir.V, bool) {
	if isI(e) {
		return -1, true
	}
	d := def(e)
	if d == nil || d.Op != ir.OAdd || len(d.Args) != 2 {
		return 0, false
	}
	switch {
	case isI(d.Args[1]):
		return d.Args[0], true
	case isI(d.Args[0]):
		return d.Args[1], true
	}
	return 0, false
}

// inside says v is defined by a statement of loop s, or is one of its regions' parameters.
func (p *printer) inside(s *ir.Stmt, v ir.V) bool {
	if v < 0 {
		return false
	}
	found := false
	var walk func(r *ir.Region)
	walk = func(r *ir.Region) {
		for _, q := range r.Params {
			found = found || q == v
		}
		for _, pi := range r.Pis {
			found = found || pi.V == v
		}
		for i := range r.Stmts {
			for _, w := range r.Stmts[i].Res {
				found = found || w == v
			}
			for _, sub := range r.Stmts[i].Sub {
				walk(sub)
			}
		}
		if r.T == ir.TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(s.Sub[0])
	return found
}

func (p *printer) isConst(v ir.V, n int64) bool {
	d := p.rowDefs()[v]
	return d != nil && d.Op == ir.OConst && d.Lit != nil && d.Lit.Kind == core.KInt && d.Lit.Int == n
}

// equalsConst says v is the constant c, a literal of its row (the mask B − 1 is U's, ADR 0252).
func (p *printer) equalsConst(v ir.V, c *big.Int) bool {
	d := p.rowDefs()[v]
	if d == nil || d.Op != ir.OConst {
		return false
	}
	x, ok := ir.ConstValue(d.Lit)
	return ok && x.Cmp(c) == 0
}

// rowDefs is each value's defining statement in the function printed.
func (p *printer) rowDefs() map[ir.V]*ir.Stmt {
	if p.defs != nil {
		return p.defs
	}
	p.defs = map[ir.V]*ir.Stmt{}
	var walk func(r *ir.Region)
	walk = func(r *ir.Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				p.defs[v] = &r.Stmts[i]
			}
			for _, sub := range r.Stmts[i].Sub {
				walk(sub)
			}
		}
		if r.T == ir.TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(p.f.Body)
	return p.defs
}

// rowAsm prints, before loop s's head, the row as one asm block where the machine has BMI2 and ADX, and the loop's state at its end: i
// its bound and k the last carry, so the loop's own test takes its exit; elsewhere the loop runs as written. head is its head's label.
//
// ONE TEST A ROW, as Go's own kernel makes it: a load and a branch that every row of a run takes alike. Made once a call, in two copies
// of each function with a row, or once a run, in two copies of the program, it was 2 to 4% faster on Catalan and the program 1.8
// times the size (rowasm-2026-12-19).
func (p *printer) rowAsm(s *ir.Stmt, r row, head string) {
	body := s.Sub[0]
	run, skip := p.fresh("rowasm"), p.fresh("rowplain")
	p.line("br label %%%s", run)
	p.label(run)
	i0, n := p.as(s.Args[r.ii], "i64"), p.as(r.bound, "i64")
	cnt := "%" + p.fresh("cnt")
	p.line("%s = sub i64 %s, %s", cnt, n, i0)
	pos := "%" + p.fresh("pos")
	p.line("%s = icmp sgt i64 %s, 0", pos, cnt)
	go1 := p.fresh("rowgo")
	if MachineFacts == "" {
		emit.LLVMImports[machineFact] = true
		has, both := "%"+p.fresh("rowhas"), "%"+p.fresh("rowboth")
		p.line("%s = call i1 @oro.machine.adx()", has)
		p.line("%s = and i1 %s, %s", both, pos, has)
		pos = both
	}
	p.line("br i1 %s, label %%%s, label %%%s", pos, go1, skip)
	p.label(go1)
	at := func(tab, off ir.V) string {
		ix := i0
		if off >= 0 {
			ix = "%" + p.fresh("ix")
			p.line("%s = add i64 %s, %s", ix, p.as(off, "i64"), i0)
		}
		return p.addr(tab, ix, "i64")
	}
	ap, dp := at(r.a, r.ao), at(s.Args[r.oi], r.oo)
	wp := dp
	if r.addend == addOther {
		wp = at(r.w, r.wo)
	}
	one, eight := "%"+p.fresh("rowone"), "%"+p.fresh("roweight")
	p.line("%s = and i64 %s, %d", one, cnt, rowTurn-1)
	p.line("%s = lshr i64 %s, 3", eight, cnt)
	res := "%" + p.fresh("rowres")
	p.line("%s = call { i64, ptr, ptr, i64, i64, ptr } asm sideeffect \"%s\", \"=r,=r,=r,={rcx},=r,=r,0,1,2,3,4,5,{rdx},~{r8},~{r9},~{r10},~{r11},~{dirflag},~{fpsr},~{flags},~{memory}\"(i64 %s, ptr %s, ptr %s, i64 %s, i64 %s, ptr %s, i64 %s)",
		res, asmText(rowKernel(r)), p.as(s.Args[r.ki], "i64"), ap, dp, one, eight, wp, p.as(r.y, "i64"))
	kf := "%" + p.fresh("rowk")
	p.line("%s = extractvalue { i64, ptr, ptr, i64, i64, ptr } %s, 0", kf, res)
	p.line("store %s %s, ptr %s", p.ty(body.Params[r.ii]), p.asTo(r.bound, p.ty(body.Params[r.ii]), body.Params[r.ii]), p.slot(body.Params[r.ii]))
	p.line("store i64 %s, ptr %s", kf, p.slot(body.Params[r.ki]))
	p.line("br label %%%s", head)
	p.label(skip)
}

// rowKernel is r's assembly: $0 the carried word, $1 the factor's address, $2 the destination's, $5 the addend's, rcx the digits taken one
// at a time (n mod 8) and $4 the eights, rdx the factor y. CF and OF carry between digits and between the two loops, so nothing between
// them writes a flag: lea steps, jrcxz tests, mov moves, not complements. Each high half is the next digit's addend, in $0 and r9 by turns.
//
// THE LOOP'S HEAD IS ALIGNED. One program's code, instruction for instruction the same, ran C(3000) in 2,125 ms or 2,334 by where the
// linker put it (rowasm-2026-12-19): the kernel places itself.
const rowTurn = 8 // the digits a turn of the long loop takes (C(3000) 1,482 ms, by four 1,541)

func rowKernel(r row) string {
	var b strings.Builder
	cut := ""
	if PlantRowAsmChainsCut {
		cut = "testq %rcx, %rcx\n\t"
	}
	negIn, negOut := r.negIn, r.negOut && !PlantRowAsmComplementDropped
	digit := func(off int, carry, high string) {
		fmt.Fprintf(&b, "mulxq %d($1), %%r8, %s\n\tadcxq %s, %%r8\n\t", off, high, carry)
		switch {
		case r.addend == addNone:
		case negIn:
			fmt.Fprintf(&b, "movq %d($5), %%r11\n\tnotq %%r11\n\tadoxq %%r11, %%r8\n\t", off)
		default:
			fmt.Fprintf(&b, "adoxq %d($5), %%r8\n\t", off)
		}
		if negOut {
			b.WriteString("notq %r8\n\t")
		}
		fmt.Fprintf(&b, "movq %%r8, %d($2)\n\t", off)
	}
	step := func(n int) {
		fmt.Fprintf(&b, "leaq %d($1), $1\n\tleaq %d($2), $2\n\tleaq %d($5), $5\n\t%sleaq -1(%%rcx), %%rcx\n", n, n, n, cut)
	}
	b.WriteString("xorl %r10d, %r10d\n\tjmp 2f\n1:\n\t")
	digit(0, "$0", "%r9")
	b.WriteString("movq %r9, $0\n\t")
	step(8)
	b.WriteString("2:\n\tjrcxz 3f\n\tjmp 1b\n3:\n\tmovq $4, %rcx\n\tjmp 5f\n\t.p2align 5\n4:\n\t")
	for d := 0; d < rowTurn; d += 2 {
		digit(8*d, "$0", "%r9")
		digit(8*d+8, "%r9", "$0")
	}
	step(8 * rowTurn)
	b.WriteString("5:\n\tjrcxz 6f\n\tjmp 4b\n6:\n\tadcxq %r10, $0\n\tadoxq %r10, $0")
	return b.String()
}

// asmText is assembly written in LLVM's inline asm string: its line ends and tabs as \XX, and `%` of a register doubled where $ is an
// operand's.
func asmText(s string) string {
	return strings.NewReplacer("\n", "\\0A", "\t", "\\09").Replace(s)
}

// MachineFacts forces the machine's fact where it is not "": "plain" prints each row as its loop alone, "adx" as the kernel with no
// test, for a machine known to have the instructions. ORO_MACHINE says it to a process.
var MachineFacts = os.Getenv("ORO_MACHINE")

// machineFact is the module's test of the machine (ADR 0249 item 3): CPUID's leaf 7, EBX's BMI2 (bit 8) and ADX (bit 19), where leaf 0
// says leaf 7 is there; asked once a process and kept, 1 none and 2 both. Two threads asking at once store one answer.
var machineFact = `@oro.machine = internal global i8 0
define internal i1 @oro.machine.adx() alwaysinline nounwind "no-builtins" {
entry:
  %v = load i8, ptr @oro.machine
  %yes = icmp eq i8 %v, 2
  br i1 %yes, label %y, label %maybe
y:
  ret i1 true
maybe:
  %no = icmp eq i8 %v, 1
  br i1 %no, label %n, label %ask
n:
  ret i1 false
ask:
  %a = call i1 @oro.machine.ask()
  ret i1 %a
}
define internal i1 @oro.machine.ask() cold noinline nounwind "no-builtins" {
entry:
  %l0 = call { i32, i32, i32, i32 } asm sideeffect "cpuid", "={ax},={bx},={cx},={dx},0,2"(i32 0, i32 0)
  %max = extractvalue { i32, i32, i32, i32 } %l0, 0
  %seven = icmp uge i32 %max, 7
  br i1 %seven, label %leaf7, label %none
leaf7:
  %l7 = call { i32, i32, i32, i32 } asm sideeffect "cpuid", "={ax},={bx},={cx},={dx},0,2"(i32 7, i32 0)
  %ebx = extractvalue { i32, i32, i32, i32 } %l7, 1
  %bits = and i32 %ebx, 524544
  %both = icmp eq i32 %bits, 524544
  %fact = select i1 %both, i8 2, i8 1
  store i8 %fact, ptr @oro.machine
  ret i1 %both
none:
  store i8 1, ptr @oro.machine
  ret i1 false
}`
