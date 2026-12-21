package ir

import (
	"strconv"
	"strings"
)

// ONE OPERATION OF THE SAME VALUES IS ONE VALUE (congruence; the book's finding 332). A pure operation is a function, so `t[j]` read in a test and read again in the arm the test chose is one integer, and what
// the test said of the first is so of the second. The intervals gave each its own fact, from its operation alone: `src[j] < 48 -> n; src[j] > 57 -> n; else -> again(j + 1, src[j] - 48)` was refused, its last
// src[j] any byte, where `d = src[j]` bound once was proven. The prover had it, by the logic's equality; a loop's result is the intervals'.
//
// The relation is one, ≡, the least congruence containing what the guards over a point say (equality-research §1); this numbering is
// its part with no guard's equality, on the integer operations, and TestTheNumberingIsTheLeastCongruence asks it to be exactly that.
//
// So the values are numbered (Cocke and Schwartz 1970; Alpern, Wegman and Zadeck 1988): a π is its source's number, an ascription its value's, a constant its literal's, and a pure operation the number of its
// name and its arguments' numbers. A number is of a value whatever the region, since an operand is one value wherever it is in scope. Then each operation starts from the fact of the nearest name of its number in
// scope, the last π of it where a guard has narrowed it. It is a fact and no rewriting: what is computed twice is (ADR 0212), and the host's compiler shares it.
//
// A buffer is a value too: a store makes another of it, so two reads of one index with a store between are of two buffers, and with none of one. A host's call is not numbered.

// PlantEachReadItsOwn gives each operation a fact of its own (TestOneOperationOfTheSameValuesIsOneValue).
var PlantEachReadItsOwn bool

// PlantAStoreIsNoVersion gives a buffer stored into the number it had, so that a read past the store is the one before it (TestOneOperationOfTheSameValuesIsOneValue).
var PlantAStoreIsNoVersion bool

// earlier is, for each operation whose value has a name in scope where it is made, the nearest one.
func earlier(f *Func) map[V]V {
	if PlantEachReadItsOwn {
		return nil
	}
	out := map[V]V{}
	num := make([]int, f.NV())
	next := 0
	fresh := func() int { next++; return next }
	of := func(v V) int {
		if v < 0 || int(v) >= len(num) {
			return 0
		}
		if num[v] == 0 {
			num[v] = fresh()
		}
		return num[v]
	}
	known := map[string]int{} // an operation's number
	last := map[int]V{}       // a number's nearest name in scope
	type was struct {
		n  int
		v  V
		ok bool
	}
	var undo []was
	names := func(n int, v V) {
		old, ok := last[n]
		undo = append(undo, was{n, old, ok})
		last[n] = v
	}
	var key strings.Builder
	var walk func(r *Region)
	walk = func(r *Region) {
		mark := len(undo)
		for _, p := range r.Pis {
			if p.V >= 0 && int(p.V) < len(num) {
				n := of(p.Of)
				num[p.V] = n
				if _, ok := last[n]; ok { // an operation's, which another may be
					names(n, p.V)
				}
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				walk(sub)
			}
			if len(s.Res) != 1 || int(s.Res[0]) >= len(num) {
				continue
			}
			v := s.Res[0]
			switch {
			case s.Op == OConst && s.Lit != nil:
				k := "c" + s.Lit.String()
				if known[k] == 0 {
					known[k] = fresh()
				}
				num[v] = known[k]
			case s.Op == OThe && s.Name == "" && len(s.Args) == 1:
				n := of(s.Args[0])
				num[v] = n
				if _, ok := last[n]; ok {
					names(n, v)
				}
			case s.Op == OSet && PlantAStoreIsNoVersion:
				num[v] = of(s.Args[0])
			case oneValue(f, s):
				key.Reset()
				key.WriteString(strconv.Itoa(int(s.Op)))
				key.WriteByte('.')
				key.WriteString(strconv.Itoa(int(s.Mode)))
				for _, x := range s.Args {
					key.WriteByte(' ')
					key.WriteString(strconv.Itoa(of(x)))
				}
				k := key.String()
				n := known[k]
				if n == 0 {
					n = fresh()
					known[k] = n
				}
				num[v] = n
				if w, ok := last[n]; ok {
					out[v] = w
				}
				names(n, v)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
		for j := len(undo) - 1; j >= mark; j-- {
			if u := undo[j]; u.ok {
				last[u.n] = u.v
			} else {
				delete(last, u.n)
			}
		}
		undo = undo[:mark]
	}
	walk(f.Body)
	return out
}

// oneValue says s is a pure operation of its operands alone, over ℤ: an arithmetic one, or a read of a table, which is a value.
func oneValue(f *Func, s *Stmt) bool {
	if len(s.Sub) > 0 || s.Name != "" || s.Mode != MExact && s.Mode != MNone && s.Mode != MTrap {
		return false
	}
	switch s.Op {
	case OAdd, OSub, OMul, ONeg, ODiv, ORem, OMod, OAnd, OOr, OXor, ONot, OShl, OShr:
		return true
	case OIndex:
		ty := f.Types[s.Args[0]]
		return strings.HasPrefix(ty, "array ") || strings.HasPrefix(ty, "buffer ")
	case OLen:
		// A TABLE'S LENGTH is a function of the table, one of a buffer's version: unnumbered, two reads of len(t) were two values, and
		// len(t) - 1 computed twice two more, 2,525 of the corpus's subtractions (equality-research §3). PlantLengthUnnumbered.
		return len(s.Args) == 1 && !PlantLengthUnnumbered
	}
	return false
}

// PlantLengthUnnumbered leaves a table's length unnumbered, as before (TestTheNumberingIsTheLeastCongruence).
var PlantLengthUnnumbered bool
