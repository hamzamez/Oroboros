package ir

import (
	"math/rand"
	"os"
	"sort"
	"strconv"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A PROPERTY TEST'S CASES ARE A SAMPLE (docs/check-research.md §1, item 5;
// hamza 2026-11-28). A property checked on k random cases finds a fault present
// in a fraction p of the case space with probability 1 − (1 − p)ᵏ, and a fixed
// seed draws the same k cases every run, which after the first adds nothing.
// So a run from scratch (the check's daily run, or a plain `go test`) draws the
// test's own fixed seed and its whole count, as before; a run the check makes
// incrementally (ORO_PROPERTY=sample) draws a fresh seed and a quarter of the
// count, so the cases accumulate over runs at a quarter of the cost. The seed
// is logged, and ORO_SEED reproduces a run.
func propertyCases(t *testing.T, fixed int64, full int) (*rand.Rand, int) {
	t.Helper()
	seed, n := fixed, full
	if os.Getenv("ORO_PROPERTY") == "sample" {
		// the clock, coarse on Windows, mixed with the test's name (FNV-1a), so
		// two tests started in one tick draw apart
		h := uint64(14695981039346656037)
		for _, b := range []byte(t.Name()) {
			h = (h ^ uint64(b)) * 1099511628211
		}
		seed, n = planted.Seed(t)^int64(h>>1), max(full/4, 1)
	}
	if v := os.Getenv("ORO_SEED"); v != "" {
		s, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("ORO_SEED=%q is not an integer", v)
		}
		seed = s
	}
	t.Logf("cases: %d of %d, seed %d (ORO_SEED=%d ORO_PROPERTY=%s reproduces)", n, full, seed, seed, os.Getenv("ORO_PROPERTY"))
	return rand.New(rand.NewSource(seed)), n
}

// scaledNeed is an anti-vacuity bound a full run requires, scaled to n of its
// full cases.
func scaledNeed(need, n, full int) int { return need * n / full }

// THE SAMPLE IS A QUARTER, FRESH, AND REPRODUCIBLE: the default draws the fixed
// seed's whole count; ORO_PROPERTY=sample a quarter from a fresh seed; ORO_SEED
// fixes it.
func TestAPropertyTestSamplesItsCases(t *testing.T) {
	t.Setenv("ORO_PROPERTY", "")
	t.Setenv("ORO_SEED", "")
	r, n := propertyCases(t, 7, 396)
	if want := rand.New(rand.NewSource(7)).Int63(); n != 396 || r.Int63() != want {
		t.Errorf("by default a property test draws its fixed seed's whole count, got %d cases", n)
	}
	t.Setenv("ORO_PROPERTY", "sample")
	_, n = propertyCases(t, 7, 396)
	if n != 99 {
		t.Errorf("sampled, a property test draws a quarter of its cases: %d, want 99", n)
	}
	t.Setenv("ORO_SEED", "12345")
	a, _ := propertyCases(t, 7, 396)
	b, _ := propertyCases(t, 7, 396)
	if a.Int63() != b.Int63() || rand.New(rand.NewSource(12345)).Int63() != rand.New(rand.NewSource(12345)).Int63() {
		t.Error("ORO_SEED should reproduce a sampled run")
	}
	if scaledNeed(100, 55, 220) != 25 {
		t.Error("an anti-vacuity bound scales with the cases drawn")
	}
}

// inSample says this run samples its properties' cases.
func inSample() bool { return os.Getenv("ORO_PROPERTY") == "sample" }

// sampleOf is the corpus a property ranges over: all of it in a run from scratch, and in an
// incremental one a third of it, drawn afresh, the draw logged. A property is ∀ c ∈ C : P(c)
// and c is a case of it, so the cases accumulate over runs as propertyCases' do. What the
// corpus is *for*, that a planted fault is seen on it, is asked of the whole corpus alone.
func sampleOf(t *testing.T, corpus []string) []string {
	t.Helper()
	sort.Strings(corpus)
	if !inSample() || len(corpus) < 2 {
		return corpus
	}
	r, _ := propertyCases(t, 1, 1)
	out := append([]string(nil), corpus...)
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	out = out[:(len(out)+2)/3]
	sort.Strings(out)
	t.Logf("sampled %v of %d", out, len(corpus))
	return out
}
