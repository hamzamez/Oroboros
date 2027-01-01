package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHERE A VALUE GOES: the edges along which it, or a part of it, may be found under another name. A handle read out of a table is one, and a table an object is put in; what a call answers of what it was given is apart, asks, since
// some who ask read the call themselves. No order is said here, which the states say (states.go).
type goesTo struct {
	tg    *emit.Target
	f     *Func
	def   map[V]*Stmt
	same  map[V][]V          // a value to those it flows to unchanged, a π's, a loop's or a join's, and an object to one a call answers, which may be it
	flow  map[V][]V          // a value to those with memory that may share its own, or hold it
	asks  map[V][]V          // a value to what a call given it answers, unless the call says it is new
	moves map[V][]sideBySide // the ways into a value, what comes with it in each (paired.go)
	round map[V]*Stmt        // a loop's variable to its loop
	loops []*Stmt
	facts []fact // of f, asked where a program ends by a status that is no constant (endsWell)
}

func whereItGoes(tg *emit.Target, f *Func) *goesTo {
	w := &goesTo{tg: tg, f: f, def: map[V]*Stmt{}, same: map[V][]V{}, flow: map[V][]V{}, asks: map[V][]V{}, moves: map[V][]sideBySide{}, round: map[V]*Stmt{}}
	w.scan(f.Body, nil)
	return w
}

func (w *goesTo) mem(v V) bool {
	return v >= 0 && int(v) < len(w.f.Types) && w.tg.HasMemory(w.f.Types[v])
}

// object reports a host object: what has memory and is no table of the program's.
func (w *goesTo) object(v V) bool {
	if !w.mem(v) {
		return false
	}
	t := w.f.Types[v]
	return !strings.HasPrefix(t, "array ") && !strings.HasPrefix(t, "map ") && !strings.HasPrefix(t, "buffer ")
}

func (w *goesTo) edge(from, to V) {
	if w.mem(to) {
		w.flow[from] = append(w.flow[from], to)
	}
}

// flows are the edges of values that stay themselves.
func (w *goesTo) flows(as, bs []V) {
	m := sideBySide{as[:min(len(as), len(bs))], bs[:min(len(as), len(bs))]}
	for _, b := range m.to {
		w.moves[b] = append(w.moves[b], m)
	}
	for i, a := range as {
		if i < len(bs) {
			w.edge(a, bs[i])
			w.same[a] = append(w.same[a], bs[i])
		}
	}
}

// answers says v may be a part of a, given to the call that answers it, and an object the object a itself.
func (w *goesTo) answers(a, v V) {
	if w.mem(v) {
		w.asks[a] = append(w.asks[a], v)
	}
	if w.object(a) && w.object(v) {
		w.same[a] = append(w.same[a], v)
	}
}

// scan reads a region, whose yield is given to out.
func (w *goesTo) scan(r *Region, out []V) {
	for _, pi := range r.Pis {
		w.flows([]V{pi.Of}, []V{pi.V})
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			w.def[v] = s
		}
		to := []V(nil)
		switch s.Op {
		case OCall:
			w.call(s)
		case OLoop:
			w.flows(s.Args, s.Sub[0].Params)
			for _, v := range s.Sub[0].Params {
				w.round[v] = s
			}
			w.loops = append(w.loops, s)
		case OIf:
			to = s.Res
		case OLen, OKeys, OFn, OEq, ONe:
		case OThe, ORequire, OAssume:
			if s.Claim == nil {
				for _, a := range s.Args {
					for _, v := range s.Res {
						w.flows([]V{a}, []V{v})
					}
				}
			}
		case OCellSet:
			w.edge(s.Args[1], s.Args[0])
		default:
			for _, a := range s.Args {
				for _, v := range s.Res {
					w.edge(a, v)
				}
			}
		}
		for _, b := range s.Sub {
			if s.Op == OTabulate { // each of an element's columns is a part of the table
				to = slices.Repeat(s.Res[:1], yielded(b))
			}
			w.scan(b, to)
		}
		if s.Op == OLoop {
			w.loops = w.loops[:len(w.loops)-1]
		}
	}
	switch r.T {
	case TBranch:
		w.scan(r.Then, out)
		w.scan(r.Else, out)
	case TYield:
		w.flows(r.Args, out)
	case TContinue:
		w.flows(r.Args, w.loops[len(w.loops)-1].Sub[0].Params)
	case TBreak:
		w.flows(r.Args, w.loops[len(w.loops)-1].Res)
	}
}

// yielded is how many values a region gives.
func yielded(r *Region) int {
	if r.T == TBranch {
		return max(yielded(r.Then), yielded(r.Else))
	}
	return len(r.Args)
}

func (w *goesTo) call(s *Stmt) {
	p, _ := w.tg.Prims.Get(s.Name)
	for j, v := range s.Res {
		if p.Gives(j) {
			continue
		}
		if w.itsArgument(s) {
			w.flows(s.Args[p.Value:p.Value+1], s.Res[j:j+1])
			continue
		}
		for _, a := range s.Args {
			w.answers(a, v)
		}
	}
}

// itsArgument says that what s answers is what it was given: a host's statement, whose value is its argument.
func (w *goesTo) itsArgument(s *Stmt) bool {
	p, ok := w.tg.Prims.Get(s.Name)
	return ok && !p.Pure && p.Kind == "stmt" && len(s.Args) > p.Value
}

// callText is a call as the program wrote it, for a message.
func callText(s *Stmt) string {
	if s == nil || s.Op != OCall {
		return "a table"
	}
	name := strings.TrimPrefix(s.Name, "#host:")
	name, _, _ = strings.Cut(emit.CallOf(name), "#object") // at which of its parameters it was given a record is the compiler's to know
	return core.ShowName(name)
}
