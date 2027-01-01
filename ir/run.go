package ir

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A CONCRETE INTERPRETER OF THE IR: the tests' oracle for the analyses, and the compiler's run of a closed loop after the decision
// (closed.go). Integers are ℤ (big.Int), never a word: a fact claims to
// contain the mathematical value (spec §5), so a value past int64 is a true
// integer the fact must contain by an infinite end. It runs the fragment the
// loop rules are about (arithmetic, comparisons, tables and buffers, `if`,
// `loop`, `build`, `tabulate`) and reports errUnsupported for the rest.
//
// Every definition of a value is RECORDED, a buffer as a snapshot of its cells
// when it is defined, since `set` updates the one buffer in place (linearity:
// the old name is never read again).

type cval struct {
	i   *big.Int
	b   bool
	arr []*big.Int // a table or a buffer
	tab bool
	// truths is of a table of Booleans, each entry 1 or 0
	truths bool
	// unset is of a value this run has not come to (askrun.go)
	unset bool
	// fresh is of a buffer nothing has been put in, whose zeros say no kind
	fresh bool
	// none says it is the table of a slot its constructor did not choose, which nothing reads: no fact is of it (prove.go, unchosen)
	none bool
	// where it is, in a run with storage (heaprun_test.go), and what a table of values with storage holds
	at  *hcell
	els []cval
	ptr bool
	// str is a text, a constant's or one made of them: what `abandon` says when a run while compiling meets it (ADR 0251)
	str  string
	text bool     // a text, whatever its letters: the empty one is no Boolean
	strs []string // a table of texts' entries, one for each of arr, which says nothing of them; nil of any other table
}

type obs struct {
	ints  []*big.Int
	elems []*big.Int
	lens  []int
}

type interp struct {
	f     *Func
	env   []cval
	seen  map[V]*obs
	steps int
	// after, when set, sees each statement once it has run (realize_test.go
	// checks a term's operations against their domains there).
	after func(s *Stmt, env []cval)
	// host, when set, gives a host operation's stated meaning: its results,
	// or a panic for one into ∅ (realize_test.go).
	host func(name string, args []cval) ([]cval, bool)
	// versions keeps each version of a buffer, for what a proof says of one after the next is made (factrun_test.go).
	versions bool
	// facts, when set, is each value's interval fact, and off the first value found outside its own (factrun_test.go)
	facts []fact
	off   error
	// held, when set, gives a value as a representation holds it (demand_test.go)
	held  func(v V, x cval) cval
	asked map[V]int
	// heap, when set, is where values with storage are (heaprun_test.go)
	heap heapRun
	tg   *emit.Target
	// quiet records nothing: the compiler's run of a closed loop, for its results (closed.go)
	quiet bool
	// world, when set, is where the process this runs is (world.go)
	world *process
	// whole has a table made of values keep each whole, a text or a table among them (world.go, RunOne)
	whole bool
	// budget is the regions a run may enter, 0 for the tests' 200,000 (closed.go gives a compile's)
	budget int
	// claims has the claims it meets asked of the run (askrun.go)
	claims bool
	// overs are the answers of its claims' quantified parts (askrun.go)
	overs map[string]*overAll
	reads map[*Prop]readOf
	// globals are the entries of the tables of constants it met
	globals map[*Stmt][]*big.Int
}

// heapRun is a run with storage (heaprun_test.go): it runs the statements it models, and counts the run's regions, its calls'
// together, saying when they pass the budget.
type heapRun interface {
	stmt(in *interp, s *Stmt) bool
	tick() bool
}

// hcell is a value's storage in a run with storage: what it is, and what gave it back.
type hcell struct {
	more   int // how many more than one have it (share.go)
	id     int
	what   string
	freed  string // what emptied it, "" while it is full
	static bool
}

var errUnsupported = fmt.Errorf("unsupported")

// outsideDomain is a partial operation run where it has no value, which no program accepted may do.
type outsideDomain struct{ error }

func outside(f string, as ...any) error { return outsideDomain{fmt.Errorf(f, as...)} }

type exit struct {
	t    Term
	args []cval
}

func runFunc(f *Func, args []cval) (map[V]*obs, error) {
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}}
	for i, p := range f.Params {
		in.bind(p, args[i])
	}
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				if e, ok := r.(error); ok {
					err = e
					return
				}
				err = fmt.Errorf("%v", r)
			}
		}()
		in.region(f.Body)
	}()
	return in.seen, err
}

// PlantNumbersCostNothing has a run count its steps alone, whatever the numbers they make: one that squares doubles its digits each round, and never ends (TestARunCountsTheDigitsItMakes).
var PlantNumbersCostNothing bool

func (in *interp) bind(v V, x cval) {
	if in.held != nil {
		x = in.held(v, x)
	}
	in.env[v] = x
	if x.i != nil && !PlantNumbersCostNothing { // a step costs what it makes, as a table's store does: a number of eight words is a step
		if in.steps += x.i.BitLen() / 512; in.steps > in.limit() {
			panic(fmt.Errorf("step budget"))
		}
	}
	if in.quiet { // a run for its values alone (closed.go)
		return
	}
	if in.versions { // a run's own values alone are asked
		if in.facts != nil && in.off == nil {
			switch {
			case x.i != nil && !x.tab:
				if !member(x.i, in.facts[v].v) {
					in.off = contained(in.f, in.facts, map[V]*obs{v: {ints: []*big.Int{x.i}}})
				}
			case x.tab && !x.none && in.asked[v] < 4: // a table's elements, and a loop makes one a round
				if in.asked == nil {
					in.asked = map[V]int{}
				}
				in.asked[v]++
				in.off = contained(in.f, in.facts, map[V]*obs{v: {lens: []int{len(x.arr)}, elems: x.arr}})
			}
		}
		return
	}
	o := in.seen[v]
	if o == nil {
		o = &obs{}
		in.seen[v] = o
	}
	switch {
	case x.tab:
		o.lens = append(o.lens, len(x.arr))
		for _, e := range x.arr {
			o.elems = append(o.elems, new(big.Int).Set(e))
		}
	case x.i != nil:
		o.ints = append(o.ints, x.i)
	}
}

func (in *interp) region(r *Region) exit {
	if in.steps++; in.steps > in.limit() {
		panic(fmt.Errorf("step budget"))
	}
	// A RUN WITH STORAGE HAS ONE BUDGET, its calls' together: each call is an interpreter of its own, so a loop that calls (a print
	// each turn, once the host's calls were modelled) had none, and one sample of the corpus ran 429 s (hostcalls-2026-12-17)
	if in.heap != nil && in.heap.tick() {
		panic(fmt.Errorf("step budget"))
	}
	for _, pi := range r.Pis {
		in.bind(pi.V, in.env[pi.Of])
	}
	return in.rest(r, 0)
}

// rest is what a region does from its i-th statement on.
func (in *interp) rest(r *Region, i int) exit {
	for ; i < len(r.Stmts); i++ {
		if s := &r.Stmts[i]; in.world != nil && s.Op == OCall && strings.HasPrefix(s.Name, "#") {
			if out, took := in.world.op(in, s, r, i); took {
				return out
			}
			continue
		}
		in.stmt(&r.Stmts[i])
	}
	switch r.T {
	case TBranch:
		if in.env[r.Cond].b {
			return in.region(r.Then)
		}
		return in.region(r.Else)
	default:
		out := exit{t: r.T}
		for _, a := range r.Args {
			out.args = append(out.args, in.env[a])
		}
		return out
	}
}

// holds puts x at the end of a table. A Boolean is its 0 or 1: put as the integer it has none of, every entry read as false, and a notation that marks what it has seen answered as if it had seen nothing
// (claimends-2026-12-25). PlantTruthsUnheld.
func (t *cval) holds(x cval) {
	if x.i == nil && !x.tab && !x.text && !x.ptr && !PlantTruthsUnheld {
		n := int64(0)
		if x.b {
			n = 1
		}
		t.arr, t.truths = append(t.arr, bigOf(n)), true
		return
	}
	if (x.text || t.strs != nil) && !PlantTextsUnheld { // an entry nothing was put in is no text yet, and reads as the empty one
		t.strs = append(append(t.strs, make([]string, len(t.arr)-len(t.strs))...), x.str)
	}
	t.arr = append(t.arr, x.i)
}

// PlantTextsUnheld puts a text in a table as no integer and nothing else, as it was: a grammar could not say while compiling what it had expected (TestANotationSaysWhatItsGrammarExpected).
var PlantTextsUnheld bool

// PlantTruthsUnheld puts a Boolean in a table as no integer (TestANotationsTableOfTruths).
var PlantTruthsUnheld bool

// bytesIn is a table's entries as bytes, and whether each is one.
func bytesIn(t cval) ([]byte, bool) {
	b := make([]byte, len(t.arr))
	for k, x := range t.arr {
		if x == nil || x.Sign() < 0 || x.BitLen() > 8 {
			return nil, false
		}
		b[k] = byte(x.Int64())
	}
	return b, t.tab && !t.none
}

func intv(x int64) cval { return cval{i: bigOf(x)} }

// smalls are the integers a run mostly makes, made once: a value of a run is never written, each operation's result its own, so one stands for every occurrence. A notation's parse spent three fifths of its run making
// its constants again (sctfail-2026-12-20).
var smalls = func() (xs [1280]big.Int) {
	for k := range xs {
		xs[k].SetInt64(int64(k) - 256)
	}
	return
}()

// bigOf is x as an integer of any size, not to be written.
func bigOf(x int64) *big.Int {
	if x >= -256 && x < int64(len(smalls))-256 {
		return &smalls[x+256]
	}
	return big.NewInt(x)
}

// ordered is whether an order holds of a comparison's sign.
func ordered(o Op, c int) bool {
	switch o {
	case OEq:
		return c == 0
	case ONe:
		return c != 0
	case OLt:
		return c < 0
	case OLe:
		return c <= 0
	case OGt:
		return c > 0
	}
	return c >= 0 // OGe
}

// limit is the regions a run may enter.
func (in *interp) limit() int {
	if in.budget > 0 {
		return in.budget
	}
	return 200000
}

func (in *interp) stmt(s *Stmt) {
	if in.after != nil {
		defer in.after(s, in.env)
	}
	if in.heap != nil && in.heap.stmt(in, s) {
		return
	}
	a := func(k int) cval { return in.env[s.Args[k]] }
	one := func(x cval) { in.bind(s.Res[0], x) }
	wrap := func(x *big.Int) {
		if s.Mode == MWrap {
			x = in.wrapped(x)
		}
		one(cval{i: x})
	}
	switch s.Op {
	case OConst:
		switch s.Lit.Kind {
		case core.KBool:
			one(cval{b: s.Lit.Int == 1})
		case core.KInt:
			one(intv(s.Lit.Int))
		case core.KStr:
			// A string is opaque here: what reads one is a host operation,
			// stated by the caller's meanings or unsupported. Its text is kept for `abandon`'s message.
			one(cval{text: true, str: s.Lit.Str})
		case core.KApp:
			// a constant of ℤ past int64, its numeral (ADR 0157)
			c, ok := ConstValue(s.Lit)
			if !ok {
				panic(errUnsupported)
			}
			one(cval{i: c})
		default:
			panic(errUnsupported)
		}
	// AN OPERATION IN THE WORD'S RING (`wrap`, ADR 0082's fusion and the words pass's residues) is S_W's: r_S of ℤ's result mod 2^W, W the target's wrap width, as the intervals say of it
	case OAdd, OSub, OMul:
		l, r, x := a(0).i, a(1).i, (*big.Int)(nil)
		switch {
		case s.Op != OMul && l.IsInt64() && r.IsInt64() && l.BitLen() < 62 && r.BitLen() < 62: // in the word, as a run's are nearly all
			if s.Op == OAdd {
				x = bigOf(l.Int64() + r.Int64())
			} else {
				x = bigOf(l.Int64() - r.Int64())
			}
		case s.Op == OAdd:
			x = new(big.Int).Add(l, r)
		case s.Op == OSub:
			x = new(big.Int).Sub(l, r)
		default:
			x = new(big.Int).Mul(l, r)
		}
		wrap(x)
	case ONeg:
		wrap(new(big.Int).Neg(a(0).i))
	// ADR 0082's operations, ℤ's 2-adic ones: math/big's are two's complement
	// on the whole integers, Rsh floors and Mod is Euclidean.
	case OAnd:
		wrap(new(big.Int).And(a(0).i, a(1).i))
	case OOr:
		wrap(new(big.Int).Or(a(0).i, a(1).i))
	case OXor:
		wrap(new(big.Int).Xor(a(0).i, a(1).i))
	case ONot:
		wrap(new(big.Int).Not(a(0).i))
	case OShl, OShr:
		k := a(1).i
		if k.Sign() < 0 || !k.IsInt64() || k.Int64() > 1<<16 {
			panic(outside("a shift by %s", k))
		}
		if s.Op == OShl {
			wrap(new(big.Int).Lsh(a(0).i, uint(k.Int64())))
		} else {
			wrap(new(big.Int).Rsh(a(0).i, uint(k.Int64())))
		}
	case OPow:
		x, k := a(0).i, a(1).i
		if k.Sign() < 0 || k.Cmp(big.NewInt(1<<14)) > 0 || x.BitLen()*int(k.Int64()) > 1<<18 {
			panic(outside("%s ^ %s", x, k))
		}
		wrap(new(big.Int).Exp(x, k, nil))
	case OMod:
		if a(1).i.Sign() <= 0 {
			panic(outside("mod by %s", a(1).i))
		}
		one(cval{i: new(big.Int).Mod(a(0).i, a(1).i)})
	case ODiv, ORem:
		if a(1).i.Sign() == 0 {
			panic(outside("a division by 0"))
		}
		if s.Op == ODiv {
			one(cval{i: new(big.Int).Quo(a(0).i, a(1).i)})
		} else {
			one(cval{i: new(big.Int).Rem(a(0).i, a(1).i)})
		}
	case OEq, ONe, OLt, OLe, OGt, OGe:
		var c int
		// TWO TEXTS ARE ONE WHERE THEIR LETTERS ARE: with neither an integer they were compared as Booleans, both false, so every two were equal, and a notation that chose by `s == "x"` chose the
		// first arm always (pegplace-2026-12-19). PlantTextsAreBooleans.
		if (a(0).text || a(1).text) && !PlantTextsAreBooleans {
			if s.Op != OEq && s.Op != ONe {
				panic(fmt.Errorf("%w: an order of texts", errUnsupported))
			}
			c = strings.Compare(a(0).str, a(1).str)
		} else if a(0).i == nil {
			if a(0).b == a(1).b {
				c = 0
			} else {
				c = 1
			}
		} else {
			c = a(0).i.Cmp(a(1).i)
		}
		one(cval{b: ordered(s.Op, c)})
	case OIndex:
		t, k := a(0), a(1).i
		if !k.IsInt64() || k.Int64() < 0 || k.Int64() >= int64(len(t.arr)) {
			panic(outside("an index %s of a table of %d", k, len(t.arr)))
		}
		if t.truths {
			one(cval{b: t.arr[k.Int64()].Sign() != 0})
			return
		}
		if t.strs != nil {
			one(cval{text: true, str: t.strs[k.Int64()]})
			return
		}
		if t.arr[k.Int64()] == nil && in.claims && !PlantTruthsUnheld { // of a text or a table, which this run does not hold in one
			panic(fmt.Errorf("%w: an entry of a table of texts or of tables", errUnsupported))
		}
		one(cval{i: t.arr[k.Int64()]})
	case OLen:
		one(intv(int64(len(a(0).arr))))
	case OArray:
		out := cval{tab: true}
		for k := range s.Args {
			out.holds(a(k))
			if in.whole {
				out.els = append(out.els, a(k))
			}
		}
		one(out)
	case OSet:
		t, k := a(0), a(1).i
		if !k.IsInt64() || k.Int64() < 0 || k.Int64() >= int64(len(t.arr)) {
			panic(outside("a store at %s of a table of %d", k, len(t.arr)))
		}
		if in.versions {
			if in.steps += len(t.arr) / 8; in.steps > 200000 {
				panic(fmt.Errorf("step budget"))
			}
			t.arr, t.strs = append([]*big.Int(nil), t.arr...), slices.Clone(t.strs)
		}
		var x cval
		x.holds(a(2))
		if x.strs != nil {
			if t.strs == nil {
				t.strs = make([]string, len(t.arr))
			}
			t.strs[k.Int64()] = x.strs[0]
		}
		t.arr[k.Int64()], t.truths, t.fresh = x.arr[0], x.truths, false
		if in.claims && !in.versions { // the version before is no more, and a claim of it is not answered by this one
			in.env[s.Args[0]].none = true
		}
		one(t)
	// A CELL IS A REFERENCE TO ONE SLOT (ADR 0048), which a host operation
	// writes through: a table of one entry, shared by its copies.
	case OCellFresh:
		one(cval{arr: []*big.Int{big.NewInt(0)}})
	case OCellGet:
		one(cval{i: a(0).arr[0]})
	case OThe:
		one(a(0))
	// A SLOT ITS TAG DOES NOT SELECT holds its type's zero (Theorem R, data.md §5.5.5): an integer's 0, which is a Boolean's false
	// too, and a table's the empty table
	case OZero:
		if in.f != nil && int(s.Res[0]) < len(in.f.Types) && (strings.HasPrefix(in.f.Types[s.Res[0]], "array") ||
			strings.HasPrefix(in.f.Types[s.Res[0]], "buffer")) {
			one(cval{tab: true, none: true})
		} else {
			one(cval{i: bigOf(0), none: in.claims})
		}
	case ORequire, OAssume:
		if s.Op == ORequire && in.claims {
			in.asksClaim(s)
		}
	case ORestrict:
		t, n := a(0), a(1).i
		if n.IsInt64() && n.Int64() >= 0 && n.Int64() < int64(len(t.arr)) {
			t.arr = t.arr[:n.Int64()]
			if t.strs != nil {
				t.strs = t.strs[:n.Int64()]
			}
		}
		one(t)
	case OIf:
		arm := s.Sub[1]
		if a(0).b {
			arm = s.Sub[0]
		}
		ex := in.region(arm)
		for k, v := range s.Res {
			in.bind(v, ex.args[k])
		}
	case OLoop:
		body := s.Sub[0]
		cur := make([]cval, len(s.Args))
		for k := range s.Args {
			cur[k] = a(k)
		}
		for {
			for k, p := range body.Params {
				in.bind(p, cur[k])
			}
			ex := in.region(body)
			if ex.t == TBreak {
				for k, v := range s.Res {
					in.bind(v, ex.args[k])
				}
				return
			}
			cur = ex.args
		}
	case ONew:
		// A BUFFER AS THE EVALUATOR MAKES ONE (spec/eval.md §7): `new` its birth, zero-filled, each `set` its next version
		// (OSet above, a copy, sound since a buffer is linear) and `freeze` the table it holds
		n := a(0).i
		if !n.IsInt64() || n.Int64() < 0 || n.Int64() > 1<<20 {
			panic(fmt.Errorf("new of %s", n))
		}
		buf := cval{tab: true, fresh: true, arr: make([]*big.Int, n.Int64())}
		for k := range buf.arr {
			buf.arr[k] = new(big.Int)
		}
		one(buf)
	case OFreeze:
		one(a(0))
	case OGlobal:
		// A TABLE OF CONSTANTS IS STATIC DATA (ADR 0209): its entries are its literal
		xs, ok := in.globals[s]
		if !ok {
			if xs, ok = GlobalInts(s); !ok {
				panic(fmt.Errorf("%w: the global %s", errUnsupported, s.Name))
			}
			if in.globals == nil {
				in.globals = map[*Stmt][]*big.Int{}
			}
			in.globals[s] = xs
		}
		one(cval{tab: true, arr: slices.Clone(xs)})
	case OTabulate:
		n := a(0).i
		if !n.IsInt64() || n.Int64() < 0 || n.Int64() > 1<<20 {
			panic(fmt.Errorf("tabulate of %s", n))
		}
		out := cval{tab: true}
		body := s.Sub[0]
		for k := int64(0); k < n.Int64(); k++ {
			in.bind(body.Params[0], intv(k))
			ex := in.region(body)
			out.holds(ex.args[0])
		}
		one(out)
	case OCall:
		if in.host != nil {
			args := make([]cval, len(s.Args))
			for k := range s.Args {
				args[k] = a(k)
			}
			if out, ok := in.host(s.Name, args); ok {
				for k, v := range s.Res {
					if k < len(out) {
						in.bind(v, out[k])
					}
				}
				return
			}
		}
		one(in.call(s, a))
	default:
		panic(fmt.Errorf("%w: %s", errUnsupported, s.Op))
	}
}

var (
	two64Big = new(big.Int).Lsh(big.NewInt(1), 64)
	two63Big = new(big.Int).Lsh(big.NewInt(1), 63)
)

// residueU and residueS are the residue map ℤ → ℤ/2⁶⁴'s representatives in U and in S (targets/go/u64.oro).
func residueU(x *big.Int) *big.Int { return new(big.Int).Mod(x, two64Big) }

// PlantWrapOfOneWidth wraps at 2⁶⁴ whatever the target's width (TestAWrapIsTheTargetsWidth).
var PlantWrapOfOneWidth bool

// wrapped is x's signed residue mod 2^W, W the target's wrap width (JavaScript's 32), 64 in a test of no target's.
func (in *interp) wrapped(x *big.Int) *big.Int {
	if in.tg == nil || in.tg.WrapWidth <= 0 || in.tg.WrapWidth == 64 || PlantWrapOfOneWidth {
		return residueS(x)
	}
	half := new(big.Int).Lsh(big.NewInt(1), uint(in.tg.WrapWidth-1))
	y := new(big.Int).Add(x, half)
	return y.Sub(y.Mod(y, new(big.Int).Lsh(half, 1)), half)
}

func residueS(x *big.Int) *big.Int {
	y := residueU(x)
	if y.Cmp(two63Big) >= 0 {
		y.Sub(y, two64Big)
	}
	return y
}

// call runs the primitives whose meaning is the language's: the unsigned
// word's, as the residue map ℤ → ℤ/2⁶⁴ with representatives in U or S
// (targets/go/u64.oro), and the mask and the shift SelectShifts writes, as
// two's complement AND and the arithmetic right shift. Anything else is a
// host's, which the interpreter does not run.
func (in *interp) call(s *Stmt, a func(int) cval) cval {
	rU, rS := residueU, residueS
	// ARBITRARY PRECISION is ℤ, and an object: a value is a *big.Int that
	// π-renaming, binding and `big-fit` share, and a destination form writes
	// INTO its receiver, as math/big does (d.Mul(a, b)). So a destination whose
	// receiver is read later gives a different answer here, the way it would
	// on Go.
	bigOp := map[string]func(z, x, y *big.Int) *big.Int{
		"+": (*big.Int).Add, "-": (*big.Int).Sub, "*": (*big.Int).Mul,
		"/": (*big.Int).Quo, "%": (*big.Int).Rem,
	}
	if len(s.Name) > 3 && s.Name[:3] == "big" {
		name := s.Name[3:]
		if op, ok := bigOp[name]; ok && len(s.Args) == 2 {
			if (name == "/" || name == "%") && a(1).i.Sign() == 0 {
				panic(outside("a division by 0"))
			}
			return cval{i: op(new(big.Int), a(0).i, a(1).i)}
		}
		if n := len(name); n > 1 && name[n-1] == '!' && len(s.Args) == 3 {
			if op, ok := bigOp[name[:n-1]]; ok {
				if (name[:n-1] == "/" || name[:n-1] == "%") && a(2).i.Sign() == 0 {
					panic(outside("a division by 0"))
				}
				d := a(0).i
				op(d, a(1).i, a(2).i)
				return cval{i: d}
			}
		}
		switch name {
		case "-of":
			return cval{i: new(big.Int).Set(a(0).i)}
		case "%-small":
			if a(1).i.Sign() == 0 {
				panic(outside("a division by 0"))
			}
			return cval{i: new(big.Int).Rem(a(0).i, a(1).i)}
		case "<", "<=", ">", ">=", "=":
			c := a(0).i.Cmp(a(1).i)
			return cval{b: map[string]bool{"<": c < 0, "<=": c <= 0, ">": c > 0, ">=": c >= 0, "=": c == 0}[name]}
		case "-fit", "-fit-signed":
			x, k := a(0).i, uint(a(1).i.Int64())
			if x.BitLen() > int(k) || (name == "-fit" && x.Sign() < 0) {
				panic(fmt.Errorf("bignum overflow: the declared range is too small"))
			}
			return cval{i: x}
		}
	}
	// ABANDON in a run while compiling is the program's refusal, in its own words (a notation's fault in its text, ADR 0251)
	if s.Name == "abandon" && len(s.Args) == 1 {
		panic(Abandoned{a(0).str})
	}
	// THE TRAP a limb instance's guard raises when a value leaves the set.
	if s.Name == "trap-if" && len(s.Args) == 1 {
		if a(0).i.Sign() != 0 {
			panic(fmt.Errorf("trap: a value left the declared set"))
		}
		return cval{i: new(big.Int)}
	}
	switch s.Name {
	// TEXT, made while compiling for a refusal to say: a notation's `abandon` tells the place of the fault in its text (pegplace-2026-12-19). No value of a run is text otherwise.
	case "string-of":
		return cval{text: true, str: string(rune(a(0).i.Int64()))}
	case core.ConcatName:
		out := ""
		for k := range s.Args {
			out += a(k).str
		}
		return cval{text: true, str: out}
	case "decimal":
		return cval{text: true, str: a(0).i.String()}
	// and what a text's bytes are, each way: a grammar shows what stands where it expected something else
	case "utf8-encode":
		out := cval{tab: true}
		for _, c := range []byte(a(0).str) {
			out.arr = append(out.arr, bigOf(int64(c)))
		}
		return out
	case "utf8-valid", "utf8-decode":
		b, ok := bytesIn(a(0))
		if !ok {
			panic(fmt.Errorf("%w: the call %s of what is no byte", errUnsupported, s.Name))
		}
		if s.Name == "utf8-valid" {
			return cval{b: utf8.Valid(b)}
		}
		if !utf8.Valid(b) {
			panic(outside("a text of bytes that are no UTF-8"))
		}
		return cval{text: true, str: string(b)}
	case "u64-of", "big-unsigned":
		return cval{i: rU(a(0).i)}
	case "int-of-u64", "big-word": // a value above the word that is proven within it, brought back
		return cval{i: rS(a(0).i)}
	case "u64+":
		return cval{i: rU(new(big.Int).Add(a(0).i, a(1).i))}
	case "u64-":
		return cval{i: rU(new(big.Int).Sub(a(0).i, a(1).i))}
	case "u64*":
		return cval{i: rU(new(big.Int).Mul(a(0).i, a(1).i))}
	case "u64/", "u64%":
		if a(1).i.Sign() == 0 {
			panic(outside("a division by 0"))
		}
		if s.Name == "u64/" {
			return cval{i: new(big.Int).Quo(a(0).i, a(1).i)}
		}
		return cval{i: new(big.Int).Rem(a(0).i, a(1).i)}
	case "u64>>":
		return cval{i: new(big.Int).Rsh(a(0).i, uint(a(1).i.Uint64()))}
	case "u64<<":
		return cval{i: rU(new(big.Int).Lsh(a(0).i, uint(a(1).i.Uint64())))}
	case "u64&":
		return cval{i: new(big.Int).And(a(0).i, a(1).i)}
	case "u64|":
		return cval{i: new(big.Int).Or(a(0).i, a(1).i)}
	case "u64^":
		return cval{i: new(big.Int).Xor(a(0).i, a(1).i)}
	case "u64<", "u64<=", "u64>", "u64>=", "u64=":
		c := a(0).i.Cmp(a(1).i)
		return cval{b: map[string]bool{"u64<": c < 0, "u64<=": c <= 0, "u64>": c > 0, "u64>=": c >= 0, "u64=": c == 0}[s.Name]}
	}
	if len(s.Args) == 2 {
		switch emit.ArithOp(s.Name, 2) {
		case "and":
			return cval{i: new(big.Int).And(a(0).i, a(1).i)}
		case "shr":
			return cval{i: new(big.Int).Rsh(a(0).i, uint(a(1).i.Int64()))}
		}
	}
	panic(fmt.Errorf("%w: the call %s", errUnsupported, s.Name))
}

// contained checks every recorded value of f against its fact, and returns
// the first value outside it.
func contained(f *Func, fs []fact, seen map[V]*obs) error {
	for v, o := range seen {
		fv := fs[v]
		for _, x := range o.ints {
			if !member(x, fv.v) {
				return fmt.Errorf("%%%d = %s, outside its fact %s", v, x, show(fv.v))
			}
		}
		if fv.hasEl {
			for _, x := range o.elems {
				if !member(x, fv.el) {
					return fmt.Errorf("%%%d holds %s, outside its element fact %s", v, x, show(fv.el))
				}
			}
		}
		if xs := fv.cols.list(); len(xs) > 0 && !strings.Contains(f.Types[v], "map ") { // a table's, each column's in its own (columns.go)
			at := 0
			for _, n := range o.lens {
				for i := 0; i < n && at < len(o.elems); i, at = i+1, at+1 {
					if x := o.elems[at]; !member(x, xs[i%len(xs)]) {
						return fmt.Errorf("%%%d holds %s at %d, outside its column's fact %s", v, x, i, show(xs[i%len(xs)]))
					}
				}
			}
		}
		if fv.hasLn {
			for _, n := range o.lens {
				if !member(big.NewInt(int64(n)), fv.ln) {
					return fmt.Errorf("%%%d has length %d, outside %s", v, n, show(fv.ln))
				}
			}
		}
	}
	return nil
}

// runResult runs f and returns its (first) result, whatever region shape it
// ends in.
func runResult(f *Func, args []cval) (cval, error) {
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}}
	for i, p := range f.Params {
		in.bind(p, args[i])
	}
	var out cval
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				if e, ok := r.(error); ok {
					err = e
					return
				}
				err = fmt.Errorf("%v", r)
			}
		}()
		ex := in.region(f.Body)
		if len(ex.args) > 0 {
			out = ex.args[0]
		}
	}()
	return out, err
}

// member reports x ∈ γ(a).
func member(x *big.Int, a iv) bool {
	if a.bot {
		return false
	}
	if !a.nlo && x.Cmp(a.lo.big()) < 0 {
		return false
	}
	if !a.phi && x.Cmp(a.hi.big()) > 0 {
		return false
	}
	return true
}

// PlantTextsAreBooleans compares two texts as the Booleans they are not (TestANotationReadsItsText).
var PlantTextsAreBooleans bool

// Abandoned is a run's `abandon`, its message: what a notation says of a fault in its text.
type Abandoned struct{ Why string }

func (a Abandoned) Error() string { return a.Why }
