package eval

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// paths is a random program over one `var` r, written a statement a line, and its meaning: the lines whose store some path loses, by running every path forward. A state is the line that wrote r and whether that was read.
type paths struct {
	r    *rand.Rand
	line int
	out  []string
	n    int // the conditions and counts taken, each its own parameter, so no path is ruled out by another's test
	lost map[int]bool
}

type heldState struct {
	at   int
	read bool
}

type step func(map[heldState]bool) map[heldState]bool

func (p *paths) say(s string) { p.line++; p.out = append(p.out, s) }

func (p *paths) block(depth int) step {
	var steps []step
	for range 1 + p.r.Intn(3) {
		steps = append(steps, p.statement(depth))
	}
	return func(s map[heldState]bool) map[heldState]bool {
		for _, f := range steps {
			s = f(s)
		}
		return s
	}
}

func (p *paths) statement(depth int) step {
	union := func(a, b map[heldState]bool) map[heldState]bool {
		o := map[heldState]bool{}
		for k := range a {
			o[k] = true
		}
		for k := range b {
			o[k] = true
		}
		return o
	}
	kind := p.r.Intn(10)
	if depth == 0 {
		kind = p.r.Intn(6)
	}
	switch {
	case kind < 3:
		p.say("ignore(r)")
		return func(s map[heldState]bool) map[heldState]bool {
			o := map[heldState]bool{}
			for k := range s {
				o[heldState{k.at, true}] = true
			}
			return o
		}
	case kind < 6:
		p.say(fmt.Sprintf("r := half(%d)", p.r.Intn(9)))
		at := p.line
		return func(s map[heldState]bool) map[heldState]bool {
			for k := range s {
				if !k.read {
					p.lost[k.at] = true
				}
			}
			if len(s) == 0 {
				return s
			}
			return map[heldState]bool{{at, false}: true}
		}
	case kind < 7:
		c := p.n
		p.n++
		p.say(fmt.Sprintf("if c%d > 4 { abandon(\"no\") } else { () }", c))
		return func(s map[heldState]bool) map[heldState]bool { return s }
	case kind < 9:
		c := p.n
		p.n++
		p.say(fmt.Sprintf("if c%d > 4 {", c))
		a := p.block(depth - 1)
		p.say("()")
		p.say("} else {")
		b := p.block(depth - 1)
		p.say("()")
		p.say("}")
		return func(s map[heldState]bool) map[heldState]bool { return union(a(s), b(s)) }
	}
	c := p.n
	p.n++
	p.say(fmt.Sprintf("loop i%d = 0 { i%d >= c%d -> (); else -> {", c, c, c))
	body := p.block(depth - 1)
	p.say(fmt.Sprintf("again(i%d + 1)", c))
	p.say("} }")
	return func(s map[heldState]bool) map[heldState]bool {
		for { // rounds until no state is new
			next := union(s, body(s))
			if len(next) == len(s) {
				return s
			}
			s = next
		}
	}
}

// firstCell is the first state binder of a tree, and the stores in it, each node's line.
func firstCell(x Exp, stores map[int]int) (cell *Cell) {
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Interface, reflect.Slice:
			if v.Kind() == reflect.Interface {
				if !v.IsNil() {
					walk(v.Elem())
				}
				return
			}
			for i := range v.Len() {
				walk(v.Index(i))
			}
		case reflect.Struct:
			if v.CanInterface() {
				switch t := v.Interface().(type) {
				case Cell:
					if cell == nil {
						cell = &t
					}
				case Assign:
					stores[t.node] = core.LineIn(t.X.at())
				case core.Term:
					return
				}
			}
			for i := range v.NumField() {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(x))
	return cell
}

// THE WALK IS THE PATHS' (held-failures-2026-12-22): on random programs of stores, reads, choices, loops and crashes, the stores the evaluator's walk finds lost are those a run forward over every path finds, each and no other.
// The walk goes backward and settles a loop by its greatest answer, so the two share nothing.
func TestStoresAgreeWithTheirPaths(t *testing.T) {
	planted.Beside(t)
	seed := planted.Seed(t) % (1 << 40)
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		seed = v
	}
	const n = 400
	var src strings.Builder
	src.WriteString("use result\nfn half(n ∈ 0..9) (result.Result(Int, Int)) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }\n")
	line, loops, losing := 2, 0, 0
	want := make([]map[int]bool, n)
	texts := make([]string, n)
	for k := range n {
		p := &paths{r: rand.New(rand.NewSource(seed + int64(k))), lost: map[int]bool{}, line: line + 1}
		p.say("var r := half(0)")
		first := p.line
		body := p.block(2)
		p.say("0")
		for s := range body(map[heldState]bool{{first, false}: true}) {
			if !s.read {
				p.lost[s.at] = true
			}
		}
		var ps []string
		for i := range p.n {
			ps = append(ps, fmt.Sprintf("c%d ∈ 0..9", i))
		}
		texts[k] = fmt.Sprintf("fn f%d(%s) (Int) {\n%s\n}\n", k, strings.Join(ps, ", "), strings.Join(p.out, "\n"))
		src.WriteString(texts[k])
		line, want[k] = p.line+1, p.lost
		if strings.Contains(texts[k], "loop") {
			loops++
		}
		if len(p.lost) > 0 {
			losing++
		}
	}
	if loops < n/10 || losing < n/10 || losing > n*19/20 {
		t.Fatalf("%d of %d with a loop and %d losing a value: the programs ask too little (seed %d)", loops, n, losing, seed)
	}
	tg, err := emit.LoadTargetLayers("go", []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.ReadModule(src.String(), "x.oro", "x")
	if err != nil {
		t.Fatal(err)
	}
	tg.PrintAnew()
	r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
	if err != nil {
		t.Fatal(err)
	}
	ev := New(tg, r)
	sorted := func(m map[int]bool) []int {
		var ls []int
		for l := range m {
			ls = append(ls, l)
		}
		slices.Sort(ls)
		return ls
	}
	check := func() (wrong []string) {
		for k := range n {
			at := map[int]int{}
			cell := firstCell(ev.rd.read(r.Defs[fmt.Sprintf("x.f%d", k)]), at)
			if cell == nil {
				t.Fatalf("no `var` in f%d", k)
			}
			first, after := placeUses(cell.Body, nil, nil, nil)
			got := map[int]bool{}
			if !first {
				got[core.LineIn(cell.Init.at())] = true
			}
			for node, read := range after {
				if !read {
					got[at[node]] = true
				}
			}
			if a, b := sorted(got), sorted(want[k]); !slices.Equal(a, b) {
				wrong = append(wrong, fmt.Sprintf("seed %d: the walk loses %v, and the paths %v, `var` at line %d\n%s", seed+int64(k), a, b, core.LineIn(cell.Init.at()), texts[k]))
			}
		}
		return wrong
	}
	wrong := check()
	for _, w := range wrong[:min(3, len(wrong))] {
		t.Error(w)
	}
	t.Logf("%d programs from seed %d: %d with a loop, %d lose a value, %d wrong", n, seed, loops, losing, len(wrong))
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"PlantRoundUnasked": &PlantRoundUnasked, "PlantStoreKeeps": &PlantStoreKeeps, "PlantEveryPathOneArm": &PlantEveryPathOneArm} {
		*p = true
		wrong := check()
		*p = false
		if len(wrong) == 0 {
			t.Errorf("with %s every program agrees, so the test cannot see it (seed %d)", name, seed)
		}
	}
}
