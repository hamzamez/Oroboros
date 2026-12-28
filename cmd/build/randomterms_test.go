package build

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/internal/randterm"
)

// termsProgram is one program of the seeds' terms, each printed at eight points that reach it unknown, a parameter's eight values the
// arms of a conditional on the counter, so its facts are their hull, the parameter's set; and what it prints.
func termsProgram(seeds []int64) (src string, want []string) {
	points := randterm.Points(rand.New(rand.NewSource(1)))
	var b strings.Builder
	b.WriteString("use io\n")
	vals := make([]func([]*big.Int) *big.Int, len(seeds))
	for k, seed := range seeds {
		def, val := randterm.Program(seed, fmt.Sprintf("s%d", k))
		b.WriteString(def)
		vals[k] = val
	}
	fmt.Fprintf(&b, "export fn main() {\n    loop i = 0 {\n        i >= %d -> ()\n        else -> {\n", len(points))
	var names []string
	for j, p := range randterm.Params {
		names = append(names, p.Name)
		arm := "0 - 0"
		for i := len(points) - 1; i >= 0; i-- {
			v := points[i][j].String()
			if points[i][j].Sign() < 0 {
				v = "0 - " + v[1:]
			}
			if i == len(points)-1 {
				arm = v
			} else {
				arm = fmt.Sprintf("if i == %d { %s } else { %s }", i, v, arm)
			}
		}
		fmt.Fprintf(&b, "            %s = %s\n", p.Name, arm)
	}
	for k := range seeds {
		fmt.Fprintf(&b, "            io.print_int(s%d(%s))\n", k, strings.Join(names, ", "))
	}
	b.WriteString("            again(i + 1)\n        }\n    }\n}\n")
	for _, e := range points {
		for _, val := range vals {
			want = append(want, val(e).String())
		}
	}
	return b.String(), want
}

// RANDOM TERMS OF ℤ'S OPERATIONS ANSWER WHAT THEY ARE on Go and windows (randterm; JavaScript is cmd/gen's): the unsigned word, the
// double word, the fused products, and LLVM's shifts, poison past the width, each chosen by proof. ORO_SEED repeats a run, ORO_SEEDS
// is its length.
func TestRandomTermsAnswerOnGoAndWindows(t *testing.T) {
	t.Parallel()
	fresh, count := planted.Seed(t)%(1<<40), int64(planted.Sample(72))
	if s := os.Getenv("ORO_SEED"); s != "" {
		fresh, _ = strconv.ParseInt(s, 10, 64)
	}
	if s := os.Getenv("ORO_SEEDS"); s != "" {
		count, _ = strconv.ParseInt(s, 10, 64)
	}
	seeds := []int64{0, 1, 2, 3, 5, 6, 7, 8}[:planted.Sample(8)] // whole at night: no fault is planted that one of them alone sees
	for k := int64(0); k < count; k++ {
		seeds = append(seeds, fresh+k)
	}
	const each = 8
	for len(seeds) > 0 {
		now := seeds[:min(each, len(seeds))]
		seeds = seeds[len(now):]
		src, want := termsProgram(now)
		for _, target := range []string{"go", "windows"} {
			out, err := buildAndRun(t, src, target, "")
			if err != nil {
				t.Errorf("%s, seeds %v: refused, %.1500s\n%s", target, now, err, src)
				continue
			}
			got := strings.Fields(out)
			if len(got) != len(want) {
				t.Errorf("%s, seeds %v: %d answers, want %d", target, now, len(got), len(want))
				continue
			}
			for i := range want {
				if got[i] != want[i] {
					def, _ := randterm.Program(now[i%len(now)], "f")
					t.Errorf("%s, seed %d at point %d: %s, want %s\n%s", target, now[i%len(now)], i/len(now), got[i], want[i], def)
				}
			}
		}
	}
	t.Logf("from seed %d", fresh)
}
