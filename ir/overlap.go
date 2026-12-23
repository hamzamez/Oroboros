package ir

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHETHER THE ORDER OF CALLS THAT MAY OVERLAP CAN MATTER (ADR 0267 item 6, 0269 item 5). A function a host keeps, its arrow not `ordered`, is run whenever the host likes, two calls at once and beside main. Each is a word of actions: a step, which its lock makes one,
// and each host's call between. Every run is some interleaving of the words, and any two are one another's by exchanging neighbours of different calls (Mazurkiewicz 1977, traces); so where every action of one call is apart from every action of another, Bernstein's
// condition (places.go), all runs give one result. Where two are not apart the order may matter, and the place and the two are said. It is a report and no refusal, and it says *may*: two steps that each add one commute, which their places do not show.
//
// WHAT IT SPEAKS OF is what the program itself shares: its places, and a host's object two calls have. What a host's call does outside the program its declaration does not say, ω, so those calls are named as not followed rather than taken to meet, or not to.

// Touch is what one action does with a place calls share.
type Touch struct {
	What   string // the action as the program wrote it, `hit(n)`
	Line   int    // where, 0 where it is not known
	Reads  bool
	Writes bool
	Main   bool // by main, once the function was given
}

// Shared is a place two overlapping calls may meet at.
type Shared struct {
	Place   string
	Touches []Touch
}

// Order is the report of one function: to whom it gives functions whose calls may overlap, where their order may matter, and the host's calls not followed.
type Order struct {
	Hosts      []string
	Meet       []Shared
	Unfollowed []string
}

// action is what one call does between two points where another may come.
type action struct {
	Effect
	what string
	line int
	by   int // the function that does it, −1 main
}

// StepName heads the source of a step's lock: the place it takes and the call that is the step, `#step n hit(n)`.
const StepName = "#step"

// OrderOf is f's report, nil where it gives no such function.
func OrderOf(tg *emit.Target, f *Func) *Order {
	x := EffectsOf(tg, f.Body)
	x.tys = f.Types
	o := &overlap{tg: tg, f: f, x: x, kept: KeptFns(tg, f), names: map[string]string{}, once: map[string]bool{}, held: map[V]bool{}, same: map[V]V{}}
	o.region(f.Body, -1, nil)
	if len(o.out.Hosts) == 0 {
		return nil
	}
	o.meet()
	sort.Strings(o.out.Unfollowed)
	return &o.out
}

type overlap struct {
	tg    *emit.Target
	f     *Func
	x     *Effects
	kept  map[V]bool
	acts  []action
	fns   int // the functions given so far
	names map[string]string
	once  map[string]bool
	held  map[V]bool // the objects a function given holds from outside it
	same  map[V]V    // a value to the one it is another name of
	out   Order
}

func (o *overlap) root(v V) V {
	for {
		w, ok := o.same[v]
		if !ok || w == v {
			return v
		}
		v = w
	}
}

// region reads r as `by` does it, step the one its statements are in, nil outside one; it answers the one the next statement is in.
func (o *overlap) region(r *Region, by int, step *action) *action {
	if r == nil {
		return step
	}
	for _, p := range r.Pis {
		o.same[p.V] = p.Of
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if s.Op == OFn {
			if len(s.Res) == 1 && !o.kept[s.Res[0]] { // its calls are its host's, during the call it is given to
				o.region(s.Sub[0], by, step)
			}
			continue
		}
		if s.Op == OCall {
			step = o.call(s, by, step)
		}
		for _, sub := range s.Sub {
			n := o.fns
			o.region(sub, by, step)
			if s.Op == OLoop && n == 0 && o.fns > 0 { // a round after the one that gave the first function is after it
				o.region(sub, by, step)
			}
		}
	}
	o.region(r.Then, by, step)
	o.region(r.Else, by, step)
	return step
}

func (o *overlap) call(s *Stmt, by int, step *action) *action {
	p := o.tg.Prims.At(s.Name)
	if n, _, op, ok := slotLeafOf(s.Name); ok {
		switch {
		case op == "lock" && step == nil:
			step = &action{by: by, what: core.ShowName(n)}
			fallthrough
		case op == "lock": // one of several a step takes
			if s.Src != nil && len(s.Src.Kids) == 3 {
				o.names[n] = core.ShowTerm(s.Src.Kids[1])
				step.what, step.line = core.ShowTerm(s.Src.Kids[2]), int(s.Src.Line)
			}
			return step
		case op == "unlock":
			if step != nil {
				o.done(*step)
			}
			return nil
		case step != nil:
			step.Reads, step.Writes = o.with(step.Effect, s)
		default: // a place of calls that come one after another, a lock of none
			o.done(o.alone(s, by))
		}
		return step
	}
	if len(s.Res) == 1 && len(s.Args) > 0 && p.Kind == "stmt" && o.f.Types[s.Res[0]] == o.f.Types[s.Args[0]] {
		o.same[s.Res[0]] = s.Args[0]
	}
	if o.tg.IsBottom(s.Name) { // it ends its process, and touches nothing
		return step
	}
	if step != nil {
		step.Reads, step.Writes = o.with(step.Effect, s)
	} else if a := o.alone(s, by); len(a.Reads)+len(a.Writes) > 0 {
		o.done(a)
	}
	for _, a := range s.Args {
		if !o.kept[a] || o.x.fns[a] == nil {
			continue
		}
		_, cs, ok := o.tg.CallbackDecl(strings.TrimPrefix(o.f.Types[a], core.CallbackPrefix))
		if !ok || cs.Ordered { // on the program's own thread, one after another: main's
			o.region(o.x.fns[a], -1, nil)
			continue
		}
		o.say(&o.out.Hosts, core.ShowName(s.Name))
		free(o.x.fns[a], func(v V) { o.held[o.root(v)] = true })
		n := o.fns
		o.fns++
		o.region(o.x.fns[a], n, nil)
	}
	return step
}

func (o *overlap) with(e Effect, s *Stmt) (Places, Places) {
	r, w := o.places(s)
	return e.Reads.Or(r), e.Writes.Or(w)
}

// places is what s itself touches, an object by its first name.
func (o *overlap) places(s *Stmt) (Places, Places) {
	q, ok := o.tg.Prims.Get(s.Name)
	r, w := o.x.touches(s, q, ok)
	root := func(ps Places) Places {
		var out []Place
		for _, p := range ps {
			if p.kind == inObject {
				p.v = o.root(p.v)
			}
			out = append(out, p)
		}
		return placesOf(out...)
	}
	return root(r), root(w)
}

func (o *overlap) alone(s *Stmt, by int) action {
	a := action{by: by, what: core.ShowName(s.Name)}
	a.Reads, a.Writes = o.places(s)
	return a
}

// done keeps an action, main's only once a function was given: before it there is none to overlap.
func (o *overlap) done(a action) {
	if a.by < 0 && o.fns == 0 {
		return
	}
	for i, b := range o.acts { // written once and met on two paths, or in two rounds, it is one
		if b.by == a.by && b.what == a.what && b.line == a.line {
			o.acts[i].Reads, o.acts[i].Writes = b.Reads.Or(a.Reads), b.Writes.Or(a.Writes)
			return
		}
	}
	o.acts = append(o.acts, a)
}

func (o *overlap) say(to *[]string, n string) {
	if k := fmt.Sprintf("%p%s", to, n); !o.once[k] {
		o.once[k] = true
		*to = append(*to, n)
	}
}

// ours is a place the program shares: a slot's, or an object a function given holds from outside it.
func (o *overlap) ours(p Place) bool { return p.kind == inSlot || p.kind == inObject && o.held[p.v] }

func (o *overlap) meet() {
	at := map[string]int{}
	told := map[string]bool{}
	tell := func(p Place, as ...action) {
		n := o.name(p)
		i, ok := at[n]
		if !ok {
			i = len(o.out.Meet)
			at[n] = i
			o.out.Meet = append(o.out.Meet, Shared{Place: n})
		}
		for _, a := range as {
			of := func(q Place) bool { return o.ours(q) && o.name(q) == n }
			_, r := a.Reads.Meet(a.Reads, of)
			_, w := a.Writes.Meet(a.Writes, of)
			t := Touch{What: a.what, Line: a.line, Reads: r, Writes: w, Main: a.by < 0}
			if k := fmt.Sprint(n, t); !told[k] {
				told[k] = true
				o.out.Meet[i].Touches = append(o.out.Meet[i].Touches, t)
			}
		}
	}
	for i, a := range o.acts {
		mine := false
		for j, b := range o.acts[:i+1] {
			if a.by < 0 && b.by < 0 { // main's come one after another
				continue
			}
			if i == j && a.by < 0 {
				continue
			}
			o.pair(a, b, tell)
		}
		for _, p := range a.Writes {
			mine = mine || o.ours(p)
		}
		if a.Writes.has(inWorld) && !mine && a.by >= 0 {
			o.say(&o.out.Unfollowed, a.what)
		}
	}
}

// pair tells every place where two actions are not apart.
func (o *overlap) pair(a, b action, tell func(Place, ...action)) {
	seen := map[string]bool{}
	for {
		p, apart := a.Apart(b.Effect, func(q Place) bool { return o.ours(q) && !seen[o.name(q)] })
		if apart {
			return
		}
		seen[o.name(p)] = true
		tell(p, b, a)
	}
}

// name is a place as the program says it.
func (o *overlap) name(p Place) string {
	if p.kind == inSlot {
		if n := o.names[p.slot]; n != "" {
			return n
		}
		return core.ShowName(p.slot)
	}
	if n := nameOf(o.f, p.v); n != "a value" {
		return n
	}
	return "one " + core.ShowSet(o.f.Types[p.v]) + " they share"
}

// Text is the report in lines.
func (r *Order) Text() []string {
	hosts := strings.Join(r.Hosts, " and ")
	var out []string
	if len(r.Meet) == 0 {
		out = append(out, fmt.Sprintf("the calls of a function given to %s may overlap, and share nothing that one of them writes", hosts))
	} else {
		out = append(out, fmt.Sprintf("the calls of a function given to %s may overlap and come in any order, and what the program answers may depend on it:", hosts))
	}
	for _, m := range r.Meet {
		for _, t := range m.Touches {
			does := "reads"
			if t.Writes && t.Reads {
				does = "reads and writes"
			} else if t.Writes {
				does = "writes"
			}
			where := ""
			if t.Line > 0 {
				where = core.Where(int32(t.Line), "") + ": "
			}
			if t.Main {
				where += "main's "
			}
			out = append(out, fmt.Sprintf("  %s%s %s %s", where, t.What, does, m.Place))
		}
	}
	if len(r.Unfollowed) > 0 {
		out = append(out, "  not followed, what a host does outside the program: "+strings.Join(r.Unfollowed, ", "))
	}
	return out
}
