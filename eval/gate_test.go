package eval_test

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// WHAT IS PROVEN IS RUN (readers-2026-12-10). Each function whose claims are proven is run over ℤ, a host's call an oracle,
// and a proven claim found false fails it. The functions are the compiles' own, written by `gen -claims` as the prover hands
// them over (IR_A, the claims in it), so nothing is compiled again: cmd/check's emission step writes the corpus's, its eval
// step the book's, and an index names each file's source and target (ORO_CLAIMS). This was ADR 0207's gate, which compiled
// every program a second time to compare it with the baseline while the compiler was rewritten; the emission step compares
// them, and the gate's list of differences was empty.
func TestGate(t *testing.T) {
	t.Parallel()
	index, target := os.Getenv("ORO_CLAIMS"), os.Getenv("ORO_GATE")
	if index == "" || target == "" {
		t.Skip("ORO_CLAIMS and ORO_GATE")
	}
	text, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(index)
	targets := map[string]*emit.Target{}
	load := func(src string) *emit.Target {
		layers, err := emit.SearchPath("../"+src, "../targets")
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		libs := []string{"../" + filepath.Dir(src), "../lib"}
		key := strings.Join(layers, ";") + "|" + filepath.Dir(src) + "|" + emit.PartKey("../"+src, target, layers, libs)
		if tg, ok := targets[key]; ok {
			return tg
		}
		tg, _, err := emit.LoadTargetFor(false, "../"+src, target, layers, libs)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		targets[key] = tg
		return tg
	}
	r := rand.New(rand.NewSource(7))
	files, funcs, claims := 0, 0, 0
	for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		w := strings.Split(line, "\t")
		if len(w) != 3 || w[2] != target {
			continue
		}
		files++
		b, err := os.ReadFile(filepath.Join(dir, w[0]))
		if err != nil {
			t.Errorf("%s on %s: no claims written: %v", w[1], target, err)
			continue
		}
		p, err := ir.Read(string(b))
		if err != nil {
			t.Errorf("%s on %s: what was proven does not read back: %v", w[1], target, err)
			continue
		}
		if len(p.Funcs) == 0 {
			continue
		}
		tg := load(w[1])
		for _, f := range p.Funcs {
			funcs++
			for k := 0; k < 60; k++ {
				n, end, bad := runOnce(tg, f, r)
				claims += n
				if bad != "" {
					t.Errorf("%s: %s: proven, and false: %s", w[1], f.Name, bad)
					break
				}
				if n == 0 && end != "" && k > 8 {
					break
				}
			}
		}
	}
	if files == 0 {
		t.Fatalf("the index names no compile for %s: nothing was run", target)
	}
	t.Logf("%s: %d compiles, %d proven functions run, %d claims seen true", target, files, funcs, claims)
}

// THE ORACLE IS SHOWN ABLE TO FAIL: under ir.PlantArmLengthUnchecked, a conditional's table given its first arm's length
// without asking the other, `assert len(t) == 3` is proven of t = if c { a } else { array { 7 } }, and the function the
// prover hands over, through its text and back as the check passes it, runs to the claim false at c = 0. A fault in an
// assumption instead (appendlen's, a length kept across a host's append) the oracle cannot see by design: a run whose
// assumption is false is outside what the proof says, and is set aside, as the claim's hypotheses are.
func TestTheOracleFindsAFalseProof(t *testing.T) {
	// tables made of c, not of constants: a table of constants is static data, a `global`, which the oracle's model does
	// not hold, and a run stops at it (owed, readers-2026-12-10)
	const src = "use io\n\nexport fn main(c ∈ 0..1) {\n    a = alloc(array { c, 2, 3 })\n" +
		"    t = if c == 1 { a } else { alloc(array { c }) }\n    assert len(t) == 3\n    io.print_int(len(t))\n}\n"
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(planted bool) (int, string) {
		var proven []*ir.Func
		var tg *emit.Target
		ir.ProveHook = func(t *emit.Target, f *ir.Func) { proven, tg = append(proven, f.Clone()), t }
		ir.PlantArmLengthUnchecked = planted
		err := guard(func() error { return compileNoting("go", path, false, func(string) {}) })
		ir.PlantArmLengthUnchecked, ir.ProveHook = false, nil
		if err != nil {
			return -1, err.Error()
		}
		p, err := ir.Read(ir.Print(&ir.Program{Target: "go", Stage: ir.StageA, Funcs: proven}))
		if err != nil {
			t.Fatal(err)
		}
		r := rand.New(rand.NewSource(7))
		for _, f := range p.Funcs {
			for k := 0; k < 60; k++ {
				if _, _, bad := runOnce(tg, f, r); bad != "" {
					return len(p.Funcs), f.Name + ": " + bad
				}
			}
		}
		return len(p.Funcs), ""
	}
	if n, why := run(false); n >= 0 || !strings.Contains(why, "assert") {
		t.Errorf("without the fault the assertion should be refused, not proven: %d functions, %q", n, why)
	}
	n, bad := run(true)
	if n < 0 {
		t.Fatalf("under the fault the false assertion should be proven and the program built: %s", bad)
	}
	if bad == "" {
		t.Errorf("a false claim proven under the fault, and the oracle ran %d functions without finding it false", n)
	}
	t.Logf("found: %s", bad)
}
