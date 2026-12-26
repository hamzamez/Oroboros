package ir

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A NOTATION'S APPLICATION IS RUN WHOLE (ADR 0251 item 3): the evaluator stages it in a region of its own, and the IR's
// interpreter (run.go) runs that region at once, its value the static value spliced where the block stands. What the region reads
// from outside it is computed from the statements that define it, as a closed loop's free values are (closed.go); a value with no
// such definition is known only at run time, and the application is no notation's.

// Static is one atom of a run's value: an integer, a Boolean, a text, or a table of integers.
type Static struct {
	Int   *big.Int
	Bool  bool
	Table []*big.Int
	// Truths says its entries are Booleans, 1 and 0
	Truths bool
	Text   string
	Kind   string // "int", "bool", "text" or "table"
}

// notationBudget is the regions a notation's run may enter: its parse and its fold, more than a closed loop's.
const notationBudget = 1 << 20

// RunRegion runs r, a region whose terminator yields the value's atoms, with nv values numbered; outside are the regions around it
// and extra the statements placed for it elsewhere (a constant table hoisted), whose definitions what it reads from outside are.
// The claims of kinds b has been given since the from-th are of r's values, which no typing will see: they are asked of the run (askrun.go).
func RunRegion(tg *emit.Target, b *Builder, from int, r *Region, nv int, outside []*Region, extra []Stmt) (out []Static, err error) {
	def := map[V]*Stmt{}
	pi := map[V]V{}
	var index func(r *Region)
	index = func(r *Region) {
		for _, p := range r.Pis {
			pi[p.V] = p.Of
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
			for _, sub := range r.Stmts[i].Sub {
				index(sub)
			}
		}
		if r.T == TBranch {
			index(r.Then)
			index(r.Else)
		}
	}
	for _, o := range outside {
		index(o)
	}
	for i := range extra {
		for _, v := range extra[i].Res {
			def[v] = &extra[i]
		}
	}
	in := &interp{env: make([]cval, nv), quiet: true, tg: tg, budget: notationBudget, claims: true}
	defer func() {
		if x := recover(); x != nil {
			out = nil
			if ab, ok := x.(Abandoned); ok { // the notation's own refusal
				err = ab
				return
			}
			if e, ok := x.(error); ok {
				err = e
				if errors.Is(e, errUnsupported) { // a host's operation, or what the interpreter does not run
					err = fmt.Errorf("it makes %s, which only the program's run makes", strings.TrimPrefix(e.Error(), "unsupported: "))
				}
				return
			}
			err = fmt.Errorf("%v", x)
		}
	}()
	inside := map[V]bool{}
	var mark func(r *Region)
	mark = func(r *Region) {
		for _, p := range r.Params {
			inside[p] = true
		}
		for _, p := range r.Pis {
			inside[p.V] = true
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				inside[v] = true
			}
			for _, sub := range r.Stmts[i].Sub {
				mark(sub)
			}
		}
		if r.T == TBranch {
			mark(r.Then)
			mark(r.Else)
		}
	}
	mark(r)
	done := map[V]bool{}
	var value func(v V)
	value = func(v V) {
		if done[v] || inside[v] {
			return
		}
		done[v] = true
		if of, isPi := pi[v]; isPi {
			value(of)
			in.bind(v, in.env[of])
			return
		}
		d := def[v]
		if d == nil {
			panic(fmt.Errorf("it reads a value known only when the program runs"))
		}
		for _, a := range d.Args {
			value(a)
		}
		for _, sub := range d.Sub {
			free(sub, value)
		}
		in.stmt(d)
	}
	free(r, value)
	kinds := b.sorts[min(from, len(b.sorts)):]
	for _, c := range kinds {
		if inside[c.v] {
			in.env[c.v].unset = true
		}
	}
	ex := in.region(r)
	in.asksKinds(kinds, inside)
	unreached(r)
	for _, x := range ex.args {
		switch {
		case x.tab:
			out = append(out, Static{Table: x.arr, Truths: x.truths, Kind: "table"})
		case x.text:
			out = append(out, Static{Text: x.str, Kind: "text"})
		case x.i != nil:
			out = append(out, Static{Int: x.i, Kind: "int"})
		default:
			out = append(out, Static{Bool: x.b, Kind: "bool"})
		}
	}
	return out, nil
}

// free calls f on each value region r reads that it does not define.
func free(r *Region, f func(V)) {
	inside := map[V]bool{}
	var walk func(r *Region)
	var reads []V
	walk = func(r *Region) {
		for _, p := range r.Params {
			inside[p] = true
		}
		for _, p := range r.Pis {
			inside[p.V] = true
			reads = append(reads, p.Of)
		}
		for i := range r.Stmts {
			reads = append(reads, r.Stmts[i].Args...)
			for _, v := range r.Stmts[i].Res {
				inside[v] = true
			}
			for _, sub := range r.Stmts[i].Sub {
				walk(sub)
			}
		}
		reads = append(reads, r.Args...)
		if r.T == TBranch {
			reads = append(reads, r.Cond)
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	for _, v := range reads {
		if !inside[v] {
			f(v)
		}
	}
}
