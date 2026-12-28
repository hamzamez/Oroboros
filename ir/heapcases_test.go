package ir

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/internal/randloop"
)

// ownedRuns compiles src for windows and runs each function it makes over a heap at each of the points: the faults, what is leaked, and how many runs came to their end.
type ownedRuns struct {
	faults []string
	leaks  []string
	runs   int
	seen   int
	cells  int
	most   int // the most cells one run had at once
	ended  map[string]int
	wrong  []string
}

func ownedOf(t *testing.T, path string, points [][]cval, want func(k int) string) (o ownedRuns, _ error) {
	t.Helper()
	o.ended = map[string]int{}
	// EVERY FUNCTION AS IT IS PRINTED FROM, kept as the hook sees it: the entries are run once the compile is done, and a call of any other runs that one's body
	funcs := map[string]*Func{}
	var entries []*Func
	var at *emit.Target
	var mu sync.Mutex
	was := OwnedHook
	OwnedHook = func(tg *emit.Target, f *Func) {
		mu.Lock()
		defer mu.Unlock()
		at = tg
		g := f.Clone()
		funcs[f.Name] = g
		if strings.HasPrefix(f.Name, "t-") { // the program's entries
			entries = append(entries, g)
		}
	}
	defer func() { OwnedHook = was }()
	if err := CompileWhole(path, "windows"); err != nil {
		return o, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	for _, f := range entries {
		o.seen++
		for k, args := range points {
			if len(args) != len(f.Params) {
				o.ended["parameters"]++
				break
			}
			r := runOwnedIn(at, f, args, funcs)
			o.cells += r.cells
			o.most = max(o.most, r.most)
			switch {
			case r.fault != nil:
				o.faults = append(o.faults, fmt.Sprintf("%s at %s: %v", f.Name, argsText(args), r.fault))
			case r.ended != nil:
				o.ended[fmt.Sprintf("%s: %.90v", f.Name, r.ended)]++
			default:
				o.runs++
				if r.leaked > 0 {
					o.leaks = append(o.leaks, fmt.Sprintf("%s at %s: %d of %d cells, the first %s", f.Name, argsText(args), r.leaked, r.cells, r.what))
				}
				if want != nil && len(r.out) == 1 && r.out[0].i != nil && r.out[0].i.String() != want(k) {
					o.wrong = append(o.wrong, fmt.Sprintf("%s at %s: %s, want %s", f.Name, argsText(args), r.out[0].i, want(k)))
				}
			}
		}
	}
	return o, nil
}

func program(t *testing.T, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func ints(ns ...int64) []cval {
	var out []cval
	for _, n := range ns {
		out = append(out, cval{i: big.NewInt(n)})
	}
	return out
}

// RANDOM LOOPS OVER INTEGERS OF ANY SIZE, RUN WITH STORAGE: no cell is read once it is given back, none is given back twice, and none is lost. The integers are read at the end by a word of them. ORO_OWNED is how many programs, from ORO_SEED.
func TestTheStorageOfALoopsIntegers(t *testing.T) {
	fresh, n := planted.Seed(t)%(1<<40), planted.Sample(12) // more with ORO_OWNED: a search the check need not pay for whole each run
	if v, _ := strconv.Atoi(os.Getenv("ORO_OWNED")); v > 0 {
		n = v
	}
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		fresh = v
	}
	at := [][2]int64{{0, 3}, {1, 1}, {2, 9}, {5, 2}, {12, 4}}
	var points [][]cval
	for _, p := range at {
		points = append(points, ints(p[0], p[1]))
	}
	runs, leaks := 0, 0
	for k := 0; k < n; k++ {
		def, val := randloop.Loop(fresh+int64(k), "g")
		src := def + "export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }\n"
		o, err := ownedOf(t, program(t, src), points, func(k int) string {
			return new(big.Int).Mod(val(at[k][0], at[k][1]), big.NewInt(1000000)).String()
		})
		if err != nil {
			t.Errorf("seed %d: %v", fresh+int64(k), err)
			continue
		}
		for _, x := range append(o.faults, o.wrong...) {
			t.Errorf("seed %d: %s\n%s", fresh+int64(k), x, src)
		}
		if len(o.leaks) > 0 {
			if leaks++; leaks <= 5 {
				t.Errorf("seed %d: %s\n%s", fresh+int64(k), strings.Join(o.leaks, "; "), src)
			}
		}
		if o.runs == 0 {
			t.Logf("seed %d: no run: %v", fresh+int64(k), o.ended)
		}
		runs += o.runs
	}
	t.Logf("%d programs from seed %d, %d runs, %d programs leak", n, fresh, runs, leaks)
	if runs < n {
		t.Errorf("%d runs of %d programs: the test sees nothing", runs, n)
	}
}

// The run with storage finds the two faults of ADR 0240, each planted: a value given twice by one jump is freed twice, and one given while something still has it is never freed.
func TestTheRunWithStorageFindsTheFaultsOfOwnership(t *testing.T) {
	const twice = `fn g(n ∈ 0..12, k ∈ 1..9) (Int) {
    loop i = 0, a = k * 10^30, b = 7 * 10^30 { i >= n -> a + b; else -> { x = a * a % 10^300 + 1; again(i + 1, x, x) } }
}
export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }
`
	const kept = `fn g(n ∈ 0..12, k ∈ 1..9) (Int) {
    b = k * 10^30
    y = loop i = 0, z = b { i >= n -> z; else -> again(i + 1, z * z % 10^300 + 1) }
    b + y
}
export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }
`
	points := [][]cval{ints(3, 2), ints(0, 1)}
	for _, c := range []struct {
		what, src string
		plants    []*bool
		fault     bool
	}{
		// the release pass's count and the copy that would have hidden it, and W11, which would have refused it, so that what finds it is the run
		{"given twice by one jump", twice, []*bool{&PlantMovesByPlace, &PlantGivenUncopied, &PlantReleasesUnchecked}, true},
		{"given while still had", kept, []*bool{&PlantGivenUncopied}, false},
	} {
		o, err := ownedOf(t, program(t, c.src), points, nil)
		if err != nil || len(o.faults)+len(o.leaks) > 0 || o.runs == 0 {
			t.Errorf("%s: %v, %v %v, %d runs %v", c.what, err, o.faults, o.leaks, o.runs, o.ended)
		}
		if !planted.Due(t) {
			continue
		}
		for _, p := range c.plants {
			*p = true
		}
		o, err = ownedOf(t, program(t, c.src), points, nil)
		for _, p := range c.plants {
			*p = false
		}
		switch {
		case err != nil:
			t.Errorf("%s, the fault planted: %v", c.what, err)
		case c.fault && len(o.faults) == 0:
			t.Errorf("%s, the fault planted: no storage used once given back: %v %v, %d functions, %d runs", c.what, o.leaks, o.ended, o.seen, o.runs)
		case !c.fault && len(o.leaks) == 0:
			t.Errorf("%s, the fault planted: nothing leaks: %v %v", c.what, o.faults, o.ended)
		}
	}
}

// THE CORPUS, RUN WITH STORAGE on windows: each entry of its programs of integers, tables and texts on random arguments in its sets. No storage is used once given back or given back twice; what leaks is counted, and named. ORO_OWNED_ALL runs every program.
func TestTheCorpusRunWithStorage(t *testing.T) {
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var files []string
	for _, g := range []string{"../examples/big/*.oro", "../examples/logic/*.oro", "../examples/table/*.oro", "../examples/int/*.oro", "../gauntlet/differential/cases/*.oro",
		"../examples/map/*.oro", "../examples/num/*.oro", "../examples/hash/*.oro", "../examples/json/*.oro", "../examples/io/*.oro", "../examples/os/*.oro",
		"../examples/case/*.oro", "../examples/u128/*.oro", "../lib/*.oro", "../lib/num/*.oro"} {
		fs, _ := filepath.Glob(g)
		files = append(files, fs...)
	}
	if os.Getenv("ORO_OWNED_ALL") == "" {
		r.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
		files = files[:min(12, len(files))]
	}
	runs, seen, leaked := 0, 0, 0
	ended, named := map[string]int{}, map[string]string{}
	for _, file := range files {
		var o ownedRuns
		funcs := map[string]*Func{}
		var entries []*Func
		var at *emit.Target
		var mu sync.Mutex
		was := OwnedHook
		OwnedHook = func(tg *emit.Target, f *Func) {
			mu.Lock()
			defer mu.Unlock()
			at = tg
			g := f.Clone()
			funcs[f.Name] = g
			if strings.HasPrefix(f.Name, "t-") {
				entries = append(entries, g)
			}
		}
		err := CompileWhole(file, "windows")
		OwnedHook = was
		if err != nil {
			continue
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
		for _, f := range entries {
			o.seen++
			for k := 0; k < 8; k++ {
				args, ok := randomArgs(r, f)
				if !ok {
					break
				}
				res := runOwnedIn(at, f, args, funcs)
				switch {
				case res.fault != nil:
					o.faults = append(o.faults, fmt.Sprintf("%s at %s: %v", f.Name, argsText(args), res.fault))
				case res.ended == nil:
					o.runs++
					if res.leaked > 0 {
						o.leaks = append(o.leaks, fmt.Sprintf("%s at %s: %d of %d cells, the first %s", f.Name, argsText(args), res.leaked, res.cells, res.what))
					}
				default:
					ended[fmt.Sprintf("%.70v", res.ended)]++
					if !strings.Contains(fmt.Sprint(res.ended), "step budget") && len(named) < 12 {
						named[filepath.Base(file)+" "+f.Name+" "+argsText(args)] = fmt.Sprintf("%.160v", res.ended)
					}
				}
			}
		}
		for _, x := range o.faults {
			t.Errorf("%s: %s", filepath.Base(file), x)
		}
		if len(o.leaks) > 0 {
			leaked++
			t.Logf("%s leaks: %s", filepath.Base(file), o.leaks[0])
		}
		runs, seen = runs+o.runs, seen+o.seen
	}
	t.Logf("%d programs, %d entries, %d runs to their end, %d programs leak; the runs that ended before it: %v\n%v", len(files), seen, runs, leaked, ended, named)
}

// A TEXT USED AFTER A LOOP TOOK IT (ownership-research §1, the third fault of its kind): it had two owners, so neither was given it, and nothing that ever came to the loop's variable was freed. It is copied, as a numeral is (contract.go).
func TestATextUsedAfterALoopTookIt(t *testing.T) {
	const src = `export fn f(n ∈ 0..9) (Bool) {
    s = decimal(n * 1000)
    y = loop i = 0, z = s { i >= 3 -> z; else -> again(i + 1, decimal(i) ++ z) }
    s ++ "-" == y
}
`
	run := func(src string) ownedRuns {
		o, err := ownedOf(t, program(t, src), [][]cval{ints(3), ints(0)}, nil)
		if err != nil || len(o.faults) > 0 || o.runs == 0 {
			t.Fatalf("%v, %v, %d runs, %v", err, o.faults, o.runs, o.ended)
		}
		return o
	}
	if o := run(src); len(o.leaks) > 0 {
		t.Errorf("a text has a share where it is given and kept, and leaks: %v", o.leaks)
	}
	if o := run(strings.Replace(src, "decimal(i) ++ z", "z ++ decimal(i)", 1)); len(o.leaks) > 0 { // one that grows begins with a copy, and s stays its owner's
		t.Errorf("a text that grows leaks: %v", o.leaks)
	}
	PlantNoShare = true
	o := run(src)
	PlantNoShare = false
	if len(o.leaks) == 0 {
		t.Error("with no share, nothing leaks")
	}
}

// THE LIBRARY RUNS ITS OWN STEPS, AND ITS ANSWER IS ITS CALLER'S (ownheap-2026-12-15). A remainder of a numeral 0 three entries long is its dividend's copy, three long, which its table frees: the model's layout,
// one entry, said it leaked. And K(ℕ*)'s modulus of a negative dividend answers a copy made on one path and drops it on the other, where the release pass read the answer as an escape and freed it on
// neither.
func TestAnAnswerIsMovedToTheCaller(t *testing.T) {
	const src = `fn g(n ∈ 0..12, k ∈ 1..9) (Int) {
    var p := array { 0 : _ ∈ 0..12 }
    last = loop i = 0, b1 = k * 10^30 {
        i >= n -> k
        else -> {
            p[i] := b1
            again(i + 1, i % 10^300)
        }
    }
    last + p[3] - 7 * p[7]
}
export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }
`
	points := [][]cval{ints(2, 9), ints(12, 4)}
	run := func(p *bool) ownedRuns {
		if p != nil {
			*p = true
			defer func() { *p = false }()
		}
		o, err := ownedOf(t, program(t, src), points, nil)
		if err != nil || len(o.faults) > 0 || o.runs != len(points) {
			t.Fatalf("%v, %v, %d runs %v", err, o.faults, o.runs, o.ended)
		}
		return o
	}
	if o := run(nil); len(o.leaks) > 0 {
		t.Errorf("leaks: %v", o.leaks)
	}
	if !planted.Due(t) {
		return
	}
	if o := run(&PlantAnswerEscapes); len(o.leaks) == 0 {
		t.Error("with the answer an escape, the negative modulus leaks nothing: the test sees nothing")
	}
	if o := run(&PlantLibraryModelled); len(o.leaks) == 0 {
		t.Error("with the library's steps the model's, the remainder's zero leaks nothing: the test sees nothing")
	}
}

// A ZERO THE LIBRARY MAKES IS TWO ENTRIES LONG (targets/llvm/nat.oro, nroom; ownheap-2026-12-15): a remainder of the zero constant is its copy, which was one entry long, and a table holding it kept it at its death, release-numeral
// taking one entry for the constant. Found by the random loops, seed 908388619332.
func TestAZeroMadeIsFreed(t *testing.T) {
	def, _ := randloop.Loop(908388619332, "g")
	src := def + "export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }\n"
	o, err := ownedOf(t, program(t, src), [][]cval{ints(5, 2), ints(12, 4)}, nil)
	if err != nil || len(o.faults) > 0 || o.runs != 2 {
		t.Fatalf("%v, %v, %d runs %v", err, o.faults, o.runs, o.ended)
	}
	if len(o.leaks) > 0 {
		t.Errorf("leaks: %v", o.leaks)
	}
}

// A TEXT K(ℕ*) RENDERS IS FREED (ownrule-2026-12-15): a call's text was nobody's, a callee being free to answer a literal, so every number of any size a program rendered was kept; and render1's
// quotients were nobody's, its loop begun at its operand. Now a callee that makes its text on every path says so (Prim.Made), and render1 begins at a copy.
func TestARenderedTextIsFreed(t *testing.T) {
	const src = "export fn f(k ∈ 1..9) (Int) { s = decimal(k * 10^40 + 7); len(utf8_encode(s)) }"
	run := func(p *bool) ownedRuns {
		if p != nil {
			*p = true
			defer func() { *p = false }()
		}
		o, err := ownedOf(t, program(t, src), [][]cval{ints(3), ints(9)}, nil)
		if err != nil || len(o.faults) > 0 || o.runs != 2 {
			t.Fatalf("%v, %v, %d runs %v", err, o.faults, o.runs, o.ended)
		}
		return o
	}
	if o := run(nil); len(o.leaks) > 0 {
		t.Errorf("leaks: %v", o.leaks)
	}
	if planted.Due(t) {
		if o := run(&PlantAnsweredTextsUnowned); len(o.leaks) == 0 {
			t.Error("with an answered text nobody's, nothing leaks: the test sees nothing")
		}
	}
}
