package ir

import "strings"

// A JUMP AFTER A JOIN IS ITS ARMS'. A region that ends in an `if` of several results and a jump that takes them,
//
//	(w̄) = if c { A; yield ā } else { B; yield b̄ } ; P ; jump f(w̄)
//
// is `if c { A; jump f(ā) } else { B; jump f(b̄) }`, the commuting conversion at a continuation that is no more than a jump: what
// is copied is its operands. P is arithmetic on scalars, and conditionals of it, that reads no wⱼ and cannot trap, so it is done
// before c, where it costs what it did. Nothing is lost but the m names, their declarations and an assignment each, from which
// a jump's variables were
// assigned; and an arm that changes one of seven variables assigns one.
//
// It is made on IR_P, after every decision: what a program proves is read at its joins (core/phi.go), and the text of a jump
// decides nothing.

// PlantSinkReads sinks a jump past arithmetic that reads the join's results (TestAJumpIsItsArms).
var PlantSinkReads bool

// PlantSinkNothing leaves the join before a jump (TestAJumpIsItsArms).
var PlantSinkNothing bool

// sinkJumps sinks each jump of f that stands after a join of several results.
// It says whether there was one: the values are then numbered again in their order.
func sinkJumps(f *Func, r *Region) bool {
	if r == nil || PlantSinkNothing {
		return false
	}
	any := false
	for sinkJump(f, r) {
		any = true
	}
	for i := range r.Stmts {
		for _, s := range r.Stmts[i].Sub {
			any = sinkJumps(f, s) || any
		}
	}
	if r.T == TBranch {
		any = sinkJumps(f, r.Then) || any
		any = sinkJumps(f, r.Else) || any
	}
	return any
}

// moves is whether s is arithmetic on scalars that cannot trap, a comparison of them, or a conditional of these.
func moves(f *Func, s *Stmt) bool {
	scalar := func(v V) bool { t := f.Types[v]; return t == "bool" || strings.HasPrefix(t, "int ") }
	for _, v := range append(append([]V(nil), s.Args...), s.Res...) {
		if !scalar(v) {
			return false
		}
	}
	switch {
	case s.Op == OConst:
		return true
	case s.Op.IsArith():
		return s.Mode == MExact && s.Via == ""
	case s.Op.IsCmp():
		return s.Via == ""
	case s.Op == OIf && len(s.Sub) == 2:
		return movesAll(f, s.Sub[0]) && movesAll(f, s.Sub[1])
	}
	return false
}

func movesAll(f *Func, r *Region) bool {
	for i := range r.Stmts {
		if !moves(f, &r.Stmts[i]) {
			return false
		}
	}
	return r.T == TYield || r.T == TBranch && movesAll(f, r.Then) && movesAll(f, r.Else)
}

// readsAny is whether s reads a value of vs.
func readsAny(s *Stmt, vs map[V]int) bool {
	in := func(as ...V) bool {
		for _, a := range as {
			if _, ok := vs[a]; ok {
				return true
			}
		}
		return false
	}
	var region func(r *Region) bool
	region = func(r *Region) bool {
		for _, p := range r.Pis {
			if in(p.Of, p.Other) {
				return true
			}
		}
		for i := range r.Stmts {
			if readsAny(&r.Stmts[i], vs) {
				return true
			}
		}
		return in(r.Args...) || r.T == TBranch && (in(r.Cond) || region(r.Then) || region(r.Else))
	}
	for _, r := range s.Sub {
		if region(r) {
			return true
		}
	}
	return in(s.Args...)
}

func sinkJump(f *Func, r *Region) bool {
	if r.T != TYield && r.T != TBreak && r.T != TContinue {
		return false
	}
	at := -1
	for i := len(r.Stmts) - 1; i >= 0 && at < 0; i-- {
		s := &r.Stmts[i]
		switch {
		case s.Op == OIf && len(s.Res) >= 2 && len(s.Sub) == 2:
			at = i
		case moves(f, s):
		default:
			return false
		}
	}
	if at < 0 {
		return false
	}
	join := r.Stmts[at]
	place := map[V]int{}
	for j, v := range join.Res {
		place[v] = j
	}
	after := r.Stmts[at+1:]
	for i := range after {
		if readsAny(&after[i], place) && !PlantSinkReads {
			return false
		}
	}
	used := false
	for _, a := range r.Args {
		_, ok := place[a]
		used = used || ok
	}
	if !used {
		return false
	}
	var end func(arm *Region)
	end = func(arm *Region) {
		switch arm.T {
		case TYield:
			args := make([]V, len(r.Args))
			for k, a := range r.Args {
				args[k] = a
				if j, ok := place[a]; ok {
					args[k] = arm.Args[j]
				}
			}
			arm.T, arm.Args = r.T, args
		case TBranch:
			end(arm.Then)
			end(arm.Else)
		}
	}
	end(join.Sub[0])
	end(join.Sub[1])
	// before the arithmetic the condition is made of too, which reads the flags it made: 1.17x on count's loop on Go
	k := at
	for k > 0 && moves(f, &r.Stmts[k-1]) {
		made := map[V]int{}
		for _, v := range r.Stmts[k-1].Res {
			made[v] = 0
		}
		reads := false
		for i := range after {
			reads = reads || readsAny(&after[i], made)
		}
		if reads {
			break
		}
		k--
	}
	stmts := append([]Stmt(nil), r.Stmts[:k]...)
	stmts = append(stmts, after...)
	r.Stmts = append(stmts, r.Stmts[k:at]...)
	r.T, r.Args, r.Cond, r.Then, r.Else = TBranch, nil, join.Args[0], join.Sub[0], join.Sub[1]
	return true
}
