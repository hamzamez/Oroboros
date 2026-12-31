package eval

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// EVERY REFUSAL OF A PROGRAM (others-2026-12-23). What a program is refused for is a set, and the parts of a program that do not rest on each other each give theirs: refusals are a
// monoid, and a program's are its parts' joined (McBride and Paterson 2008, §5, an applicative of errors, where the evaluator's panic is the monad that stops at the first). What rests on
// something refused is asked nothing, so nothing is said twice nor said of a program nobody wrote:
//
//   - a name bound to what is refused is `bad`, and what reads it is refused in silence, as is a place a refused statement names and a call of a refused definition;
//   - both arms of a choice are asked, every argument of a call, and every statement of a block;
//   - a claim after something refused may rest on it, a lemma's use or a fact of what was bound, and is taken and not asked;
//   - a claim not proven is known after it, as it is where it is proven, so `b[n]` is refused once and not at each read.
//
// What is asked of a function once it is whole, its claims by the prover, its operations' sizes and its values' kinds, is asked where its value rests on nothing refused.
//
// It is a second evaluation, made only of a program already refused and where its refusal is shown, so which programs are accepted and what the first refusal says cannot change by it.

// Refused is a program's refusal: the first, and the others where they are asked for.
type Refused struct {
	Err    error
	Others func() []string
}

func (r *Refused) Error() string { return r.Err.Error() }
func (r *Refused) Unwrap() error { return r.Err }

// refusals are what a second evaluation has found, and the definitions among them.
type refusals struct {
	said   []string
	defs   map[string]bool
	places map[int]bool    // the places a refused statement names
	absent map[string]bool // the modules the target has nothing of
	rests  bool            // something was refused before the point, in this entry
}

type (
	// bad is what a name refused is bound to
	bad struct{}
	// already is the panic of what rests on something refused
	already struct{}
)

var numbers = regexp.MustCompile(`\d+`)

// kindOf is what a refusal is of, its line and what it says of what: a fault is met at each round of a loop and at each call its body is staged at, of other values and in the words of
// each, and is one. So is a claim that no run decides, said with why and, by the prover, without (the book's finding 414; PlantCannotRunApart).
func kindOf(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if at := cannotRun.FindStringIndex(s); at != nil && !PlantCannotRunApart {
		s = s[:at[0]]
	}
	line := atLine.FindString(s)
	s, _, _ = strings.Cut(s, " is ")
	return line + numbers.ReplaceAllString(s, "#")
}

var cannotRun = regexp.MustCompile(`, and (-checked|a draft) cannot run it: `)

// PlantCannotRunApart tells it as two (TestADraftNamesWhatRestsOnWhatItLeft).
var PlantCannotRunApart bool

// lineOf is the line a refusal says, 0 where none.
func lineOf(s string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(atLine.FindString(s), "line "))
	return n
}

var atLine = regexp.MustCompile(`line \d+`)

func (a *refusals) add(msg string) {
	if !slices.Contains(a.said, msg) {
		a.said = append(a.said, msg)
	}
}

// unbound keeps each name nothing binds. A MODULE THE TARGET HAS NOTHING OF IS ONE FAULT, said of its first name: `go/fmt` in a program built for the browser, whose every other name of it
// rests on that. PlantAbsentModuleEach.
func (a *refusals) unbound(env *core.Env) func(string, error) {
	module := func(n string) string { return n[:max(strings.LastIndexByte(n, '.'), 0)] }
	has := map[string]bool{"": true}
	for n := range env.Prim {
		has[module(n)] = true
	}
	for n := range env.Sets {
		has[module(n)] = true
	}
	for n := range env.Defs {
		has[module(n)] = true
	}
	return func(n string, err error) {
		a.defs[n] = true
		if m := module(n); !has[m] && !PlantAbsentModuleEach {
			if a.absent[m] {
				return
			}
			if a.absent == nil {
				a.absent = map[string]bool{}
			}
			a.absent[m] = true
		}
		a.add(err.Error())
	}
}

// takes keeps an error of a part, where every refusal is asked for: the next part is asked then.
func (a *refusals) takes(err error) bool {
	if a == nil {
		return false
	}
	if _, was := err.(said_); !was {
		a.add(err.Error())
	}
	return true
}

// said_ is the error of what holds only refusals already kept
type said_ struct{}

func (said_) Error() string { return "refused already" }

// each decides definition n by f, its refusal its own where every one is asked for.
func (p *Program) each(n string, f func()) {
	if p.all != nil {
		defer func() {
			switch x := recover().(type) {
			case nil:
				return
			case already:
			case refusal:
				msg := x.msg
				if x.line > 0 && !PlantHeaderLineUnsaid {
					msg = core.Where(x.line, "") + ": " + msg
				}
				p.all.add(msg)
			default:
				panic(x)
			}
			p.all.defs[n] = true
		}()
	}
	f()
}

// unrefused is of a definition read: refused at its own place, what reads it says nothing. WHOSE A REFUSAL IS does not turn on who asked first: a definition's claim is met while another
// is decided, which opens it, and that one was marked refused where this one was left to be decided at each call, and so proven again, and said again, at every other that calls it. A heap
// whose `child` was wrong was refused in a second and looked at for a minute more. PlantRefusedOfWhoAsked.
func (p *Program) unrefused(n string) {
	if p == nil || p.all == nil || PlantRefusedRead {
		return
	}
	if _, was := p.notProven[n]; p.all.defs[n] || was && !PlantRefusedOfWhoAsked {
		panic(already{})
	}
}

// PlantRefusedOfWhoAsked keeps a claim's refusal as the definition's that was being decided and not as its own, as before (TestARefusedClaimIsSaidOnce).
var PlantRefusedOfWhoAsked bool

// asking is whether every refusal is being asked for here: not in a formula, whose refusals are answers.
func (e *ev) asking() bool { return e.all != nil && e.logic == nil }

// tried evaluates a part of a program, and says whether it was accepted: refused, its refusal is kept, and the evaluator is where it was.
func (e *ev) tried(f func() Val) (v Val, ok bool) {
	if !e.asking() {
		return f(), true
	}
	was, store, stmts, closed := *e, copyStore(e.store), len(e.cur.Stmts), e.cur.closed
	defer func() {
		x := recover()
		if x == nil {
			return
		}
		e.keep(x)
		e.all.rests = true
		e.forget(len(was.log))
		nloc := e.nloc
		*e = was
		e.nloc, e.store = nloc, store
		e.cur.Stmts, e.cur.closed = e.cur.Stmts[:stmts], closed
		v, ok = bad{}, false
	}()
	return f(), true
}

// keep keeps the refusal x is; a question of the evaluator's own goes on up.
func (e *ev) keep(x any) {
	switch x := x.(type) {
	case already:
	case refusal:
		if e.all.rests && strings.Contains(x.msg, " not decided") && !PlantClaimPastARefusal { // a question, which may rest on what was refused, as a claim not proven
			return
		}
		if x.claim {
			e.all.add(x.msg)
			return
		}
		e.all.add(e.refusedAt(x.msg))
	case ir.Refused:
		e.all.add(fmt.Sprintf("%s: lowering: %s", core.ShowName(e.ofEntry), x.Msg))
	case restart, reshape, undecided:
		panic(x)
	default: // of what is refused, made of what is not there
		if len(e.all.said) == 0 {
			panic(x)
		}
	}
}

// refusedAt is a refusal with the entry it is in and its line.
func (e *ev) refusedAt(msg string) string {
	if e.line > 0 && !PlantRefusalLineDropped {
		in := e.prog.Resolved.Within(e.line, e.ofEntry)
		return fmt.Sprintf("%s, %s: %s", core.ShowName(in), core.Where(e.line, in), msg)
	}
	return fmt.Sprintf("%s: %s", core.ShowName(e.ofEntry), msg)
}

// quiet evaluates f asking for no refusal, where one is an answer: a trial.
func (e *ev) quiet() func() {
	all := e.all
	e.all = nil
	return func() { e.all = all }
}

// arms are a choice's two, each asked, and what is called once both were: where one was refused it takes back what they made, and the choice rests on that.
func (e *ev) arms(a, b func() Val) (func() Val, func() Val, func(undo func())) {
	if !e.asking() {
		return a, b, func(func()) {}
	}
	refused := false
	arm := func(f func() Val) func() Val {
		return func() Val {
			v, ok := e.tried(f)
			if !ok {
				refused = true
				return unit()
			}
			return v
		}
	}
	return arm(a), arm(b), func(undo func()) {
		if refused {
			if undo != nil {
				undo()
			}
			panic(already{})
		}
	}
}

// eachOf evaluates each of several, each asked.
func (e *ev) eachOf(n int, f func(i int) Val) []Val {
	vs, refused := make([]Val, n), false
	for i := range vs {
		v, ok := e.tried(func() Val { return f(i) })
		vs[i], refused = v, refused || !ok
	}
	if refused {
		panic(already{})
	}
	return vs
}

// past evaluates what follows something refused: body, its names bound to nothing, and what the refused part names of the places no longer known. What it is worth is so where it reads
// none of these, and the function goes on, its claims asked of the prover.
func (e *ev) past(refused []Exp, en *env, names int) *env {
	seen := map[*env]bool{}
	var lost func(x Exp, en *env)
	lost = func(x Exp, en *env) {
		walkExp(x, 0, func(x Exp, d int) bool {
			if v, ok := x.(Var); ok && v.D >= d && en != nil {
				switch w := en.at(v.D-d, v.I).(type) {
				case place:
					if e.all.places == nil {
						e.all.places = map[int]bool{}
					}
					e.all.places[w.l] = true
				case clo:
					if w.env != nil && !seen[w.env] {
						seen[w.env] = true
						lost(w.lam.Body, &env{make([]Val, len(w.lam.Params)), w.env})
					}
				}
			}
			return true
		})
	}
	for _, x := range refused {
		lost(x, en)
	}
	vs := make([]Val, names)
	for i := range vs {
		vs[i] = bad{}
	}
	return &env{vs, en}
}

// called is a call's function and its arguments; where they are refused and the call is a block's binding, its names are bound to nothing.
func (e *ev) called(t App, en *env) (f Val, as []Val) {
	l, block := t.F.(Lam)
	if !e.asking() || !block {
		return e.call(t, en)
	}
	if _, ok := e.tried(func() Val { f, as = e.call(t, en); return nil }); !ok {
		in := e.past(t.Args, en, len(l.Params))
		return clo{lam: Lam{id: l.id, Params: l.Params, Body: l.Body}, env: en}, in.vs
	}
	return f, as
}

// begun is the environment a `var`'s scope begins with, made by made.
func (e *ev) begun(init Exp, en *env, made func() *env) (in *env) {
	if !e.asking() {
		return made()
	}
	if _, ok := e.tried(func() Val { in = made(); return nil }); !ok {
		return e.past([]Exp{init}, en, 1)
	}
	return in
}

// unlost is a name's value, or, of one refused, nothing.
func (e *ev) unlost(v Val) Val {
	if e.all == nil || PlantRefusedRead {
		return v
	}
	switch w := v.(type) {
	case bad:
		panic(already{})
	case place:
		if e.all.places[w.l] {
			panic(already{})
		}
	}
	return v
}

// others are the refusals of a program that is refused, but for the first. PlantFirstRefusalAlone.
func others(tg *emit.Target, r *core.Resolved, prefix string, checked bool, first error) (out []string) {
	if PlantFirstRefusalAlone {
		return nil
	}
	all := &refusals{defs: map[string]bool{}}
	defer func() {
		_ = recover() // the program is refused already: what is found of it is what was found
		said := programNames(prefix, r)
		told := first.Error()
		if fe := (*FileError)(nil); errors.As(first, &fe) {
			told = fe.Error()
		}
		seen := map[string]bool{kindOf(told): true}
		for _, m := range all.said {
			if strings.Contains(m, "does not verify:") && !PlantVerifierAmongOthers { // of a function made without what was refused, and no refusal of the program's
				continue
			}
			m = said(m)
			if k := kindOf(m); !seen[k] {
				seen[k] = true
				out = append(out, m)
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return lineOf(out[i]) < lineOf(out[j]) })
	}()
	delete(r.Defs, "#run")
	delete(r.Sigs, "#run")
	_, err := compile(tg, r, prefix, checked, nil, attempt{}, nil, all)
	if err != nil {
		all.takes(err)
	}
	return nil
}

// Told is a program's refusal with what asks for the others.
func Told(tg *emit.Target, r *core.Resolved, prefix string, checked bool, err error) error {
	if err == nil {
		return nil
	}
	return &Refused{err, func() []string { return others(tg, r, prefix, checked, err) }}
}

// PlantVerifierAmongOthers says after a program's refusal what the verifier found of what was left of it (TestATableTheHostFilledIsSaidOfOnce).
var PlantVerifierAmongOthers bool

// PlantFirstRefusalAlone says a program's first refusal and no other, as before; PlantRefusedRead reads what is refused, so that what rests on it is said to be refused too
// (TestEveryRefusalOfAProgram).
var PlantFirstRefusalAlone, PlantRefusedRead, PlantAbsentModuleEach, PlantClaimPastARefusal bool
