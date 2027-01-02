package judge

import (
	"strings"

	"github.com/hamzamez/oroboros/ir"
)

// A FUNCTION THAT HANDS BACK THE TABLE IT WAS LENT HANDS BACK ONE AS LONG (ADR 0336). A store makes a new version of a table and no longer one, so where each way out of a function gives a version of one parameter, its answer is as long
// as what the call gave for it, which is read off its text. Unread, each length known of a table after such a call was owed a reason: 55 of them in one program, whose `put` is a function of its own.

// PlantBackOfAnyWay has one way out speak for all (TestATableHandedBackIsAsLong).
var PlantBackOfAnyWay bool

// backs is, for each answer of f, the parameter it is a version of on every way out, or -1.
func backs(f *ir.Func, prog map[string]*ir.Func, asked map[*ir.Func][]int) []int {
	if b, ok := asked[f]; ok {
		return b
	}
	out := make([]int, len(f.Results))
	for k := range out {
		out[k] = -1
	}
	asked[f] = out // one that calls itself says nothing of itself
	from := map[ir.V][]ir.V{}
	join := func(vs []ir.V, exits [][]ir.V) {
		for _, xs := range exits {
			for k, x := range xs {
				if k < len(vs) {
					from[vs[k]] = append(from[vs[k]], x)
				}
			}
		}
	}
	f.Walk(func(r *ir.Region) {
		for _, p := range r.Pis {
			from[p.V] = append(from[p.V], p.Of)
		}
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case ir.OSet, ir.OFreeze:
				from[s.Res[0]] = s.Args[:1]
			case ir.OIf:
				join(s.Res, leaves(s.Sub[0], ir.TYield))
				join(s.Res, leaves(s.Sub[1], ir.TYield))
			case ir.OLoop:
				join(s.Sub[0].Params, append(leaves(s.Sub[0], ir.TContinue), s.Args))
				join(s.Res, leaves(s.Sub[0], ir.TBreak))
			case ir.OCall:
				if g := prog[s.Name]; g != nil {
					for k, p := range backs(g, prog, asked) {
						if p >= 0 && p < len(s.Args) && k < len(s.Res) {
							from[s.Res[k]] = s.Args[p : p+1]
						}
					}
				}
			}
		}
	})
	exits := leaves(f.Body, ir.TYield)
	if PlantBackOfAnyWay && len(exits) > 1 {
		exits = exits[:1]
	}
	for k := range out {
		for p, v := range f.Params {
			if !strings.HasPrefix(f.Types[v], "buffer ") && !strings.HasPrefix(f.Types[v], "array ") {
				continue
			}
			all, seen := len(exits) > 0, map[ir.V]bool{}
			var versions func(x ir.V) bool
			versions = func(x ir.V) bool {
				if x == v || seen[x] {
					return true
				}
				seen[x] = true
				for _, y := range from[x] {
					if !versions(y) {
						return false
					}
				}
				return len(from[x]) > 0
			}
			for _, xs := range exits {
				all = all && k < len(xs) && versions(xs[k])
			}
			if all {
				out[k] = p
				break
			}
		}
	}
	return out
}

// leaves is what each way out of r by t gives: a loop's own are its own, and so is what an arm of an `if` yields.
func leaves(r *ir.Region, t ir.Term) (out [][]ir.V) {
	for i := range r.Stmts {
		if s := &r.Stmts[i]; t != ir.TYield && s.Op != ir.OLoop {
			for _, sub := range s.Sub {
				out = append(out, leaves(sub, t)...)
			}
		}
	}
	if r.T == ir.TBranch {
		return append(append(out, leaves(r.Then, t)...), leaves(r.Else, t)...)
	}
	if r.T == t {
		out = append(out, r.Args)
	}
	return out
}
