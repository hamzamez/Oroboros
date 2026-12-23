package build

import (
	"fmt"
	"io"
	"math/big"
	"math/rand"
	randv2 "math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// EVERY NAME OF math/rand, and those of math/rand/v2 declared beside it, CALLED (golib-math-2026-12-23). What has a seed answers what Go's answers, in the order the program
// asks; what has none is asked to be in its set.
func TestRandIsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-math/rand.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	s := rand.NewSource(7)
	p(s.Int63())
	s.Seed(-3)
	p(s.Int63())
	s64 := s.(rand.Source64)
	p(s64.Uint64(), s64.Int63())
	s64.Seed(9)
	r := rand.New(s)
	p(r.Intn(1000), r.Int63n(1e12), r.Int31n(77), r.Int(), r.Int63(), r.Int31(), r.Uint64(), r.Uint32())
	p(r.Float64(), float64(r.Float32()), r.NormFloat64(), r.ExpFloat64())
	b := make([]byte, 11)
	r.Read(b)
	p(b[0], b[5], b[10])
	r.Seed(12)
	q := r.Perm(9)
	p(q[0]*q[0], q[4]*q[4], q[8]*q[8])
	z := rand.NewZipf(r, 2, 3, 1000)
	p(z.Uint64(), z.Uint64())
	p("none")
	p(new(big.Int).Rand(r, new(big.Int).Exp(big.NewInt(10), big.NewInt(40), nil)))
	p(strings.TrimSpace(strings.Repeat("true ", 13)))
	c := randv2.NewPCG(1, 2)
	p(c.Uint64())
	m, _ := c.MarshalBinary()
	p(len(m), "taken")
	x := c.Uint64()
	p(x, x, "failed")
	var seed [32]byte
	for i := range seed {
		seed[i] = byte(i)
	}
	e, f := randv2.NewChaCha8(seed), randv2.NewChaCha8([32]byte{})
	e.Read(b)
	p(b[0], b[5], b[10])
	m, _ = e.MarshalBinary()
	p(len(m), "taken")
	f.UnmarshalBinary(m)
	f.Read(b)
	p(b[0], b[5], b[10], f.Uint64())
	five, _ := io.ReadAll(io.LimitReader(e, 5))
	p(five[0], five[4])
	state, _ := c.AppendBinary([]byte{1})
	n := len(state)
	state, _ = f.AppendBinary(state)
	p(n, len(state), state[1])
	g := randv2.New(c)
	p(g.IntN(1000), true)
	y := randv2.NewZipf(g, 2, 3, 1000)
	p(y.Uint64(), y.Uint64())
	sameLines(t, got, o.String())
}

// examples/num/visits.oro: the pages are those Go draws, and two runs with a state between them are one.
func TestVisitsGoOnFromAState(t *testing.T) {
	t.Parallel()
	v := golibEncoding(t, "../../examples/num/visits.oro")
	z := randv2.NewZipf(randv2.New(randv2.NewPCG(7, 0)), 1.2, 1, 499)
	want := ""
	for range 3000 {
		want += fmt.Sprintln(z.Uint64())
	}
	state := filepath.Join(t.TempDir(), "load.state")
	if got := v("", "7", "3000", "500"); got != want {
		t.Error("3000 visits are not the ones Go draws")
	}
	if got := v("", "7", "1234", "500", state) + v("", "0", "1766", "500", state); got != want {
		t.Error("1234 visits and 1766 from the state they left are not the 3000 of one run")
	}
	if err := os.WriteFile(state, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	sameLines(t, v("", "7", "1", "500", state), "visits: invalid PCG encoding\nexit status 1\n")
	usage := "visits: usage: visits SEED N PAGES [STATE], none below 0 or past 2^40, PAGES 1 or more\nexit status 1\n"
	sameLines(t, v("", "7", "1"), usage)
	sameLines(t, v("", "7", "1", "0"), usage)
}

// examples/lines/shuffle.oro: a seed's order is Go's Perm of it, and with none the lines are the input's in some order.
func TestShuffleIsPerm(t *testing.T) {
	t.Parallel()
	s := golibEncoding(t, "../../examples/lines/shuffle.oro")
	in, lines := "", []string{}
	for i := range 200 {
		lines = append(lines, fmt.Sprintf("line %d", i*i))
		in += lines[i] + "\n"
	}
	want := []string{}
	for _, k := range rand.New(rand.NewSource(41)).Perm(200) {
		want = append(want, lines[k])
	}
	sameLines(t, s(in, "-seed", "41"), strings.Join(want, "\n")+"\n")
	sameLines(t, s(strings.TrimSuffix(in, "\n"), "-seed", "41", "-n", "3"), strings.Join(want[:3], "\n")+"\n")
	sameLines(t, s("", "-seed", "41"), "")
	seen := map[string]bool{}
	for _, l := range strings.Split(strings.TrimSpace(s(in)), "\n") {
		seen[l] = true
	}
	for _, l := range lines {
		if !seen[l] {
			t.Errorf("%q is lost", l)
		}
	}
	if len(seen) != 200 {
		t.Errorf("%d lines came out of 200", len(seen))
	}
}
