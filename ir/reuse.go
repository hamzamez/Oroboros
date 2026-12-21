package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A DEAD TABLE'S STORAGE IS REUSED BY THE NEXT TABLE OF ITS SIZE (ADR 0096,
// R1b). After W11 a released region has no reference, so its address is
// unobservable, and as transformers of the heap
//
//	release(p, b) ; q ← region(b)   ≡   q ← zero(p, b)
//
// region's contract being b fresh bytes, every one 0. That is Perceus's reuse
// (Reinking et al. 2021), and frame-limited reuse when the token is carried to
// the next allocation (Lorenzen and Leijen 2022). A token flows forward from a
// death to the next allocation of its size:
//   - LOCALLY, a release followed in its region by an allocation of its size:
//     the allocation takes the region, and the release is gone;
//   - ACROSS A LOOP'S BACK EDGE, where a carried table dies at the end of an
//     iteration and the next is made early in the next one. The body gains a
//     token parameter, null on entry, and the token is LINEAR: on every path
//     through the body it is consumed once, by the allocation that takes it
//     (`reuse`: the token zeroed, or a fresh region when it is null), or given
//     back (`discard`: released unless null) at the start of an arm that does
//     not allocate. Every continuing arm passes the next token: the storage of
//     a table of the size it releases, or null.
// Sizes are static, the facts' singletons, so a token never meets a table it
// does not fit. W12 checks every token apart from the pass.
//
// A SIZE OF THE RUN'S (R1d): a region answered for b serves any b' ≤ b of the
// same class (Σ_OS's `class`, the rule `region` and `release` dispatch on),
//
//	release(p, b) ; q ← region(b')   ≡   q ← zero(p, b')     for b' ≤ b, class(b') = class(b)
//
// and a reuse keeps the region's class, so the table's own release later gives
// it back by the right rule. Where either size is not static the token carries
// its table's element count k with it, and `reuse-fit` compares the request
// with it at run time, taking the region when it fits and giving it back
// otherwise. A K(ℕ*) value's size grows slowly across a loop, so its dead
// predecessor's region almost always fits.

// The planted faults, each of which W12 must refuse.
var (
	// PlantFitCount hands a fitting token the allocation's own count as k, not
	// its table's: a region too small taken as fitting.
	PlantFitCount bool
	// PlantFitUnchecked takes a token of a run-time size by `reuse`, unchecked.
	PlantFitUnchecked bool
	// PlantReuseSize hands a token to an allocation of another size.
	PlantReuseSize bool
	// PlantReuseKeepRelease keeps the release of a region handed on as a
	// token: freed, then written.
	PlantReuseKeepRelease bool
	// PlantTokenLeavesOnly hands a loop's token to its terminal arms' allocations alone, as before heapone-2026-12-16: an
	// allocation before the round's last branch takes none (TestATokenReachesTheRoundsPrefix).
	PlantTokenLeavesOnly bool
	// PlantTokenTakenBeforeAppend rewrites the allocation through the pointer taken before its arms were given their tokens, as
	// before: a token can go into the next round untaken (TestATokenIsTakenWhereItsArmIsWritten).
	PlantTokenTakenBeforeAppend bool
	// PlantReuseNoDiscard leaves a token unconsumed on an arm that does not
	// allocate.
	PlantReuseNoDiscard bool
)

// a release statement: release(storage(t), len t, w) at r.Stmts[i]
type relStmt struct {
	r    *Region
	i    int
	p    V     // the storage
	size int64 // n·w + 8, or −1 when not static
	n, w V     // the count and the width
}

// an allocation statement: q = alloc(count, w) at r.Stmts[i], or a call of an
// instance with a token variant, whose result is a request of the run's size at
// width wc (ADR 0125)
type allocStmt struct {
	r    *Region
	i    int
	size int64
	n, w V
	call bool
	wc   int64
}

// staticInt is v's value when a constant or a singleton fact gives it.
func staticInt(def map[V]*Stmt, fs []fact, v V) (int64, bool) {
	if s := def[v]; s != nil && s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt {
		return s.Lit.Int, true
	}
	if int(v) >= len(fs) {
		return 0, false
	}
	x := fs[v].v
	if !x.bot && !x.nlo && !x.phi && !x.lo.lt(x.hi) && x.lo.big().IsInt64() {
		return x.lo.big().Int64(), true
	}
	return 0, false
}

// terminalArms is a loop body's terminator tree's leaves: the regions an
// iteration ends in, one on every path.
func terminalArms(body *Region) []*Region {
	var arms []*Region
	var walk func(r *Region)
	walk = func(r *Region) {
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
			return
		}
		arms = append(arms, r)
	}
	walk(body)
	return arms
}

// reuseOf is the reuse an allocation becomes: one that zeroes the token for a
// table that reads its fill, and one that does not for a table born full.
func reuseOf(alloc string) string {
	if alloc == "alloc-raw" {
		return "reuse-raw"
	}
	return "reuse"
}

// fitOf is the reuse by fit an allocation becomes, by its kind as reuseOf.
func fitOf(alloc string) string {
	if PlantFitUnchecked {
		return reuseOf(alloc)
	}
	if alloc == "alloc-raw" {
		return "reuse-fit-raw"
	}
	return "reuse-fit"
}

// Reuse is the pass. It reports how many allocations take a token.
func Reuse(tg *emit.Target, f *Func) int {
	if !termRealized(tg, "reuse") || !termRealized(tg, "discard") {
		return 0
	}
	fs := analyse(tg, f)
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	size := func(n, w V) int64 {
		k, ok1 := staticInt(def, fs, n)
		c, ok2 := staticInt(def, fs, w)
		if !ok1 || !ok2 {
			return -1
		}
		return k*c + 8
	}
	isRelease := func(r *Region, i int) (relStmt, bool) {
		s := &r.Stmts[i]
		if s.Op != OCall || s.Name != "release" || len(s.Args) != 3 {
			return relStmt{}, false
		}
		return relStmt{r, i, s.Args[0], size(s.Args[1], s.Args[2]), s.Args[1], s.Args[2]}, true
	}
	isAlloc := func(r *Region, i int) (allocStmt, bool) {
		s := &r.Stmts[i]
		// A CALL WHOSE RESULT A TOKEN CAN SERVE (ADR 0125): an instance with a
		// token variant, its result a request of the run's size
		if termRealized(tg, "reuse-fit") && !PlantNoTokenCall && s.Op == OCall && len(s.Res) == 1 && hasTokVariant(tg, s.Name) {
			return allocStmt{r: r, i: i, size: -1, n: -1, w: -1, call: true, wc: int64(ElemBytes(tg, f.Types[s.Res[0]]))}, true
		}
		if s.Op != OCall || (s.Name != "alloc" && s.Name != "alloc-raw") || len(s.Args) != 2 {
			return allocStmt{}, false
		}
		return allocStmt{r: r, i: i, size: size(s.Args[0], s.Args[1]), n: s.Args[0], w: s.Args[1]}, true
	}
	fits := func(a, b int64) bool { return PlantReuseSize || (a >= 0 && a == b) }
	// by fit: either size the run's, the widths one constant
	fitting := termRealized(tg, "reuse-fit")
	byFit := func(relSize int64, relW V, a allocStmt) bool {
		if !fitting || (relSize >= 0 && a.size >= 0) {
			return false
		}
		x, ok1 := staticInt(def, fs, relW)
		if a.call {
			return ok1 && x == a.wc
		}
		y, ok2 := staticInt(def, fs, a.w)
		return ok1 && ok2 && x == y
	}
	fitArgs := func(tok, k V, a allocStmt) []V {
		if PlantFitCount {
			k = a.n
		}
		if PlantFitUnchecked {
			return []V{tok, a.n, a.w}
		}
		return []V{tok, k, a.n, a.w}
	}
	// takeFit hands the token (tok, k) to a: a reuse by fit for an
	// allocation, the token variant for a call (ADR 0125 item 3)
	takeFit := func(s *Stmt, tok, k V, a allocStmt) {
		if a.call {
			if PlantFitCount && len(s.Args) > 0 {
				k = s.Args[0]
			}
			s.Name, s.Args = s.Name+TokSuffix, append(append([]V(nil), s.Args...), tok, k)
			return
		}
		s.Name, s.Args = fitOf(s.Name), fitArgs(tok, k, a)
	}
	n := 0
	used := map[*Region]map[int]bool{} // a release already handed on
	use := func(r *Region, i int) {
		if used[r] == nil {
			used[r] = map[int]bool{}
		}
		used[r][i] = true
	}
	// LOCALLY: in each region, a release's token goes to the next allocation
	// of its size at the same level.
	f.Walk(func(r *Region) {
		var pending []relStmt
		for i := range r.Stmts {
			if rel, ok := isRelease(r, i); ok && (rel.size >= 0 || fitting) {
				pending = append(pending, rel)
				continue
			}
			if a, ok := isAlloc(r, i); ok {
				for k, rel := range pending {
					s := &r.Stmts[i]
					switch {
					case !a.call && rel.size >= 0 && fits(rel.size, a.size):
						s.Name, s.Args = reuseOf(s.Name), []V{rel.p, s.Args[0], s.Args[1]}
					case byFit(rel.size, rel.w, a):
						takeFit(s, rel.p, rel.n, a)
					default:
						continue
					}
					use(rel.r, rel.i)
					pending = append(pending[:k], pending[k+1:]...)
					n++
					break
				}
			}
		}
	})
	// ACROSS A LOOP'S BACK EDGE.
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	type at struct {
		r *Region
		i int
	}
	var loops []at
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OLoop {
				loops = append(loops, at{r, i})
			}
		}
	})
	before := map[*Region]map[int][]Stmt{} // statements before a loop: its null tokens
	front := map[*Region][]Stmt{}          // statements at an arm's start: its discards
	for _, l := range loops {
		s := &l.r.Stmts[l.i]
		body := s.Sub[0]
		arms := terminalArms(body)
		// AT ANY NODE OF THE TERMINATOR TREE (heapone-2026-12-16): an allocation in a region that every path below it passes
		// consumes the token there, on each of those paths, and every other arm gives it back at its start. A terminal arm is
		// the node with itself alone below it, the rule as it was; π's round makes most of its numerals before its last
		// branch, in the body itself, where no token reached them.
		var nodes []*Region
		var tree func(r *Region)
		tree = func(r *Region) {
			if PlantTokenLeavesOnly && r.T == TBranch {
				tree(r.Then)
				tree(r.Else)
				return
			}
			nodes = append(nodes, r)
			if r.T == TBranch {
				tree(r.Then)
				tree(r.Else)
			}
		}
		tree(body)
		for _, home := range nodes {
			below := map[*Region]bool{}
			for _, a := range terminalArms(home) {
				below[a] = true
			}
			for i := range home.Stmts {
				a, ok := isAlloc(home, i)
				if !ok {
					continue
				}
				// a size of the run's takes a token by fit, its count k with it
				dyn := a.size < 0
				if dyn && !fitting {
					continue
				}
				// a producer: some continuing arm's release of the size
				tokOf := map[*Region]relStmt{}
				for _, arm := range arms {
					if arm.T != TContinue {
						continue
					}
					for j := range arm.Stmts {
						// the last release first; the planted fault takes the first
						k := len(arm.Stmts) - 1 - j
						if PlantReuseSize {
							k = j
						}
						rel, ok := isRelease(arm, k)
						if ok && !used[arm][k] && ((!dyn && fits(rel.size, a.size)) || (dyn && byFit(rel.size, rel.w, a))) {
							tokOf[arm] = rel
							break
						}
					}
				}
				if len(tokOf) == 0 {
					continue
				}
				as := &home.Stmts[i]
				had := len(home.Stmts)
				var count, wv V = -1, -1
				if !a.call {
					count, wv = as.Args[0], as.Args[1]
				}
				tok := fresh("ptr")
				body.Params = append(body.Params, tok)
				// by fit, the token's element count travels beside it: 0 on entry
				kp := V(-1)
				if dyn {
					kp = fresh("int")
					body.Params = append(body.Params, kp)
				}
				null := fresh("ptr")
				if before[l.r] == nil {
					before[l.r] = map[int][]Stmt{}
				}
				before[l.r][l.i] = append(before[l.r][l.i], Stmt{Op: OCall, Name: "llvm.null", Res: []V{null}, FromTerm: true})
				s.Args = append(s.Args, null)
				if dyn {
					zero := fresh("int")
					before[l.r][l.i] = append(before[l.r][l.i], Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}, FromTerm: true})
					s.Args = append(s.Args, zero)
				}
				for _, arm := range arms {
					// consumed by the allocation on its arm, given back on the others
					// with constants of its own where the size is static, and with
					// the token's own count where it is the run's
					if !below[arm] && arm.T != TUnreachable && !PlantReuseNoDiscard {
						c := a.wc
						if !a.call {
							c, _ = staticInt(def, fs, wv)
						}
						kv, cv, ok := kp, fresh("int"), fresh("bool")
						if !dyn {
							k, _ := staticInt(def, fs, count)
							kv = fresh("int")
							front[arm] = append(front[arm], Stmt{Op: OConst, Lit: core.Int(k), Res: []V{kv}, FromTerm: true})
						}
						front[arm] = append(front[arm],
							Stmt{Op: OConst, Lit: core.Int(c), Res: []V{cv}, FromTerm: true},
							Stmt{Op: OCall, Name: "discard", Args: []V{tok, kv, cv}, Res: []V{ok}, FromTerm: true})
					}
					if arm.T != TContinue {
						continue
					}
					if rel, ok := tokOf[arm]; ok {
						arm.Args = append(arm.Args, rel.p)
						if dyn {
							arm.Args = append(arm.Args, rel.n)
						}
						use(arm, rel.i)
						continue
					}
					nv := fresh("ptr")
					arm.Stmts = append(arm.Stmts, Stmt{Op: OCall, Name: "llvm.null", Res: []V{nv}, FromTerm: true})
					arm.Args = append(arm.Args, nv)
					if dyn {
						zv := fresh("int")
						arm.Stmts = append(arm.Stmts, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zv}, FromTerm: true})
						arm.Args = append(arm.Args, zv)
					}
				}
				// THE STATEMENT IS TAKEN AGAIN WHERE IT IS REWRITTEN (tokenarm-2026-12-16): an arm with no release to hand on is given a
				// null token by an append, and where that arm is the allocation's own and its statements outgrow their array, the
				// append moves them; a pointer taken before it rewrote the old array, the allocation took no token, and the token
				// passed into the next round was neither taken nor given back. Under the node rule it lost a nat.sqr's cell
				// (TestTheStorageOfALoopsIntegers' seed 597402347302), under the arms' rule it could whenever an append moved them;
				// W12 reads the text, which said nothing was meant. PlantTokenTakenBeforeAppend.
				// The fault writes to the old array wherever an append was made, and not only where Go's allocator moved one: with it left to that, a field added to Stmt
				// was enough to hide the fault (heads-2026-12-20).
				if old := *as; PlantTokenTakenBeforeAppend && len(home.Stmts) > had {
					as = &old
				} else {
					as = &home.Stmts[i]
				}
				if dyn {
					takeFit(as, tok, kp, a)
				} else {
					as.Name, as.Args = reuseOf(as.Name), []V{tok, count, wv}
				}
				n++
			}
		}
	}
	// the releases handed on, the null tokens before loops, the discards
	f.Walk(func(r *Region) {
		if used[r] == nil && before[r] == nil && front[r] == nil {
			return
		}
		out := append([]Stmt(nil), front[r]...)
		for i := range r.Stmts {
			out = append(out, before[r][i]...)
			if !used[r][i] || PlantReuseKeepRelease {
				out = append(out, r.Stmts[i])
			}
		}
		r.Stmts = out
	})
	return n
}

// CheckReuse is W12, re-derived apart from the pass: every token is null, or
// the storage of a table no one uses after it was taken and whose region
// nothing else releases, each of the size its allocation asks for; and a loop's
// token is consumed, by one `reuse` or one `discard`, exactly once on every
// path through the body.
func CheckReuse(tg *emit.Target, f *Func) error {
	fs := analyse(tg, f)
	def := map[V]*Stmt{}
	defAt := map[V]loc{}
	paramOf := map[V]*Region{}
	loopOf := map[*Region]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				def[v], defAt[v] = s, loc{r, i}
			}
			if s.Op == OLoop {
				loopOf[s.Sub[0]] = s
				for _, p := range s.Sub[0].Params {
					paramOf[p] = s.Sub[0]
				}
			}
		}
	})
	released := map[V]bool{}
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if s.Op == OCall && s.Name == "release" && len(s.Args) == 3 {
				released[s.Args[0]] = true
			}
		}
	})
	c := newRelCtx(tg, f)
	token := func(v V, b int64) error {
		s := def[v]
		switch {
		case s != nil && s.Op == OCall && s.Name == "llvm.null":
			return nil
		case s != nil && s.Op == OStorage:
			t := c.rootOf(s.Args[0])
			if released[v] {
				return fmt.Errorf("W12: the region of %%%d is handed on as a token and released too", t)
			}
			k, ok := int64(0), false
			for _, u := range c.uses[t] {
				if st := stmtAt(u.at); st != nil && st.Op == OLen {
					if x, ok2 := staticInt(def, fs, st.Res[0]); ok2 {
						k, ok = x, true
					}
				}
			}
			if !ok {
				return fmt.Errorf("W12: %%%d's size is not static, so its token fits nothing", t)
			}
			w := int64(ElemBytes(tg, f.Types[t]))
			if k*w+8 != b {
				return fmt.Errorf("W12: a token of %d bytes is handed to an allocation of %d", k*w+8, b)
			}
			here := defAt[v]
			for _, u := range c.uses[t] {
				if st := stmtAt(u.at); st != nil && (st.Op == OLen || st.Op == OStorage) && u.at.r == here.r {
					continue
				}
				if c.mayFollow(c.def[t].r, here, u.at) {
					return fmt.Errorf("W12: %%%d is used after its region is handed on", t)
				}
			}
			return nil
		}
		return fmt.Errorf("W12: a token %%%d that is neither null nor a table's storage", v)
	}
	// BY FIT (R1d): the token is null, or the storage of a table handed on as
	// a static token is, and k beside it is that table's own length, so the
	// comparison n ≤ k and a token given back are the region's (W12, re-derived)
	fitToken := func(v, k V, wn int64) error {
		s := def[v]
		switch {
		case s != nil && s.Op == OCall && s.Name == "llvm.null":
			return nil
		// A TOKEN VARIANT'S OWN PARAMETERS (ADR 0125 item 4): the caller's W12
		// proved the pair it hands; here they must travel together
		case isTok(f, v):
			if _, kt, _ := f.Tok(); k != kt {
				return fmt.Errorf("W12: a token variant's token is taken with a count not its own")
			}
			return nil
		case s != nil && s.Op == OStorage:
			t := c.rootOf(s.Args[0])
			if released[v] {
				return fmt.Errorf("W12: the region of %%%d is handed on as a token and released too", t)
			}
			if d := def[k]; d == nil || d.Op != OLen || c.rootOf(d.Args[0]) != t {
				return fmt.Errorf("W12: the count handed with %%%d's region is not its length", t)
			}
			if wn != int64(ElemBytes(tg, f.Types[t])) {
				return fmt.Errorf("W12: a token of %%%d's width is handed to an allocation of another", t)
			}
			here := defAt[v]
			for _, u := range c.uses[t] {
				if st := stmtAt(u.at); st != nil && (st.Op == OLen || st.Op == OStorage) && u.at.r == here.r {
					continue
				}
				if c.mayFollow(c.def[t].r, here, u.at) {
					return fmt.Errorf("W12: %%%d is used after its region is handed on", t)
				}
			}
			return nil
		}
		return fmt.Errorf("W12: a token %%%d that is neither null nor a table's storage", v)
	}
	sizeOf := func(s *Stmt) (int64, bool) {
		n, ok1 := staticInt(def, fs, s.Args[1])
		w, ok2 := staticInt(def, fs, s.Args[2])
		return n*w + 8, ok1 && ok2
	}
	var err error
	checked := map[V]bool{}
	// a reuse by fit, [tok, k, n, w]: local, its token checked where it stands;
	// a loop's, its pair checked at every source, and the token consumed once
	// on every path, a discard giving it back by the same k
	checkFit := func(tok, k V, w int64) error {
		body, isParam := paramOf[tok]
		if !isParam {
			return fitToken(tok, k, w)
		}
		if checked[tok] {
			return nil
		}
		checked[tok] = true
		ls := loopOf[body]
		j, jk := -1, -1
		for x, p := range body.Params {
			if p == tok {
				j = x
			}
			if p == k {
				jk = x
			}
		}
		if jk < 0 {
			return fmt.Errorf("W12: a loop's fitting token travels without its count")
		}
		type pair struct{ t, k V }
		srcs := []pair{{ls.Args[j], ls.Args[jk]}}
		for _, arm := range terminalArms(body) {
			if arm.T == TContinue {
				srcs = append(srcs, pair{arm.Args[j], arm.Args[jk]})
			}
			if arm.T == TUnreachable {
				continue
			}
			uses := 0
			for p := arm; ; {
				for _, st := range p.Stmts {
					// a token variant's call consumes the pair it is handed last
					if tokCall(&st) && st.Args[len(st.Args)-2] == tok {
						if st.Args[len(st.Args)-1] != k {
							return fmt.Errorf("W12: a fitting token is handed to a call with a count not its own")
						}
						uses++
						continue
					}
					if st.Op != OCall || len(st.Args) < 2 || st.Args[0] != tok {
						continue
					}
					switch st.Name {
					case "reuse-fit", "reuse-fit-raw":
						uses++
					case "discard":
						if st.Args[1] != k {
							return fmt.Errorf("W12: a fitting token is given back by a count not its own")
						}
						uses++
					case "reuse", "reuse-raw":
						return fmt.Errorf("W12: a token of a run-time size is taken unchecked")
					}
				}
				q, ok := c.parent[p]
				if !ok || p == body {
					break
				}
				p = q.r
			}
			if uses != 1 {
				return fmt.Errorf("W12: a loop's token is consumed %d times on a path through its body, not once", uses)
			}
		}
		for _, src := range srcs {
			if d := def[src.t]; d != nil && d.Op == OCall && d.Name == "llvm.null" {
				continue
			}
			if e := fitToken(src.t, src.k, w); e != nil {
				return e
			}
		}
		return nil
	}
	if err := checkResultToken(f); err != nil {
		return err
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if err == nil && s.Op == OCall && (s.Name == "reuse-fit" || s.Name == "reuse-fit-raw") && len(s.Args) == 4 {
				w, ok := staticInt(def, fs, s.Args[3])
				if !ok {
					err = fmt.Errorf("W12: a reuse by fit whose width is not static")
					return
				}
				err = checkFit(s.Args[0], s.Args[1], w)
				continue
			}
			// A TOKEN VARIANT'S CALL (ADR 0125 item 4): its pair is a fitting
			// token at the width of its result's elements
			if err == nil && tokCall(s) && len(s.Res) == 1 {
				err = checkFit(s.Args[len(s.Args)-2], s.Args[len(s.Args)-1], int64(ElemBytes(tg, f.Types[s.Res[0]])))
				continue
			}
			if err != nil || s.Op != OCall || (s.Name != "reuse" && s.Name != "reuse-raw") || len(s.Args) != 3 {
				continue
			}
			b, ok := sizeOf(s)
			if !ok {
				err = fmt.Errorf("W12: a reuse whose size is not static")
				return
			}
			tok := s.Args[0]
			body, isParam := paramOf[tok]
			if !isParam {
				err = token(tok, b)
				continue
			}
			if checked[tok] {
				continue
			}
			checked[tok] = true
			ls := loopOf[body]
			j := -1
			for k, p := range body.Params {
				if p == tok {
					j = k
				}
			}
			srcs := []V{ls.Args[j]}
			for _, arm := range terminalArms(body) {
				if arm.T == TContinue {
					srcs = append(srcs, arm.Args[j])
				}
				// LINEAR: consumed once on the arm's path, by a reuse or a discard
				if arm.T == TUnreachable {
					continue
				}
				uses := 0
				for p := arm; ; {
					for _, st := range p.Stmts {
						if st.Op == OCall && (st.Name == "reuse" || st.Name == "reuse-raw" || st.Name == "discard") && len(st.Args) > 0 && st.Args[0] == tok {
							uses++
						}
					}
					q, ok := c.parent[p]
					if !ok || p == body {
						break
					}
					p = q.r
				}
				if uses != 1 {
					err = fmt.Errorf("W12: a loop's token is consumed %d times on a path through its body, not once", uses)
					return
				}
			}
			for _, src := range srcs {
				if e := token(src, b); e != nil {
					err = e
					return
				}
			}
		}
	})
	return err
}

// PlantTokenBuildsOnly reads a returned table's origin as a build only, as before: a new buffer's token variant then has none
// (TestKNStarsInstancesByTheEvaluator's token variants).
var PlantTokenBuildsOnly bool

// PlantTokenAnyBuild makes a variant where some path makes no result of its own: W12 must refuse it, its token consumed on some paths only.
var PlantTokenAnyBuild bool

// PlantTokenOneAllocation makes a variant only where one allocation serves every return, as before ADR 0255: a product then has none (TestAProductTakesADeadRegion).
var PlantTokenOneAllocation bool

// TakeResultToken is ADR 0125 item 2 on a token variant, by path (ADR 0255): THE TOKEN IS CONSUMED ONCE ON EVERY PATH THAT RETURNS, the rule a loop's obeys. Each path makes its result's table by an allocation outside any loop, and
// that allocation becomes reuse-fit(tok, k_tok, n, w). It was one allocation whose table every return yields, and a product that chooses its algorithm, one allocation on each way, had no variant: a loop s + a·b freed its product and
// asked for the next at every step. An instance with a path that makes none so, a result made in a loop or an argument answered, has no variant.
func TakeResultToken(tg *emit.Target, f *Func) error {
	tok, k, _ := f.Tok()
	makes := resultAllocs(f)
	if PlantTokenOneAllocation && len(makes) > 1 {
		return fmt.Errorf("its returns yield more than one table, so no token serves its result")
	}
	// takes is whether every path of r takes the token, or none does; some is whether one does
	var take func(r *Region) (all, some bool)
	both := func(all, some, all2, some2 bool) (bool, bool) { return all && all2, some || some2 }
	take = func(r *Region) (all, some bool) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if makes[s] {
				s.Name, s.Args = fitOf(s.Name), []V{tok, k, s.Args[0], s.Args[1]}
				return true, true
			}
			if s.Op != OIf {
				continue
			}
			all, some = true, false
			for _, arm := range s.Sub {
				a, b := take(arm)
				all, some = both(all, some, a, b)
			}
			if some {
				return all, true
			}
		}
		switch r.T {
		case TUnreachable: // returns nothing, owes nothing
			return true, false
		case TBranch:
			a, b := take(r.Then)
			c, d := take(r.Else)
			return both(a, b, c, d)
		}
		return false, false
	}
	if all, some := take(f.Body); !some || !all && !PlantTokenAnyBuild {
		return fmt.Errorf("not every path of it makes its result's table by an allocation outside a loop, so no token serves it (ADR 0255)")
	}
	return nil
}

// resultAllocs are the allocations that store a table some return of f yields, each outside any loop: a token variant's takers.
func resultAllocs(f *Func) map[*Stmt]bool {
	def := map[V]*Stmt{}
	inLoop := map[*Stmt]bool{}
	alias := names{}
	var walk func(r *Region, loop bool)
	walk = func(r *Region, loop bool) {
		for _, pi := range r.Pis {
			alias[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				def[v] = s
			}
			inLoop[s] = loop
			for _, sub := range s.Sub {
				walk(sub, loop || s.Op == OLoop)
			}
		}
		if r.T == TBranch {
			walk(r.Then, loop)
			walk(r.Else, loop)
		}
	}
	walk(f.Body, false)
	root := alias.root
	// A RETURNED TABLE'S ORIGINS, the statements that make it: a build or a tabulation, or a new buffer, which a store, a
	// freeze or a π passes through, an `if`'s value from its arms' yields, a loop's from its breaks, and a loop's variable from
	// its initial value and its continues (the evaluator's tables are new buffers, step 5(e2)). nil is an origin unknown.
	type at struct {
		s *Stmt
		j int
	}
	param := map[V]at{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && len(s.Sub) == 1 {
				for j, p := range s.Sub[0].Params {
					param[p] = at{s, j}
				}
			}
		}
	})
	exits := func(r *Region, t Term, j int) []V {
		var out []V
		var tree func(x *Region)
		tree = func(x *Region) {
			switch {
			case x.T == TBranch:
				tree(x.Then)
				tree(x.Else)
			case x.T == t && j < len(x.Args):
				out = append(out, x.Args[j])
			}
		}
		tree(r)
		return out
	}
	seen := map[V]bool{}
	var origins func(v V) []*Stmt
	origins = func(v V) []*Stmt {
		v = root(v)
		if seen[v] {
			return nil
		}
		seen[v] = true
		if p, ok := param[v]; ok {
			var out []*Stmt
			if p.j < len(p.s.Args) {
				out = append(out, origins(p.s.Args[p.j])...)
			}
			for _, c := range exits(p.s.Sub[0], TContinue, p.j) {
				out = append(out, origins(c)...)
			}
			return out
		}
		s := def[v]
		if s == nil {
			return []*Stmt{nil}
		}
		j := 0
		for k, r := range s.Res {
			if r == v {
				j = k
			}
		}
		switch s.Op {
		case OTabulate, ONew:
			return []*Stmt{s}
		case OFreeze, OSet:
			if PlantTokenBuildsOnly || len(s.Args) == 0 {
				return []*Stmt{nil}
			}
			return origins(s.Args[0])
		case OIf:
			var out []*Stmt
			for _, sub := range s.Sub {
				for _, y := range exits(sub, TYield, j) {
					out = append(out, origins(y)...)
				}
			}
			return out
		case OLoop:
			var out []*Stmt
			for _, b := range exits(s.Sub[0], TBreak, j) {
				out = append(out, origins(b)...)
			}
			return out
		}
		return []*Stmt{nil}
	}
	makes := map[*Stmt]bool{}
	var leaves func(r *Region)
	leaves = func(r *Region) {
		switch r.T {
		case TBranch:
			leaves(r.Then)
			leaves(r.Else)
		case TYield:
			for _, y := range r.Args {
				for _, s := range origins(y) {
					if s == nil || len(s.Store) != 1 || inLoop[s] {
						continue
					}
					if a := def[s.Store[0]]; a != nil && a.Op == OCall && !inLoop[a] && (a.Name == "alloc" || a.Name == "alloc-raw") && len(a.Args) == 2 {
						makes[a] = true
					}
				}
			}
		}
	}
	leaves(f.Body)
	return makes
}

// tokCall says s calls an instance's token variant, whose last two arguments
// are the token and its count (ADR 0125).
func tokCall(s *Stmt) bool {
	return s.Op == OCall && strings.HasSuffix(s.Name, TokSuffix) && len(s.Args) >= 2
}

// checkResultToken is W12 inside a token variant (ADR 0125 item 4), re-derived from the text alone: its token is consumed once on every path that returns, by a reuse by fit or a discard, each with the token's own count, and nothing
// in a loop names it. A path into ∅ returns nothing, and owes nothing.
func checkResultToken(f *Func) error {
	tok, kt, ok := f.Tok()
	if !ok {
		return nil
	}
	const dead = -1 // a path that does not return
	var err error
	bad := func(format string, args ...any) int {
		if err == nil {
			err = fmt.Errorf("W12: a token variant's token "+format, args...)
		}
		return dead
	}
	var named func(r *Region) bool
	named = func(r *Region) bool {
		found := false
		(&Func{Body: r}).Walk(func(r *Region) {
			found = found || slices.Contains(r.Args, tok)
			for i := range r.Stmts {
				found = found || slices.Contains(r.Stmts[i].Args, tok)
			}
		})
		return found
	}
	both := func(a, b int) int {
		switch {
		case a == dead:
			return b
		case b != dead && a != b:
			return bad("is consumed %d times on one path and %d on another, not once on each", a, b)
		}
		return a
	}
	var uses func(r *Region) int
	uses = func(r *Region) int {
		n := 0
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if slices.Contains(s.Args, tok) {
				switch {
				case s.Op == OCall && (s.Name == "reuse-fit" || s.Name == "reuse-fit-raw") && len(s.Args) == 4 && s.Args[0] == tok && s.Args[1] == kt && !slices.Contains(s.Args[1:], tok),
					s.Op == OCall && s.Name == "discard" && len(s.Args) == 3 && s.Args[0] == tok && s.Args[1] == kt && !slices.Contains(s.Args[1:], tok):
					n++
				default:
					bad("is taken by %s, or with a count not its own", s.Name)
				}
			}
			switch {
			case s.Op == OIf:
				at := dead
				for _, arm := range s.Sub {
					at = both(at, uses(arm))
				}
				if at == dead {
					return dead
				}
				n += at
			default:
				for _, sub := range s.Sub {
					if named(sub) {
						bad("is named in a loop, where it is taken more than once")
					}
				}
			}
		}
		switch {
		case slices.Contains(r.Args, tok):
			bad("leaves by an exit")
		case r.T == TUnreachable:
			return dead
		case r.T == TBranch:
			at := both(uses(r.Then), uses(r.Else))
			if at == dead {
				return dead
			}
			n += at
		}
		return n
	}
	if n := uses(f.Body); err == nil && n != 1 && n != dead {
		bad("is consumed %d times on a path that returns, not once", n)
	}
	return err
}

// PlantNoTokenCall hands no token to a call: TestADeadRegionCrossesACall must
// see the fact loop allocate at every step again.
var PlantNoTokenCall bool

// hasTokVariant says name is a K(ℕ*) instance with a token variant on tg,
// built and decided (ADR 0125 item 2).
func hasTokVariant(tg *emit.Target, name string) bool {
	fn, ok := strings.CutPrefix(name, natPrefix)
	if !ok || strings.HasSuffix(fn, TokSuffix) || !isNatCalled(fn) {
		return false
	}
	_, err := natCallee(tg, fn+TokSuffix)
	return err == nil
}

// isTok says v is f's token, if f is a token variant.
func isTok(f *Func, v V) bool {
	tok, _, ok := f.Tok()
	return ok && v == tok
}
