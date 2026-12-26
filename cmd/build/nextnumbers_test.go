package build

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// NUMBERS: int's gcd, lcm, Bezout and root, lib/next's numeral, residue, ratio, random, matrix and units, each held on random values to math/big or to a plain definition written here (relateHolds: three targets, and a fault for
// each, which must be seen). What a function proves of itself is asked by changing its claim or its proof, and the refusal's reason is read (TestWhatTheNumbersClaimIsProven).

// words draws as the programs do: one of up to 62 bits, its size a draw too.
func (d *draws) word() int64 {
	a, b, k := d.to(1<<24), d.to(1<<24), d.to(48)
	return (a<<24 + b) >> k
}

// A loop whose rounds are not known while compiling: so all the compiler knows of the word is its bounds, as of a number read, and not the products it came by.
const wording = drawing + `
fn word(s0 ∈ 1..2147483646) (v ∈ 0..2^48-1, s ∈ 1..2147483646) {
    (v, s1) = loop j = 0, v = 0, s = s0 invariant 0 <= j && 1 <= s && s <= 2147483646 { j >= 2 + s0 / 2^31 -> (v, s); else -> { s1 = next(s); again(j + 1, (v * 2^24 + s1 / 64 % 2^24) mod 2^48, s1) } }
    s2 = next(s1)
    (v >> (s2 / 64 % 48), s2)
}
`

const intProgram = `use int
use next/numeral
use io
` + drawing + `
// the k-th draw's two numbers, a loop of its own for each function: what is proven of one is then no weight on the next
fn each(show) {
    ignore(loop k = 0, s0 = SEED { k >= 60 -> s0; else -> { x = next(s0); y = next(x); show(x >> (k % 31), y >> (k * 7 % 31), k % 50 + 2); again(k + 1, y) } })
}
// and of 70 bits
fn wide(show) { ignore(loop k = 0, s0 = SEED { k >= 60 -> s0; else -> { x = next(s0); y = next(x); show(x * 2^40, y * 2^30, k % 50 + 2); again(k + 1, y) } }) }
export fn main() {
    io.print_line(decimal(int.gcd(0, 0)) ++ decimal(int.gcd(0, 5)) ++ decimal(int.gcd(5, 0)) ++ decimal(int.lcm(0, 0)) ++ decimal(int.lcm(0, 5)) ++ decimal(int.root(0)) ++ decimal(len(numeral.digits(0, 2))))
    each(fn(a, b, c) { io.print_line(decimal(int.gcd(a, b))) })
    each(fn(a, b, c) { io.print_line(decimal(int.lcm(a, b))) })
    each(fn(a, b, c) { (g, s, t) = int.bezout(a, b); io.print_line(decimal(g) ++ " " ++ decimal(a * s + b * t)) })
    each(fn(a, b, c) { io.print_line(decimal(int.root(a))) })
    each(fn(a, b, c) { row_of(numeral.digits(a, c)) })
    each(fn(a, b, c) { io.print_line(decimal(numeral.read(numeral.digits(a, c), c))) })
    wide(fn(a, b, c) { io.print_line(decimal(int.gcd(a, b))) })
    wide(fn(a, b, c) { io.print_line(decimal(int.root(a))) })
    wide(fn(a, b, c) { row_of(numeral.digits(a, c)) })
}
`

func TestIntsFunctionsAreMathBigs(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	var w [9]strings.Builder
	digits := func(n *big.Int, base int64) string {
		var ds []int64
		for n, r := new(big.Int).Set(n), new(big.Int); n.Sign() > 0; {
			n.QuoRem(n, big.NewInt(base), r)
			ds = append(ds, r.Int64())
		}
		return written(ds)
	}
	draw := func() int64 {
		d.s = d.s * 48271 % 2147483647
		return d.s
	}
	for k := range 60 {
		x, y := draw(), draw()
		a, b, base := big.NewInt(x>>(k%31)), big.NewInt(y>>(k*7%31)), int64(k%50+2)
		g, l := new(big.Int).GCD(nil, nil, a, b), new(big.Int)
		if g.Sign() > 0 {
			l.Mul(l.Quo(a, g), b)
		}
		fmt.Fprintln(&w[0], g)
		fmt.Fprintln(&w[1], l)
		fmt.Fprintln(&w[2], g, g)
		fmt.Fprintln(&w[3], new(big.Int).Sqrt(a))
		w[4].WriteString(digits(a, base))
		fmt.Fprintln(&w[5], a)
		a, b = new(big.Int).Lsh(big.NewInt(x), 40), new(big.Int).Lsh(big.NewInt(y), 30)
		fmt.Fprintln(&w[6], new(big.Int).GCD(nil, nil, a, b))
		fmt.Fprintln(&w[7], new(big.Int).Sqrt(a))
		w[8].WriteString(digits(a, base))
	}
	want := "0550000\n"
	for i := range w {
		want += w[i].String()
	}
	src := strings.ReplaceAll(intProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want, "numeral.oro", [2]string{"again(i + 1, n + t[i] * p, b * p)", "again(i + 1, n + t[i] * p, b + p)"})
}

const moduloProgram = `use next/residue
use io
` + wording + `
export fn main() {
    ignore(loop k = 0, s0 = SEED {
        k >= 40 -> s0
        else -> {
            (x, s1) = word(s0)
            (y, s2) = word(s1)
            (z, s3) = word(s2)
            (u, s4) = word(s3)
            // a third of the moduli are just below 2^63, where a sum of two passes the word
            n = if k % 3 == 0 { 2^63 - 1 - z % 1000 } else { z + 2 }
            a = (x * 32768 + u % 32768) % n
            b = (y * 32768 + u / 32768 % 32768) % n
            io.print_line(decimal(residue.plus(a, b, n)) ++ " " ++ decimal(residue.minus(a, b, n)) ++ " " ++ decimal(residue.times(a, b, n)) ++ " " ++
                decimal(residue.power(a, u, n)) ++ " " ++ decimal(residue.inverse(a, n)))
            again(k + 1, s4)
        }
    })
}
`

func TestArithmeticModuloNIsMathBigs(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	var w strings.Builder
	for k := range 40 {
		x, y, z, u := d.word(), d.word(), d.word(), d.word()
		n := big.NewInt(z + 2)
		if k%3 == 0 {
			n.SetInt64(1<<63 - 1 - z%1000)
		}
		mod := func(v *big.Int) *big.Int { return v.Mod(v, n) }
		a, b := mod(big.NewInt(x*32768+u%32768)), mod(big.NewInt(y*32768+u/32768%32768))
		inv := new(big.Int)
		if inv.ModInverse(a, n) == nil {
			inv = new(big.Int)
		}
		fmt.Fprintln(&w, mod(new(big.Int).Add(a, b)), mod(new(big.Int).Sub(a, b)), mod(new(big.Int).Mul(a, b)), new(big.Int).Exp(a, big.NewInt(u), n), inv)
	}
	relateHolds(t, strings.Replace(moduloProgram, "SEED", fmt.Sprint(seed), 1), w.String(), "residue.oro")
}

const primeProgram = `use next/residue
use io
` + wording + `
fn told(n ∈ 1..2^63-1) () {
    (t, m) = residue.factors(n)
    // their product, how many of them are prime, and how many they are
    (p, c) = loop i = 0, p = 1, c = 0 invariant 0 <= i { i >= m -> (p, c); else -> { q = t[i]; again(i + 1, p * q, if q > 0 && q < 2^63 && residue.prime(q) { c + 1 } else { c }) } }
    ignore(io.print_line(decimal(p) ++ " " ++ decimal(c) ++ " " ++ decimal(m) ++ (if m == 1 { " prime" } else { "" })))
}
export fn main() {
    // products of primes that pass for a prime to the first few bases: 561; the least that do to 2; 2 3; 2 3 5; … 2 to 23 (OEIS A014233)
    known = array { 1, 2, 4, 37, 41, 1681, 561, 2047, 1373653, 25326001, 3215031751, 2152302898747, 3474749660383, 341550071728321, 3825123056546413051, 9223372036854775783, 9223372036854775807 }
    ignore(loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 77 -> s0
        else -> {
            (x, s1) = if k < 17 { (0, s0) } else { word(s0) }
            told(if k < 17 { known[k] } else { x + 1 })
            again(k + 1, s1)
        }
    })
}
`

func TestAPrimeIsDecidedAndANumberParted(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	var w strings.Builder
	for k := range 77 {
		var n int64
		if k < 17 {
			n = []int64{1, 2, 4, 37, 41, 1681, 561, 2047, 1373653, 25326001, 3215031751, 2152302898747, 3474749660383, 341550071728321, 3825123056546413051, 9223372036854775783, 9223372036854775807}[k]
		} else {
			n = d.word() + 1
		}
		count := 0
		for m, p := n, int64(2); m > 1; p++ {
			if big.NewInt(m).ProbablyPrime(0) { // of 64 bits, decided (math/big)
				count++
				break
			}
			for m%p != 0 {
				p++
			}
			for m%p == 0 {
				count, m = count+1, m/p
			}
		}
		fmt.Fprintf(&w, "%d %d %d", n, count, count)
		if count == 1 {
			w.WriteString(" prime")
		}
		w.WriteString("\n")
	}
	relateHolds(t, strings.Replace(primeProgram, "SEED", fmt.Sprint(seed), 1), w.String(), "residue.oro",
		[2]string{"            i >= 12 -> true\n            passes(", "            i >= 4 -> true\n            passes("}) // 3215031751 passes for 2, 3, 5 and 7
}

const ratioProgram = `use next/ratio
use io
` + wording + `
fn fraction(x, y) { ratio.of(if x % 3 == 0 { -(x / 3) } else { x }, if y % 5 == 0 { -(y / 5) - 1 } else { y + 1 }) }
export fn main() {
    ignore(loop k = 0, s0 = SEED, a = ratio.whole(0) invariant a.d >= 1 {
        k >= 40 -> s0
        else -> {
            (x, s1) = word(s0)
            (y, s2) = word(s1)
            b = if k % 7 == 6 { a } else { fraction(x, y) }
            c = if b.n == 0 { a } else { ratio.over(a, b) }
            io.print_line(ratio.text(ratio.plus(a, b)) ++ " " ++ ratio.text(ratio.minus(a, b)) ++ " " ++ ratio.text(ratio.times(a, b)) ++ " " ++ ratio.text(c) ++ " " ++
                ratio.text(ratio.less_times(a, b, b)) ++ (if ratio.less(a, b) { " less" } else { "" }) ++ (if ratio.equal(a, b) { " equal" } else { "" }))
            again(k + 1, s2, if k % 5 == 4 { b } else { ratio.plus(a, b) })
        }
    })
}
`

func TestAFractionIsMathBigs(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	var w strings.Builder
	a := new(big.Rat)
	for k := range 40 {
		x, y := d.word(), d.word()
		if x%3 == 0 {
			x = -(x / 3)
		}
		if y%5 == 0 {
			y = -(y / 5) - 1
		} else {
			y++
		}
		b := new(big.Rat).SetFrac(big.NewInt(x), big.NewInt(y))
		if k%7 == 6 {
			b.Set(a)
		}
		c := new(big.Rat).Set(a)
		if b.Sign() != 0 {
			c.Quo(a, b)
		}
		n := func() *big.Rat { return new(big.Rat) }
		fmt.Fprint(&w, n().Add(a, b).RatString(), " ", n().Sub(a, b).RatString(), " ", n().Mul(a, b).RatString(), " ", c.RatString(), " ", n().Sub(a, n().Mul(b, b)).RatString())
		if a.Cmp(b) < 0 {
			w.WriteString(" less")
		}
		if a.Cmp(b) == 0 {
			w.WriteString(" equal")
		}
		w.WriteString("\n")
		if k%5 == 4 {
			a = b
		} else {
			a = n().Add(a, b)
		}
	}
	relateHolds(t, strings.Replace(ratioProgram, "SEED", fmt.Sprint(seed), 1), w.String(), "ratio.oro",
		[2]string{"short(a.n * b.d - b.n * a.d, a.d * b.d)", "short(a.n * b.d - b.n, a.d * b.d)"})
}

const randomProgram = `use next/random
use io
` + drawing + `
export fn main() {
    loop i = 0, s = record { a : 1, b : 2, c : 3, d : 4 } { i >= 10 -> (); else -> { (x, s1) = random.next(s); io.print_line(decimal(x)); again(i + 1, s1) } }
    ignore(loop n = 1, s = random.seed(SEED * 2^31 + 5) invariant 1 <= n {
        n > 40 -> s
        else -> {
            (p, s1) = random.order(n, s)
            row_of(p)
            (x, s2) = random.below(2^31 + n, s1)
            io.print_line(decimal(x))
            again(n + 1, s2)
        }
    })
}
`

// xoshiro is xoshiro128**, from https://prng.di.unimi.it/xoshiro128starstar.c
type xoshiro [4]uint32

func (s *xoshiro) next() uint32 {
	rotl := func(x uint32, k int) uint32 { return x<<k | x>>(32-k) }
	r, t := rotl(s[1]*5, 7)*9, s[1]<<9
	s[2] ^= s[0]
	s[3] ^= s[1]
	s[1] ^= s[2]
	s[0] ^= s[3]
	s[2] ^= t
	s[3] = rotl(s[3], 11)
	return r
}

func (s *xoshiro) below(n uint64) int64 {
	q := (1 << 32) / n
	for {
		if y := uint64(s.next()) / q; y < n {
			return int64(y)
		}
	}
}

func TestRandomNumbersAreXoshirosAndAShuffleKnuths(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	var w strings.Builder
	s := &xoshiro{1, 2, 3, 4}
	for range 10 {
		fmt.Fprintln(&w, s.next())
	}
	stir := func(x uint32) uint32 {
		x = (x ^ x>>16) * 0x85ebca6b
		x = (x ^ x>>13) * 0xc2b2ae35
		return x ^ x>>16
	}
	n := uint64(seed)<<31 + 5
	s = &xoshiro{stir(uint32(n)), stir(uint32(n>>32) ^ 0x9e3779b9), stir(uint32(n) ^ 0x3c6ef372), 0xdaa66d2b}
	for n := 1; n <= 40; n++ {
		p := make([]int64, n)
		for i := range p {
			p[i] = int64(i)
		}
		for i := n - 1; i > 0; i-- {
			j := s.below(uint64(i) + 1)
			p[i], p[j] = p[j], p[i]
		}
		w.WriteString(written(p))
		fmt.Fprintln(&w, s.below(1<<31+uint64(n)))
	}
	relateHolds(t, strings.Replace(randomProgram, "SEED", fmt.Sprint(seed), 1), w.String(), "random.oro",
		[2]string{"turned(d, 11)", "turned(d, 12)"}, [2]string{"q = 2^32 / n", "q = 2^32 / n / 2 + 1"})
}

const matrixProgram = `use next/matrix
use next/residue
use io
` + wording + `
P = 10007
R = matrix.ring(0, 1, fn(a, b) { (a + b) mod P }, fn(a, b) { a * b mod P })
F = matrix.field(R, fn(a) { a == 0 }, fn(c, x, y) { (c + (P - x) * y) mod P }, fn(a, b) { a * residue.inverse(b mod P, P) mod P })
fn drawn(rows, cols, s0) {
    var t := array { 0 : _ ∈ 0..rows * cols - 1 }
    s = loop i = 0, s = s0 invariant 0 <= i { i >= rows * cols -> s; else -> { (x, s1) = word(s); t[i] := if x % 3 == 0 { 0 } else { x mod P }; again(i + 1, s1) } }
    (record { rows : rows, cols : cols, t : alloc(t) }, s)
}
export fn main() {
    ignore(loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 12 -> s0
        else -> {
            n = 1 + k % 5
            m = 1 + k % 4
            (a, s1) = drawn(n, m, s0)
            (b, s2) = drawn(m, n, s1)
            c = matrix.times(R, a, b)
            row_of(c.t)
            row_of(matrix.power(R, c, k).t)
            (e, rank) = matrix.reduced(F, a)
            row_of(e.t)
            io.print_line(decimal(rank))
            again(k + 1, s2)
        }
    })
}
`

func TestAMatrixIsItsRowsAndColumns(t *testing.T) {
	t.Parallel()
	const p = 10007
	seed := relateSeed(t)
	d := &draws{seed}
	var w strings.Builder
	drawn := func(n int) []int64 {
		x := make([]int64, n)
		for i := range x {
			if v := d.word(); v%3 != 0 {
				x[i] = v % p
			}
		}
		return x
	}
	times := func(a, b []int64, rows, mid, cols int) []int64 { // each number a row times a column
		c := make([]int64, rows*cols)
		for i := range rows {
			for j := range cols {
				for k := range mid {
					c[i*cols+j] += a[i*mid+k] * b[k*cols+j]
				}
				c[i*cols+j] %= p
			}
		}
		return c
	}
	for k := range 12 {
		n, m := 1+k%5, 1+k%4
		a, b := drawn(n*m), drawn(m*n)
		c := times(a, b, n, m, n)
		w.WriteString(written(c))
		pow := make([]int64, n*n)
		for i := range n {
			pow[i*n+i] = 1
		}
		for range k {
			pow = times(pow, c, n, n, n)
		}
		w.WriteString(written(pow))
		rank := 0
		for j := 0; j < m && rank < n; j++ {
			up := rank
			for up < n && a[up*m+j] == 0 {
				up++
			}
			if up == n {
				continue
			}
			inv := new(big.Int).ModInverse(big.NewInt(a[up*m+j]), big.NewInt(p)).Int64()
			for q := range m {
				a[up*m+q], a[rank*m+q] = a[rank*m+q], a[up*m+q]*inv%p
			}
			for i := range n {
				if x := a[i*m+j]; i != rank {
					for q := range m {
						a[i*m+q] = (a[i*m+q] + (p-x)*a[rank*m+q]) % p
					}
				}
			}
			rank++
		}
		w.WriteString(written(a))
		fmt.Fprintln(&w, rank)
	}
	relateHolds(t, strings.Replace(matrixProgram, "SEED", fmt.Sprint(seed), 1), w.String(), "matrix.oro",
		[2]string{"loop k = j invariant j <= k", "loop k = j + 1 invariant j <= k"})
}

// TestWhatTheNumbersClaimIsProven changes a claim or a step of its proof, one at a time, and reads the refusal: a claim that is false is refused, and so is a true one whose proof is taken away.
func TestWhatTheNumbersClaimIsProven(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	const (
		gcd   = "use int\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { int.gcd(a, b) }\n"
		bez   = "use int\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { (g, s, t) = int.bezout(a, b); g + s + t }\n"
		lcm   = "use int\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { int.lcm(a, b) }\n"
		root  = "use int\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { int.root(a) }\n"
		digit = "use next/numeral\nfn f(a ∈ 1..1000, b ∈ 2..1000) (Int) { len(numeral.digits(a, b)) }\n"
		inv   = "use next/residue\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { residue.inverse(a, 1009) }\n"
		pow   = "use next/residue\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { residue.power(a, b, 1009) }\n"
		frac  = "use next/ratio\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { ratio.of(a, b).n }\n"
		mix   = "use next/random\nfn f(a ∈ 1..1000, b ∈ 1..1000) (Int) { (p, s) = random.order(a, random.seed(b)); p[0] }\n"
		asked = "use io\nexport fn main() { loop a = 1 { a > 9 -> (); else -> { io.print_line(decimal(f(a, a + 1))); again(a + 1) } } }\n"
	)
	lib := func(file, from, to string) string {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "next", file)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), from); n != 1 {
			t.Errorf("%s has %q %d times, and the change is of one", file, from, n)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	for _, use := range []string{gcd, bez, lcm, root, digit, inv, pow, frac, mix} {
		if got := relateRun(t, "../../lib", use+asked, "go"); strings.HasPrefix(got, "refused: ") {
			t.Fatalf("the library as it is: %s%s", use, got)
		}
	}
	for _, f := range []struct{ use, file, from, to, says string }{
		{gcd, "../int.oro", "ensure rest(common(a, b), d) == 0 {", "ensure rest(common(a, b) + 1, d) == 0 {", "does not establish"},
		{gcd, "../int.oro", "        assert takes(d, b / a, a, b)\n", "", "does not"},
		{bez, "../int.oro", "        x <= 0 -> (y, u, v)\n", "        x <= 0 -> (y, u, v + 1)\n", "does not establish"},
		{lcm, "../int.oro", "assert shared(a, b, g); a / g * b", "assert shared(a, b, g); a * b", "does not establish"},
		{root, "../int.oro", "            again((r + n / r) / 2)\n", "            again((r + n / r) / 2 - 1)\n", "invariant does not hold"},
		{digit, "numeral.oro", "t[i] := int.rest(m, b)", "t[i] := m / b", "invariant does not hold"},
		{inv, "residue.oro", "        k == 0 -> n - c\n", "        k == 1 -> n - c\n", "does not"},
		{pow, "residue.oro", "        assert halves(h - 1, int.rest(u * int.rest(b * b, n), n), b, n)\n", "", "does not"},
		{frac, "ratio.oro", "    assert parted(a, b, g, int.common(a / g, b / g))\n", "", "does not establish"},
		{mix, "random.oro", "    assert sort.exchanged(was, a, i, j, n)\n", "", "does not"},
		{mix, "random.oro", "ensure (x / q == y ⇔ y * q <= x && x < y * q + q)", "ensure (x / q == y ⇔ y * q <= x && x <= y * q + q)", "does not establish"},
	} {
		if got := relateRun(t, lib(f.file, f.from, f.to), f.use+asked, "go"); !strings.HasPrefix(got, "refused: ") || !strings.Contains(got, f.says) {
			t.Errorf("%s with %q for %q: %.300s", f.file, f.to, f.from, got)
		}
	}
}

// TestAUnitIsKept: a sum of two units is refused for that and nothing else, and one of the same is the numbers' own.
func TestAUnitIsKept(t *testing.T) {
	t.Parallel()
	const src = `use next/units
use io
export fn main() {
    v = units.over(units.metres(100), units.seconds(10))
    e = units.times(units.kilograms(80), units.times(v, v))
    io.print_line(if units.in(units.plus(e, WHAT), units.joules(1)) == 8500 { "8500 J" } else { "not" })
}
`
	if got := relateRun(t, "../../lib", strings.Replace(src, "WHAT", "units.joules(500)", 1), "go"); got != "8500 J\n" {
		t.Errorf("a sum of energies: %q", got)
	}
	if got := relateRun(t, "../../lib", strings.Replace(src, "WHAT", "units.newtons(500)", 1), "go"); !strings.HasPrefix(got, "refused: ") || !strings.Contains(got, "alike") {
		t.Errorf("an energy and a force are added: %q", got)
	}
}
