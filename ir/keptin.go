package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE A HOST'S OBJECT KEEPS, AND A CALL THAT WRITES WHAT THE OBJECT HOLDS (keptin-2026-12-23): W20, W18's other half, a table lent for good where a window is one borrowed.
//
//	b = Block.ref(t, "K")            t ↦ v is b's to read from here on, `ensure t' == t` and nothing given back
//	var box := b
//	json.Unmarshal(data, box)        {box ↦ b ∗ what b reaches}: Go writes into the memory it finds there
//
// The promise that a call leaves a table as it was is the call's own, and is over when it ends. What writes later is a call given a reference to a cell, which may write whatever the cell's object
// reaches: no other writes a table that is held, by its declaration (bytes.NewBuffer keeps a copy). So a table is the object's alone from the first such call that may come after: refused where
// it is read past it, and where it never was the function's to give, a constant of the program's, a parameter, an element.
//
// WHICH OBJECTS. Two are one component where the memory of one may be a part of the other's: values that flow into each other, and what one call is given and answers, but for what the call says it
// gives back or gives new. An object put where no object of the function's holds it, `rpc.Register(x)`, may be the one a call given nothing answers.

// PlantKeptTableUnwritten forgets that a call given a cell writes what is in it (TestATableAnObjectKeepsIsWrittenThroughIt).
var PlantKeptTableUnwritten bool

// PlantKeptTableOwn takes every table for the function's to give (TestATableAnObjectKeepsIsWrittenThroughIt).
var PlantKeptTableOwn bool

type keptIn struct {
	w     *winCtx
	of    map[V]V // the components, a union-find: −1 is what any object put away may be
	calls []loc
}

const anyones = V(-1)

func (k *keptIn) find(v V) V {
	for {
		p, ok := k.of[v]
		if !ok || p == v {
			return v
		}
		v = p
	}
}

func (k *keptIn) join(a, b V) {
	if x, y := k.find(a), k.find(b); x != y {
		k.of[max(x, y)] = min(x, y)
	}
}

func (k *keptIn) table(v V) bool { return k.w.mem(v) && !k.w.object(v) }

// writes is what a call is given whose objects it may write into: the cells of objects given by reference, and what a function of the program that has such a call is given.
func (k *keptIn) writes(s *Stmt) []V {
	var out []V
	if p, ok := k.w.tg.Prims.Get(s.Name); ok && p.Program {
		if !p.WritesHeld {
			return nil
		}
		for _, a := range s.Args {
			if k.w.object(a) || k.table(a) && !k.plain(a) {
				out = append(out, a)
			}
		}
		return out
	}
	for _, a := range s.Args {
		if t := k.w.f.Types[a]; core.IsCell(t) && k.w.tg.HasMemory(core.CellElem(t)) {
			out = append(out, a)
		}
	}
	return out
}

// writesHeld is whether a call in f may write into an object f was given, as far as its types say.
func writesHeld(tg *emit.Target, f *Func) bool {
	k := &keptIn{w: newWinCtx(tg, f)}
	found := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			found = found || r.Stmts[i].Op == OCall && len(k.writes(&r.Stmts[i])) > 0
		}
	})
	return found && slices.ContainsFunc(f.Params, func(v V) bool { return k.w.object(v) || k.table(v) && !k.plain(v) })
}

// CheckKeptTables refuses a table that is read after a call may have written it through the object that keeps it.
func CheckKeptTables(tg *emit.Target, f *Func) error {
	k := &keptIn{w: newWinCtx(tg, f), of: map[V]V{}}
	writers := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall {
				k.calls = append(k.calls, loc{r, i})
				writers = writers || len(k.writes(s)) > 0
			}
		}
	})
	if !writers || PlantKeptTableUnwritten {
		return nil
	}
	k.w.scan(f.Body)
	k.objects()
	for _, at := range k.calls {
		if err := k.kept(at); err != nil {
			return err
		}
	}
	return nil
}

// objects builds the components.
func (k *keptIn) objects() {
	w := k.w
	for _, by := range []map[V][]V{w.same, w.flow, w.draws, w.into} {
		for a, bs := range by {
			for _, b := range bs {
				if w.object(a) && w.object(b) || (w.object(a) || w.object(b)) && !k.plain(a) && !k.plain(b) {
					k.join(a, b)
				}
			}
		}
	}
	w.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OFn && len(s.Res) == 1 { // the host gives a λ parts of what its call is given
				for _, b := range s.Sub {
					for _, x := range b.Params {
						if w.object(x) {
							k.join(s.Res[0], x)
						}
					}
				}
			}
		}
	})
	for _, at := range k.calls {
		s := stmtAt(at)
		objs, answers, memory := k.holds(s)
		for _, o := range objs {
			k.join(objs[0], o)
		}
		// put where no object of the function's holds it, or come from there: what is given alone, but a receiver, which is lent for the call, and a cell, which is the program's
		if p, ok := w.tg.Prims.Get(s.Name); (!ok || !p.Pure) && (len(objs) == 1 && !answers && !core.IsCell(w.f.Types[objs[0]]) && !(ok && len(p.Names) > 0 && p.Names[0] == "self" && s.Args[0] == objs[0]) ||
			len(objs) > 0 && answers && !memory && !(ok && p.Gives(0))) { // but one it says is new was no one's
			k.join(objs[0], anyones)
		}
	}
}

// plain is a table that holds no object: of numbers, of texts, of such tables.
func (k *keptIn) plain(v V) bool {
	if !k.table(v) {
		return false
	}
	e := k.w.f.Types[v]
	for x := core.ArrayElem(e); x != ""; x = core.ArrayElem(e) {
		e = x
	}
	return !k.w.tg.HasMemory(e) && e != "any"
}

// holds is the objects a call may put into each other or answer parts of: whether it answers one, and whether it is given anything with memory.
func (k *keptIn) holds(s *Stmt) (objs []V, answers, memory bool) {
	p, ok := k.w.tg.Prims.Get(s.Name)
	for i, a := range s.Args {
		fn := strings.HasPrefix(k.w.f.Types[a], emit.CallbackPrefix)
		if !k.w.mem(a) && !fn {
			continue
		}
		memory = true
		if (k.w.object(a) || fn || !k.plain(a)) && !(ok && !p.Program && !p.Lent(i).Keeps) {
			objs = append(objs, a)
		}
	}
	for j, v := range s.Res {
		if k.w.mem(v) && !k.plain(v) && !(ok && p.Pure && p.Gives(j)) {
			objs, answers = append(objs, v), true
		}
	}
	return objs, answers, memory
}

// kept refuses each plain table the call at keeps, where something may write it.
func (k *keptIn) kept(at loc) error {
	s := stmtAt(at)
	p, ok := k.w.tg.Prims.Get(s.Name)
	if !ok || !p.HostCall() {
		return nil
	}
	objs, _, _ := k.holds(s)
	if len(objs) == 0 {
		return nil
	}
	in := k.find(objs[0])
	for i, t := range s.Args {
		if !k.plain(t) || !p.Lent(i).Keeps {
			continue
		}
		names, own := k.names(t)
		var defs, held []loc
		for _, v := range names {
			defs = append(defs, k.w.c.def[v])
		}
		for v, d := range k.w.c.def {
			if k.find(v) == in {
				held = append(held, d)
			}
		}
		if in == anyones {
			held = append(held, loc{})
		}
		dt, do := k.region(at, defs), k.region(at, held)
		for _, o := range k.calls {
			ws := k.writes(stmtAt(o))
			if !slices.ContainsFunc(ws, func(c V) bool { return k.find(c) == in }) || !k.follows(do, at, o) {
				continue
			}
			why := ""
			if !own && !PlantKeptTableOwn {
				why = "and it is not this call's alone to give: another name has it, or it is a constant of the program's"
			}
			for _, v := range names {
				for _, u := range k.w.uses[v] {
					if why == "" && k.follows(dt, o, u) {
						why = "and it is read after that"
					}
				}
			}
			if why != "" {
				return fmt.Errorf("%s keeps the table it is given, and %s may write it, being given what holds it, %s. Give %s a copy no one else has, one a call says is new (`bytes.Clone`)",
					k.w.text(s), k.w.text(stmtAt(o)), why, k.w.text(s))
			}
		}
	}
	return nil
}

// follows is whether b may come after a while the region d runs once, a itself on a later round among them.
func (k *keptIn) follows(d *Region, a, b loc) bool {
	if a == b {
		return k.w.c.loopBetween(d, a)
	}
	return k.w.c.mayFollow(d, a, b)
}

// region is the innermost region around at that every one of defs is inside of.
func (k *keptIn) region(at loc, defs []loc) *Region {
	ch := k.w.c.chain(at)
	n := len(ch) - 1
	for _, d := range defs {
		if d.r == nil {
			return k.w.f.Body
		}
		o := k.w.c.chain(d)
		j := 0
		for j < len(o) && j < len(ch) && o[j].r == ch[j].r {
			j++
		}
		n = min(n, j-1)
	}
	return ch[max(n, 0)].r
}

// names is every name of the table t, and whether it is the function's alone: each it began as was made new, and is no constant.
func (k *keptIn) names(t V) (names []V, own bool) {
	back := map[V][]V{}
	for a, bs := range k.w.flow {
		for _, b := range bs {
			back[b] = append(back[b], a)
		}
	}
	own = true
	seen := map[V]bool{t: true}
	for todo := []V{t}; len(todo) > 0; todo = todo[1:] {
		x := todo[0]
		names = append(names, x)
		from := 0
		for _, y := range back[x] {
			if k.table(y) {
				from++
			}
		}
		if from == 0 {
			own = own && k.made(x)
		}
		for _, y := range append(slices.Clone(back[x]), k.w.flow[x]...) {
			if k.table(y) && !seen[y] {
				seen[y] = true
				todo = append(todo, y)
			}
		}
	}
	slices.Sort(names)
	return names, own
}

// made is whether a table was made new where it is defined, and is none the compiler may hold once for every run.
func (k *keptIn) made(v V) bool {
	at, ok := k.w.c.def[v]
	if !ok || at.i >= len(at.r.Stmts) {
		return false
	}
	s := stmtAt(at)
	runs := func(x V) bool {
		d, ok := k.w.c.def[x]
		return !ok || d.i >= len(d.r.Stmts) || stmtAt(d).Op != OConst
	}
	switch s.Op {
	case OCall:
		p, ok := k.w.tg.Prims.Get(s.Name)
		return ok && p.HostCall() && slices.IndexFunc(s.Res, func(r V) bool { return r == v }) >= 0 && p.Gives(slices.Index(s.Res, v))
	case OArray, ONew:
		return slices.ContainsFunc(s.Args, runs)
	}
	return false
}
