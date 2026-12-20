package java

import (
	"github.com/hamzamez/Oroboros/ir"
)

// JAVA'S `int` AND `long` PER VALUE, BY A MINIMUM CUT (docs/jvmint-research.md). A value whose fact lies in [−2³¹, 2³¹) may be
// held in either carrier, and the printer prints any choice correctly (arith widens first, coerce narrows, index casts); what
// the choice changes is where the conversions are. Each statement relates its integer values, and a related pair held apart pays
// one conversion at the statement's frequency (8^depth). An index, a length, an `int[]`'s element and a host's `int` prefer
// `int`; a `long[]`'s element, a host's `long` and a value outside `int` prefer `long`. The cost is a sum of pairwise Potts terms
// and unary ones, submodular, so a minimum s–t cut minimizes it exactly (Greig, Porteous and Seheult 1989; Kolmogorov and Zabih
// 2004). A statement the cut does not model keeps the range's rule for its values (pinned), so nothing unmodelled moves.

// wideByCut is the set of values whose range is `int`'s and which the cut holds in `long`.
func (p *printer) wideByCut() map[ir.V]bool {
	if PlantIntByRange {
		return nil
	}
	g := &cutGraph{node: map[ir.V]int{}}
	g.adj = make([][]int, 2) // 0 the source, `int`; 1 the sink, `long`
	cand := func(v ir.V) bool {
		if v < 0 {
			return false
		}
		r := p.pl.Res(v)
		if int(r) >= len(p.f.Types) || p.pl.Const[r] != nil || p.dbl[r] {
			return false
		}
		return p.jty(p.f.Types[r]) == p.int32
	}
	integer := func(v ir.V) bool {
		if v < 0 {
			return false
		}
		r := p.pl.Res(v)
		if int(r) >= len(p.f.Types) || p.pl.Const[r] != nil {
			return false
		}
		t := p.jty(p.f.Types[r])
		return t == p.int32 || t == p.word
	}
	id := func(v ir.V) int {
		r := p.pl.Res(v)
		if n, ok := g.node[r]; ok {
			return n
		}
		n := len(g.adj)
		g.node[r] = n
		g.adj = append(g.adj, nil)
		return n
	}
	const inf = int64(1) << 50
	// pref: v prefers `int` (toInt) or `long` at weight w
	pref := func(v ir.V, toInt bool, w int64) {
		if !cand(v) {
			return
		}
		if toInt {
			g.add(0, id(v), w, 0)
		} else {
			g.add(id(v), 1, w, 0)
		}
	}
	// rel: u and v pay w where they are held apart; a value outside `int` is `long`'s
	rel := func(u, v ir.V, w int64) {
		cu, cv := cand(u), cand(v)
		switch {
		case cu && cv:
			if p.pl.Res(u) != p.pl.Res(v) {
				g.add(id(u), id(v), w, w)
			}
		case cu && integer(v):
			pref(u, false, w)
		case cv && integer(u):
			pref(v, false, w)
		}
	}
	// pin: v keeps the range's rule, `int`
	pin := func(v ir.V) { pref(v, true, inf) }
	// elem: a table's element, read or stored, at weight w: an `int[]`'s or a narrower one's is an `int` (Java promotes a
	// `short`, a `byte` and a `char` to `int`), a `long[]`'s a `long`
	elem := func(v ir.V, ty string, w int64) {
		switch ty {
		case p.int32, "short", "byte", "char":
			pref(v, true, w)
		case p.word:
			pref(v, false, w)
		}
	}
	for _, q := range p.f.Params {
		pin(q) // the method's signature
	}
	weight := func(d int) int64 {
		if d > 6 {
			d = 6
		}
		return int64(1) << (3 * d)
	}
	// exits: the terminators' arguments of kind t, within r and its branches, not within nested statements
	var exits func(r *ir.Region, t ir.Term, out [][]ir.V) [][]ir.V
	exits = func(r *ir.Region, t ir.Term, out [][]ir.V) [][]ir.V {
		if r == nil {
			return out
		}
		if r.T == t {
			out = append(out, r.Args)
		}
		if r.T == ir.TBranch {
			out = exits(r.Then, t, out)
			out = exits(r.Else, t, out)
		}
		return out
	}
	var walk func(r *ir.Region, d int, top bool)
	walk = func(r *ir.Region, d int, top bool) {
		if r == nil {
			return
		}
		w := weight(d)
		for _, pi := range r.Pis {
			rel(pi.V, pi.Of, w)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case p.readsDouble(s):
				// THE DOUBLE WORD IS TWO `long` DIGITS (double.go): a word it reads or reads back is a `long`'s
				for _, v := range append(append([]ir.V(nil), s.Args...), s.Res...) {
					pref(v, false, w)
				}
			case s.Op.IsCmp() && len(s.Args) == 2:
				rel(s.Args[0], s.Args[1], w)
			case len(s.Res) == 1 && s.Name == "" && (s.Op == ir.OAdd || s.Op == ir.OSub || s.Op == ir.OMul || s.Op == ir.ONeg ||
				s.Op == ir.ODiv || s.Op == ir.ORem || s.Op == ir.OMod || s.Op == ir.OAnd || s.Op == ir.OOr || s.Op == ir.OXor ||
				s.Op == ir.ONot):
				for _, a := range s.Args {
					rel(a, s.Res[0], w)
				}
			case len(s.Res) == 1 && s.Name == "" && (s.Op == ir.OShl || s.Op == ir.OShr) && len(s.Args) == 2:
				rel(s.Args[0], s.Res[0], w) // the count takes either carrier
			case s.Op == ir.OIndex && len(s.Args) == 2 && len(s.Res) == 1:
				pref(s.Args[1], true, w)
				elem(s.Res[0], p.elemTy(s.Args[0]), w)
			case s.Op == ir.OSet && len(s.Args) == 3:
				pref(s.Args[1], true, w)
				elem(s.Args[2], p.elemTy(s.Args[0]), w)
			case s.Op == ir.OLen && len(s.Res) == 1:
				pref(s.Res[0], true, w)
			case s.Op == ir.OCall && hostDecl(p, s):
				// A HOST'S DECLARATION is the Java type of each argument and of the result: each prefers its own
				q := p.tg.Prims.At(s.Name)
				side := func(v ir.V, ty string) {
					switch p.jty(ty) {
					case p.int32:
						pref(v, true, w)
					case p.word:
						pref(v, false, w)
					default:
						pin(v)
					}
				}
				for i, a := range s.Args {
					side(a, q.Args[i])
				}
				if len(s.Res) == 1 {
					side(s.Res[0], q.Result)
				}
			case s.Op == ir.OIf:
				for _, sub := range s.Sub {
					for _, ys := range exits(sub, ir.TYield, nil) {
						for j, y := range ys {
							if j < len(s.Res) {
								rel(y, s.Res[j], w)
							}
						}
					}
				}
			case s.Op == ir.OLoop && len(s.Sub) == 1:
				body := s.Sub[0]
				wl := weight(d + 1)
				for j, q := range body.Params {
					if j < len(s.Args) {
						rel(s.Args[j], q, w)
					}
				}
				for _, cs := range exits(body, ir.TContinue, nil) {
					for j, c := range cs {
						if j < len(body.Params) {
							rel(c, body.Params[j], wl)
						}
					}
				}
				for _, bs := range exits(body, ir.TBreak, nil) {
					for j, b := range bs {
						if j < len(s.Res) {
							rel(b, s.Res[j], w)
						}
					}
				}
			default:
				// NOT MODELLED: its values keep the range's rule
				for _, v := range append(append([]ir.V(nil), s.Args...), s.Res...) {
					pin(v)
				}
				for _, sub := range s.Sub {
					for _, q := range sub.Params {
						pin(q)
					}
				}
			}
			for _, sub := range s.Sub {
				dd := d
				if s.Op == ir.OLoop {
					dd = d + 1
				}
				walk(sub, dd, false)
			}
		}
		if top {
			for _, ys := range exits(r, ir.TYield, nil) {
				for _, y := range ys {
					pin(y) // the method's result
				}
			}
		}
		walk(r.Then, d, top)
		walk(r.Else, d, top)
	}
	walk(p.f.Body, 0, true)
	g.maxflow(0, 1)
	// the minimal sink side, the values that reach `long` in the residual graph: a value the cut leaves free keeps `int`
	toLong := g.reaching(1)
	wide := map[ir.V]bool{}
	for v, n := range g.node {
		if toLong[n] {
			wide[v] = true
		}
	}
	return wide
}

// hostDecl says s calls a host declaration of one result or none, each argument a declared parameter.
func hostDecl(p *printer, s *ir.Stmt) bool {
	q, ok := p.tg.Prims.Get(s.Name)
	return ok && len(s.Sub) == 0 && len(s.Res) <= 1 && len(s.Args) <= len(q.Args)
}

// PlantIntByRange holds every value whose range is `int`'s in an `int`, as before the cut (TestTheJVMsIntIsChosenByACut).
var PlantIntByRange bool

// cutGraph is a flow network, its edges in pairs (an edge and its reverse), for Dinic's maximum flow.
type cutGraph struct {
	node map[ir.V]int
	adj  [][]int // each node's edges
	to   []int
	cap  []int64
}

// add is an edge u → v of capacity c and its reverse of capacity rc.
func (g *cutGraph) add(u, v int, c, rc int64) {
	g.adj[u] = append(g.adj[u], len(g.to))
	g.to, g.cap = append(g.to, v), append(g.cap, c)
	g.adj[v] = append(g.adj[v], len(g.to))
	g.to, g.cap = append(g.to, u), append(g.cap, rc)
}

func (g *cutGraph) maxflow(s, t int) {
	n := len(g.adj)
	level := make([]int, n)
	it := make([]int, n)
	bfs := func() bool {
		for i := range level {
			level[i] = -1
		}
		level[s] = 0
		q := []int{s}
		for len(q) > 0 {
			u := q[0]
			q = q[1:]
			for _, e := range g.adj[u] {
				if g.cap[e] > 0 && level[g.to[e]] < 0 {
					level[g.to[e]] = level[u] + 1
					q = append(q, g.to[e])
				}
			}
		}
		return level[t] >= 0
	}
	var dfs func(u int, f int64) int64
	dfs = func(u int, f int64) int64 {
		if u == t {
			return f
		}
		for ; it[u] < len(g.adj[u]); it[u]++ {
			e := g.adj[u][it[u]]
			v := g.to[e]
			if g.cap[e] > 0 && level[v] == level[u]+1 {
				if d := dfs(v, min(f, g.cap[e])); d > 0 {
					g.cap[e] -= d
					g.cap[e^1] += d
					return d
				}
			}
		}
		return 0
	}
	for bfs() {
		for i := range it {
			it[i] = 0
		}
		for dfs(s, int64(1)<<62) > 0 {
		}
	}
}

// reaching are the nodes from which the residual graph reaches t: the sink's side of the minimum cut, the smallest one.
func (g *cutGraph) reaching(t int) []bool {
	seen := make([]bool, len(g.adj))
	seen[t] = true
	q := []int{t}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		for _, e := range g.adj[v] {
			// e is v → x; its reverse e^1 is x → v, residual where its capacity is left
			if x := g.to[e]; g.cap[e^1] > 0 && !seen[x] {
				seen[x] = true
				q = append(q, x)
			}
		}
	}
	return seen
}
