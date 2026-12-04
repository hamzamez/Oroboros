package ir

// A CHOICE IN A TAIL IS A TAIL (ADR 0202, on the IR): a region whose last statement is an `if` and which yields exactly that
// `if`'s results, in their order, is that choice: (val x̄ (if c A B)) (yield x̄) = (branch c A B), each arm yielding what the
// region would have yielded through x̄. The lowerer wrote a choice in a tail so; the evaluator stages a choice as a value, then
// yields it, which a printer writes as a join variable of its own (the JVM's `boolean v = false; … v = w;` inside the
// enclosing one). A region's yield is the function's answer only where it is the function's body or, recursively, an arm of its
// branch: the tails the lowerer wrote. An `if` inside an expression, a loop's or a tabulation's region, is not touched: there a
// branch is not what was written, and the decision joins a value's facts differently (measured: four programs on Go lost their
// loop invariant or a map's capacity, and TinyRetroPad grew 512 bytes, with every `if`'s arms taken).
func TailBranches(f *Func) bool {
	if PlantTailIfKept {
		return false
	}
	changed := false
	var visit func(r *Region, answer bool)
	visit = func(r *Region, answer bool) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				visit(sub, false)
			}
		}
		if r.T == TBranch {
			visit(r.Then, answer)
			visit(r.Else, answer)
		}
		if !answer || r.T != TYield || len(r.Stmts) == 0 {
			return
		}
		n := len(r.Stmts) - 1
		s := &r.Stmts[n]
		if s.Op != OIf || len(s.Sub) != 2 || len(s.Args) != 1 || !sameVs(s.Res, r.Args) {
			return
		}
		c, a, b := s.Args[0], s.Sub[0], s.Sub[1]
		r.Stmts = r.Stmts[:n]
		r.T, r.Args, r.Cond, r.Then, r.Else = TBranch, nil, c, a, b
		changed = true
		// the arms are the function's answer now: a choice in their tail is one too
		visit(a, true)
		visit(b, true)
	}
	visit(f.Body, true)
	return changed
}

func sameVs(a, b []V) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// PlantTailIfKept leaves a choice in a tail a value yielded: the JVM prints a join variable inside the enclosing one
// (TestATailChoiceIsABranch).
var PlantTailIfKept bool
