package build

import (
	"crypto/sha3"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/cmplx"
	"math/rand"
	randv2 "math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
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

// EVERY FUNCTION OF math/cmplx AND GO'S ARITHMETIC OF complex128, at points in each quadrant, on both sides of the branch cuts, at zeros of both signs and where a part is no number.
func TestCmplxIsGos(t *testing.T) {
	t.Parallel()
	points := []complex128{0, complex(math.Copysign(0, -1), 0), 1, -1, 1i, -1i, 0.5 + 0.25i, -2 + 1e-3i, complex(-2, math.Copysign(0, -1)), -2, 3 - 4i, 1e200 + 1e200i, 20 + 700i,
		complex(math.Inf(1), 1), complex(1, math.Inf(-1)), complex(math.NaN(), 1), complex(math.NaN(), math.Inf(1)), 1e-320 + 1i}
	in, w := "", complex128(1+2i)
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	p(cmplx.Inf(), cmplx.NaN(), true, true)
	for _, z := range points {
		in += strconv.FormatComplex(z, 'g', -1, 128) + "\n"
		for _, f := range []struct {
			name string
			of   func(complex128) complex128
		}{{"Conj", cmplx.Conj}, {"Exp", cmplx.Exp}, {"Log", cmplx.Log}, {"Log10", cmplx.Log10}, {"Sqrt", cmplx.Sqrt}, {"Sin", cmplx.Sin}, {"Cos", cmplx.Cos}, {"Tan", cmplx.Tan},
			{"Cot", cmplx.Cot}, {"Asin", cmplx.Asin}, {"Acos", cmplx.Acos}, {"Atan", cmplx.Atan}, {"Sinh", cmplx.Sinh}, {"Cosh", cmplx.Cosh}, {"Tanh", cmplx.Tanh},
			{"Asinh", cmplx.Asinh}, {"Acosh", cmplx.Acosh}, {"Atanh", cmplx.Atanh}} {
			p(f.name, f.of(z))
		}
		p("Pow", cmplx.Pow(z, w))
		r, θ := cmplx.Polar(z)
		p(r, θ, cmplx.Abs(z), cmplx.Phase(z), cmplx.IsInf(z), cmplx.IsNaN(z))
		p("Rect", cmplx.Rect(r, θ))
		p("+", z+w)
		p("-", z-w)
		p("*", z*w)
		p("/", z/w)
		w = z
	}
	sameLines(t, golibEncoding(t, "testdata/golib-math/cmplx.oro")(in), o.String())
}

// examples/num/response.oro against the filter's definition: a wave goes in, and what comes out is measured, with no complex number.
func TestResponseIsWhatTheFilterDoes(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "../../examples/num/response.oro")
	want := ""
	for k := range 5 {
		// yₙ = 0.2xₙ + 0.8yₙ₋₁ of xₙ = cos ωn and of sin ωn, once what was at the start is gone, is |H|cos(ωn + φ) and |H|sin(ωn + φ); n = 400 whole turns
		ω, c, s := 2*math.Pi*float64(k)/8, 0.0, 0.0
		for n := range 401 {
			c, s = 0.2*math.Cos(ω*float64(n))+0.8*c, 0.2*math.Sin(ω*float64(n))+0.8*s
		}
		gain, φ := 20*math.Log10(math.Hypot(c, s)), math.Atan2(s, c)*180/math.Pi
		want += fmt.Sprintf("%.4f %10.2f dB %8.1f°\n", float64(k)/8, gain, φ)
	}
	// a zero's sign is its rounding's
	unsigned := strings.NewReplacer(" -0.00 dB", "  0.00 dB", " -0.0°", "  0.0°")
	sameLines(t, unsigned.Replace(got("", "-n", "4", "0.2", ":", "1", "-0.8")), unsigned.Replace(want))
	usage := "response: usage: response [-n N] B0 B1 … : A0 A1 …\nexit status 1\n"
	for _, a := range [][]string{{}, {"1", ":"}, {":", "1"}, {"1", "2"}, {"-n", "0", "1", ":", "1"}} {
		sameLines(t, got("", a...), usage)
	}
	sameLines(t, got("", "1", "x", ":", "1"), "response: a coefficient is no number\nexit status 1\n")
}

// hash/maphash's laws, and hash.XOF's bytes against Go's.
func TestHashesAreGos(t *testing.T) {
	t.Parallel()
	want := "true false\ntrue false\ntrue true false\ntrue false\n"
	for _, x := range []*sha3.SHAKE{sha3.NewSHAKE128(), sha3.NewSHAKE256()} {
		b := make([]byte, 16)
		x.Write([]byte("a stream of any length"))
		x.Read(b)
		want += fmt.Sprintln(b[0], b[7]) + fmt.Sprintln(b[8], b[15], x.BlockSize()) + fmt.Sprintln(b[0], b[7])
	}
	sameLines(t, golibEncoding(t, "testdata/golib-math/hash.oro")(""), want)
}

// examples/lines/about.oro: the count is within six of its standard errors, 1.04/√4096, whatever the order and however often a line comes; the seed is drawn, so no exact
// answer is asked for but the one of no line.
func TestAboutIsNear(t *testing.T) {
	t.Parallel()
	about := golibEncoding(t, "../../examples/lines/about.oro")
	for _, n := range []int{0, 1, 3000, 12000, 60000} {
		var in strings.Builder
		for i := range n + n/2 {
			fmt.Fprintf(&in, "line %d\n", i*7%max(n, 1))
		}
		var got float64
		if _, err := fmt.Sscanf(about(in.String()), "about %f different lines, give or take 1.6 in a hundred\n", &got); err != nil {
			t.Fatal(err)
		}
		if math.Abs(got-float64(n)) > float64(n)*6*1.04/64 {
			t.Errorf("%d different lines are said to be about %.0f", n, got)
		}
	}
}
