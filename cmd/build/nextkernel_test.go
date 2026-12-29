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

// WHAT A MATRIX TAKES TO NOTHING: next/exact's kernel, whose rows are held to be the one basis of { x ∈ ℤⁿ : a · x = 0 } of its shape, by a judge that shares nothing with it.

const kernelPrinted = `
fn printed(k) {
    io.print_line(decimal(k.rows) ++ " by " ++ decimal(k.cols))
    loop l = 0 invariant 0 <= l {
        l >= k.rows -> ()
        else -> { io.print_line(loop j = 0, w = "" invariant 0 <= j { j >= k.cols -> w; else -> again(j + 1, w ++ " " ++ decimal(matrix.at(k, l, j))) }); again(l + 1) }
    }
}
`

// Kernels known without the library: of nothing lost, of all lost, of no equation, one that fractions do not find, of numbers with a common part two by two and none together, of numbers past the word, and a reaction's.
func TestKernelsThatAreKnown(t *testing.T) {
	t.Parallel()
	const src = `use next/exact
use next/matrix
use io
` + kernelPrinted + `
export fn main() {
    printed(exact.kernel(matrix.of(3, 3, fn(i, j) { if i == j { 2 } else { 0 } })))
    printed(exact.kernel(matrix.of(2, 3, fn(i, j) { 0 })))
    printed(exact.kernel(matrix.of(0, 2, fn(i, j) { 0 })))
    printed(exact.kernel(record { rows : 2, cols : 0, t : array { 0 : _ ∈ 0..-1 } }))
    printed(exact.kernel(matrix.of(1, 2, fn(i, j) { 2 * j + 2 })))
    printed(exact.kernel(record { rows : 1, cols : 3, t : array { 2, 1, 1 } }))
    printed(exact.kernel(record { rows : 1, cols : 3, t : array { 6, 10, 15 } }))
    printed(exact.kernel(record { rows : 1, cols : 2, t : array { 2^70, -3^50 } }))
    printed(exact.kernel(record { rows : 3, cols : 4, t : array { 3, 0, -1, 0, 8, 0, 0, -2, 0, 2, -2, -1 } }))
}
`
	want := "0 by 3\n" +
		"3 by 3\n 1 0 0\n 0 1 0\n 0 0 1\n" +
		"2 by 2\n 1 0\n 0 1\n" +
		"0 by 0\n" +
		"1 by 2\n -2 1\n" +
		"2 by 3\n -1 2 0\n -1 1 1\n" +
		"2 by 3\n -5 3 0\n -5 0 2\n" +
		"1 by 2\n 717897987691852588770249 1180591620717411303424\n" +
		"1 by 4\n 1 5 3 4\n"
	for _, target := range codecTargetsNamed() {
		if got := relateRun(t, "../../lib", src, target); got != want {
			t.Errorf("%s: %s", target, firstDifference(got, want))
		}
	}
}

// codecTargetsNamed is the three targets by the names relateRun takes.
func codecTargetsNamed() []string {
	ts := codecTargets()
	for i := range ts {
		if ts[i] == "js" {
			ts[i] = "browser"
		}
	}
	return ts
}

// It draws matrices of 1 to 5 rows and 1 to 6 columns: a third of the numbers 0 and the rest below 13, in every fifth matrix of up to 47 bits; in every third the last row is the first two's sum.
const kernelProgram = `use next/exact
use next/matrix
use io
` + wording + kernelPrinted + `
export fn main() {
    ignore(loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 60 -> s0
        else -> {
            rows = 1 + k % 5
            cols = 1 + k % 6
            var t := array { 0 : _ ∈ 0..rows * cols - 1 }
            s = loop i = 0, s = s0 invariant 0 <= i {
                i >= rows * cols -> s
                else -> { (x, s1) = word(s); t[i] := if x % 3 == 0 { 0 } else if k % 5 == 3 { x / 2 - 2^40 } else { x % 25 - 12 }; again(i + 1, s1) }
            }
            if k % 3 == 2 && rows >= 3 { loop j = 0 invariant 0 <= j { j >= cols -> (); else -> { t[(rows - 1) * cols + j] := t[j] + t[cols + j]; again(j + 1) } } } else { () }
            printed(exact.kernel(record { rows : rows, cols : cols, t : t }))
            again(k + 1, s)
        }
    })
}
`

func TestAKernelIsAllThatIsTakenToNothing(t *testing.T) {
	planted.Beside(t)
	seed := relateSeed(t)
	d := &draws{seed}
	var as [][][]*big.Int
	lost, long, common := 0, 0, 0
	for k := range 60 {
		rows, cols := 1+k%5, 1+k%6
		a := make([][]*big.Int, rows)
		for i := range a {
			for range cols {
				x := d.word()
				switch {
				case x%3 == 0:
					x = 0
				case k%5 == 3:
					x = x/2 - 1<<40
				default:
					x = x%25 - 12
				}
				a[i] = append(a[i], big.NewInt(x))
			}
		}
		if k%3 == 2 && rows >= 3 {
			for j := range cols {
				a[rows-1][j] = new(big.Int).Add(a[0][j], a[1][j])
			}
		}
		as = append(as, a)
	}
	src := strings.Replace(kernelProgram, "SEED", fmt.Sprint(seed), 1)
	judged := func(lib, target string) error {
		got := relateRun(t, lib, src, target)
		if strings.HasPrefix(got, "refused: ") || strings.HasPrefix(got, target+": ") {
			return fmt.Errorf("%.300s", got)
		}
		lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
		lost, long, common = 0, 0, 0
		for n, a := range as {
			var r, cols int
			if len(lines) == 0 {
				return fmt.Errorf("matrix %d has no answer", n)
			}
			if _, err := fmt.Sscanf(lines[0], "%d by %d", &r, &cols); err != nil || cols != len(a[0]) || len(lines) < 1+r {
				return fmt.Errorf("matrix %d: %q", n, lines[0])
			}
			ks := make([][]*big.Int, r)
			for l, line := range lines[1 : 1+r] {
				for _, f := range strings.Fields(line) {
					x, ok := new(big.Int).SetString(f, 10)
					if !ok {
						return fmt.Errorf("matrix %d: %q", n, line)
					}
					ks[l] = append(ks[l], x)
					if x.BitLen() > 63 {
						long++
					}
				}
			}
			lines = lines[1+r:]
			ends, err := theBasis(a, ks)
			if err != nil {
				return fmt.Errorf("matrix %d, %v, answered %v: %w", n, a, ks, err)
			}
			if r > 0 {
				lost++
			}
			if ends {
				common++
			}
		}
		if len(lines) > 0 {
			return fmt.Errorf("%q after the last", lines[0])
		}
		return nil
	}
	for _, target := range codecTargetsNamed() {
		if err := judged("../../lib", target); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	if lost < 20 || lost == len(as) || long == 0 || common < 3 {
		t.Fatalf("of %d matrices %d have a kernel, %d numbers are past the word, and %d have a last number that is no 1: this tries too little", len(as), lost, long, common)
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct{ from, to, says string }{
		{"v[j] := d * a - e * b", "v[j] := 2 * d * a - 2 * e * b", "part in common"},                  // a basis of half of it: each row is taken to nothing, and not all that is
		{"v[j] := d * a - e * b", "v[j] := x * a - p * b", "part in common"},                          // the elimination of fractions
		{"loop i = last invariant i < w {", "loop i = -1 invariant i < w {", "is not in 0"},           // the rows are not made small
		{"m[c * w + j] := s * a + t * b", "m[c * w + j] := s * a - t * b", ""},                        // a step that cannot be taken back
		{"if x < 0 { -((p - 1 - x) / p) } else { x / p }", "x / p", "is not in 0"},                    // rounded toward 0
		{"else if i == w - 1 - j { 1 }", "else if i == rows + j { 1 }", "a row that is not taken to"}, // the check the program runs
	} {
		err := judged(changedLibrary(t, "exact.oro", f.from, f.to), "go")
		if err == nil || !strings.Contains(err.Error(), f.says) {
			t.Errorf("with %q for %q: %v", f.to, f.from, err)
		}
		t.Logf("%q: %.300v", f.to, err)
	}
}

// theBasis is whether the rows of ks are the basis of { x ∈ ℤⁿ : a · x = 0 } that next/exact says it answers, and whether some last number is above 1. FOUR THINGS SAY SO: each is taken to 0; there
// are n - rank(a) of them, which their last numbers, each further right, make independent; the largest minors have no part in common, so that nothing whole lies between them (a lattice is all the
// whole points of its space where its elementary divisors are 1, whose product that is: Smith 1861); and the shape, which one basis has (Hermite 1851).
func theBasis(a, ks [][]*big.Int) (bool, error) {
	n := len(a[0])
	last := make([]int, len(ks))
	above := false
	for l, k := range ks {
		if len(k) != n {
			return false, fmt.Errorf("row %d has %d numbers", l, len(k))
		}
		for i := range a {
			s := new(big.Int)
			for j := range n {
				s.Add(s, new(big.Int).Mul(a[i][j], k[j]))
			}
			if s.Sign() != 0 {
				return false, fmt.Errorf("row %d is taken to %v", l, s)
			}
		}
		last[l] = n - 1
		for last[l] >= 0 && k[last[l]].Sign() == 0 {
			last[l]--
		}
		if last[l] < 0 || k[last[l]].Sign() < 0 || l > 0 && last[l] <= last[l-1] {
			return false, fmt.Errorf("row %d ends wrongly", l)
		}
		above = above || k[last[l]].Cmp(big.NewInt(1)) > 0
		for h := range l {
			if x := k[last[h]]; x.Sign() < 0 || x.Cmp(ks[h][last[h]]) >= 0 {
				return false, fmt.Errorf("row %d has %v where row %d ends, which is not in 0..%v - 1", l, x, h, ks[h][last[h]])
			}
		}
	}
	if rank := rankOf(a); len(ks) != n-rank {
		return false, fmt.Errorf("%d rows, and the rank is %d of %d", len(ks), rank, n)
	}
	if len(ks) == 0 {
		return false, nil
	}
	g := new(big.Int)
	for set := range 1 << n {
		var m []*big.Int
		for _, k := range ks {
			for j := range n {
				if set>>j&1 == 1 {
					m = append(m, k[j])
				}
			}
		}
		if len(m) != len(ks)*len(ks) {
			continue
		}
		zeros := make([]*big.Int, len(ks))
		for i := range zeros {
			zeros[i] = new(big.Int)
		}
		det, _, _ := byFractions(m, zeros, len(ks))
		g.GCD(nil, nil, g, det.Abs(det))
	}
	if g.Cmp(big.NewInt(1)) != 0 {
		return false, fmt.Errorf("the largest minors have a part in common, %v", g)
	}
	return above, nil
}

// rankOf counts the rows Gauss' elimination leaves, over the fractions.
func rankOf(a [][]*big.Int) int {
	m := make([][]*big.Rat, len(a))
	for i := range a {
		for _, x := range a[i] {
			m[i] = append(m[i], new(big.Rat).SetInt(x))
		}
	}
	r := 0
	for c := range a[0] {
		up := r
		for up < len(m) && m[up][c].Sign() == 0 {
			up++
		}
		if up == len(m) {
			continue
		}
		m[up], m[r] = m[r], m[up]
		for i := r + 1; i < len(m); i++ {
			q := new(big.Rat).Quo(m[i][c], m[r][c])
			for j := range m[i] {
				m[i][j] = new(big.Rat).Sub(m[i][j], new(big.Rat).Mul(q, m[r][j]))
			}
		}
		r++
	}
	return r
}

// TestWhatAKernelClaimsIsProven changes what the claim rests on, one thing at a time, and reads the refusal. It asks the check by itself: beside the elimination a refusal takes three to five minutes
// (gauntlet/results/kernel-2026-12-29.md).
func TestWhatAKernelClaimsIsProven(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	const src = `use next/exact
use io
use os
export fn main() {
    var t := array { 1, -1, 0, 0, 1, -1 }
    t[0] := len(os.Args())
    io.print_int(if exact.nothing(t, alloc(array { 1, 1, 1, 2, 2, 2 }), 2, 3, 2) { 1 } else { 0 })
}
`
	asked := func(from, to string) string {
		dir := changedLibrary(t, "exact.oro", from, to)
		path := filepath.Join(dir, "next", "exact.oro")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(plantOnce(t, string(b), "\nfn nothing(", "\npub fn nothing(")), 0o644); err != nil {
			t.Fatal(err)
		}
		return relateRun(t, dir, src, "go")
	}
	if got := asked("fn met(", "fn  met("); got != "1\n" && got != "1" {
		t.Fatalf("the library as it is: %s", got)
	}
	for _, f := range [][2]string{
		{"if s == 0 { again(i + 1) } else { false }", "if s >= 0 { again(i + 1) } else { false }"},
		{"        met(t, k, rows, n, r, l) -> again(l + 1)\n", "        l >= 0 -> again(l + 1)\n"},
		{"again(c + 1, s + t[i * n + c] * k[l * n + c])", "again(c + 1, s + t[i * n + c])"},
		{"loop i = 0 invariant 0 <= i && (∀ h ∈ 0..i - 1 : meet(", "loop i = 1 invariant 0 <= i && (∀ h ∈ 0..i - 1 : meet("},
	} {
		got := asked(f[0], f[1])
		if !strings.HasPrefix(got, "refused: ") || !strings.Contains(got, "invariant does not hold") {
			t.Errorf("with %q for %q: %.300s", f[1], f[0], got)
		}
		t.Logf("%q: %.200s", f[1], got)
	}
}

// TestWhatHasNoUnit runs examples/num/unitless.oro, which reads text and names things and so is none of those TestTheLibrarysExamplesAnswerAlike compares.
func TestWhatHasNoUnit(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../examples/num/unitless.oro")
	if err != nil {
		t.Fatal(err)
	}
	const want = `period s, length m, mass kg, gravity m s^-2:
    period^2 gravity / length
force kg m s^-2, density kg m^-3, viscosity kg m^-1 s^-1, speed m s^-1, width m:
    viscosity^2 / force density
    viscosity speed width / force
energy kg m^2 s^-2, density kg m^-3, time s, radius m:
    density radius^5 / energy time^2
charge A s, permittivity A^2 s^4 kg^-1 m^-3, light m s^-1, action kg m^2 s^-1:
    permittivity light action / charge^2
speed m s^-1, time s:
    nothing but 1
angle, length m, height m:
    angle
    height / length
speed m s^, time s:
    line 1, column 11: expected a whole number, found ` + "`, time s`" + `
`
	for _, target := range codecTargetsNamed() {
		if got := relateRun(t, "../../lib", string(b), target); got != want {
			t.Errorf("%s: %s", target, firstDifference(got, want))
		}
	}
}
