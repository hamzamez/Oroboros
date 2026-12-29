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

	"github.com/hamzamez/oroboros/ir"
)

// RANDOM LOOPS WHOSE STATE IS A NUMBER MODULO 2ⁿ ANSWER WHAT THEY ARE (ir/ringdouble.go, ir/fuse.go, ir/big.go; ringdouble-2026-12-14). A state below 2ⁿ, n to 130, goes round some ring term of itself, of words, of numbers of any size and, now and then, of an integer of any size, reduced; and is read in pieces that are words, so that nothing asks for
// it whole. The meaning is math/big's, and no word is in it. Two wrong answers of 2026-12-14 are of this kind: a high digit left out of a sum, and the residue of an integer held exactly taken for its retraction.
type sterm struct {
	text string
	val  func(e map[string]*big.Int) *big.Int
}

type sgen struct {
	r     *rand.Rand
	names []string
}

func pow2(k int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(k)) }

func (g *sgen) number() sterm {
	c := new(big.Int).Rand(g.r, pow2(1+g.r.Intn(128)))
	switch g.r.Intn(6) {
	case 0:
		c = new(big.Int).Sub(pow2(64), big.NewInt(int64(g.r.Intn(3))))
	case 1:
		c = big.NewInt(int64(g.r.Intn(4)))
	}
	return sterm{c.String(), func(map[string]*big.Int) *big.Int { return c }}
}

func (g *sgen) term(d int) sterm {
	if d == 0 || g.r.Intn(6) == 0 {
		if g.r.Intn(3) == 0 {
			return g.number()
		}
		n := g.names[g.r.Intn(len(g.names))]
		return sterm{n, func(e map[string]*big.Int) *big.Int { return e[n] }}
	}
	x, y := g.term(d-1), g.term(d-1)
	bin := func(op string, f func(z, a, b *big.Int) *big.Int) sterm {
		return sterm{"(" + x.text + " " + op + " " + y.text + ")", func(e map[string]*big.Int) *big.Int { return f(new(big.Int), x.val(e), y.val(e)) }}
	}
	switch g.r.Intn(10) {
	case 0, 1, 2:
		return bin("+", (*big.Int).Add)
	case 3, 4:
		return bin("-", (*big.Int).Sub)
	case 5, 6, 7:
		return bin("*", (*big.Int).Mul)
	case 8:
		return g.reduced(x)
	}
	k := g.r.Intn(70)
	return sterm{fmt.Sprintf("(%s >> %d)", g.reduced(x).text, k), nil}.of(g, x, k)
}

// of is the shift's meaning, its operand reduced by the modulus last drawn
func (t sterm) of(g *sgen, x sterm, k int) sterm {
	m := lastModulus
	t.val = func(e map[string]*big.Int) *big.Int { return new(big.Int).Rsh(new(big.Int).Mod(x.val(e), m), uint(k)) }
	return t
}

var lastModulus *big.Int

func (g *sgen) reduced(x sterm) sterm {
	n := []int{8, 31, 32, 63, 64, 65, 96, 127, 128, 128, 128, 130}[g.r.Intn(12)]
	m := pow2(n)
	lastModulus = m
	return sterm{fmt.Sprintf("(%s mod 2^%d)", x.text, n), func(e map[string]*big.Int) *big.Int { return new(big.Int).Mod(x.val(e), m) }}
}

// residueProgram is n such loops, each run for a few counts, and what they print.
func residueProgram(seed int64, n int) (string, []string) {
	r := rand.New(rand.NewSource(seed))
	var b strings.Builder
	b.WriteString("use io\n")
	type fun struct {
		step  sterm
		begin *big.Int
		reads []func(*big.Int) *big.Int
		big   bool
	}
	var fs []fun
	for k := 0; k < n; k++ {
		g := &sgen{r: r, names: []string{"s", "s", "a", "c", "i"}}
		f := fun{big: r.Intn(5) == 0}
		if f.big {
			g.names = append(g.names, "v")
		}
		f.step = g.reduced(g.term(1 + r.Intn(3)))
		f.begin = new(big.Int).Rand(r, pow2(1+r.Intn(8)))
		read := ""
		for q := 0; q < 3; q++ {
			at, bits := r.Intn(128), 1+r.Intn(60)
			f.reads = append(f.reads, func(s *big.Int) *big.Int {
				return new(big.Int).Mod(new(big.Int).Rsh(s, uint(at)), pow2(bits))
			})
			read += fmt.Sprintf("    io.print_int((s >> %d) mod 2^%d)\n", at, bits)
		}
		v := ""
		if f.big {
			v = "    v = loop j = 0, v = a + 1 { j >= 4 -> v; else -> again(j + 1, (0 - v) * 0xda942042e4dd58b5) }\n"
		}
		fmt.Fprintf(&b, "fn f%d(n ∈ 0..4, a ∈ 0..2^64-1, c ∈ -2^63..2^63-1) () {\n%s    s = loop i = 0, s = %s { i >= n -> s; else -> again(i + 1, %s) }\n%s    ()\n}\n", k, v, f.begin, f.step.text, read)
		fs = append(fs, f)
	}
	as := []string{"0", "18446744073709551615", "12345678901234567", "9223372036854775808"}
	cs := []string{"-9223372036854775808", "9223372036854775807", "-1", "77"}
	pickOf := func(vs []string) string {
		t := lit(vs[len(vs)-1])
		for q := len(vs) - 2; q >= 0; q-- {
			t = fmt.Sprintf("if q == %d { %s } else { %s }", q, lit(vs[q]), t)
		}
		return t
	}
	fmt.Fprintf(&b, "export fn main() () {\n    loop q = 0 {\n        q >= 4 -> ()\n        else -> {\n            a = %s\n            c = %s\n", pickOf(as), pickOf(cs))
	for k := range fs {
		fmt.Fprintf(&b, "            f%d(q + 1, a, c)\n", k)
	}
	b.WriteString("            again(q + 1)\n        }\n    }\n}\n")
	var want []string
	for q := 0; q < 4; q++ {
		for _, f := range fs {
			e := map[string]*big.Int{"s": f.begin}
			e["a"], _ = new(big.Int).SetString(as[q], 10)
			e["c"], _ = new(big.Int).SetString(cs[q], 10)
			v := new(big.Int).Add(e["a"], big.NewInt(1))
			for j := 0; j < 4; j++ {
				v = new(big.Int).Mul(new(big.Int).Neg(v), new(big.Int).SetUint64(0xda942042e4dd58b5))
			}
			e["v"] = v
			for i := 0; i < q+1; i++ {
				e["i"] = big.NewInt(int64(i))
				e["s"] = f.step.val(e)
			}
			for _, read := range f.reads {
				want = append(want, read(e["s"]).String())
			}
		}
	}
	return b.String(), want
}

func lit(v string) string {
	if v[0] == '-' {
		return "(0 - " + v[1:] + ")"
	}
	return v
}

func residuesWrong(t *testing.T, target string, seeds []int64) (wrong []string) {
	t.Helper()
	for _, s := range seeds {
		src, want := residueProgram(s, 6)
		out, err := buildAndRun(t, src, target, "")
		if err != nil {
			wrong = append(wrong, fmt.Sprintf("%s, seed %d: refused, %.900s\n%s", target, s, err, src))
			continue
		}
		got := strings.Fields(out)
		for i, w := range want {
			if i >= len(got) || got[i] != w {
				wrong = append(wrong, fmt.Sprintf("%s, seed %d: answer %d, of f%d, is %.80v, and is to be %s\n%s", target, s, i, i/3%6, got[min(i, len(got)-1):], w, src))
				break
			}
		}
	}
	return wrong
}

func TestRandomResiduesAnswer(t *testing.T) {
	fresh, count := planted.Seed(t)%(1<<40), int64(planted.Sample(6))
	if s := os.Getenv("ORO_SEED"); s != "" {
		fresh, _ = strconv.ParseInt(s, 10, 64)
	}
	if s := os.Getenv("ORO_SEEDS"); s != "" {
		count, _ = strconv.ParseInt(s, 10, 64)
	}
	const wide = 961224981980 // a constant past 2^113 under a `mod 2^130`, read through its residue (rescut-2026-12-23)
	fixed := []int64{0, 1, 2, 3, wide}
	var seeds []int64
	if planted.Due(t) { // the fixed ones are what the faults below are seen by
		seeds = append(seeds, fixed...)
	}
	for k := int64(0); k < count; k++ {
		seeds = append(seeds, fresh+k)
	}
	for _, target := range []string{"go", "windows"} {
		for _, w := range residuesWrong(t, target, seeds) {
			t.Error(w)
		}
	}
	t.Logf("%d programs of 6 loops, from seed %d", len(seeds), fresh)
	if os.Getenv("ORO_SEEDS") != "" || !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what  string
		p     *bool
		seeds []int64
	}{{"what the low digits carry forgotten", &ir.PlantRingDoubleCarryLost, fixed[:4]},
		{"a constant's higher digit cut to a word", &ir.PlantConstantInTwoDigits, []int64{wide}}} {
		*c.p = true
		wrong := residuesWrong(t, "go", c.seeds)
		*c.p = false
		if len(wrong) == 0 {
			t.Errorf("with %s no program answers wrongly, so the test cannot fail", c.what)
		}
	}
}

// The residues of an integer of any size, on both targets: one of 2^64 lost its top bit on windows since fusion met the numerals (ir/big.go; the fault is planted in cmd/gen's TestTheResidueOfAnIntegerHeldExactly).
func TestTheResiduesOfAnIntegerOfAnySize(t *testing.T) {
	t.Parallel()
	const src = `use io
export fn main() () {
    loop q = 0 {
        q > 2 -> ()
        else -> {
            v = loop i = 0, v = q + 3 { i >= 5 -> v; else -> again(i + 1, (0 - v) * 0xda942042e4dd58b5da942042e4dd58b5) }
            io.print_line(decimal((v + q) mod 2^32))
            io.print_line(decimal((v * 7 - q) mod 2^64))
            io.print_line(decimal(((v >> 64) * 3) mod 2^64))
            again(q + 1)
        }
    }
}
`
	var want []string
	m, _ := new(big.Int).SetString("da942042e4dd58b5da942042e4dd58b5", 16)
	for q := int64(0); q < 3; q++ {
		v := big.NewInt(q + 3)
		for i := 0; i < 5; i++ {
			v = new(big.Int).Mul(new(big.Int).Neg(v), m)
		}
		mod := func(x *big.Int, n int) { want = append(want, new(big.Int).Mod(x, pow2(n)).String()) }
		mod(new(big.Int).Add(v, big.NewInt(q)), 32)
		mod(new(big.Int).Sub(new(big.Int).Mul(v, big.NewInt(7)), big.NewInt(q)), 64)
		mod(new(big.Int).Mul(new(big.Int).Rsh(v, 64), big.NewInt(3)), 64)
	}
	for _, target := range []string{"go", "windows"} {
		out, err := buildAndRun(t, src, target, "")
		if got := strings.Join(strings.Fields(out), " "); err != nil || got != strings.Join(want, " ") {
			t.Errorf("%s: %v\n%s\nwant\n%s", target, err, got, strings.Join(want, " "))
		}
	}
}

// A value of two words that may be negative has the one element of its residue that is its own: its high digit is read signed (ir/ringdouble.go).
func TestAValueOfTwoWordsMayBeNegative(t *testing.T) {
	const src = `use io
fn f(a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1, d ∈ 0..2^63-1) (Int) { x = a * b * 4 + c * d * 2 - a * b * 5; if x < 0 { x >> 66 } else { 7 } }
export fn main() () {
    loop q = 0 {
        q > 2 -> ()
        else -> {
            a = if q == 0 { 2^63 - 1 } else { if q == 1 { 3 } else { 2^62 } }
            b = if q == 0 { 2^63 - 1 } else { if q == 1 { 5 } else { 2^62 + 7 } }
            c = if q == 0 { 0 } else { if q == 1 { 2^63 - 1 } else { 2^61 } }
            io.print_int(f(a, b, c, c))
            again(q + 1)
        }
    }
}
`
	var want []string
	top := new(big.Int).Sub(pow2(63), big.NewInt(1))
	for _, p := range [][3]*big.Int{{top, top, new(big.Int)}, {big.NewInt(3), big.NewInt(5), top}, {pow2(62), new(big.Int).Add(pow2(62), big.NewInt(7)), pow2(61)}} {
		x := new(big.Int).Mul(new(big.Int).Mul(p[2], p[2]), big.NewInt(2))
		if x.Sub(x, new(big.Int).Mul(p[0], p[1])); x.Sign() < 0 {
			want = append(want, x.Rsh(x, 66).String())
		} else {
			want = append(want, "7")
		}
	}
	for _, target := range []string{"go", "windows"} {
		out, err := buildAndRun(t, src, target, "")
		if got := strings.Join(strings.Fields(out), " "); err != nil || got != strings.Join(want, " ") {
			t.Errorf("%s: %v, %s, want %v", target, err, got, want)
		}
	}
	ir.PlantRingDoubleNatural = true
	out, err := buildAndRun(t, src, "go", "")
	ir.PlantRingDoubleNatural = false
	if err == nil && strings.Join(strings.Fields(out), " ") == strings.Join(want, " ") {
		t.Error("with the high digit read as a natural's it answers right still")
	}
}

// A READING THAT FAILS TAKES ITS DEFINITIONS WITH IT (ir/relate.go; relkey-2026-12-15): the relational decision, reading a guard's other side past its node budget, kept what an ascription on the way had
// defined, its operand read as 0 and said to be in its fact, false; from it a residue mod 2^65 of a value past 2^190 was proven in the word, its interval empty, and the loop gave the constant 0 on Go and
// windows. Found by the residues' random programs, on 2026-12-15.
func TestAFailedReadingTakesItsDefinitions(t *testing.T) {
	const src = `use io
fn f0(n ∈ 0..4, a ∈ 0..2^64-1, c ∈ -2^63..2^63-1) () {
    s = loop i = 0, s = 20 { i >= n -> s; else -> again(i + 1, ((((130079776020718046 + a) - (18446744073709551615 * 16346792430549468095978799974052207375)) - ((i - a) + (s * 18446744073709551615))) mod 2^65)) }
    io.print_int((s >> 26) mod 2^54)
    io.print_int((s >> 80) mod 2^12)
    io.print_int((s >> 109) mod 2^17)
    ()
}
export fn main() () {
    loop q = 0 {
        q >= 4 -> ()
        else -> {
            a = if q == 0 { 0 } else { if q == 1 { 18446744073709551615 } else { if q == 2 { 12345678901234567 } else { 9223372036854775808 } } }
            c = if q == 0 { (0 - 9223372036854775808) } else { if q == 1 { 9223372036854775807 } else { if q == 2 { (0 - 1) } else { 77 } } }
            f0(q + 1, a, c)
            again(q + 1)
        }
    }
}
`
	M, _ := new(big.Int).SetString("18446744073709551615", 10)
	K, _ := new(big.Int).SetString("16346792430549468095978799974052207375", 10)
	MK := new(big.Int).Mul(M, K)
	var want []string
	for q, a := range []*big.Int{new(big.Int), M, big.NewInt(12345678901234567), pow2(63)} {
		s := big.NewInt(20)
		for i := 0; i <= q; i++ {
			x := new(big.Int).Add(big.NewInt(130079776020718046), a)
			x.Sub(x, MK)
			x.Sub(x, new(big.Int).Add(new(big.Int).Sub(big.NewInt(int64(i)), a), new(big.Int).Mul(s, M)))
			s = x.Mod(x, pow2(65))
		}
		for _, sh := range [][2]int{{26, 54}, {80, 12}, {109, 17}} {
			want = append(want, new(big.Int).Mod(new(big.Int).Rsh(s, uint(sh[0])), pow2(sh[1])).String())
		}
	}
	run := func(target string) string {
		out, err := buildAndRun(t, src, target, "")
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		return strings.Join(strings.Fields(out), " ")
	}
	for _, target := range []string{"go", "windows"} {
		if got := run(target); got != strings.Join(want, " ") {
			t.Errorf("%s: %s, want %v", target, got, want)
		}
	}
	ir.PlantFailedDefsKept = true
	got := run("go")
	ir.PlantFailedDefsKept = false
	if got == strings.Join(want, " ") {
		t.Error("with a failed reading's definitions kept, the answers are right: the test sees nothing")
	}
}

// AN OPERATION COMPUTED ON RESIDUES KEEPS THE VERDICT IT WAS GIVEN ON THE INTEGERS (unprovenresidue-2026-12-29). Of n in the unsigned word and past the signed one, a ring's operation or a
// bit's whose result nothing puts in a word was written on the residues and ascribed the word, "proven before": n + k answered 2^63 + 11 - 2^64, and under -checked too. Refused now, both ways,
// and what is proven answers the integers' own number.
func TestAnUnprovenResidueIsRefused(t *testing.T) {
	planted.Beside(t)
	const refused = ""
	src := func(n, e string) string {
		return "use go\nuse go/fmt\nuse time\nexport fn main() {\n    a = if time.unix() < 0 { 7 } else { 2^63 - 1 }\n    k = if time.unix() < 0 { 0 - 5 } else { 11 }\n    n = " + n +
			"\n    ignore(fmt.Println(" + e + "))\n}\n"
	}
	const next, twice, last = "if a >= 100 { a + 1 } else { 6 }", "2 * a", "if a >= 100 { 2^64 - 5 } else { 2^64 - 1 }"
	for _, c := range []struct{ n, e, is string }{
		{next, "n - k", refused}, {next, "n * k", refused},
		{twice, "~n", refused}, {twice, "n ⊕ k", refused}, {twice, "n - 2^62", refused},
		{last, "n + n", refused}, {last, "n << 1", refused}, {last, "n * 3", refused}, {last, "0 - n", refused}, {last, "~n", refused},
		// proven, though the residues are other integers
		{next, "n + 11", "9223372036854775819"}, {next, "n + k - 2^63", "11"}, {next, "n - 2^62", "4611686018427387904"}, {last, "n - 2^63", "9223372036854775803"}, {twice, "n + 1 - n", "1"},
	} {
		want := c.is
		if want == refused {
			want = "!cannot be proven to stay inside the word"
		}
		if got, ok := answeredOn(t, src(c.n, c.e), want, "go"); !ok {
			t.Errorf("%s of n = %s: %s; want %q", c.e, c.n, got, want)
		}
	}
	if _, err := buildChecked(t, src(next, "n - k"), "go"); err == nil || !strings.Contains(err.Error(), "neither proven nor trapped") {
		t.Errorf("under -checked n - k is neither trapped nor refused: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantResidueTakenForProven, src(last, "n + n"), "!cannot be proven to stay inside the word", "go")
	withFault(t, &ir.PlantResidueTakenForProven, src(twice, "~n"), "!cannot be proven to stay inside the word", "go")
}
