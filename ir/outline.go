package ir

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// FUNCTIONS BY SHAPE (rewrite-research §3.4, step 3). The evaluator marks a definition's body at each call, a block between two marks
// in the region it is in (eval's block), so the decision and the representations read every call's body under that call's facts, as
// if it were inlined, which it is. After them, the program's blocks are replaced by calls of functions made of their statements:
// what they read and do not make the parameters, what they make and what follows reads the results.
//
// WHICH BLOCKS ARE ONE FUNCTION is anti-unification (Plotkin 1970; Reynolds 1970): the blocks whose texts agree but in their
// constants and in their values' ranges have, as their least general generalization, the text with a parameter at each constant on
// which they disagree, and the hull of their ranges; each block is that function applied to its own constants. Constants on which
// they agree stay in the body. Facts per instance, code per shape: no verdict depends on which blocks are functions, since none was
// decided on functions, and each call's arguments are the block's own values.

// BlockPrefix names a block's first mark, by the definition whose body it is; its last mark is BlockPrefix alone.
const BlockPrefix = "#def:"

// BlockMark is a block's first mark, of the definition name, or its last where name is "".
func BlockMark(name string) Stmt {
	return Stmt{Op: ORequire, Name: BlockPrefix + name, Claim: &Claim{P: True, Assumed: true}}
}

// IsBlockMark says a statement is a block's mark.
func IsBlockMark(s *Stmt) bool { return s.Op == ORequire && strings.HasPrefix(s.Name, BlockPrefix) }

// PlantNoBlockShare makes a function of every block, one per block, as if no two had one shape.
var PlantNoBlockShare bool

// Final takes f to IR_P, which it is from here and is not taken to again; its blocks wait for Outline.
func Final(tg *emit.Target, f *Func) error {
	if err := ToP(tg, f); err != nil {
		return err
	}
	f.final = true
	reg := regOf(tg)
	if !PlantEveryRoundBlocked { // a body decided again is one function, as it is now: what it was in a round before shares no block with the program
		reg.blocked = slices.DeleteFunc(reg.blocked, func(g *Func) bool { return g.Name == f.Name })
	}
	reg.blocked = append(reg.blocked, f)
	return nil
}

// PlantEveryRoundBlocked outlines a body as it was in every round it was decided in, as before (TestTwoBodiesOfOneTextAreOne).
var PlantEveryRoundBlocked bool

// ForgetBlocked drops the functions waiting for Outline, of a compile that is begun again.
func ForgetBlocked(tg *emit.Target) { regOf(tg).blocked = nil }

// Outline replaces the blocks of every function Final took since the last Outline: a block of fewer than small statements, one
// whose last mark is not in its region, one that chooses by a truth value made outside it, or one that makes the truth value its
// region then chooses by (chosenAfter), is left in its place, and every other is a call. It answers the functions it made.
func Outline(tg *emit.Target, small int) ([]*Func, error) {
	reg := regOf(tg)
	fs := reg.blocked
	reg.blocked = nil
	o := &outliner{tg: tg, small: small, def: map[*Func]map[V]*Stmt{}, inLoop: map[*Region]bool{}}
	for _, f := range fs {
		o.loops(f.Body, false)
	}
	for {
		var bs []*block
		for _, f := range fs {
			o.index(f)
			bs = append(bs, o.innermost(f, f.Body)...)
		}
		if len(bs) == 0 {
			break
		}
		o.group(bs)
	}
	for _, g := range o.made {
		g.final = true
		// A FUNCTION MADE OF A BLOCK MAY CALL ANOTHER, made of a block in it, and its guards lose what a program's do: a length the inner one answers is no longer the table's to a π of its arm
		if !PlantPiOfPartKept && !PlantPiOfMadeKept {
			dropUnimplied(tg, g)
		}
		if err := Verify(tg, &Program{Target: tg.Name, Stage: StageP, Funcs: []*Func{g}}); err != nil {
			return nil, fmt.Errorf("%s: IR_P does not verify:\n%v", g.Name, err)
		}
	}
	for _, f := range fs {
		// AND WHERE THE TRUTH VALUE CARRIED AWAY IS ONLY PART OF A GUARD, `n == 0 || !whole(a)`, the erasure at the block did not reach its arms: asked by the verifier's own rule, once
		if len(o.made) > 0 && !PlantPiOfPartKept {
			dropUnimplied(tg, f)
		}
		if err := Verify(tg, &Program{Target: tg.Name, Stage: StageP, Funcs: []*Func{f}}); err != nil {
			return nil, fmt.Errorf("%s: IR_P does not verify:\n%v", f.Name, err)
		}
	}
	// W11's LAST CLAUSE ONCE MORE: the blocks' functions are given what they read, and a table given back before its block is not to be read there. Each function's releases were checked before its blocks left it; the two faults of this kind were both made here, and nothing asked again.
	if len(o.made) > 0 && !PlantReleasesUnasked {
		for _, f := range append(append([]*Func(nil), fs...), o.made...) {
			if err := readsNothingReleased(tg, f); err != nil {
				return nil, fmt.Errorf("%s: what its blocks were given does not verify:\n%v", f.Name, err)
			}
		}
	}
	return o.made, nil
}

// readsNothingReleased is W11's last clause where the releases are the target's terms, `term.lang.release`, and no longer `release`: no statement after a table's release reads it (storageOp says which operation a term is).
func readsNothingReleased(tg *emit.Target, f *Func) error {
	type end struct {
		at loc
		of V
	}
	var ends []end
	storage := map[V]V{}
	var dropped []V
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && len(s.Args) > 0 && slices.Contains([]string{"release-keys", releaseWords, releaseWordsLast}, storageOp(tg, s.Name)) {
				dropped = append(dropped, s.Args[0])
			}
			switch s := &r.Stmts[i]; {
			case s.Op == OStorage && len(s.Res) == 1:
				storage[s.Res[0]] = s.Args[0]
			case s.Op == OCall && len(s.Args) > 0 && taken(storageOp(tg, s.Name)) > 0:
				if v, ok := storage[s.Args[0]]; ok {
					ends = append(ends, end{loc{r, i}, v})
				}
			}
		}
	})
	if len(ends) == 0 {
		return nil
	}
	c := newRelCtxOf(tg, f, true)
	// A WORD READ OUT OF A TABLE IS THE TABLE'S ONLY WHERE THE TABLE GIVES ITS WORDS BACK. `ks = keys(m)` holds m's words and is given back alone; a function given ks does not see m, and a word of ks used after was
	// read as a use of ks, so a sort of a map's words was refused (mapkeys-2027-01-01). PlantWordsAreTheTables.
	words := map[V]bool{}
	for _, v := range dropped {
		words[c.rootOf(v)] = true
	}
	names := func(u loc, v V) bool {
		vs := u.r.Args
		if u.i < len(u.r.Stmts) {
			vs = append(append([]V(nil), u.r.Stmts[u.i].Args...), u.r.Stmts[u.i].Store...)
		}
		return slices.ContainsFunc(vs, func(a V) bool { return c.rootOf(a) == v })
	}
	for _, e := range ends {
		v, d := c.rootOf(e.of), f.Body // where a parameter is from
		if at, ok := c.def[v]; ok && at.r != nil {
			d = at.r
		}
		for _, u := range c.uses[v] {
			if u.at != e.at && (words[v] || names(u.at, v) || PlantWordsAreTheTables) && c.mayFollow(d, e.at, u.at) {
				return fmt.Errorf("W11: %%%d is used after it is released", v)
			}
		}
	}
	return nil
}

// PlantWordsAreTheTables takes each word read out of a table for a part of the table, whoever's it is, as at first (TestAMapsWordsAreSorted).
var PlantWordsAreTheTables bool

// PlantReleasesUnasked does not ask W11 again after the blocks left their functions, as before (TestAGuardIsNoReadOfATable).
var PlantReleasesUnasked bool

// PlantPiOfPartKept leaves a π whose guard is built of what a block made, as before (TestAGuardOfAnOutlinedTest).
var PlantPiOfPartKept bool

// PlantPiOfMadeKept leaves it in a function made of a block (TestABlockInABlockThatAnswersALength).
var PlantPiOfMadeKept bool

type outliner struct {
	tg    *emit.Target
	small int
	def   map[*Func]map[V]*Stmt
	of    map[*Func]map[V]V // a π's source, a value's another renames
	made  []*Func
	byKey map[string][]*shared
	// inLoop holds the regions inside a loop's body, where a block runs once an iteration (chosenAfter)
	inLoop map[*Region]bool
	// erased is, of each function, each π erased and its source: a block shaped before the erasure names it among its arguments
	erased map[*Func]map[V]V
	// dbl is, of each function, the double word's values, which no block hands across its boundary (doubleCrosses)
	dbl map[*Func]map[V]bool
	// bufs is, of each function, its live buffers (typing.go's buffers)
	bufs map[*Func][]bool
}

// guard says a statement is a comparison: the language's, or a host's the verifier reads as one (callRel), pure, so made again where
// its π-parameters are.
func (o *outliner) guard(f *Func, s *Stmt) bool {
	if s.Op.IsCmp() {
		return true
	}
	if s.Op != OCall || len(s.Args) != 2 || len(s.Res) != 1 || f.Types[s.Res[0]] != "bool" {
		return false
	}
	p, ok := o.tg.Prims.Get(s.Name)
	return ok && p.Pure && (&verifier{tg: o.tg}).callRel(s.Name) != ""
}

// root is what a value of f renames.
func (o *outliner) root(f *Func, v V) V {
	for i := 0; i < 256; i++ {
		w, ok := o.of[f][v]
		if !ok {
			if d := o.def[f][v]; d != nil && d.Op == OThe && len(d.Args) == 1 {
				w, ok = d.Args[0], true
			}
		}
		if !ok {
			return v
		}
		v = w
	}
	return v
}

// block is one block to be a call: its statements in r between its marks at and end, of f.
type block struct {
	f       *Func
	r       *Region
	at, end int
	name    string
	fn      *Func  // its function, numbered from 0
	free    []V    // its arguments, in the function's order
	res     []V    // its results
	again   []Stmt // the comparisons made again after the call
	consts  []V    // its constants' values, in the order of the function's statements
	key     string // its text, its constants and ranges abstracted
	literal []string
	copied  map[V]bool // what is made again inside it, made before it too
	call    []Stmt     // what it becomes
}

func (o *outliner) index(f *Func) {
	d := map[V]*Stmt{}
	if o.of == nil {
		o.of = map[*Func]map[V]V{}
	}
	of := map[V]V{}
	o.of[f] = of
	for p, q := range f.same {
		of[p] = q
	}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			of[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				d[v] = &r.Stmts[i]
			}
		}
	})
	o.def[f] = d
}

// innermost is, of each region of f, its first block that holds no other, made ready to be a call; a block that is not to be one
// loses its marks on the way.
func (o *outliner) innermost(f *Func, r *Region) []*block {
	if r == nil {
		return nil
	}
	var out []*block
	for i := range r.Stmts {
		for _, sub := range r.Stmts[i].Sub {
			out = append(out, o.innermost(f, sub)...)
		}
	}
	out = append(out, o.innermost(f, r.Then)...)
	out = append(out, o.innermost(f, r.Else)...)
	reads := readsOf(r)
	// what is shaped already, by where its block begins: a mark dropped after it moves nothing of it, and shaping each block again at
	// every one dropped made a long body's outlining cubic (longmain-2026-12-24)
	shaped := map[int]*block{}
	drop := func(i int) {
		r.Stmts = append(r.Stmts[:i:i], r.Stmts[i+1:]...)
		reads.drop(i)
	}
	for again := true; again; {
		again = false
		var marks []int
		for i := range r.Stmts {
			if IsBlockMark(&r.Stmts[i]) {
				marks = append(marks, i)
			}
		}
		begins := 0
		for _, m := range marks {
			if r.Stmts[m].Name != BlockPrefix {
				begins++
			}
		}
		if begins == 0 { // a last mark whose first was another region's
			for i := len(marks) - 1; i >= 0; i-- {
				drop(marks[i])
			}
			return out
		}
		var ready []*block
		for k, at := range marks {
			if r.Stmts[at].Name == BlockPrefix {
				continue
			}
			if k+1 == len(marks) { // a block that does not end in its region: it stays where it is
				drop(at)
				again = true
				break
			}
			end := marks[k+1]
			if r.Stmts[end].Name != BlockPrefix {
				continue // another block begins inside it
			}
			if b := shaped[at]; b != nil {
				ready = append(ready, b)
				continue
			}
			body := r.Stmts[at+1 : end]
			if marked(body) {
				continue // a block below it is a call first
			}
			if n := size(body); n < o.small || o.guardedIn(f, body) || o.chosenAfter(f, r, end, body) || o.doubleCrosses(f, reads, end, body) || o.yieldsBuffer(f, r, end, body) {
				drop(end)
				drop(at)
				again = true
				break
			}
			shaped[at] = o.shape(f, r, reads, at, end, strings.TrimPrefix(r.Stmts[at].Name, BlockPrefix))
			ready = append(ready, shaped[at])
		}
		if !again {
			return append(out, ready...)
		}
	}
	return out
}

// marked says a block's statements' regions hold a mark.
func marked(ss []Stmt) bool {
	for _, s := range ss {
		for _, sub := range s.Sub {
			if markedIn(sub) {
				return true
			}
		}
	}
	return false
}

func markedIn(r *Region) bool {
	if r == nil {
		return false
	}
	for i := range r.Stmts {
		if IsBlockMark(&r.Stmts[i]) {
			return true
		}
	}
	return marked(r.Stmts) || markedIn(r.Then) || markedIn(r.Else)
}

// size is how many statements there are that make code, their regions' included. AN ASSUMPTION MAKES NONE, nor what is computed for it alone, its constant and its comparison: counted, what is known of a block made it larger, and a shift told that its count is not negative was outlined for it (evidence-2026-12-14). PlantAssumptionWeighs.
func size(ss []Stmt) int {
	uses, ghostOf := map[V]int{}, map[V]bool{} // who reads each, and whether an assumption does
	var all []*Stmt
	var read func(r *Region)
	block := func(ss []Stmt) {
		for i := range ss {
			s := &ss[i]
			all = append(all, s)
			for _, a := range s.Args {
				uses[a]++
			}
			for _, sub := range s.Sub {
				read(sub)
			}
		}
	}
	read = func(r *Region) {
		if r == nil {
			return
		}
		for _, p := range r.Pis {
			uses[p.Of]++
			uses[p.Other]++
		}
		block(r.Stmts)
		for _, a := range r.Args {
			uses[a]++
		}
		if r.T == TBranch {
			uses[r.Cond]++
		}
		read(r.Then)
		read(r.Else)
	}
	block(ss)
	n := len(all)
	if PlantAssumptionWeighs {
		return n
	}
	for i := len(all) - 1; i >= 0; i-- { // what reads a value is after what makes it
		s := all[i]
		for _, v := range s.Res {
			if d := uses[v]; d != 0 {
				s = nil // read by what makes code
				break
			}
		}
		if s == nil || s.Op != OAssume && (s.Op != OConst && !s.Op.IsCmp() || len(s.Res) != 1 || !ghostOf[s.Res[0]]) {
			continue
		}
		n--
		for _, a := range s.Args {
			uses[a]--
			ghostOf[a] = true
		}
	}
	return n
}

// PlantAssumptionWeighs counts an assumption and what is computed for it as code (TestAnAssumptionWeighsNothing).
var PlantAssumptionWeighs bool

// guardedIn says the block chooses by a truth value made before it and not by a comparison, whose π-parameters only its making
// justifies (W6): a parameter would hide it, so the block stays where it is.
func (o *outliner) guardedIn(f *Func, body []Stmt) bool {
	free := map[V]bool{}
	for _, v := range freeIn(&Region{Stmts: body, T: TYield}) {
		if d := o.def[f][v]; d == nil || !o.guard(f, d) && d.Op != OLen {
			free[v] = true
		}
	}
	found := false
	var walk func(r *Region)
	walk = func(r *Region) {
		if r == nil || found {
			return
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OIf && free[s.Args[0]] && (len(s.Sub[0].Pis) > 0 || len(s.Sub[1].Pis) > 0) {
				found = true
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		if r.T == TBranch {
			found = found || free[r.Cond] && (len(r.Then.Pis) > 0 || len(r.Else.Pis) > 0)
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(&Region{Stmts: body, T: TYield})
	return found
}

// chosenAfter says a truth value the block makes is what its region chooses by after it: the block introduces a sum,
// 𝔹 = 1 + 1, and the choice eliminates it. Kept together they are a case of a case, which fuses (the choice's arms reached from
// the block's own, case-of-known-constructor); a call between them makes the truth value a value, materialized by the callee and
// tested again by the caller. The windows JSON tree's scan tested `space?`'s outlined disjunction as one range and bit test before
// the jump table its other arms share, where the old compiler's one switch dispatched every byte (tree-2026-12-03). So the block
// stays where it is. The dual of guardedIn: there the truth value is made before the block and chosen by inside it.
//
// WHERE IT RUNS ONCE AN ITERATION. Outlining shares a block's code, which is space, paid once a copy; fusing the case of a case
// saves a materialized truth value and its second test, which is time, paid once an execution. Only a block in a loop's body runs
// more than once a call, so there the time is the cost and the block stays; elsewhere the space is, and it is outlined.
// TinyRetroPad's choices outside any loop, kept, made `trp.exe` 1 KB larger (treeshape-2026-12-03).
func (o *outliner) chosenAfter(f *Func, r *Region, end int, body []Stmt) bool {
	if PlantCaseOfCaseOutlined || !o.inLoop[r] {
		return false
	}
	made := map[V]bool{}
	for i := range body {
		for _, v := range body[i].Res {
			if f.Types[v] == "bool" {
				made[v] = true
			}
		}
	}
	if len(made) == 0 {
		return false
	}
	for i := end + 1; i < len(r.Stmts); i++ {
		if s := &r.Stmts[i]; s.Op == OIf && len(s.Args) > 0 && made[s.Args[0]] {
			return true
		}
	}
	return r.T == TBranch && made[r.Cond]
}

// loops marks the regions inside a loop's body, in is whether r is.
func (o *outliner) loops(r *Region, in bool) {
	if r == nil {
		return
	}
	if in {
		o.inLoop[r] = true
	}
	for i := range r.Stmts {
		for _, sub := range r.Stmts[i].Sub {
			o.loops(sub, in || r.Stmts[i].Op == OLoop)
		}
	}
	o.loops(r.Then, in)
	o.loops(r.Else, in)
}

// PlantPiKept keeps a π whose justification an outlined call carried away: the text's choice then has πs its guard does not
// imply (TestTheFileIsItsTextsPrint).
var PlantPiKept bool

// PlantSameUnread leaves a shared parameter's uses its own, as before: the text then has a π another name's guard justifies
// (TestTheFileIsItsTextsPrint).
var PlantSameUnread bool

// renameUses renames every value r and the regions in it read, by to: π sources, operands, storage, exits and conditions.
func renameUses(r *Region, to func(V) V) {
	vs := func(xs []V) {
		for i, x := range xs {
			xs[i] = to(x)
		}
	}
	(&Func{Body: r}).Walk(func(q *Region) {
		for i := range q.Pis {
			q.Pis[i].Of, q.Pis[i].Other = to(q.Pis[i].Of), to(q.Pis[i].Other)
		}
		for i := range q.Stmts {
			vs(q.Stmts[i].Args)
			vs(q.Stmts[i].Store)
		}
		vs(q.Args)
		if q.T == TBranch {
			q.Cond = to(q.Cond)
		}
	})
}

// PlantCaseOfCaseOutlined outlines a block whose truth value its region then chooses by, as before (TestACaseOfACaseStaysTogether).
var PlantCaseOfCaseOutlined bool

// shape is a block's function, its arguments and results, its constants and its key.
func (o *outliner) shape(f *Func, r *Region, reads *reads, at, end int, name string) *block {
	b := &block{f: f, r: r, at: at, end: end, name: name, copied: map[V]bool{}}
	body := append([]Stmt(nil), r.Stmts[at+1:end]...)
	blk := &Region{Stmts: body, T: TYield}
	free := freeIn(blk)
	// a comparison a π inside reads is made again inside, where the π's guard is (W6), and a length it compares. A STATEMENT MADE
	// AGAIN READS ITS ARGUMENTS AT THE BLOCK: pure as a function of values, but on LLVM `len t`, or a comparison of strings, reads
	// t's storage, which may be released by then. So it is made again only where each argument with storage already lives at the
	// block, free in it as written: words' `decimal(n)`, n = len(ks) taken before ks's release, outlined as a function of ks
	// called after it, printed a freed header (stepfive, (d)(iii)). PlantLenCopiedFree makes every one again.
	// AND A π IS NO READ: it says of a table what a guard showed and the table may be given back by then, so a table only π's name is not alive at the block, and they go, for the block's function would take it for nothing. `m = len(os.Args())`, the arguments given
	// back, and `m < 9` asked in a loop after: the loop's function took them and read a length out of freed memory (outlinedlen-2027-01-01, a wrong answer). PlantPiReadsStorage.
	stored := func(v V) bool { return isSized(f.Types[v]) || f.Types[v] == "string" || f.Types[v] == "ptr" }
	lives := map[V]bool{}
	live := func(vs []V) {
		for _, v := range vs {
			lives[o.root(f, v)] = true
		}
	}
	if PlantPiReadsStorage {
		live(free)
	}
	(&Func{Body: blk}).Walk(func(q *Region) { // what it reads, through a π or not
		for i := range q.Stmts {
			live(q.Stmts[i].Args)
			live(q.Stmts[i].Store)
		}
		live(q.Args)
	})
	if !PlantPiReadsStorage && !PlantLenCopiedFree {
		gone := false
		(&Func{Body: blk}).Walk(func(q *Region) {
			kept := q.Pis[:0:0]
			for _, p := range q.Pis {
				if !stored(p.Of) || lives[o.root(f, p.Of)] {
					kept = append(kept, p)
				}
			}
			gone = gone || len(kept) < len(q.Pis)
			q.Pis = kept
		})
		if gone {
			reads.stale = true
			free = freeIn(blk)
		}
	}
	alive := func(d *Stmt) bool {
		for _, a := range d.Args {
			if stored(a) && !lives[o.root(f, a)] && !PlantLenCopiedFree {
				return false
			}
		}
		return true
	}
	for again := true; again; {
		again = false
		for _, v := range free {
			if d := o.def[f][v]; d != nil && (o.guard(f, d) || d.Op == OLen || d.Op == OConst) && alive(d) {
				c := *d
				c.Args, c.Res = append([]V(nil), d.Args...), append([]V(nil), d.Res...)
				blk.Stmts = append([]Stmt{c}, blk.Stmts...)
				b.copied[v] = true
				again = true
			}
		}
		free = freeIn(blk)
	}
	// A π WHOSE JUSTIFICATION THE CALL CARRIES AWAY IS ERASED: a truth value the block makes and returns, not one comparison made
	// again after it (a disjunction, a host's test), may choose what follows, and that choice's πs then have a guard the text does
	// not show to imply them (W6, Theorem E). At IR_P the decision is done, and a π is the identity on its value: its readers read
	// its source, and nothing the text says is unjustified (os.classify's not-found?, step 5(d)'s item 1). Keeping the block in
	// place instead cost TinyRetroPad a kilobyte. It is done before the block's results are chosen, so a π's source the arms now read
	// is one of them.
	if !PlantPiKept {
		// the truth values the block makes, not one comparison, that what follows reads: its results-to-be
		made := map[V]bool{}
		for i := range body {
			for _, v := range body[i].Res {
				if reads.after(v, end) && f.Types[v] == "bool" && !o.guard(f, &body[i]) {
					made[v] = true
				}
			}
		}
		erase := func(arm *Region) {
			if len(arm.Pis) == 0 {
				return
			}
			of := map[V]V{}
			if o.erased == nil {
				o.erased = map[*Func]map[V]V{}
			}
			if o.erased[f] == nil {
				o.erased[f] = map[V]V{}
			}
			for _, p := range arm.Pis {
				of[p.V] = p.Of
				o.erased[f][p.V] = p.Of
			}
			arm.Pis = nil
			reads.stale = true
			renameUses(arm, func(v V) V {
				for i := 0; i < 8; i++ {
					w, ok := of[v]
					if !ok {
						return v
					}
					v = w
				}
				return v
			})
		}
		for i := end + 1; i < len(r.Stmts); i++ {
			if st := &r.Stmts[i]; st.Op == OIf && len(st.Args) > 0 && made[st.Args[0]] && len(st.Sub) == 2 {
				erase(st.Sub[0])
				erase(st.Sub[1])
			}
		}
		if r.T == TBranch && made[r.Cond] {
			erase(r.Then)
			erase(r.Else)
		}
	}
	// its results, what it makes that what follows reads; a comparison what follows reads is made after the call, where a π's guard
	// is (W6)
	if reads.stale {
		*reads = *readsOf(r)
	}
	read := map[V]bool{}
	for _, s := range body {
		for _, v := range s.Res {
			if reads.after(v, end) {
				read[v] = true
			}
		}
	}
	for _, s := range body {
		for _, v := range s.Res {
			if read[v] && o.guard(f, &s) {
				b.again = append(b.again, s)
				for _, a := range s.Args {
					read[a] = true
				}
			}
		}
	}
	in := map[V]bool{}
	for _, s := range body {
		for _, v := range s.Res {
			if read[v] && !o.guard(f, &s) && !in[v] {
				b.res, in[v] = append(b.res, v), true
			}
		}
	}

	blk.Args = b.res
	b.free = free
	fn := &Func{}
	num := map[V]V{}
	var of []V // a number's value
	var types []string
	number := func(v V) V {
		if w, ok := num[v]; ok {
			return w
		}
		w := V(len(types))
		num[v] = w
		of = append(of, v)
		types = append(types, f.Types[v])
		return w
	}
	for _, v := range free {
		fn.Params = append(fn.Params, number(v))
	}
	fn.Body = renumber(blk, number)
	for _, v := range b.res {
		fn.Results = append(fn.Results, f.Types[v])
	}
	fn.Types = types
	for i, v := range of {
		if l, ok := f.Long[v]; ok {
			if fn.Long == nil {
				fn.Long = map[V][2]int64{}
			}
			fn.Long[V(i)] = l
		}
	}
	// its constants in the order of its statements, and its key with them and its ranges abstracted
	key := &Func{Params: fn.Params, Body: cloneRegion(fn.Body), Types: make([]string, len(types))}
	for i, t := range types {
		key.Types[i] = o.repOf(t)
	}
	for _, t := range fn.Results {
		key.Results = append(key.Results, o.repOf(t))
	}
	var walk func(src, dst *Region)
	walk = func(src, dst *Region) {
		if src == nil {
			return
		}
		for i := range src.Stmts {
			s := &src.Stmts[i]
			if len(s.Res) == 1 && blockConst(s, f.Types[of[s.Res[0]]]) && !in[of[s.Res[0]]] {
				b.consts = append(b.consts, of[s.Res[0]])
				if s.Op == OGlobal { // a table of constants, named by its integers (ADR 0209)
					b.literal = append(b.literal, s.Name)
					dst.Stmts[i].Name, dst.Stmts[i].Lit = "k", nil
				} else {
					b.literal = append(b.literal, s.Lit.String())
					dst.Stmts[i].Lit = core.Name("k")
				}
			}
			for k, sub := range s.Sub {
				walk(sub, dst.Stmts[i].Sub[k])
			}
		}
		walk(src.Then, dst.Then)
		walk(src.Else, dst.Else)
	}
	walk(fn.Body, key.Body)
	b.fn = fn
	b.key = Print(&Program{Target: o.tg.Name, Stage: StageP, Funcs: []*Func{key}})
	return b
}

func isIntConst(s *Stmt) bool { return s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt }

// blockConst is a constant a class of blocks may disagree on and take as a parameter: an integer, or a table of constants, which is
// a constant too (ADR 0209), its read costing nothing wherever it stands. Read inside a block, each table its own constant in the
// text, blocks that differ only in the table they read were each a function (the JSON tree's parse four, 1.10 → 1.18× the old
// compiler's on windows).
func blockConst(s *Stmt, ty string) bool {
	return isIntConst(s) && isInt(ty) || s.Op == OGlobal && s.Lit != nil && !PlantGlobalNotLifted
}

// PlantGlobalNotLifted keeps a table of constants inside each block: blocks that read different tables are then each a function
// (TestATableReadIsLiftedLikeAConstant).
var PlantGlobalNotLifted bool

// group makes one function of each class of blocks of one key, with a parameter at each constant they disagree on, and puts each
// block's call in its place.
func (o *outliner) group(bs []*block) {
	classes := map[string][]*block{}
	var keys []string
	for i, b := range bs {
		k := b.key
		if PlantNoBlockShare {
			k += fmt.Sprint(i)
		}
		if classes[k] == nil {
			keys = append(keys, k)
		}
		classes[k] = append(classes[k], b)
	}
	sort.Strings(keys)
	for _, k := range keys {
		cl := classes[k]
		if o.reuse(k, cl) {
			continue
		}
		g := cl[0].fn
		varies := map[int]bool{}
		for _, b := range cl[1:] {
			for i, l := range b.literal {
				if l != cl[0].literal[i] {
					varies[i] = true
				}
			}
			for i, t := range b.fn.Types { // the hull of their ranges
				g.Types[i] = hullType(g.Types[i], t)
			}
			for i, t := range b.fn.Results {
				g.Results[i] = hullType(g.Results[i], t)
			}
			g.joinLengths(b.fn)
		}
		// a constant they disagree on is a parameter, and its statement leaves the body
		ci := 0
		var extra []V
		var extraAt []int // each lifted constant's place among the blocks' literals
		var lift func(r *Region)
		lift = func(r *Region) {
			if r == nil {
				return
			}
			var out []Stmt
			for i := range r.Stmts {
				s := r.Stmts[i]
				if len(s.Res) == 1 && blockConst(&s, g.Types[s.Res[0]]) && !slices.Contains(g.Body.Args, s.Res[0]) { // shape's literals, which a constant that is a result is none of
					c := ci
					ci++
					if varies[c] {
						extra = append(extra, s.Res[0]) // its set the hull of the blocks'
						extraAt = append(extraAt, c)
						continue
					}
				}
				for _, sub := range s.Sub {
					lift(sub)
				}
				out = append(out, s)
			}
			r.Stmts = out
			lift(r.Then)
			lift(r.Else)
		}
		lift(g.Body)
		// two parameters every call gives one value renamed are one (W6 reads a π's source through them)
		for i := range cl[0].free {
			for j := 0; j < i; j++ {
				one := true
				for _, b := range cl {
					one = one && o.root(b.f, b.free[i]) == o.root(b.f, b.free[j])
				}
				if one {
					if g.same == nil {
						g.same = map[V]V{}
					}
					if _, has := g.same[g.Params[i]]; !has {
						g.same[g.Params[i]] = g.Params[j]
					}
				}
			}
		}
		// AND TWO CONSTANTS EVERY BLOCK AGREES ON ARE ONE (Plotkin's least general generalization, 1970: one disagreement, one
		// variable): `l >= 48 && l <= 57 -> l - 48` and `… 65 … 90 …` of base32's two alphabets made 57 two parameters, the `&&`'s
		// test and its arm's π, and the π was no longer implied by its guard (W6, storechain-2026-12-21). Every use of the second
		// reads the first, and the second is a parameter no use reads: a renaming, not an equality to record. Recorded in `same`,
		// whose keys the renumbering below moves, the verifier read two other values as one (segment-lent, json-tree). PlantConstantsApart.
		one := map[V]V{}
		for i := range extra {
			for j := 0; j < i && !PlantConstantsApart; j++ {
				all := true
				for _, b := range cl {
					all = all && b.literal[extraAt[i]] == b.literal[extraAt[j]]
				}
				if all {
					one[extra[i]] = extra[j]
					break
				}
			}
		}
		if len(one) > 0 {
			renameUses(g.Body, func(v V) V {
				if w, ok := one[v]; ok {
					return w
				}
				return v
			})
		}
		// AND THE BODY READS THEM AS ONE: a parameter every call gives another's value is that value, so its uses are the other's.
		// The text then says it (ADR 0038): a π the guard of another name justifies (len %2 beside len %0) is W6's again, where
		// same alone, in memory, had told the verifier and the text did not (sort.pass, step 5(d)'s item 1)
		if len(g.same) > 0 && !PlantSameUnread {
			to := func(v V) V {
				for i := 0; i < 8; i++ {
					w, ok := g.same[v]
					if !ok {
						return v
					}
					v = w
				}
				return v
			}
			renameUses(g.Body, to)
		}
		g.Params = append(g.Params, extra...)
		if len(g.Results) == 0 { // a call has a value: what does only effects answers 0, which nothing reads
			z := V(len(g.Types))
			g.Types = append(g.Types, "int")
			g.Body.Stmts = append(g.Body.Stmts, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{z}})
			g.Body.Args = []V{z}
			g.Results = []string{"int"}
		}
		text := Print(&Program{Target: o.tg.Name, Stage: StageP, Funcs: []*Func{g}})
		sum := sha256.Sum256([]byte(text))
		// A SYMBOL IS NO INTRINSIC'S: LLVM reserves the names llvm.*, and a module under llvm/ spelled with "." for "/" was in
		// it (`llvm.os.class~…`: "llvm intrinsics cannot be defined"), and a/b.c and a.b.c were one symbol. "/" is an identifier
		// character of the IR's text (core's symbolChars) and LLVM quotes a name holding it, so a path keeps its "/": the map is
		// injective and its image misses llvm.*. "$" was tried first, and is no character of the IR's text (ADR 0038).
		// PlantOutlineSlashDot spells "/" as "." again.
		slash := "/"
		if PlantOutlineSlashDot {
			slash = "."
		}
		// A member of a family over sets, `sort.by#[int]`, goes by its family's name: a set is spelled with what no identifier has, and the text's digest tells one member from another (wholefill-2026-12-29).
		name := cl[0].name
		for i := strings.Index(name, "#["); i > 0 && !PlantOutlineNamesSets; i = strings.Index(name, "#[") {
			end, deep := i+1, 0
			for ; end < len(name); end++ {
				if name[end] == '[' {
					deep++
				} else if name[end] == ']' {
					if deep--; deep == 0 {
						break
					}
				}
			}
			name = name[:i] + name[min(end+1, len(name)):]
		}
		g.Name = strings.NewReplacer("/", slash, "#", "~", ":", ".").Replace(fmt.Sprintf("%s~%x", name, sum[:5]))
		o.made = append(o.made, g)
		calleeMu.Lock()
		regOf(o.tg).callees[calleeKey{g.Name, false}] = g
		calleeMu.Unlock()
		registerProgramFunc(o.tg, g)
		if o.byKey == nil {
			o.byKey = map[string][]*shared{}
		}
		o.byKey[k] = append(o.byKey[k], &shared{g: g, lit: cl[0].literal, varies: varies})
		for _, b := range cl {
			o.callOf(b, g, varies)
		}
	}
	// each block's call in its place, the last of a region first, so that the others' places stand
	sort.SliceStable(bs, func(i, j int) bool { return bs[i].at > bs[j].at })
	for _, b := range bs {
		r := b.r
		r.Stmts = append(append(append([]Stmt(nil), r.Stmts[:b.at]...), b.call...), r.Stmts[b.end+1:]...)
	}
}

// shared is a function made of a key's blocks: their first's constants, and those that are its parameters.
type shared struct {
	g      *Func
	lit    []string
	varies map[int]bool
}

// reuse makes a class's blocks calls of a function an earlier round made of their key, where they agree with it on every constant
// it keeps and on the parameters it reads as one; its sets are then the hull of theirs too.
func (o *outliner) reuse(k string, cl []*block) bool {
	if PlantNoBlockShare {
		return false
	}
	for _, sh := range o.byKey[k] {
		fits := true
		for _, b := range cl {
			for i, l := range b.literal {
				fits = fits && (sh.varies[i] || i < len(sh.lit) && l == sh.lit[i])
			}
			for p, q := range sh.g.same {
				pi, qi := -1, -1
				for i, x := range sh.g.Params {
					if x == p {
						pi = i
					}
					if x == q {
						qi = i
					}
				}
				fits = fits && pi >= 0 && qi >= 0 && pi < len(b.free) && qi < len(b.free) && o.root(b.f, b.free[pi]) == o.root(b.f, b.free[qi])
			}
		}
		if !fits {
			continue
		}
		for _, b := range cl {
			for i, t := range b.fn.Types {
				if i < len(sh.g.Types) {
					sh.g.Types[i] = hullType(sh.g.Types[i], t)
				}
			}
			for i, t := range b.fn.Results {
				if i < len(sh.g.Results) {
					sh.g.Results[i] = hullType(sh.g.Results[i], t)
				}
			}
			sh.g.joinLengths(b.fn)
			o.callOf(b, sh.g, sh.varies)
		}
		registerProgramFunc(o.tg, sh.g)
		return true
	}
	return false
}

// callOf is a block's call of g, its varying constants given.
func (o *outliner) callOf(b *block, g *Func, varies map[int]bool) {
	{
		{
			args := append([]V(nil), b.free...)
			for i, v := range args { // a π erased since the block was shaped is its source (shape's erasure)
				for k := 0; k < 8; k++ {
					w, ok := o.erased[b.f][v]
					if !ok {
						break
					}
					v = w
				}
				args[i] = v
			}
			var call []Stmt
			for i, v := range b.consts {
				if varies[i] {
					if !b.copied[v] {
						call = append(call, *o.def[b.f][v])
					}
					args = append(args, v)
				}
			}
			res := b.res
			if len(res) == 0 {
				u := V(len(b.f.Types))
				b.f.Types = append(b.f.Types, "int")
				res = []V{u}
			}
			call = append(call, Stmt{Op: OCall, Name: g.Name, Args: args, Res: res})
			for _, s := range b.again {
				c := s
				c.Args, c.Res = append([]V(nil), s.Args...), append([]V(nil), s.Res...)
				call = append(call, c)
			}
			b.call = call
		}
	}
}

var rangeIn = regexp.MustCompile(`int (-?[0-9]+) (-?[0-9]+)`)

// repOf is a set as its representation: a range the word, unless the target holds one in a narrower scalar; a table's element by its
// width.
func (o *outliner) repOf(t string) string {
	// a range is its rung: the signed word, the unsigned one, or itself past both (another representation, not abstracted)
	rung := func(s string) string {
		m := rangeIn.FindStringSubmatch(s)
		lo, _ := new(big.Int).SetString(m[1], 10)
		hi, _ := new(big.Int).SetString(m[2], 10)
		switch {
		case lo.IsInt64() && hi.IsInt64() && o.tg.ScalarWidth == 32 && lo.Int64() >= -1<<31 && hi.Int64() < 1<<31:
			return "int32"
		case lo.IsInt64() && hi.IsInt64():
			return "int S"
		case lo.Sign() >= 0 && hi.IsUint64():
			return "int U"
		}
		return s
	}
	out := rangeIn.ReplaceAllStringFunc(t, rung)
	if strings.HasPrefix(t, "array ") || strings.HasPrefix(t, "buffer ") {
		return fmt.Sprintf("%s/%d", out, ElemBytes(o.tg, t))
	}
	return out
}

// A FRESH BUFFER STORED INTO AFTER THE BLOCK IS NO FUNCTION'S RESULT: a table a function returns is frozen to its caller,
// unless it is a lent buffer handed back, which the call carries (lend.go). So a block whose result is a live buffer the
// block may have allocated, and that what follows stores into (a map's grown table, ADR 0215, the old table or a fresh one,
// claimed in place next), stays where it is: W7 would refuse the store into the call's result. Any other buffer result is
// outlined as before. PlantBufferOutlined outlines it anyway, and W7 refuses the caller's store.
func (o *outliner) yieldsBuffer(f *Func, r *Region, end int, body []Stmt) bool {
	if PlantBufferOutlined {
		return false
	}
	if o.bufs == nil {
		o.bufs = map[*Func][]bool{}
	}
	if o.bufs[f] == nil {
		o.bufs[f] = buffers(o.tg, f)
	}
	rest := &Region{Stmts: r.Stmts[end+1:], T: r.T, Args: r.Args, Cond: r.Cond, Then: r.Then, Else: r.Else}
	for i := range body {
		for _, v := range body[i].Res {
			if int(v) < len(o.bufs[f]) && o.bufs[f][v] && storedInto(rest, v) && bornIn(body, v) {
				return true
			}
		}
	}
	return false
}

// bornIn says v may be storage the block allocates: traced back through stores, ascriptions, joins, loops and π's, it
// reaches a table made there. A lent buffer handed back reaches only its parameter, which a lending call carries (lend.go).
func bornIn(body []Stmt, v V) bool {
	src := map[V][]V{}
	born := map[V]bool{}
	exits := func(x *Region, res []V) {
		var w func(x *Region)
		w = func(x *Region) {
			if x.T == TYield || x.T == TBreak || x.T == TContinue {
				for k, a := range x.Args {
					if k < len(res) {
						src[res[k]] = append(src[res[k]], a)
					}
				}
			}
			if x.T == TBranch {
				w(x.Then)
				w(x.Else)
			}
		}
		w(x)
	}
	var walk func(x *Region)
	walk = func(x *Region) {
		for _, p := range x.Pis {
			src[p.V] = append(src[p.V], p.Of)
		}
		for i := range x.Stmts {
			d := &x.Stmts[i]
			switch {
			case d.Op == ONew || d.Op == ONewMap || d.Op == OArray || d.Op == OTabulate ||
				d.Op == OCall && (d.Name == "alloc" || d.Name == "alloc-raw"):
				for _, r := range d.Res {
					born[r] = true
				}
			case (d.Op == OSet || d.Op == OInsert || d.Op == OThe || d.Op == OFreeze) && len(d.Args) > 0 && len(d.Res) > 0:
				src[d.Res[0]] = append(src[d.Res[0]], d.Args[0])
			case d.Op == OIf:
				for _, sub := range d.Sub {
					exits(sub, d.Res)
				}
			case d.Op == OLoop && len(d.Sub) > 0:
				for k, a := range d.Args {
					if k < len(d.Sub[0].Params) {
						src[d.Sub[0].Params[k]] = append(src[d.Sub[0].Params[k]], a)
					}
				}
				exits(d.Sub[0], d.Res)
			}
			for _, sub := range d.Sub {
				walk(sub)
			}
		}
		if x.T == TBranch {
			walk(x.Then)
			walk(x.Else)
		}
	}
	walk(&Region{Stmts: body, T: TYield})
	seen := map[V]bool{}
	for todo := []V{v}; len(todo) > 0; {
		x := todo[0]
		todo = todo[1:]
		if seen[x] {
			continue
		}
		seen[x] = true
		if born[x] {
			return true
		}
		todo = append(todo, src[x]...)
	}
	return false
}

// storedInto says r stores into v: a `set` or an insert of v or of a π of it. (A loop's parameter v starts is a buffer to
// W7 of its own, where its `continue` brings a store's result.)
func storedInto(r *Region, v V) bool {
	same := map[V]bool{v: true}
	for grew := true; grew; {
		grew = false
		var walk func(x *Region)
		walk = func(x *Region) {
			for _, p := range x.Pis {
				if same[p.Of] && !same[p.V] {
					same[p.V], grew = true, true
				}
			}
			for i := range x.Stmts {
				d := &x.Stmts[i]
				for _, sub := range d.Sub {
					walk(sub)
				}
			}
			if x.T == TBranch {
				walk(x.Then)
				walk(x.Else)
			}
		}
		walk(r)
	}
	found := false
	var walk func(x *Region)
	walk = func(x *Region) {
		for i := range x.Stmts {
			d := &x.Stmts[i]
			if (d.Op == OSet || d.Op == OInsert) && len(d.Args) > 0 && same[d.Args[0]] {
				found = true
			}
			for _, sub := range d.Sub {
				walk(sub)
			}
		}
		if x.T == TBranch {
			walk(x.Then)
			walk(x.Else)
		}
	}
	walk(r)
	return found
}

// PlantBufferOutlined outlines a block whose result is stored into after it, as before ADR 0215 met one.
var PlantBufferOutlined bool

// hullType is the least set of both, where they differ only in their ranges' ends.
func hullType(a, b string) string {
	if a == b {
		return a
	}
	if a == "int" || b == "int" { // ℤ is a representation of its own, which no range shares
		return a
	}
	if strings.HasPrefix(a, "array ") != strings.HasPrefix(b, "array ") {
		return a
	}
	ra, rb := rangeIn.FindAllStringSubmatchIndex(a, -1), rangeIn.FindAllStringSubmatchIndex(b, -1)
	if len(ra) != len(rb) || rangeIn.ReplaceAllString(a, "int") != rangeIn.ReplaceAllString(b, "int") {
		return a
	}
	out, last := "", 0
	for k := range ra {
		alo, _ := new(big.Int).SetString(a[ra[k][2]:ra[k][3]], 10)
		ahi, _ := new(big.Int).SetString(a[ra[k][4]:ra[k][5]], 10)
		blo, _ := new(big.Int).SetString(b[rb[k][2]:rb[k][3]], 10)
		bhi, _ := new(big.Int).SetString(b[rb[k][4]:rb[k][5]], 10)
		if blo.Cmp(alo) < 0 {
			alo = blo
		}
		if bhi.Cmp(ahi) > 0 {
			ahi = bhi
		}
		out += a[last:ra[k][0]] + fmt.Sprintf("int %s %s", alo, ahi)
		last = ra[k][1]
	}
	return out + a[last:]
}

// freeIn is what a region reads and does not make, in the order it is first read.
//
// A value is a small integer, so what is known of each is an entry of a table and not of three maps: asked of every block the outliner
// tries, it was a sixth of a big program's compile (rulevalue-2026-12-19).
func freeIn(r *Region) []V {
	type known struct{ made, used bool }
	var at []known
	var order []V // the values read, in the order each is first
	of := func(v V) *known {
		if int(v) >= len(at) {
			at = append(at, make([]known, int(v)+1-len(at)+len(at)/2)...)
		}
		return &at[v]
	}
	note := func(v V) {
		if v < 0 {
			return
		}
		if k := of(v); !k.used {
			k.used = true
			order = append(order, v)
		}
	}
	var walk func(r *Region)
	walk = func(r *Region) {
		if r == nil {
			return
		}
		for _, p := range r.Params {
			of(p).made = true
		}
		for _, p := range r.Pis {
			of(p.V).made = true
			note(p.Of)
			note(p.Other)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, a := range s.Args {
				note(a)
			}
			for _, a := range s.Store {
				note(a)
			}
			for _, v := range s.Res {
				of(v).made = true
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		for _, a := range r.Args {
			note(a)
		}
		if r.T == TBranch {
			note(r.Cond)
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	var out []V
	for _, v := range order {
		if !at[v].made {
			out = append(out, v)
		}
	}
	return out
}

// renumber is a copy of r with each value numbered by num.
func renumber(r *Region, num func(V) V) *Region {
	if r == nil {
		return nil
	}
	out := &Region{T: r.T}
	for _, p := range r.Params {
		out.Params = append(out.Params, num(p))
	}
	for _, p := range r.Pis {
		out.Pis = append(out.Pis, Pi{V: num(p.V), Of: num(p.Of), Other: num(p.Other), Rel: p.Rel, Len: p.Len})
	}
	for _, s := range r.Stmts {
		t := s
		t.Args, t.Res, t.Sub, t.Store = nil, nil, nil, nil
		for _, a := range s.Args {
			t.Args = append(t.Args, num(a))
		}
		for _, a := range s.Store {
			t.Store = append(t.Store, num(a))
		}
		for _, v := range s.Res {
			t.Res = append(t.Res, num(v))
		}
		for _, sub := range s.Sub {
			t.Sub = append(t.Sub, renumber(sub, num))
		}
		out.Stmts = append(out.Stmts, t)
	}
	for _, a := range r.Args {
		out.Args = append(out.Args, num(a))
	}
	if r.T == TBranch {
		out.Cond = num(r.Cond)
		out.Then, out.Else = renumber(r.Then, num), renumber(r.Else, num)
	}
	return out
}

// PlantOutlineSlashDot spells a path's "/" as "." in an outlined function's name, as first built: a module under llvm/ then names
// an LLVM intrinsic (TestAnOutlinedNameIsNoIntrinsics).
var PlantOutlineSlashDot bool

// PlantLenCopiedFree makes every length a block reads again inside it, as first built: a table's length read after its release
// (TestALengthIsMadeAgainOnlyWhereItsTableLives).
var PlantLenCopiedFree bool

// PlantPiReadsStorage has a π of a table count as a read of it, as before (TestAGuardIsNoReadOfATable).
var PlantPiReadsStorage bool

// doubleCrosses says a block would hand a value of the double word across its function's boundary, as an argument or a
// result: E is a term computed in place (ADR 0103, 0153; W14), never a function's value, so the block stays where it is.
// rational's halves, its loop's double-word value yielded out of the outlined block, did not verify. PlantDoubleOutlined.
func (o *outliner) doubleCrosses(f *Func, reads *reads, end int, body []Stmt) bool {
	if PlantDoubleOutlined {
		return false
	}
	if o.dbl == nil {
		o.dbl = map[*Func]map[V]bool{}
	}
	d, ok := o.dbl[f]
	if !ok {
		d = Doubles(f)
		o.dbl[f] = d
	}
	if len(d) == 0 {
		return false
	}
	for _, v := range freeIn(&Region{Stmts: body, T: TYield}) {
		if d[v] {
			return true
		}
	}
	for i := range body {
		for _, v := range body[i].Res {
			if d[v] && reads.after(v, end) {
				return true
			}
		}
	}
	return false
}

// reads is where a region last reads each value, by the statement, its regions with it, and its exit last. A value is made once, so
// one a block makes is free in what follows the block exactly where its last read is after it: one walk of the region answers for
// every block of it, where a walk of the rest for each made a body of many blocks quadratic.
type reads struct {
	last  map[V]int
	at    []int // each statement's place when the walk was made, which a mark dropped since does not change
	exit  int
	stale bool // an arm's πs were erased since
}

func readsOf(r *Region) *reads {
	rs := &reads{last: map[V]int{}, at: make([]int, len(r.Stmts)), exit: len(r.Stmts)}
	note := func(i int, vs ...V) {
		for _, v := range vs {
			rs.last[v] = i
		}
	}
	var walk func(q *Region, i int)
	walk = func(q *Region, i int) {
		if q == nil {
			return
		}
		for _, p := range q.Pis {
			note(i, p.Of, p.Other)
		}
		for k := range q.Stmts {
			s := &q.Stmts[k]
			note(i, s.Args...)
			note(i, s.Store...)
			for _, sub := range s.Sub {
				walk(sub, i)
			}
		}
		note(i, q.Args...)
		if q.T == TBranch {
			note(i, q.Cond)
			walk(q.Then, i)
			walk(q.Else, i)
		}
	}
	for i := range r.Stmts {
		rs.at[i] = i
		walk(&Region{Stmts: r.Stmts[i : i+1]}, i)
	}
	walk(&Region{Args: r.Args, T: r.T, Cond: r.Cond, Then: r.Then, Else: r.Else}, rs.exit)
	return rs
}

func (rs *reads) drop(i int) { rs.at = append(rs.at[:i:i], rs.at[i+1:]...) }

// after says v is read after the region's statement i.
func (rs *reads) after(v V, i int) bool {
	l, ok := rs.last[v]
	return ok && l > rs.at[i]
}

// PlantDoubleOutlined outlines a block whatever of the double word crosses it (TestARationalOfAnySize).
var PlantDoubleOutlined bool

// PlantConstantsApart makes each lifted constant a parameter of its own, as before (TestTwoEqualConstantsAreOneParameter).
var PlantConstantsApart bool

// PlantOutlineNamesSets keeps the sets in that name, which the reader of the IR's text refuses (TestAMembersFunctionIsNamed).
var PlantOutlineNamesSets bool
