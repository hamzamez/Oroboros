package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TEXT THAT GROWS IN A LOOP IS WRITTEN IN PLACE (concat-2026-12-25). `loop acc = "" { … again(acc ++ x) }` copied the whole text at each round, n² letters in all. A target may state
// a text that grows, B, by three operations of its own: `text-grow` : () → B, `concat!` : B × Σ* → B, which writes at the end and hands B back, and `text-grown` : B → Σ*. Their law is
//
//	text(concat!(b, x)) = text(b) ++ x,   text(text-grow()) = ""
//
// so a value acc of Σ* and the b with text(b) = acc are one thing, and every version of acc along a path is the one object as it is there. What is asked is that no version is read once a
// later one is made: each statement reads the version current where it stands, or none. The versions are a loop's variable, each `++` onto the current one, what an `if` or a loop within
// hands on of it, and nothing else reads one, but for a way out of the loop, which reads the text there. It is a choice of representation, made where the types are final and written in
// the IR's text; a target that states none keeps `++`.

const (
	textGrow  = "text-grow"
	concatIn  = "concat!"
	textGrown = "text-grown"
	// charIn : B × scalar → B, text(charIn(b, c)) = text(b) ++ string_of(c): a character written at the end, no text of it made
	charIn = "concat-char!"
)

// PlantTextCopied leaves every growing text to be copied, PlantTextOldTaken extends an old version, or hands it on,
// where there is a later one, and PlantTextPartsSwapped writes the second part of a text first (TestATextThatGrowsIsWrittenInPlace).
var PlantTextCopied, PlantTextOldTaken, PlantTextPartsSwapped bool

func textsInPlace(tg *emit.Target, f *Func) bool {
	ty, ok := growingType(tg)
	if !ok || PlantTextCopied {
		return false
	}
	g := &growing{f: f, ty: ty, pi: map[V]V{}, lit: map[V]*core.Term{}, sum: map[V][]V{}, char: map[V]V{}, uses: useCounts(f), gone: map[V]bool{}}
	f.Walk(func(r *Region) {
		for _, q := range r.Pis {
			g.pi[q.V] = q.Of
		}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst {
				g.lit[s.Res[0]] = s.Lit
			} else if s.Op == OCall && s.Name == core.ConcatName && len(s.Args) == 2 {
				g.sum[s.Res[0]] = s.Args
			} else if s.Op == OCall && s.Name == "string-of" && len(s.Args) == 1 && writesCharacters(tg) {
				g.char[s.Res[0]] = s.Args[0]
			}
		}
	})
	any := g.in(f.Body)
	if any {
		// A TEXT WHOSE PARTS ARE WRITTEN IS NOT MADE: what made it goes with its one reader (charwrite-2026-12-31)
		f.Walk(func(r *Region) {
			r.Stmts = slices.DeleteFunc(r.Stmts, func(s Stmt) bool { return len(s.Res) == 1 && g.gone[s.Res[0]] && !PlantWrittenTextMade })
		})
		Canonicalize(f)
	}
	return any
}

// PlantCharacterMadeAText makes a text of each character and adds that, as before: a measure's, the answers being the same.
var PlantCharacterMadeAText bool

// PlantWrittenTextMade leaves the making of a text whose parts are written already.
var PlantWrittenTextMade bool

// writesCharacters says tg states charIn.
func writesCharacters(tg *emit.Target) bool {
	if _, ok := tg.Prims.Get(charIn); ok {
		return true
	}
	names, _, ok := tg.RealizedNames(charIn)
	return ok && len(names) > 0
}

// growingType is B: a host's object, or, where a text is a table of the target's own, a text, whose room is a function of its length (targets/llvm/lang.oro) and whose move is `concat!`'s, a map's growth.
func growingType(tg *emit.Target) (string, bool) {
	if p, ok := tg.Prims.Get(concatIn); ok && len(p.Args) == 2 {
		return p.Args[0], true
	}
	names, _, ok := tg.RealizedNames(concatIn)
	return "string", ok && len(names) > 0 && tg.IsDefinition(names[0])
}

// GrowingObject is the host's object a growing text is held in, if the target has one: its versions are one variable to a printer. Where B is a text, a text that grows is a value as any other, and no printer's rule is asked of it.
func GrowingObject(tg *emit.Target) (string, bool) {
	ty, ok := growingType(tg)
	return ty, ok && ty != "string"
}

type growing struct {
	f       *Func
	ty      string // B
	pi      map[V]V
	lit     map[V]*core.Term
	sum     map[V][]V // the two texts of which a `++` is made
	char    map[V]V   // the number of the character a text is
	uses    map[V]int
	gone    map[V]bool // the texts whose parts are written in their place
	class   map[V]bool // the versions
	appends map[V]bool // those that a `++` makes
}

// textExit is a way out of a region: its terminator's, the version current there, and whether one was made on the way.
type textExit struct {
	r    *Region
	cur  V
	grew bool
}

func (g *growing) base(v V) V {
	for {
		w, ok := g.pi[v]
		if !ok {
			return v
		}
		v = w
	}
}

func (g *growing) is(v V) bool { return v >= 0 && g.class[g.base(v)] }

// now says v is the version current where cur is.
func (g *growing) now(v, cur V) bool {
	return g.base(v) == cur || PlantTextOldTaken && g.is(v)
}

// in rewrites each loop of r, an outer one first, whose class holds the inner ones it goes through.
func (g *growing) in(r *Region) (any bool) {
	if r == nil {
		return false
	}
	for i := 0; i < len(r.Stmts); i++ {
		if r.Stmts[i].Op == OLoop {
			for j := range r.Stmts[i].Args {
				if made := g.loop(&r.Stmts[i], j); made != nil {
					r.Stmts = slices.Insert(r.Stmts, i, made...)
					i, any = i+len(made), true
				}
			}
		}
		for _, sub := range r.Stmts[i].Sub {
			any = g.in(sub) || any
		}
	}
	return g.in(r.Then) || g.in(r.Else) || any
}

// loop holds the loop's variable j as a growing text, and answers what is made before the loop, or nil where it is no such variable.
func (g *growing) loop(s *Stmt, j int) []Stmt {
	q := s.Sub[0].Params[j]
	if g.f.Types[q] != "string" {
		return nil
	}
	g.class, g.appends = map[V]bool{q: true}, map[V]bool{}
	exits, ok := g.region(s.Sub[0], q, false)
	if !ok {
		return nil
	}
	grows := false
	for _, e := range exits {
		if e.r.T != TContinue && e.r.T != TBreak {
			return nil
		}
		for k, a := range e.r.Args {
			if e.r.T == TContinue && k == j {
				if !g.now(a, e.cur) {
					return nil
				}
			} else if g.is(a) && (e.r.T == TContinue || !g.now(a, e.cur)) {
				return nil
			}
		}
		grows = grows || e.grew && e.r.T == TContinue
	}
	if !grows {
		return nil
	}
	for v := range g.class {
		g.f.Types[v] = g.ty
	}
	for v, of := range g.pi {
		if g.class[g.base(of)] {
			g.f.Types[v] = g.ty
		}
	}
	g.write(s.Sub[0])
	for _, e := range exits { // the text, where the loop is left
		if e.r.T != TBreak {
			continue
		}
		for k, a := range e.r.Args {
			if g.is(a) && g.ty != "string" {
				t := g.f.fresh("string")
				e.r.Stmts = append(e.r.Stmts, Stmt{Op: OCall, Name: textGrown, Args: []V{a}, Res: []V{t}})
				e.r.Args[k] = t
			}
		}
	}
	b := g.f.fresh(g.ty)
	made := []Stmt{{Op: OCall, Name: textGrow, Res: []V{b}}}
	if d := g.lit[s.Args[j]]; d == nil || d.Str != "" {
		c := g.f.fresh(g.ty)
		made = g.add(made, b, s.Args[j], c)
		b = c
	}
	s.Args[j] = b
	return made
}

// write makes each `++` onto a version, in r and within it, a write.
func (g *growing) write(r *Region) {
	if r == nil {
		return
	}
	var out []Stmt
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, sub := range s.Sub {
			g.write(sub)
		}
		if s.Op == OCall && g.appends[s.Res[0]] {
			out = g.add(out, s.Args[0], s.Args[1], s.Res[0])
		} else {
			out = append(out, *s)
		}
	}
	r.Stmts = out
	g.write(r.Then)
	g.write(r.Else)
}

// add writes x at the end of b, and to is b then: b ++ (x ++ y) = (b ++ x) ++ y, so a text made only to be added is never made, each of its parts being written.
func (g *growing) add(out []Stmt, b, x, to V) []Stmt {
	if xs := g.sum[x]; xs != nil && g.uses[x] == 1 {
		if PlantTextPartsSwapped {
			xs = []V{xs[1], xs[0]}
		}
		g.gone[x] = true
		mid := g.f.fresh(g.ty)
		return g.add(g.add(out, b, xs[0], mid), mid, xs[1], to)
	}
	if c, ok := g.char[x]; ok && g.uses[x] == 1 && !PlantCharacterMadeAText {
		g.gone[x] = true
		return append(out, Stmt{Op: OCall, Name: charIn, Args: []V{b, c}, Res: []V{to}})
	}
	return append(out, Stmt{Op: OCall, Name: concatIn, Args: []V{b, x}, Res: []V{to}})
}

// region follows the version from cur through r, and answers r's ways out, or false where a version is read otherwise than as the current one is extended or handed on.
func (g *growing) region(r *Region, cur V, grew bool) ([]textExit, bool) {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		switch {
		case s.Op == OCall && s.Name == core.ConcatName && len(s.Args) == 2 && g.now(s.Args[0], cur) && !g.is(s.Args[1]):
			cur, grew = s.Res[0], true
			g.class[cur] = true
			g.appends[cur] = true
		case s.Op == OIf:
			var ways []textExit
			for _, sub := range s.Sub {
				es, ok := g.region(sub, cur, grew)
				if !ok {
					return nil, false
				}
				ways = append(ways, es...)
			}
			to, ok := g.join(s, ways, TYield, cur)
			if !ok {
				return nil, false
			}
			cur, grew = to, grew || grown(ways)
		case s.Op == OLoop:
			at := -1
			for k, a := range s.Args {
				if !g.is(a) {
					continue
				}
				if at >= 0 || g.base(a) != cur {
					return nil, false
				}
				at = k
			}
			if at < 0 {
				if g.read(s) {
					return nil, false
				}
				continue
			}
			q := s.Sub[0].Params[at]
			g.class[q] = true
			es, ok := g.region(s.Sub[0], q, grew)
			if !ok {
				return nil, false
			}
			var out []textExit
			for _, e := range es {
				if e.r.T == TBreak {
					out = append(out, e)
					continue
				}
				if e.r.T != TContinue {
					return nil, false
				}
				for k, a := range e.r.Args {
					if k == at && !g.now(a, e.cur) || k != at && g.is(a) {
						return nil, false
					}
				}
			}
			to, ok := g.join(s, out, TBreak, q)
			if !ok {
				return nil, false
			}
			cur, grew = to, grew || grown(es)
		default:
			if g.read(s) {
				return nil, false
			}
		}
	}
	switch r.T {
	case TUnreachable:
		return nil, true
	case TBranch:
		a, ok := g.region(r.Then, cur, grew)
		if !ok {
			return nil, false
		}
		b, ok := g.region(r.Else, cur, grew)
		return append(a, b...), ok
	}
	return []textExit{{r, cur, grew}}, true
}

func grown(es []textExit) bool {
	return slices.ContainsFunc(es, func(e textExit) bool { return e.grew })
}

// join is the version after s, whose ways out are es: the one result that is the current version on each of them, or was, where none made another and none hands it on.
func (g *growing) join(s *Stmt, es []textExit, by Term, was V) (V, bool) {
	at, moved := -1, false
	for _, e := range es {
		if e.r.T != by {
			return 0, false
		}
		moved = moved || e.cur != was
	}
	for m := range s.Res {
		n := 0
		for _, e := range es {
			if a := e.r.Args[m]; g.now(a, e.cur) {
				n++
			} else if g.is(a) {
				return 0, false
			}
		}
		if n == 0 {
			continue
		}
		if n != len(es) || at >= 0 {
			return 0, false
		}
		at = m
	}
	if at < 0 {
		return was, !moved && by == TYield || len(es) == 0
	}
	g.class[s.Res[at]] = true
	return s.Res[at], true
}

// read reports whether s, or what is in it, reads a version.
func (g *growing) read(s *Stmt) bool {
	any := slices.ContainsFunc(s.Args, g.is) || slices.ContainsFunc(s.Store, g.is)
	var walk func(r *Region)
	walk = func(r *Region) {
		if r == nil || any {
			return
		}
		any = slices.ContainsFunc(r.Args, g.is)
		for i := range r.Stmts {
			any = any || g.read(&r.Stmts[i])
		}
		walk(r.Then)
		walk(r.Else)
	}
	for _, sub := range s.Sub {
		walk(sub)
	}
	return any
}
