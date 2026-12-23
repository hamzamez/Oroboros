package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// leastCongruence is ≡'s part with no guard's equality, computed the plain way, as the specification of the numbering (equality-research
// §1, §4): each pure operation's value is one with an earlier one in scope where their operations and their operands' classes are one,
// a π is its source, a constant its literal, and anything else (a store's buffer, a host's call, a parameter) a value of its own. Every
// pure operation is a node, the comparisons and lengths among them, so that an operand's class is the closure's whatever made it. It
// gives, for each value that is one with an earlier, the earliest of its class; a π is one with its source.
func leastCongruence(f *Func) map[V]V {
	parent := map[V]V{}
	find := func(v V) V {
		for {
			w, ok := parent[v]
			if !ok {
				return v
			}
			v = w
		}
	}
	pure := func(s *Stmt) bool {
		return len(s.Sub) == 0 && len(s.Res) == 1 && s.Name == "" &&
			(s.Op.IsArith() || s.Op.IsBit() || s.Op.IsCmp() || s.Op == OIndex || s.Op == OConst || s.Op == OLen || s.Op == ONeg || s.Op == ONot)
	}
	key := func(s *Stmt) string {
		var k strings.Builder
		k.WriteString(s.Op.String() + " " + strconv.Itoa(int(s.Mode)))
		if s.Op == OConst && s.Lit != nil {
			k.WriteString(" =" + s.Lit.String())
		}
		for _, a := range s.Args {
			k.WriteString(" " + strconv.Itoa(int(find(a))))
		}
		return k.String()
	}
	out := map[V]V{}
	var scope []map[string]V
	var walk func(r *Region)
	walk = func(r *Region) {
		scope = append(scope, map[string]V{})
		var added []V
		for _, p := range r.Pis {
			if p.V >= 0 && p.Of >= 0 {
				parent[p.V] = find(p.Of)
				added = append(added, p.V)
				out[p.V] = find(p.Of)
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				walk(sub)
			}
			if !pure(s) {
				continue
			}
			k := key(s)
			hit := V(-1)
			for j := len(scope) - 1; j >= 0 && hit < 0; j-- {
				if w, ok := scope[j][k]; ok {
					hit = w
				}
			}
			if hit >= 0 {
				parent[s.Res[0]] = hit
				added = append(added, s.Res[0])
				out[s.Res[0]] = hit
			} else {
				scope[len(scope)-1][k] = s.Res[0]
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
		for _, v := range added {
			delete(parent, v)
		}
		scope = scope[:len(scope)-1]
	}
	walk(f.Body)
	return out
}

// THE NUMBERING IS THE LEAST CONGRUENCE, its part with no guard's equality on the integer operations (equality-research §4): every value
// the numbering takes for an earlier one the closure does (sound), and every integer operation the closure takes for an earlier one the
// numbering does (complete), on programs of limbs, whose functions read a table's length again and again, and of buffers stored between
// reads. With a store taken for no version the numbering is unsound; with a length unnumbered it misses `len(t) - 1` read twice.
func TestTheNumberingIsTheLeastCongruence(t *testing.T) {
	planted.Beside(t)
	sources := []struct{ src, target string }{
		{"examples/big/fact.oro", "windows"},
		{"examples/big/partitions.oro", "windows"},
		{"examples/table/sieve.oro", "go"},
		{"examples/table/sudoku.oro", "go"},
	}
	// a buffer read at one index, stored there, and read again: two versions, two reads
	stored := filepath.Join(t.TempDir(), "stored.oro")
	if err := os.WriteFile(stored, []byte("export fn f(n ∈ 0..100, m ∈ 0..255, k ∈ 0..255) (0..255) { var b := array { m : _ ∈ 0..9 }; "+
		"loop i = 0, r = 0 { i >= n -> r; b[3] < 10 -> { b[3] := k; again(i + 1, b[3]) }; else -> r } }"), 0o644); err != nil {
		t.Fatal(err)
	}
	type count struct{ merges, unsound, missed int }
	compare := func() (c count, said []string) {
		for _, x := range append(sources, struct{ src, target string }{stored, "go"}) {
			var p *Program
			if filepath.IsAbs(x.src) {
				c, err := compiledAt(t, x.target, x.src)
				if err != nil || c.P == nil {
					t.Fatalf("%s: %v", x.src, err)
				}
				p = c.P
			} else {
				_, p = compileFinal(t, x.src, x.target)
			}
			for _, f := range p.Funcs {
				num, ref := earlier(f), leastCongruence(f)
				defs := map[V]*Stmt{}
				f.Walk(func(r *Region) {
					for i := range r.Stmts {
						for _, v := range r.Stmts[i].Res {
							defs[v] = &r.Stmts[i]
						}
					}
				})
				// one name is one class: the closure's earliest member, and the numbering's chain to its first
				class := func(m map[V]V, v V) V {
					for {
						w, ok := m[v]
						if !ok {
							return v
						}
						v = w
					}
				}
				for v, w := range num {
					c.merges++
					if class(ref, v) != class(ref, w) {
						c.unsound++
						said = append(said, fmt.Sprintf("%s %s: %%%d taken for %%%d, which the closure does not", x.src, f.Name, v, w))
					}
				}
				for v := range ref {
					if s := defs[v]; s != nil && oneValue(f, s) {
						if _, ok := num[v]; !ok {
							c.missed++
							if len(said) < 6 {
								said = append(said, fmt.Sprintf("%s %s: %%%d (%s) is one with %%%d, and the numbering does not say so", x.src, f.Name, v, s.Op, ref[v]))
							}
						}
					}
				}
			}
		}
		return
	}
	c, said := compare()
	if c.merges == 0 || c.unsound > 0 || c.missed > 0 {
		t.Fatalf("%d merges, %d unsound, %d missed:\n%s\n", c.merges, c.unsound, c.missed, strings.Join(said, "\n"))
	}
	if !planted.Due(t) {
		return
	}
	PlantLengthUnnumbered = true
	if m, _ := compare(); m.missed == 0 {
		t.Errorf("with a length unnumbered, the numbering misses nothing: the test cannot see an incomplete numbering")
	}
	PlantLengthUnnumbered = false
	PlantAStoreIsNoVersion = true
	if m, _ := compare(); m.unsound == 0 {
		t.Errorf("with a store taken for no version, the numbering is still sound: the test cannot see an unsound one")
	}
	PlantAStoreIsNoVersion = false
}
