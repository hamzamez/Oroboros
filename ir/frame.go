package ir

import (
	"fmt"
	"strings"

	"oroboros/core"
	"oroboros/emit"
)

// A REGION THAT DIES IN THE CALL THAT MADE IT IS THE FRAME'S (ADR 0241, frame-research.md). Activations nest or are
// disjoint, so the regions whose lives lie inside one form a laminar family, and a stack serves it: the next call takes the
// addresses this one gave back by returning, which is ADR 0100's equation at every call with no token (Tofte and Talpin's
// letregion). A table belongs to the family when
//   - its allocation is outside every loop of the function, so each activation makes it once and the frame stays bounded;
//   - its storage goes nowhere but the function's own names: every move of it is to a loop's variable or a join's result
//     that only its storage reaches, never the function's answer, never a table it is put in, never a host that keeps it;
//   - nothing lends it out (a segment, a text over its bytes), and its storage is handed to nothing but its releases, no
//     token among them.
//
// Such an allocation becomes alloc-frame (alloc-frame-raw for a table born full) and each of its releases release-frame,
// the target's terms: the frame up to os.frame_max() bytes and the heap above, each release choosing by the same test.

var (
	// PlantNoFrames is the compiler before ADR 0241, every region the heap's: a test of where the heap's releases fall sets it,
	// since a region the frame takes is released by the return and has no release of its own.
	PlantNoFrames bool
	// PlantFrameInLoop takes an allocation inside a loop into the frame: each round takes more of it. CheckFrames must refuse it.
	PlantFrameInLoop bool
	// PlantFrameSlotShort gives a fixed slot one element fewer than the facts' bound: a table longer than its slot. CheckFrames
	// must refuse it.
	PlantFrameSlotShort bool
	// PlantFrameCrossesBlock takes a table read past the block that made it into the frame: the outliner may make the block a
	// call, whose frame is popped before its caller reads the table. CheckFrames must refuse it.
	PlantFrameCrossesBlock bool
	// PlantFrameTaken takes a table a call takes into the frame: the callee frees it on the heap. CheckFrames must refuse it.
	PlantFrameTaken bool
	// PlantFrameAnswered takes a table the function answers into the frame: its caller reads a popped frame. CheckFrames must refuse it.
	PlantFrameAnswered bool
)

// frameRule is which conditions a closure ignores: the pass's planted faults, never W11's.
type frameRule struct{ inLoop, answered, escapes, taken, crosses bool }

// frameClass is the storage of the table t (its root) and every name it flows to inside f, or nil where it leaves the family.
func frameClass(c *relCtx, t V, rule frameRule) map[V]bool {
	f := c.f
	// a table of words, a buffer's or a frozen one's: what a table of tables, of texts or of numerals holds has its own owners and releases
	if !wordTable(f.Types[t]) {
		return nil
	}
	m := map[V]bool{t: true}
	queue := []V{t}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, u := range c.uses[v] {
			switch u.kind {
			case useBorrow:
			case useMove:
				if u.to < 0 {
					if rule.answered {
						continue
					}
					return nil // the function's answer
				}
				to := c.rootOf(u.to)
				if !hasV(c.edges[to], v) || !c.table(to) {
					return nil // put somewhere that keeps it
				}
				// A CALL THAT TAKES IT owns it from there, and frees it on the heap: a program function kept as a function
				// (ADR 0113) takes a table it releases, and its result, whatever its sort, is no renaming of this storage. Only
				// a loop's variable, a join's result and an operation on the buffer itself rename it.
				if st := stmtAt(u.at); st != nil && st.Op == OCall && !rule.taken {
					return nil
				}
				if !m[to] {
					m[to] = true
					queue = append(queue, to)
				}
			default:
				if rule.escapes {
					continue
				}
				return nil
			}
		}
	}
	// only this storage reaches each name of the class
	for v := range m {
		if v == t {
			if len(c.edges[v]) > 0 {
				return nil
			}
			continue
		}
		for _, from := range c.edges[v] {
			if !m[from] {
				return nil
			}
		}
	}
	// nothing lends it out
	for lent, owner := range c.borrowOf {
		if m[owner] && !m[c.rootOf(lent)] {
			return nil
		}
	}
	for _, b := range c.borrows {
		if m[b.owner] {
			return nil
		}
	}
	// its storage is handed to its releases alone: the pass runs before reuse (pipeline.go), so no token is made yet, and this
	// holds of what an earlier pass hands on
	for v := range m {
		for _, st := range c.users[v] {
			if st == nil || st.Op != OStorage {
				continue
			}
			for _, user := range c.users[st.Res[0]] {
				if user == nil || user.Op != OCall || !strings.HasPrefix(user.Name, "release") || strings.Contains(user.Name, "-keys") || strings.Contains(user.Name, "-strings") || strings.Contains(user.Name, "-numeral") || user.Args[0] != st.Res[0] {
					return nil
				}
			}
		}
	}
	return m
}

// wordTable says ty is a table or a buffer of integers, words or truth values.
func wordTable(ty string) bool {
	e := strings.TrimPrefix(strings.TrimPrefix(ty, "array "), "buffer ")
	if e == ty {
		return false
	}
	e = strings.TrimPrefix(e, "(")
	return strings.HasPrefix(e, "int") || e == "u64" || e == "bool"
}

func hasV(vs []V, v V) bool {
	for _, x := range vs {
		if x == v {
			return true
		}
	}
	return false
}

// frameSites is each allocation of f with the table whose storage it is, and whether it lies inside a loop.
type frameSite struct {
	alloc  *Stmt
	table  V
	inLoop bool
}

func frameSites(f *Func, names ...string) []frameSite {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	allocs := map[V]*Stmt{}
	loops := map[*Stmt]bool{}
	var walk func(r *Region, in bool)
	walk = func(r *Region, in bool) {
		if r == nil {
			return
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall && want[s.Name] && len(s.Res) == 1 {
				allocs[s.Res[0]] = s
				loops[s] = in
			}
			for k, sub := range s.Sub {
				walk(sub, in || s.Op == OLoop && k == 0 || s.Op == OFn)
			}
		}
		walk(r.Then, in)
		walk(r.Else, in)
	}
	walk(f.Body, false)
	var out []frameSite
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Store) == 1 && len(s.Res) == 1 {
				if a := allocs[s.Store[0]]; a != nil {
					out = append(out, frameSite{a, s.Res[0], loops[a]})
				}
			}
		}
	})
	return out
}

// Frames is the pass, after the releases and the tokens are placed (pipeline.go). It reports how many allocations it took.
func Frames(tg *emit.Target, f *Func) int {
	if PlantNoFrames || !termRealized(tg, "alloc-frame") || !termRealized(tg, "release-frame") {
		return 0
	}
	c := newRelCtx(tg, f)
	rule := frameRule{inLoop: PlantFrameInLoop, answered: PlantFrameAnswered, taken: PlantFrameTaken, crosses: PlantFrameCrossesBlock}
	bm := blocksOf(f)
	fixed := fixedSlots(tg, f)
	var consts []Stmt // the slots' bounds, made at the function's entry
	n := 0
	framed := map[V]bool{}
	for _, s := range frameSites(f, "alloc", "alloc-raw") {
		if s.inLoop && !rule.inLoop {
			continue
		}
		m := frameClass(c, c.rootOf(s.table), rule)
		if m == nil || !rule.crosses && !bm.holds(c, s.alloc, m) {
			continue
		}
		rels := releasesOf(f, m)
		if len(rels) == 0 && !rule.answered { // a table answered on every path has no release: the fault takes it anyway
			continue
		}
		// A SLOT OF A SIZE THE FACTS FIX: the count's upper bound within C makes the region certainly the frame's, a constant's
		// size, zeroed in place and never released (the fixed forms); otherwise the run's size is tested at both ends
		if cap, ok := fixed(s.alloc); ok {
			if PlantFrameSlotShort && cap > 0 {
				cap--
			}
			cv := V(len(f.Types))
			f.Types = append(f.Types, fmt.Sprintf("int %d %d", cap, cap))
			consts = append(consts, Stmt{Op: OConst, Lit: core.Int(cap), Res: []V{cv}, FromTerm: true})
			s.alloc.Name = strings.Replace(s.alloc.Name, "alloc", "alloc-frame-fixed", 1)
			s.alloc.Args = append(s.alloc.Args, cv)
			for _, r := range rels {
				r.Name, r.Args = "release-frame-fixed", append(r.Args, cv)
			}
		} else {
			if s.alloc.Name == "alloc-raw" {
				s.alloc.Name = "alloc-frame-raw"
			} else {
				s.alloc.Name = "alloc-frame"
			}
			for _, r := range rels {
				r.Name = "release-frame"
			}
		}
		for v := range m {
			framed[v] = true
		}
		n++
	}
	if len(consts) > 0 {
		f.Body.Stmts = append(consts, f.Body.Stmts...)
	}
	return n
}

// fixedSlots answers, for an allocation, the facts' upper bound of its count where the region it asks, b(cap, w) = cap·w + 9
// bytes, is within the target's frame_max (ADR 0241): a size the facts fix.
func fixedSlots(tg *emit.Target, f *Func) func(a *Stmt) (int64, bool) {
	c, ok := tg.ConstantDef("llvm/os", "frame-max")
	var fs []fact // the facts, asked only of a function that has a site
	def := map[V]*Stmt{}
	return func(a *Stmt) (int64, bool) {
		if fs == nil && ok {
			fs = analyse(tg, f)
			f.Walk(func(r *Region) {
				for i := range r.Stmts {
					for _, v := range r.Stmts[i].Res {
						def[v] = &r.Stmts[i]
					}
				}
			})
		}
		if !ok || len(a.Args) < 2 || int(a.Args[0]) >= len(fs) {
			return 0, false
		}
		w, okW := staticInt(def, fs, a.Args[1])
		x := fs[a.Args[0]].v
		if !okW || x.bot || x.phi || !x.hi.big().IsInt64() {
			return 0, false
		}
		hi := x.hi.big().Int64()
		if hi < 0 || w < 1 || hi > (c-17)/w { // the table, its zero byte and its record (ADR 0242)
			return 0, false
		}
		return hi, true
	}
}

// releasesOf is every release of a table of the class m: release(storage(x), len x, w) with x in m.
func releasesOf(f *Func, m map[V]bool) []*Stmt {
	var out []*Stmt
	c := map[V]V{} // a storage's table
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OStorage && len(s.Args) == 1 && len(s.Res) == 1 {
				c[s.Res[0]] = s.Args[0]
			}
		}
	})
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OCall && (s.Name == "release" || s.Name == "release-frame" || s.Name == "release-frame-fixed") && len(s.Args) >= 3 {
				if x, ok := c[s.Args[0]]; ok && m[x] {
					out = append(out, s)
				}
			}
		}
	})
	return out
}

// CheckFrames is W11's frame rule, derived again apart from the pass and without its planted faults: an alloc-frame is
// outside every loop, its table's class leaves the family nowhere, and every release of the class is release-frame, as
// every release-frame releases a frame's class.
func CheckFrames(tg *emit.Target, f *Func) error {
	c := newRelCtxOf(tg, f, true)
	bm := blocksOf(f)
	var errs []string
	inFrame := map[*Stmt]bool{}
	fixed := fixedSlots(tg, f)
	for _, s := range frameSites(f, "alloc-frame", "alloc-frame-raw", "alloc-frame-fixed", "alloc-frame-fixed-raw") {
		// a fixed slot holds its table: the facts bound the count by the slot's own
		if strings.Contains(s.alloc.Name, "fixed") {
			hi, ok := fixed(s.alloc)
			if cv := s.alloc.Args[len(s.alloc.Args)-1]; !ok || !constAtLeast(f, cv, hi) {
				errs = append(errs, fmt.Sprintf("W11: the frame's slot of %%%d is not proven to hold its table: its count may be %d", s.table, hi))
				continue
			}
		}
		if s.inLoop {
			errs = append(errs, fmt.Sprintf("W11: the frame's region %%%d is made inside a loop, each round taking more of the frame", s.alloc.Res[0]))
			continue
		}
		// W11 as it was reads no escape of a birth, in this rule as in the others (PlantW11EscapeUnread)
		m := frameClass(c, c.rootOf(s.table), frameRule{escapes: PlantW11EscapeUnread})
		if m != nil && !bm.holds(c, s.alloc, m) {
			errs = append(errs, fmt.Sprintf("W11: the frame's table %%%d is read past the block that made it, which may be a call", s.table))
			continue
		}
		if m == nil {
			errs = append(errs, fmt.Sprintf("W11: the frame's table %%%d leaves the call that made it: answered, kept, lent or handed on as a token", s.table))
			continue
		}
		for _, r := range releasesOf(f, m) {
			if !strings.HasPrefix(r.Name, "release-frame") {
				errs = append(errs, fmt.Sprintf("W11: the frame's table %%%d is released by the heap's rule", s.table))
			}
			inFrame[r] = true
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && strings.HasPrefix(s.Name, "release-frame") && !inFrame[s] {
				errs = append(errs, fmt.Sprintf("W11: a frame's release of %%%d, which no frame's table owns", s.Args[0]))
			}
		}
	})
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// A BLOCK IS A CALL THE OUTLINER MAY MAKE (ir/outline.go): a definition's body the evaluator marked becomes a function where
// its shape repeats. A region born in a block and read past its end would then be the callee's frame, popped at its return, so
// the family is taken block by block: every name of the class is read inside the block its allocation lies in.

// blockMap gives each statement, and each region's end, the innermost block it lies in, and each block its enclosing one; 0
// is the function's own body.
type blockMap struct {
	of     map[*Stmt]int
	end    map[*Region]int
	parent []int
}

func blocksOf(f *Func) *blockMap {
	b := &blockMap{of: map[*Stmt]int{}, end: map[*Region]int{}, parent: []int{-1}}
	var walk func(r *Region, cur int)
	walk = func(r *Region, cur int) {
		if r == nil {
			return
		}
		stack := []int{cur}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			top := stack[len(stack)-1]
			if IsBlockMark(s) {
				switch {
				case s.Name != BlockPrefix:
					b.parent = append(b.parent, top)
					stack = append(stack, len(b.parent)-1)
				case len(stack) > 1:
					stack = stack[:len(stack)-1]
				}
				continue
			}
			b.of[s] = top
			for _, sub := range s.Sub {
				walk(sub, top)
			}
		}
		top := stack[len(stack)-1]
		b.end[r] = top
		walk(r.Then, top)
		walk(r.Else, top)
	}
	walk(f.Body, 0)
	return b
}

// within says block x is outer or lies inside it.
func (b *blockMap) within(x, outer int) bool {
	for ; x >= 0; x = b.parent[x] {
		if x == outer {
			return true
		}
	}
	return false
}

// holds says every use of the class m lies in the block of the allocation a: its reads, its moves and its releases.
func (b *blockMap) holds(c *relCtx, a *Stmt, m map[V]bool) bool {
	home := b.of[a]
	at := func(l loc) int {
		if l.i < len(l.r.Stmts) {
			return b.of[&l.r.Stmts[l.i]]
		}
		return b.end[l.r]
	}
	for v := range m {
		for _, u := range c.uses[v] {
			if !b.within(at(u.at), home) {
				return false
			}
		}
		for _, st := range c.users[v] {
			if st != nil && !b.within(b.of[st], home) {
				return false
			}
		}
	}
	return true
}

// constAtLeast says v is a constant of f no less than k.
func constAtLeast(f *Func, v V, k int64) bool {
	ok := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && len(s.Res) == 1 && s.Res[0] == v && s.Lit != nil {
				ok = s.Lit.Int >= k
			}
		}
	})
	return ok
}
