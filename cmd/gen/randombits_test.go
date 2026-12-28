package gen

import (
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/internal/randterm"
	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
)

// runBits compiles each seed's term for the browser, runs it in Node at eight points, and gives the seeds refused and those whose
// answers are not the oracle's.
func runBits(t *testing.T, seeds []int64) (refused, wrong map[int64]string) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "surfacetest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	refused, wrong = map[int64]string{}, map[int64]string{}
	points := randterm.Points(rand.New(rand.NewSource(1)))
	var calls strings.Builder
	texts, vals := map[int64]string{}, map[int64]func([]*big.Int) *big.Int{}
	for _, seed := range seeds {
		src, val := randterm.Program(seed, "f")
		src = "export " + src
		f := filepath.Join(dir, fmt.Sprintf("p%d", seed))
		if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", f+".oro", "browser", f+".mjs", "a", "../../lib", false, ""); err != nil {
			refused[seed] = err.Error() + "\n" + src
			continue
		}
		texts[seed], vals[seed] = src, val
		fmt.Fprintf(&calls, "{ const m = await import('./p%d.mjs'); const f = Object.values(m)[0];\n", seed)
		for i, e := range points {
			args := make([]string, len(e))
			for j, v := range e {
				args[j] = v.String()
			}
			fmt.Fprintf(&calls, "console.log('%d|%d|' + f(%s));\n", seed, i, strings.Join(args, ", "))
		}
		calls.WriteString("}\n")
	}
	main := filepath.Join(dir, "main.mjs")
	if err := os.WriteFile(main, []byte(calls.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", main).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%.3000s", err, out)
	}
	got := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if p := strings.SplitN(strings.TrimSpace(l), "|", 3); len(p) == 3 {
			got[p[0]+"|"+p[1]] = p[2]
		}
	}
	for seed, val := range vals {
		for i, e := range points {
			if g, w := got[fmt.Sprintf("%d|%d", seed, i)], val(e).String(); g != w {
				wrong[seed] = fmt.Sprintf("f%v is %q, want %q\n%s", e, g, w, texts[seed])
				break
			}
		}
	}
	return refused, wrong
}

// RANDOM TERMS OF ℤ'S OPERATIONS ANSWER WHAT THEY ARE, on JavaScript (randterm; Go and windows are cmd/build's), fixed seeds and a
// fresh range's; with an arm's operation written by its default form some are answered wrongly. ORO_SEED repeats a run, ORO_SEEDS
// is its length.
func TestRandomBitTermsAnswer(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	fresh, count := planted.Seed(t)%(1<<40), int64(planted.Sample(24))
	if s := os.Getenv("ORO_SEED"); s != "" {
		fresh, _ = strconv.ParseInt(s, 10, 64)
	}
	if s := os.Getenv("ORO_SEEDS"); s != "" {
		count, _ = strconv.ParseInt(s, 10, 64)
	}
	// 33, 73, 104 to 107: a product fused under `mod 2^k` in an arm, which the fault below answers wrongly; 89042008345: a pair's
	// digit shifted past the word (TestAFusedLiteralIsItsResidue)
	fused := []int64{33, 73, 104, 106, 107}
	seeds := append([]int64{89042008345}, []int64{0, 1, 2, 3, 5, 6, 7, 8, 9, 10}[:planted.Sample(10)]...)
	if planted.Due(t) {
		seeds = append(seeds, fused...)
	}
	for k := int64(0); k < count; k++ {
		seeds = append(seeds, fresh+k)
	}
	refused, wrong := runBits(t, seeds)
	for seed, m := range refused {
		t.Errorf("seed %d: refused, %.1200s", seed, m)
	}
	for seed, w := range wrong {
		t.Errorf("seed %d: %s", seed, w)
	}
	t.Logf("%d programs, from seed %d", len(seeds), fresh)
	if !planted.Due(t) {
		return
	}
	plan.PlantExprDefaultForm = true
	defer func() { plan.PlantExprDefaultForm = false }()
	if _, wrong := runBits(t, fused); len(wrong) == 0 {
		t.Error("with an arm's operation written by its default form no program answers wrongly: the test cannot fail")
	}
}
