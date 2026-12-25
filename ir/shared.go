package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT CALLS THAT MAY OVERLAP MAY HOLD, AND WHAT A STEP MAY DO (ADR 0267). Two calls of a function the host keeps, or one and main, run at once where the host does not
// promise otherwise, so of what is around it the function takes only what may be held twice; and a step, the statements between a lock taken and given up, ends and
// waits for nothing, or every other call waits with it.

// CheckShared refuses a function given to such a host for what it captures, and a step for what it does.
func CheckShared(tg *emit.Target, f *Func) error {
	var err error
	kept := KeptFns(tg, f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OFn || err != nil || len(s.Res) != 1 || !kept[s.Res[0]] || PlantCaptureUnasked {
				continue
			}
			q := strings.TrimPrefix(s.Type, core.CallbackPrefix)
			if _, cs, ok := tg.CallbackDecl(q); !ok || cs.Ordered {
				continue
			}
			free(s.Sub[0], func(v V) {
				if t := f.Types[v]; err == nil && !tg.IsShared(t) {
					who := "the function"
					if s.Src != nil {
						who = core.ShowTerm(s.Src)
					}
					err = fmt.Errorf("%s holds %s, %s, from outside it, and its host may run two calls of it at once (%s is not `ordered`): only what every call may hold at once "+
						"is safe there, a number, a text, a table, or a host's object whose type is in `Shared` (ADR 0267). Make one in the function, or keep what changes in a `var` lent to a definition",
						who, nameOf(f, v), core.ShowSet(t), core.ShowSet(q))
				}
			})
		}
	})
	if err == nil {
		err = fromOutside(tg, f)
	}
	if err == nil {
		err = putIn(tg, f)
	}
	if err == nil {
		err = heldAlone(tg, f, kept)
	}
	if err == nil {
		err = crosses(tg, f)
	}
	if err != nil {
		return err
	}
	w := &waits{tg: tg}
	w.region(f.Body, "")
	return w.err
}

// putIn refuses to put into a shared object what is not shared, where some call gets it out again (emit.HandsOut): every process that holds the object then holds what is in it,
// as two goroutines each loaded one bytes.Buffer of a sync.Map and wrote it (sharedcontents-2026-12-23). Rust asks the same of a container's elements, `Mutex<T>` apart.
func putIn(tg *emit.Target, f *Func) error {
	if PlantPutInUnasked {
		return nil
	}
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			def[p.V] = &Stmt{Op: OThe, Args: []V{p.Of}}
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	holds := func(p emit.Prim) string {
		for _, t := range append(append([]string{}, p.Args...), append([]string{p.Result}, p.Results...)...) {
			if t != "" && tg.HandsOut(t) {
				return t
			}
		}
		return ""
	}
	// a box got out of a shared object holds what is shared, by this rule; of any other nothing is known
	var ok func(v V, n int) bool
	ok = func(v V, n int) bool {
		if tg.IsShared(f.Types[v]) {
			return true
		}
		d := def[v]
		if n == 0 || d == nil || !tg.IsEmptyInterface(f.Types[v]) {
			return false
		}
		switch d.Op {
		case OThe:
			return ok(d.Args[0], n-1)
		case OCall:
			return holds(tg.Prims.At(d.Name)) != ""
		}
		return false
	}
	var err error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || err != nil {
				continue
			}
			p := tg.Prims.At(s.Name)
			in := holds(p)
			if in == "" {
				continue
			}
			for j, a := range s.Args {
				if j < len(p.Args) && tg.IsEmptyInterface(p.Args[j]) && err == nil && !ok(a, 8) {
					err = fmt.Errorf("%s puts %s, %s, into a %s, which every function that holds it can get it out of, and two that run at once would both have it: only what is "+
						"`Shared` goes in, a number, a text, a table, or a host's object whose type is said to be (ADR 0267)", core.ShowName(s.Name), nameOf(f, a),
						core.ShowSet(f.Types[a]), core.ShowSet(in))
				}
			}
		}
	})
	return err
}

// heldAlone refuses a call that needs an object to itself (`where x ↦ _`, `ensure x' ↦ _`) once a function whose calls may overlap has it: in that function, and after it was
// given, a loop's body read twice, since what a round gives the next still shares. An object a call answers for itself, `re.Longest()`, is the one it was given.
func heldAlone(tg *emit.Target, f *Func, kept map[V]bool) error {
	same := map[V]V{}
	root := func(v V) V {
		for {
			w, ok := same[v]
			if !ok || w == v {
				return v
			}
			v = w
		}
	}
	shared, lam := map[V]bool{}, map[V]*Region{}
	from := map[V]*Stmt{}
	// whose is what a call answers that does not say it is new: http.DefaultClient's is every request's, whoever asks for it, though no function was given it
	var others func(v V, n int) string
	others = func(v V, n int) string {
		v = root(v)
		s := from[v]
		if s == nil || n == 0 || PlantAnswerTakenForNew {
			return ""
		}
		at := slices.Index(s.Res, v)
		switch s.Op {
		case OCall:
			if p := tg.Prims.At(s.Name); p.HostCall() && !p.Gives(at) {
				for j, x := range s.Args { // what a call answers of the one object it had to itself is that object's, `t.Parse(s)`
					if p.Alone[j] && f.Types[x] == f.Types[v] {
						return others(x, n-1)
					}
				}
				return s.Name
			}
		case OIf, OLoop:
			k := TYield
			if s.Op == OLoop {
				if k = TBreak; at < 0 { // a variable of the loop's: what it begins with
					if at = slices.Index(s.Sub[0].Params, v); at >= 0 && at < len(s.Args) {
						return others(s.Args[at], n-1)
					}
					return ""
				}
			}
			for _, sub := range s.Sub {
				for _, y := range exitsOf(sub, k) {
					if at < len(y) {
						if who := others(y[at], n-1); who != "" {
							return who
						}
					}
				}
			}
		}
		return ""
	}
	var err error
	var walk func(r *Region)
	walk = func(r *Region) {
		if r == nil {
			return
		}
		for _, p := range r.Pis {
			same[p.V] = p.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				from[v] = s
			}
			if s.Op == OLoop {
				for _, v := range s.Sub[0].Params {
					from[v] = s
				}
			}
			if s.Op == OFn && len(s.Res) == 1 {
				lam[s.Res[0]] = s.Sub[0]
				if !kept[s.Res[0]] {
					walk(s.Sub[0])
				}
				continue
			}
			if s.Op == OCall {
				p := tg.Prims.At(s.Name)
				for j, a := range s.Args {
					if kept[a] && lam[a] != nil {
						if _, cs, ok := tg.CallbackDecl(strings.TrimPrefix(f.Types[a], core.CallbackPrefix)); ok && !cs.Ordered {
							free(lam[a], func(v V) { shared[root(v)] = true })
						}
						walk(lam[a])
					} else if p.Alone[j] && shared[root(a)] && err == nil && !PlantAloneUnasked {
						err = fmt.Errorf("%s needs %s to itself while it runs, and a function whose calls may run at once with this has it too (ADR 0267). Call it before the function is given, or make the function one of its own",
							shown(s.Name), nameOf(f, root(a)))
					} else if who := others(a, 8); p.Alone[j] && who != "" && err == nil {
						err = fmt.Errorf("%s needs %s to itself while it runs, and %s answers one that others may have too: its declaration does not say it is new, `ensure r ↦ _` (ADR 0267). Make one of your own",
							shown(s.Name), nameOf(f, root(a)), shown(who))
					}
				}
				if len(s.Res) == 1 && len(s.Args) > 0 && p.Kind == "stmt" && f.Types[s.Res[0]] == f.Types[s.Args[0]] {
					same[s.Res[0]] = s.Args[0]
				}
				for j, x := range s.Args {
					for k, v := range s.Res {
						if p.Alone[j] && !p.Gives(k) && f.Types[x] == f.Types[v] {
							same[v] = x
						}
					}
				}
			}
			for _, sub := range s.Sub {
				n := len(shared)
				walk(sub)
				if s.Op == OLoop && len(shared) > n { // and a round after one that gave it
					walk(sub)
				}
			}
		}
		walk(r.Then)
		walk(r.Else)
	}
	walk(f.Body)
	return err
}

// PlantAnswerTakenForNew takes what any call answers for the program's own, as before: a handler that sets http.DefaultClient's timeout, which every request writes at once
// (TestWhatCallsThatOverlapHold).
var PlantAnswerTakenForNew bool

// shown is a call as the program names it, without what the compiler made of it, `setTransport#object1`.
func shown(name string) string {
	if i := strings.LastIndexByte(name, '#'); i > 0 {
		name = name[:i]
	}
	return core.ShowName(name)
}

// nameOf is what a value is, as the program wrote it, or nothing more than one.
func nameOf(f *Func, v V) string {
	out := "a value"
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, x := range r.Stmts[i].Res {
				if x == v && r.Stmts[i].Src != nil {
					out = core.ShowTerm(r.Stmts[i].Src)
				}
			}
		}
	})
	return out
}

// waits finds what a step does that may wait or not end.
type waits struct {
	tg  *emit.Target
	err error
}

// region reads r where the lock in is held, "" where none is.
func (w *waits) region(r *Region, in string) {
	if r == nil {
		return
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if s.Op == OCall {
			if n, _, op, ok := slotLeafOf(s.Name); ok {
				switch op {
				case "lock":
					in = n
				case "unlock":
					in = ""
				}
				continue
			}
		}
		if in != "" && w.err == nil && !PlantStepMayWait {
			w.stmt(s)
		}
		for _, sub := range s.Sub {
			w.region(sub, in)
		}
	}
	w.region(r.Then, in)
	w.region(r.Else, in)
}

func (w *waits) stmt(s *Stmt) {
	at := ""
	if s.Src != nil {
		at = " in " + core.ShowTerm(s.Src)
	}
	const step = "a call of a definition lent a `var` that calls running at once share is one step, and every other call waits for it (ADR 0267): "
	switch {
	case s.Op == OCall:
		if p, ok := w.tg.Prims.Get(s.Name); (!ok || !p.Pure) && !w.tg.IsBottom(s.Name) {
			w.err = fmt.Errorf("%sit does nothing outside itself, and calls %s%s, which may wait. Call it before the step or after, and give the step what it answers", step, core.ShowName(s.Name), at)
		}
	case s.Op == OLoop && !s.Halts:
		w.err = fmt.Errorf("%sit has a loop that is not proven to end%s. Give the loop a bound it counts to", step, at)
	case s.Mode == MTrap:
		w.err = fmt.Errorf("%sit has an operation checked as it runs%s, and one that stops the program with the lock taken is not built. Prove it, or compile without `-checked`", step, at)
	}
}

// PlantCaptureUnasked lets a function whose calls may overlap hold what it finds, as `kept` alone did (TestACallThatMayOverlapHoldsWhatIsShared).
// PlantPutInUnasked puts anything into a shared object, as before: two goroutines write one Buffer of a sync.Map (TestWhatASharedObjectHoldsIsShared).
// PlantStepMayWait lets a step do what may wait or not end (TestACallThatMayOverlapHoldsWhatIsShared).
// PlantAloneUnasked lets an object another call may be using be changed as if it were held alone (TestACallThatMayOverlapHoldsWhatIsShared).
var PlantCaptureUnasked, PlantPutInUnasked, PlantStepMayWait, PlantAloneUnasked bool

// StepsEnd refuses a process one of whose steps is not proven to end (spec/processes.md §9): between two messages a process has the one thread its others wait for (kept-research §8 item 4), so
// a step without an end holds every one of them, for ever. A loop round a `receive` owes the end of a round (sct.go's stepEdges), and any other its own.
func StepsEnd(tg *emit.Target, f *Func) error {
	if at := endlessAt(tg, f); at != "" && !PlantStepWithoutEnd {
		return fmt.Errorf("%s: a process has a step that is not proven to end, and every other process waits for it (spec/processes.md §9). Give the loop a bound it counts to, "+
			"`i >= n` and not `i == n`, or take a message in each round", at)
	}
	return nil
}

// endlessAt is where f's first loop not proven to end is, its own or one of a function of the program it calls: "" where each ends.
func endlessAt(tg *emit.Target, f *Func) string {
	at := ""
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if at != "" {
				return
			}
			if s.Op == OLoop && !s.Halts {
				at = core.Where(s.Line, f.Name)
			} else if s.Op == OCall {
				if p, ok := tg.Prims.Get(s.Name); ok && p.Program && p.Endless && (!strings.HasPrefix(s.Name, natPrefix) || PlantNumeralsAskedToEnd) {
					at = core.Where(s.Line, f.Name) + ", in " + core.ShowName(s.Name)
				}
			}
		}
	})
	return at
}

// PlantNumeralsAskedToEnd asks it of the numerals' own functions too: `decimal` of an integer of any size is total by what it means, and that its realization on K(ℕ*) ends is the target's to answer for, once, and not
// each program's (TestAMessageHoldsANumberPastTheWord).
var PlantNumeralsAskedToEnd bool

// PlantStepWithoutEnd lets a process run a step not proven to end, as before (TestAProgramWhoseStepMayNotEndIsRefused).
var PlantStepWithoutEnd bool

// fromOutside refuses a function the host runs later, or at once with others, that does what is a process's, but for a `send` of its own (outside.go): the table of
// processes and the heap of messages for later are the scheduler's, which is not then running, or is on another thread.
func fromOutside(tg *emit.Target, f *Func) error {
	var err error
	out := outsides(tg, f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OFn || err != nil || len(s.Res) != 1 || PlantOutsideSends || !out[s.Res[0]] {
				continue
			}
			q := strings.TrimPrefix(s.Type, core.CallbackPrefix)
			for _, sub := range s.Sub {
				if name, line := sendsIn(tg, sub); name != "" {
					at := ""
					if line == 0 {
						line = s.Line
					}
					q, _, _ = strings.Cut(q, "~") // the host's function, and not its parameter's type
					if line > 0 {
						at = core.Where(line, f.Name) + ", "
					}
					if name == core.ShowName(core.AfterName) {
						name += "(a, m, ms)"
					}
					err = fmt.Errorf("%s`%s` in a function the host calls later, or on another thread (%s): what is done there is outside every process, which can only send to one, "+
						"`send(a, m)` written in the function itself (ADR 0287)", at, name, core.ShowSet(q))
				}
			}
		}
	})
	return err
}

// sendsIn is the first of a process's operations in r that touch the queue or the table of processes, or a function of the program that has one.
func sendsIn(tg *emit.Target, r *Region) (name string, line int32) {
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || name != "" {
				continue
			}
			for _, n := range []string{core.AfterName, core.StartName, core.WatchName} {
				if strings.HasPrefix(s.Name, n+":") || s.Name == n {
					name, line = core.ShowName(n), s.Line
				}
			}
			if p, ok := tg.Prims.Get(s.Name); ok && p.Program && p.Sends {
				name, line = core.ShowName(s.Name), s.Line
			}
		}
	})
	return name, line
}

// OfAProcess says that f does what only a process may: one of its operations is a process's.
func OfAProcess(tg *emit.Target, f *Func) bool {
	of := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			of = of || s.Op == OCall && tg.Prims.At(s.Name).Kind == emit.ProcessKind
		}
	})
	return of
}

// PlantOutsideSends lets a function the host keeps do what is a process's, as before (TestWhatIsDoneOutsideAProcess).
var PlantOutsideSends bool

// crosses refuses to give a process, when it is started or in a message, what two may not hold at once (spec/processes.md §2): who sends keeps what it had.
func crosses(tg *emit.Target, f *Func) error {
	var err error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || err != nil || PlantCrossesUnasked || !strings.HasPrefix(s.Name, core.StartName+":") && !strings.HasPrefix(s.Name, core.SendName+":") && !strings.HasPrefix(s.Name, core.AfterName+":") {
				continue
			}
			for _, a := range s.Args {
				t := f.Types[a]
				if _, addr := core.AddressOf(t); err == nil && !addr && !tg.IsShared(t) {
					err = fmt.Errorf("%s gives another process %s, %s, which the one that gives it may still use: only what two may hold at once crosses, a number, a text, a finished "+
						"table, an address, or a host's object whose type is in `Shared` (ADR 0267, spec/processes.md §2)", core.ShowName(s.Name[:strings.Index(s.Name, ":")]), nameOf(f, a), core.ShowSet(t))
				}
			}
		}
	})
	return err
}

// PlantCrossesUnasked lets anything cross from a process to another (TestWhatCrossesIsShared).
var PlantCrossesUnasked bool
