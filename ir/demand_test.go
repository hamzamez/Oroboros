package ir

import (
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// NO READER CAN TELL (demand.go's theorem). Random programs, each as it is decided, run over ℤ three ways: as it is; with a random multiple of 2^d(x) added to every value x no one asks the whole of, as it is
// made; and as HoldResidues writes it. The answers are one. Three faults show the test sees: one bit fewer than is asked, a right shift that asks no more than its result, and a value cut before it is
// shifted down.
func TestNoReaderCanTell(t *testing.T) {
	programs := planted.Sample(100)
	seed := planted.Seed(t) % (1 << 40)
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if v, err := strconv.Atoi(os.Getenv("ORO_ASKED")); err == nil { // a long run: ORO_ASKED=2000
		programs = v
	}
	dir := t.TempDir()
	defer func() { demandSeen = nil }()
	type tally struct{ programs, held, moved, runs, noisy, written int }
	ask := func(seed int64, srcs []string, fewer int) (n tally, first string) {
		r := rand.New(rand.NewSource(seed))
		for _, src := range srcs {
			path := filepath.Join(dir, "p.oro")
			if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			seen := false
			demandSeen = func(f *Func, d *demand, after *Func) {
				if seen {
					return
				}
				seen = true
				n.programs++
				for v := range d.need {
					if d.residue(V(v)) {
						n.held++
					}
				}
				for j := 0; j < 5; j++ {
					a := r.Int63n(1 << 62)
					switch {
					case strings.Contains(src, "-2^62.."):
						a = 2*a - 1<<62
					case strings.Contains(src, "0..1000"):
						a %= 1001
					}
					args := ints(a, r.Int63n(1<<62), r.Int63n(7))
					run := func(f *Func, held func(v V, x cval) cval) (out string) {
						defer func() {
							if x := recover(); x != nil {
								out = fmt.Sprint("stopped: ", x)
							}
						}()
						in := &interp{f: f, env: make([]cval, f.NV()), quiet: true, budget: 200000, held: held, tg: d.tg}
						in.after = func(s *Stmt, env []cval) { // what is said of a value is true of it
							if s.Op != OThe || held != nil {
								return
							}
							if lo, hi, ok := core.IntRangeBig(s.Type); ok {
								if x := env[s.Args[0]].i; x != nil && (x.Cmp(lo) < 0 || x.Cmp(hi) > 0) {
									panic(fmt.Sprintf("%v is said to be in %v..%v", x, lo, hi))
								}
							}
						}
						for q, p := range f.Params {
							in.bind(p, args[q])
						}
						for _, v := range in.region(f.Body).args {
							out += fmt.Sprint(v.i, " ")
						}
						return out
					}
					noise := func(v V, x cval) cval {
						if x.i == nil || x.tab || !d.integer(v) {
							return x
						}
						if c, ok := d.point(v); ok {
							return cval{i: c} // known, so written and not computed
						}
						k, fa := d.need[v], d.fs[v].v
						if k > 128 {
							return x
						}
						if k >= d.width(v) { // the whole of it, read by its fact
							m := new(big.Int).Lsh(big.NewInt(1), uint(k))
							y := new(big.Int).Sub(x.i, fa.lo.big())
							return cval{i: y.Mod(y, m).Add(y, fa.lo.big())}
						}
						n.moved++
						y := big.NewInt(r.Int63n(1 << 40))
						if x.i.Sign() < 0 { // a natural's stays one: `/ 2ᶜ` of a residue is a shift's floor, where the quotient of a negative number is not
							y.Neg(y)
						}
						return cval{i: y.Add(y.Lsh(y, uint(max(0, k-fewer))), x.i)}
					}
					n.runs++
					want := run(f, nil)
					if got := run(f, noise); got != want {
						if n.noisy++; first == "" {
							first = fmt.Sprintf("by %v %v %v, with noise above what is asked %s, want %s\n%s%s", args[0].i, args[1].i, args[2].i, got, want, src, Print(&Program{Target: d.tg.Name, Stage: StageA, Funcs: []*Func{f}}))
						}
					}
					if got := run(after, nil); got != want {
						if n.written++; first == "" {
							first = fmt.Sprintf("by %v %v %v, as it is held %s, want %s\n%s%s", args[0].i, args[1].i, args[2].i, got, want, src, Print(&Program{Target: d.tg.Name, Stage: StageA, Funcs: []*Func{after}}))
						}
					}
				}
			}
			_ = CompileWhole(path, "go")
			demandSeen = nil
		}
		return n, first
	}
	r := rand.New(rand.NewSource(seed))
	var srcs []string
	for p := 0; p < programs; p++ {
		set, body := planted.Asked(r, "62")
		srcs = append(srcs, "export fn f(a ∈ "+set+", b ∈ 0..2^62, m ∈ 0..6) (0..2^41) { "+body+" }\n")
	}
	n, first := ask(seed, srcs, 0)
	t.Logf("seed %d: %d programs of %d held a residue, %d values; %d runs, %d values moved", seed, n.programs, programs, n.held, n.runs, n.moved)
	if n.noisy > 0 || n.written > 0 {
		t.Errorf("seed %d: a reader can tell in %d runs of %d, and of the function as it is held in %d\n%s", seed, n.noisy, n.runs, n.written, first)
	}
	if n.held == 0 || n.moved == 0 {
		t.Error("nothing was held as a residue: the test sees nothing")
	}
	if !planted.Due(t) {
		return
	}
	of := func(body string) []string {
		return []string{"export fn f(a ∈ 0..2^62, b ∈ 0..2^62, m ∈ 0..6) (0..2^41) { " + body + " }\n"}
	}
	shift := of("((a * a * b) >> 40) mod 2^16")
	past := of("x = loop s = 0, i = 0 { i >= m -> s; else -> again(((s mod 2^90) / 2^20) + (s | b), i + 1) }; (x & 4095)")
	whole := of("x = (b * a - a) >> 40; (x mod 2^40) / 3")
	for _, f := range []struct {
		what    string
		src     []string
		plant   *bool
		fewer   int
		written bool
	}{
		{"one bit fewer than is asked", shift, nil, 1, false},
		{"a right shift that asks for no more than its result", shift, &PlantDemandShiftFree, 0, false},
		{"a value cut before it is shifted down", whole, &PlantCutBeforeTheShift, 0, true},
		{"what no word holds read as a word", past, &PlantPastReadAsAWord, 0, true},
	} {
		if n, first := ask(1, f.src, 0); n.noisy+n.written > 0 || n.runs == 0 && !f.written { // what is shifted down whole holds no residue
			t.Errorf("%s: without the fault %d runs, and\n%s", f.what, n.runs, first)
		}
		if f.plant != nil {
			*f.plant = true
		}
		n, _ := ask(1, f.src, f.fewer)
		if f.plant != nil {
			*f.plant = false
		}
		if n.noisy == 0 && !f.written || n.written == 0 && f.written {
			t.Errorf("with %s a reader should tell: %+v", f.what, n)
		}
	}
}

// A VALUE HELD WHOLE FOR ANOTHER READER IS CUT FOR THE ONE THAT ASKS FOR A WORD: a, b words, p = a·b is read whole by the quotient, m = (p / k)·k is asked a word of, and r = p − m is proven in one. Where p was no residue
// its reader took none, and m was held in two words.
func TestAWholeValueIsCutForItsReader(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	f := &Func{Name: "f", Params: []V{0, 1, 2}, Types: make([]string, 7), Body: &Region{T: TYield, Args: []V{6}, Stmts: []Stmt{
		{Op: OMul, Args: []V{0, 1}, Res: []V{3}}, {Op: ODiv, Args: []V{3, 2}, Res: []V{4}}, {Op: OMul, Args: []V{4, 2}, Res: []V{5}}, {Op: OSub, Args: []V{3, 5}, Res: []V{6}}}}}
	word, past := fact{v: iv{hi: ei(tg.Word.Hi)}}, fact{v: iv{phi: true}}
	f.facts = []fact{word, word, word, past, word, past, word}
	for i := range f.Types {
		f.Types[i] = "int"
	}
	if n := HoldResidues(tg, f); n != 1 {
		t.Errorf("%d values held as residues, want m alone", n)
	}
	in := &interp{f: f, env: make([]cval, f.NV()), quiet: true, budget: 1000, tg: tg}
	for i, x := range ints(1<<62+7, 1<<61+5, 1<<40+3) {
		in.bind(V(i), x)
	}
	x := new(big.Int).Mul(big.NewInt(1<<62+7), big.NewInt(1<<61+5))
	if got, want := in.region(f.Body).args[0].i, x.Rem(x, big.NewInt(1<<40+3)); got.Cmp(want) != 0 {
		t.Errorf("%v, want %v", got, want)
	}
}
