package core

import (
	"strings"
)

// A TAG IS AN ELEMENT OF ITS VARIANT'S SET (ADR 0196). A declared variant S =
// 'c₀ ∪ 'c₁(T) ∪ … has the finite set T_S = {c₀, c₁, …} of its tags, and a value
// of S is a pair of a tag in T_S and the payload it selects. The integer i that
// represents cᵢ (ADR 0042) is its place in S and says nothing of S: read as an
// integer, 'x(5) of S is Option's some(5) or none by its place alone. So a tag's
// literal keeps T_S beside the integer, as an annotation that no rule of the
// reducer reads and every rule carries, and T_S meets another T_R only where an
// eliminator tests it, `(= t c)`: every case has such a test, a set of one
// constructor's last arm too (ofItsSet, ADR 0331). There
//
//   - of two literals, `=` is Δ on one set (ADR 0186), and two sets' is refused;
//   - of a tag known only at run time, the test is left in the residual, and its
//     set is found there by unification: the sets are constants, every flow of a
//     first-order residual (a binding, a conditional, a loop's variable, a
//     table's element) an equation, and the program is well sorted iff the
//     equations have a solution (Robinson 1965, with no function symbols).

// TagSet is T_S: S's qualified name, and its constructors in order.
type TagSet struct {
	Key   string
	Names []string
}

func (s *TagSet) String() string {
	names := make([]string, len(s.Names))
	for i, n := range s.Names {
		names[i] = tagJ(n)
	}
	return ShowSet(s.Key) + " (" + strings.Join(names, ", ") + ")"
}

// tag is the literal of S's constructor i.
func (s *TagSet) tag(i int) *Term { return &Term{Kind: KInt, Int: int64(i), Tag: s} }

// TagSet is T_S of a declaration of qualified name key.
func (s *Sum) TagSet(key string) *TagSet {
	if i := strings.IndexByte(key, '('); i >= 0 {
		key = key[:i] // an instance's tags are its declaration's
	}
	out := &TagSet{Key: key}
	for _, v := range s.Variants {
		out.Names = append(out.Names, v.Name)
	}
	return out
}
