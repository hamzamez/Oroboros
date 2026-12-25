package ir_test

import (
	"fmt"
	"maps"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/judge"
	"github.com/hamzamez/oroboros/planted"
)

// finalText is the program at path, compiled for a target and read again from its text, with the target.
func finalText(path, target string) (*ir.Program, *emit.Target, error) {
	layers, err := emit.SearchPath(path, "../targets")
	if err != nil {
		return nil, nil, err
	}
	libs := []string{filepath.Dir(path), "../lib"}
	tg, err := emit.LoadTargetOf(path, target, layers, libs)
	if err != nil {
		return nil, nil, err
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	forms, err := core.ReadCompiled(string(src), path, nil)
	if err != nil {
		return nil, nil, err
	}
	r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
	if err != nil {
		return nil, nil, err
	}
	us, err := eval.Compile(tg, r, "t", false, func(string) {})
	if err != nil {
		return nil, nil, err
	}
	p := &ir.Program{Target: target, Stage: ir.StageP}
	for _, u := range us {
		if u.Func != nil {
			p.Funcs = append(p.Funcs, u.Func)
		}
	}
	p, err = ir.Read(ir.Print(p))
	return p, tg, err
}

// A RANGE THAT A RUN LEAVES IS NOT BELIEVED (ir/judge). A function the judge owes no reason for is true of every run: each range follows from others, and what is first is the target's. So where one is made to leave out a number that a run had, the judge must owe a reason or deny it, if not there then where it is used. Here functions are run on random
// arguments, one value's range or one table's length is made false by a number it had, and the judge is asked again. ORO_JUDGED is how many times of each function.
func TestAFalseRangeIsNotBelieved(t *testing.T) {
	t.Parallel()
	n := 12
	if v, _ := strconv.Atoi(os.Getenv("ORO_JUDGED")); v > 0 {
		n = v
	}
	draw := rand.New(rand.NewSource(planted.Seed(t)))
	var files []string
	for _, g := range []string{"../examples/logic/*.oro", "../examples/table/*.oro", "../examples/int/*.oro", "../gauntlet/differential/cases/*.oro"} {
		fs, _ := filepath.Glob(g)
		files = append(files, fs...)
	}
	if os.Getenv("ORO_JUDGED") == "" {
		draw.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	}
	asked, funcs, kinds := 0, 0, map[string]int{}
	for _, file := range files {
		if funcs >= 8 && os.Getenv("ORO_JUDGED") == "" { // a sample, and of a size that says something
			break
		}
		target := []string{"go", "browser", "windows"}[draw.Intn(3)]
		p, tg, err := finalText(file, target)
		if err != nil {
			continue
		}
		host := judge.HostOf(tg)
		owes := func() map[string]string {
			out := map[string]string{}
			r := judge.Read(p, host)
			for _, o := range append(r.Owed, r.Wrong...) {
				out[o.Func] = o.String()
			}
			return out
		}
		owed := owes()
		for _, f := range p.Funcs {
			if owed[f.Name] != "" {
				continue
			}
			ints, longs := ir.SeenOf(f, draw, 30)
			given := map[ir.V]bool{} // what a function is given is asked at its calls
			for _, v := range f.Params {
				given[v] = true
			}
			made := map[ir.V]string{}
			f.Walk(func(r *ir.Region) {
				for _, v := range r.Params {
					made[v] = "a loop's variable"
				}
				for _, p := range r.Pis {
					made[p.V] = "a name under its test"
				}
				for i := range r.Stmts {
					for _, v := range r.Stmts[i].Res {
						made[v] = r.Stmts[i].Op.String()
					}
				}
			})
			type false_ struct {
				v    ir.V
				lo   *big.Int
				hi   *big.Int
				long bool
			}
			could := map[string][]false_{} // by what makes the value, one kind as likely as another
			without := func(v ir.V, lo, hi *big.Int, seen [2]*big.Int, long bool) {
				if given[v] || seen[0].Cmp(lo) < 0 || seen[1].Cmp(hi) > 0 {
					return // the interpreter's is not the host's here
				}
				one, what := big.NewInt(1), made[v]
				if long {
					what += ", how long"
				}
				for _, x := range seen {
					switch {
					case lo.Cmp(x) < 0:
						could[what] = append(could[what], false_{v, lo, new(big.Int).Sub(x, one), long})
					case x.Cmp(hi) < 0:
						could[what] = append(could[what], false_{v, new(big.Int).Add(x, one), hi, long})
					default:
						could[what] = append(could[what], false_{v, new(big.Int).Add(x, one), new(big.Int).Add(x, one), long})
					}
				}
			}
			for v := range f.Types {
				if seen, ok := ints[ir.V(v)]; ok && strings.HasPrefix(f.Types[v], "int ") {
					if lo, hi, ok := core.IntRangeBig(f.Types[v]); ok {
						without(ir.V(v), lo, hi, seen, false)
					}
				}
				if seen, ok := longs[ir.V(v)]; ok {
					if l, ok := f.Long[ir.V(v)]; ok {
						without(ir.V(v), big.NewInt(l[0]), big.NewInt(l[1]), seen, true)
					}
				}
			}
			if len(could) == 0 {
				continue
			}
			funcs++
			for k := 0; k < n; k++ {
				whats := slices.Sorted(maps.Keys(could))
				what := whats[draw.Intn(len(whats))]
				c := could[what][draw.Intn(len(could[what]))]
				asked++
				if c.long {
					was := f.Long[c.v]
					f.Long[c.v] = [2]int64{c.lo.Int64(), c.hi.Int64()}
					if len(owes()) <= len(owed) {
						t.Errorf("%s on %s, %s: %%%d, %s, is said to be %s to %s long, and a run had another\n%s", file, target, f.Name, c.v, what, c.lo, c.hi, ir.Print(p))
					}
					f.Long[c.v] = was
				} else {
					was := f.Types[c.v]
					f.Types[c.v] = fmt.Sprintf("int %s %s", c.lo, c.hi)
					if len(owes()) <= len(owed) {
						t.Errorf("%s on %s, %s: %%%d, %s, was said %s and is said %s..%s, and a run had another\n%s", file, target, f.Name, c.v, what, was, c.lo, c.hi, ir.Print(p))
					}
					f.Types[c.v] = was
				}
				kinds[what]++
			}
		}
	}
	t.Logf("%d false ranges in %d functions, of %v", asked, funcs, kinds)
	if asked < 50 {
		t.Errorf("%d false ranges were asked: the test sees nothing", asked)
	}
}
