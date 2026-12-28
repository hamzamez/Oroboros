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

// A FIT IS OWED WHERE A VALUE IS READ (ir/demand.go, ADR 0239 item 3), run: terms of + − · whose intermediates pass every word and whose value is small, since what was added is taken away again in another order, at the ends of their
// sets. The meaning is math/big's, of the same term, and no word is in it.

type rterm struct {
	text string
	val  func(env []*big.Int) *big.Int
}

func ringTerm(r *rand.Rand, d int) rterm {
	if d == 0 || r.Intn(6) == 0 {
		if r.Intn(5) == 0 {
			k := []int64{2, 3, 1000, 1 << 31}[r.Intn(4)]
			return rterm{fmt.Sprint(k), func([]*big.Int) *big.Int { return big.NewInt(k) }}
		}
		i := r.Intn(3)
		return rterm{string("abc"[i]), func(e []*big.Int) *big.Int { return e[i] }}
	}
	x, y := ringTerm(r, d-1), ringTerm(r, d-1)
	return ringOp([]string{"+", "-", "*"}[r.Intn(3)], x, y)
}

func ringOp(op string, x, y rterm) rterm {
	f := map[string]func(z, a, b *big.Int) *big.Int{"+": (*big.Int).Add, "-": (*big.Int).Sub, "*": (*big.Int).Mul}[op]
	return rterm{"(" + x.text + " " + op + " " + y.text + ")", func(e []*big.Int) *big.Int { return f(new(big.Int), x.val(e), y.val(e)) }}
}

// cancels is t − t' + s, t' the term t written another way, s a word's.
func cancels(r *rand.Rand) rterm {
	x, y, z := ringTerm(r, 1), ringTerm(r, 1), ringTerm(r, 1)
	var t, u rterm
	switch r.Intn(4) {
	case 0: // a product over a sum
		t, u = ringOp("*", x, ringOp("+", y, z)), ringOp("+", ringOp("*", x, y), ringOp("*", x, z))
	case 1: // and over a difference
		t, u = ringOp("*", ringOp("-", y, z), x), ringOp("-", ringOp("*", y, x), ringOp("*", z, x))
	case 2: // a sum's order
		t, u = ringOp("+", ringOp("-", x, y), z), ringOp("+", z, ringOp("-", x, y))
	default: // the square of a sum
		t = ringOp("*", ringOp("+", x, y), ringOp("+", x, y))
		u = ringOp("+", ringOp("+", ringOp("*", x, x), ringOp("*", ringOp("*", x, y), rterm{"2", func([]*big.Int) *big.Int { return big.NewInt(2) }})), ringOp("*", y, y))
	}
	leaf := ringTerm(r, 0)
	// the term from either arm of a choice, written both ways, or by a name with a set said of it: a join of residues, and a name of one (ir/demand.go)
	switch r.Intn(4) {
	case 0:
		return rterm{"{ x = if a < c { " + t.text + " } else { " + u.text + " }; x - " + u.text + " + " + leaf.text + " }", leaf.val}
	case 1:
		return rterm{"{ x ∈ Int = " + t.text + "; x - " + u.text + " + " + leaf.text + " }", leaf.val}
	}
	if r.Intn(2) == 0 {
		return ringOp("+", ringOp("-", t, u), leaf)
	}
	return ringOp("-", ringOp("+", leaf, t), u)
}

// ringTerms is the first n terms of a seed.
func ringTerms(seed int64, n int) (ts []rterm) {
	r := rand.New(rand.NewSource(seed))
	for range n {
		ts = append(ts, cancels(r))
	}
	return ts
}

// ringProgram is one program of the terms, a function each, each at each point, and the answers.
func ringProgram(ts []rterm) (string, []string) {
	points := [][3]int64{{0, 1, 0}, {1<<63 - 1, 1<<40 - 1, -(1 << 62)}, {1<<63 - 1, 1, 1 << 62}, {12345678901234567, 1 << 39, -7}, {1 << 62, 1<<40 - 1, 1 << 62}}
	var b strings.Builder
	b.WriteString("use io\n")
	for k, t := range ts {
		fmt.Fprintf(&b, "fn f%d(a ∈ 0..2^63-1, b ∈ 1..2^40, c ∈ -2^62..2^62) (Int) { %s }\n", k, t.text)
	}
	b.WriteString("export fn main() () {\n    loop q = 0 {\n        q >= " + fmt.Sprint(len(points)) + " -> ()\n        else -> {\n")
	for i, v := range []string{"a", "b", "c"} {
		text := fmt.Sprintf("(%d)", points[len(points)-1][i])
		for q := len(points) - 2; q >= 0; q-- {
			p := fmt.Sprint(points[q][i])
			if points[q][i] < 0 {
				p = "0 - " + p[1:]
			}
			text = fmt.Sprintf("if q == %d { %s } else { %s }", q, p, text)
		}
		fmt.Fprintf(&b, "            %s = %s\n", v, text)
	}
	for k := range ts {
		fmt.Fprintf(&b, "            io.print_int(f%d(a, b, c))\n", k)
	}
	b.WriteString("            again(q + 1)\n        }\n    }\n}\n")
	var want []string
	for _, p := range points {
		env := []*big.Int{big.NewInt(p[0]), big.NewInt(p[1]), big.NewInt(p[2])}
		for _, t := range ts {
			want = append(want, t.val(env).String())
		}
	}
	return b.String(), want
}

func ringWrong(t *testing.T, target string, seed int64, ts []rterm) (wrong []string) {
	t.Helper()
	n := len(ts)
	src, want := ringProgram(ts)
	out, err := buildAndRun(t, src, target, "")
	if err != nil {
		t.Fatalf("%s, seed %d: %.1200s\n%s", target, seed, err, src)
	}
	got := strings.Fields(out)
	for i, w := range want {
		if i >= len(got) || got[i] != w {
			wrong = append(wrong, fmt.Sprintf("%s, seed %d, f%d at point %d: want %s, got %.60v", target, seed, i%n, i/n, w, got[min(i, len(got)-1):min(i+1, len(got))]))
		}
	}
	return wrong
}

func TestATermOfTheRingIsItsValue(t *testing.T) {
	planted.Beside(t)
	seed, rounds := planted.Seed(t)%(1<<40), 1
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if v, err := strconv.Atoi(os.Getenv("ORO_SEEDS")); err == nil {
		rounds = v
	}
	n := planted.Sample(25)
	for k := 0; k < rounds; k++ {
		for _, target := range []string{"go", "windows"} {
			for _, w := range ringWrong(t, target, seed+int64(k), ringTerms(seed+int64(k), n)) {
				t.Error(w)
			}
		}
	}
	t.Logf("%d terms from seed %d", n*rounds, seed)
	if planted.Due(t) {
		ir.PlantRingReadByAny = true
		defer func() { ir.PlantRingReadByAny = false }()
		out, err := buildAndRun(t, "use io\nfn f(a ∈ 0..2^63-1, b ∈ 1..2^40) (Int) { x = a * b; if x > 2^62 { x - x + 1 } else { 0 } }\n"+
			"export fn main() () { loop q = 0 { q >= 3 -> (); else -> { io.print_int(f(2^62 + q, q + 8)); again(q + 1) } } }\n", "go", "")
		if err == nil && strings.Join(strings.Fields(out), " ") == "1 1 1" {
			t.Error("with a product read by a comparison in the ring, its answer is to be wrong")
		}
	}
}

// A REMAINDER AND A QUOTIENT BY A WORD OF THE RUN, of any sign and any size, of a product past the word and of an integer of any size (ir/fit.go, ir/big.go): refused on windows until 2026-12-14 where the divisor was no constant.
func TestARemainderByAWordOfTheRun(t *testing.T) {
	t.Parallel()
	const src = "use io\nfn p(a ∈ 0..2^63-1, w ∈ 1..2^63-1) (Int) { (a * 3) % w }\nfn s(a ∈ -2^62..2^62, b ∈ -2^62..2^62, w ∈ 1..2^62) (Int) { (a * b) % w }\n" +
		"fn g(n ∈ 0..9, k ∈ 1..9) (Int) { b = k * 10^40 + 7; b % ((n - k) * (n - k) + 3) }\nfn h(n ∈ 0..4) (Int) { b = 0 - n * 10^40 - 7; b % (n - 5) + b / (n - 5) }\n" +
		"export fn main() () { loop q = 0 { q >= 4 -> (); else -> { io.print_int(p(2^63 - 1 - q, 2^62 + q)); io.print_int(s(0 - 2^62 + q, 2^61 + 7, 2^40 + q)); " +
		"io.print_int(g(q + 3, q + 1)); io.print_int(h(q)); again(q + 1) } } }\n"
	var want []string
	b := func(n int64) *big.Int { return big.NewInt(n) }
	mul := func(x, y *big.Int) *big.Int { return new(big.Int).Mul(x, y) }
	add := func(x, y *big.Int) *big.Int { return new(big.Int).Add(x, y) }
	e40 := new(big.Int).Exp(b(10), b(40), nil)
	for q := int64(0); q < 4; q++ {
		want = append(want, new(big.Int).Rem(mul(b(1<<63-1-q), b(3)), b(1<<62+q)).String(), new(big.Int).Rem(mul(b(-1<<62+q), b(1<<61+7)), b(1<<40+q)).String(),
			new(big.Int).Rem(add(mul(b(q+1), e40), b(7)), b(2*2+3)).String())
		x, y := new(big.Int).Neg(add(mul(b(q), e40), b(7))), b(q-5)
		want = append(want, add(new(big.Int).Rem(x, y), new(big.Int).Quo(x, y)).String())
	}
	for _, target := range []string{"go", "windows"} {
		if out, err := buildAndRun(t, src, target, ""); err != nil || strings.Join(strings.Fields(out), " ") != strings.Join(want, " ") {
			t.Errorf("%s: %v, %v\nwant %v", target, strings.Fields(out), err, want)
		}
	}
}

// A RESIDUE IS NO VALUE TO RELATE (wrong-answers.md, 2026-12-21): the terms of seed 263022816689, where x − y + b, x and y one value
// 1000 + a past the signed word, answered 2⁶⁴ + b on Go and windows. The demand held a part of y as a residue and wrote it back by
// u64-of, which the relational analysis read as the identity: the residue's term, whose fact is the signed word, "proved" y inside
// it, y was taken into the big integer by the signed word's conversion, and x − y was 2⁶⁴. u64-of is the identity only on 0..2⁶³−1.
// With the conversion read through whatever its argument, as before, the wrong answer comes back.
func TestAResidueIsNoValueToRelate(t *testing.T) {
	planted.Beside(t)
	const seed = 263022816689
	ts := ringTerms(seed, 25)
	one := ts[15:16] // the term that was wrong, asked in every run; the 24 others at night
	if planted.Sample(len(ts)) < len(ts) {
		ts = one
	}
	for _, target := range []string{"go", "windows"} {
		for _, w := range ringWrong(t, target, seed, ts) {
			t.Error(w)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantResidueReadThrough = true
	defer func() { ir.PlantResidueReadThrough = false }()
	if len(ringWrong(t, "go", seed, one)) == 0 {
		t.Error("with a residue read through, the term answers right: the test cannot see the wrong answer")
	}
}
