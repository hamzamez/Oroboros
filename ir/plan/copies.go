package plan

import "github.com/hamzamez/oroboros/ir"

// A COPY OF A TABLE'S BEGINNING IS ONE OPERATION OF THE HOST'S (copyfree-2027-01-01): `array { t[i] : i ∈ 0..n - 1 }` is t restricted to [0, n), and a table to be stored into is made of another so, by a rule or,
// where it is a buffer from its birth, by a loop that fills it. A host copies memory many places at a time.
//
// That n is no more than len(t) is known, since each t[i] was proven inside it.

// Copied is a table that a statement makes a copy of, its first N places.
type Copied struct {
	Of, N, To ir.V
	New       *ir.Stmt // the buffer's birth, of a copy by a loop
	Last      int      // the statement of the region that ends it
}

// CopiedAt is the copy that begins at r's i-th statement.
func (p *Plan) CopiedAt(r *ir.Region, i int) (Copied, bool) {
	s := &r.Stmts[i]
	switch s.Op {
	case ir.OTabulate:
		if len(s.Args) != 1 || len(s.Res) != 1 || len(s.Sub) != 1 || len(s.Sub[0].Params) != 1 || s.Sub[0].T != ir.TYield {
			break
		}
		k := s.Sub[0]
		if t, ok := p.readAlone(k.Stmts, k.Args[0], k.Params[0]); ok {
			return Copied{Of: t, N: s.Args[0], To: s.Res[0], Last: i}, true
		}
	case ir.ONew:
		for j := i + 1; j < len(r.Stmts); j++ {
			l := &r.Stmts[j]
			if l.Op == ir.OConst || !p.Live(l) {
				continue
			}
			if l.Op != ir.OLoop {
				break
			}
			if t, ok := p.filledFrom(s, l); ok {
				return Copied{Of: t, N: s.Args[0], To: p.Res(l.Res[0]), New: s, Last: j}, true
			}
			break
		}
	}
	return Copied{}, false
}

// readAlone is t where v is t[at] and ss read it and do nothing else, t from outside of them.
func (p *Plan) readAlone(ss []ir.Stmt, v, at ir.V) (ir.V, bool) {
	t, found := ir.V(0), false
	for i := range ss {
		s := &ss[i]
		switch {
		case s.Op == ir.OConst || !p.Live(s):
		case s.Op == ir.OIndex && !found && len(s.Args) == 2 && s.Res[0] == p.Res(v) && p.Res(s.Args[1]) == p.Res(at):
			t, found = p.Res(s.Args[0]), true
		default:
			return 0, false
		}
	}
	return t, found
}

// filledFrom is t where l is `loop i = 0, b = new { i >= n -> b; else -> again(i + 1, b[i := t[i]]) }`, n what new was made with.
func (p *Plan) filledFrom(made, l *ir.Stmt) (ir.V, bool) {
	k := l.Sub[0]
	if len(l.Args) != 2 || len(k.Params) != 2 || len(l.Res) != 1 || k.T != ir.TBranch || len(made.Args) != 1 {
		return 0, false
	}
	i, b := 0, 1
	if p.Res(l.Args[0]) == made.Res[0] {
		i, b = 1, 0
	}
	at, buf, n := k.Params[i], k.Params[b], p.Res(made.Args[0])
	if p.Res(l.Args[b]) != made.Res[0] || !p.isInt(l.Args[i], 0) {
		return 0, false
	}
	var asks *ir.Stmt
	for j := range k.Stmts {
		switch s := &k.Stmts[j]; {
		case s.Op == ir.OConst || !p.Live(s):
		case asks == nil && s.Res[0] == p.Res(k.Cond) && len(s.Args) == 2 && p.Res(s.Args[0]) == p.Res(at) && p.same(s.Args[1], n):
			asks = s
		default:
			return 0, false
		}
	}
	if asks == nil {
		return 0, false
	}
	round, end := k.Else, k.Then
	switch asks.Op {
	case ir.OGe, ir.OEq:
	case ir.OLt, ir.ONe:
		round, end = end, round
	default:
		return 0, false
	}
	if end.T != ir.TBreak || len(end.Args) != 1 || p.Res(end.Args[0]) != p.Res(buf) || round.T != ir.TContinue || !p.nothing(end.Stmts) {
		return 0, false
	}
	var rest []ir.Stmt
	var set, step *ir.Stmt
	for j := range round.Stmts {
		switch s := &round.Stmts[j]; {
		case s.Op == ir.OSet && set == nil:
			set = s
		case s.Op == ir.OAdd && step == nil:
			step = s
		default:
			rest = append(rest, *s)
		}
	}
	if set == nil || step == nil || len(set.Args) != 3 || p.Res(set.Args[0]) != p.Res(buf) || p.Res(set.Args[1]) != p.Res(at) || p.Res(round.Args[b]) != p.Res(set.Res[0]) ||
		p.Res(round.Args[i]) != step.Res[0] || p.Res(step.Args[0]) != p.Res(at) || !p.isInt(step.Args[1], 1) {
		return 0, false
	}
	t, ok := p.readAlone(rest, set.Args[2], at)
	return t, ok && t != p.Res(buf) && t != p.Res(at)
}

func (p *Plan) nothing(ss []ir.Stmt) bool {
	for i := range ss {
		if ss[i].Op != ir.OConst && p.Live(&ss[i]) {
			return false
		}
	}
	return true
}

// same says two values are one, or one number written twice: `5` is a statement at each place it is asked.
func (p *Plan) same(v, w ir.V) bool {
	if p.Res(v) == p.Res(w) {
		return true
	}
	a, b := p.IntConst(v), p.IntConst(w)
	return a != nil && b != nil && a.Cmp(b) == 0
}

func (p *Plan) isInt(v ir.V, n int64) bool {
	c := p.IntConst(v)
	return c != nil && c.IsInt64() && c.Int64() == n
}
