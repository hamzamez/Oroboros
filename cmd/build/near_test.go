package build

import (
	"fmt"
	"math/bits"
	"math/rand"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// NEAR FINDS EVERY PAIR (examples/hash/near.oro): what the triangle's law lets it pass over is what comparing each with each does not find, on random fingerprints of a fresh seed, and it looks at fewer.
func TestNearFindsEveryPair(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "near.exe")
	if err := run("../../targets", "../../examples/hash/near.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	fewer := false
	for _, n := range []int{0, 1, 2, 7, 60, 500} {
		var xs []int
		var in []string
		for i := 0; i < n; i++ {
			x := int(r.Int63())
			if i > 0 && r.Intn(3) > 0 { // near one already given, or not quite
				x = xs[r.Intn(i)]
				for k := r.Intn(6); k > 0; k-- {
					x ^= 1 << r.Intn(63)
				}
			}
			xs, in = append(xs, x), append(in, fmt.Sprint(x))
		}
		c := exec.Command(exe)
		c.Stdin = strings.NewReader(strings.Join(in, " "))
		out, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		var got, want [][2]int
		var ns []int
		for _, f := range strings.Fields(string(out)) {
			var v int
			fmt.Sscan(f, &v)
			ns = append(ns, v)
		}
		looked := 0
		if n > 0 {
			looked, ns = ns[len(ns)-1], ns[:len(ns)-1]
		}
		for i := 0; i+1 < len(ns); i += 2 {
			got = append(got, [2]int{min(ns[i], ns[i+1]), max(ns[i], ns[i+1])})
		}
		for i := range xs {
			for j := range i {
				if bits.OnesCount64(uint64(xs[i]^xs[j])) <= 3 {
					want = append(want, [2]int{min(xs[i], xs[j]), max(xs[i], xs[j])})
				}
			}
		}
		by := func(a, b [2]int) int { return slices.Compare(a[:], b[:]) }
		slices.SortFunc(got, by)
		slices.SortFunc(want, by)
		if !slices.Equal(got, want) {
			t.Fatalf("seed %d, of %d: %d pairs, and each with each finds %d", seed, n, len(got), len(want))
		}
		fewer = fewer || looked < n*(n-1)/2
	}
	if !fewer {
		t.Error("no pair was passed over: the search ends nowhere before its end")
	}
}
