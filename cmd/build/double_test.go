package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// emittedFor is src's text on a target, with faults planted in the compiler that writes it.
func emittedFor(t *testing.T, src, target, plants string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(oroExe(t), "gen", "-root=../..", "-target="+target, "-name=x", "-o", p+".out", p)
	c.Env = append(os.Environ(), "ORO_PLANTS="+plants, planted.ReadsBy(t))
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s, %s: %s", target, plants, b)
	}
	b, err := os.ReadFile(p + ".out")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A TABLE OF THE UNSIGNED WORD IS STATIC DATA, its rule run while compiling, by a definition that chooses: the program's one copy on each target that has the word (ADR 0209, eval.staticInts).
func TestATableOfWordsIsStaticData(t *testing.T) {
	const src = "fn at(i ∈ 0..9) (0..2^64-1) { if i > 3 { 2^64 - 1 - i } else { 2^63 + i } }\nts = array { at(i) : i ∈ 0..9 }\nexport fn f(k ∈ 0..9) (0..2^64-1) { ts[k] }\n"
	for _, c := range []struct{ target, data string }{
		{"go", "= [10]uint64{9223372036854775808, 9223372036854775809,"},
		{"windows", "i64 -9223372036854775808, i64 -9223372036854775807,"},
		{"java", "new long[]{-9223372036854775808L, -9223372036854775807L,"},
	} {
		if g := emittedFor(t, src, c.target, ""); !strings.Contains(g, c.data) {
			t.Errorf("%s holds no table %q:\n%s", c.target, c.data, g)
		}
	}
	if !planted.Due(t) {
		return
	}
	// a definition's own table: a constant's is the program's, made once and apart from the code that reads it (constgraph-2026-12-28), and no fault of that code is in it
	const local = "fn at(i ∈ 0..9) (0..2^64-1) { if i > 3 { 2^64 - 1 - i } else { 2^63 + i } }\nexport fn f(k ∈ 0..9) (0..2^64-1) { ts = array { at(i) : i ∈ 0..9 }; ts[k] }\n"
	if data := "i64 -9223372036854775808, i64 -9223372036854775807,"; !strings.Contains(emittedFor(t, local, "windows", ""), data) || strings.Contains(emittedFor(t, local, "windows", "eval.PlantEntryIsCode"), data) {
		t.Error("PlantEntryIsCode: windows holds the table all the same, or holds none without it")
	}
	for _, c := range []struct{ target, data, plant string }{
		{"go", "= [10]uint64{9223372036854775808,", "eval.PlantStaticWordNarrowest"},
		{"go", "= [10]uint64{9223372036854775808,", "eval.PlantCalledChoiceUnseen"},
	} {
		if g := emittedFor(t, src, c.target, c.plant); strings.Contains(g, c.data) {
			t.Errorf("%s: %s holds the table all the same", c.plant, c.target)
		}
	}
}

// A PRODUCT BY WHAT A CLAIM ALONE BOUNDS IS IN TWO WORDS: the shift is from 1 to 4 by up's claim, which the rung keeps and the double word's prediction reads (ir/big.go, doublesAfterTheRung).
func TestADoublesProductsAreTwoWords(t *testing.T) {
	const src = "fn up(q ∈ -1074..971) (1..4) { q + (((0 - ((q * 1262611) >> 22)) * 1741647) >> 19) + 1 }\n" +
		"export fn f(q ∈ -1074..971, g ∈ 0..2^64-1, c ∈ 1..2^53) (0..2^64-1) { (g * (c << up(q))) >> 64 }\n"
	if g := emittedFor(t, src, "go", ""); strings.Contains(g, "math/big") || !strings.Contains(g, "bits.Mul64") {
		t.Errorf("the product is not two words':\n%s", g)
	}
	if !planted.Due(t) {
		return
	}
	if g := emittedFor(t, src, "go", "ir.PlantPredictedWithoutClaims"); !strings.Contains(g, "math/big") {
		t.Errorf("with the claim forgotten, the product is two words' all the same")
	}
}

// A DOUBLE'S TEXT IS ITS SHORTEST DECIMAL, as ECMA-262 writes it (lib/double, ADR 0274): against Go's digits, which are the shortest too, at the ends of every power of two and of ten, the least
// doubles, and random ones, spelled by hand here as Number::toString is.
func TestADoublesTextIsItsShortest(t *testing.T) {
	t.Parallel()
	src := filepath.Join(t.TempDir(), "t.oro")
	if err := os.WriteFile(src, []byte("use double\nexport fn text(x ∈ F64) (String) { double.decimal(x) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := program(withDriver(t, src, "x", strings.Replace(doubleDriver, "SEED", fmt.Sprint(planted.Seed(t)), 1))).CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "all as asked" {
		t.Errorf("%v\n%s", err, out)
	}
}

// AND IT IS ONE TEXT ON EVERY TARGET, JavaScript's own among them.
func TestADoublesTextIsOneOnEveryTarget(t *testing.T) {
	t.Parallel()
	const src = `use io
use double

export fn main() (Int) {
    xs = array { round(F64, 0.1), round(F64, 1e21), round(F64, 1.5e-7), round(F64, 123456789.125), round(F64, 1e-6), round(F64, 100), round(F64, 2e23), round(F64, 1.7976931348623157e308),
        round(F64, 0.000001234), round(F64, 0), round(F64, 1 ÷ 3), round(F64, 5e-324), round(F64, 2^53), round(F64, 1.2e20) }
    loop i = 0 {
        i < len(xs) -> { io.print_line(double.decimal(xs[i])); io.print_line(double.decimal(round(F64, 0 - xs[i]))); again(i + 1) }
        else -> 0
    }
}
`
	const want = "0.1 -0.1 1e+21 -1e+21 1.5e-7 -1.5e-7 123456789.125 -123456789.125 0.000001 -0.000001 100 -100 2e+23 -2e+23 1.7976931348623157e+308 -1.7976931348623157e+308 " +
		"0.000001234 -0.000001234 0 0 0.3333333333333333 -0.3333333333333333 5e-324 -5e-324 9007199254740992 -9007199254740992 120000000000000000000 -120000000000000000000"
	for _, target := range []string{"go", "js", "java", "windows", "windows32"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			if got, err := runOn(t, src, target); err != nil || got != want {
				t.Errorf("%s: %v\n got %s\nwant %s", target, err, got, want)
			}
		})
	}
}

// A CONSTANT PAST THE WORD IS ROUNDED AS ANY OTHER IS (the book's finding 357), and one no double is near is said so.
func TestAConstantPastTheWordIsRounded(t *testing.T) {
	planted.Beside(t)
	src := func(n string) string {
		return "use double\nuse io\nexport fn main() (Int) { io.print_line(double.decimal(round(F64, " + n + "))); 0 }\n"
	}
	for n, want := range map[string]string{"2^70": "1.1805916207174113e+21", "0 - 9223372036854775809": "-9223372036854776000", "2^53 + 1": "9007199254740992", "10^300": "1e+300"} {
		if got, err := runOn(t, src(n), "go"); err != nil || got != want {
			t.Errorf("%s: %v, got %s, want %s", n, err, got, want)
		}
	}
	if _, err := runOnMayFail(t, src("2^1024"), "go"); err == nil || !strings.Contains(err.Error(), "overflows F64") {
		t.Errorf("2^1024: want it refused as past every double, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLargeUnrounded = true
	defer func() { ir.PlantLargeUnrounded = false }()
	if _, err := runOnMayFail(t, src("2^70"), "go"); err == nil {
		t.Error("planted, and 2^70 is rounded still")
	}
}

const doubleDriver = `package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

func ecma(x float64) string {
	if x == 0 {
		return "0"
	}
	neg := ""
	if x < 0 {
		neg, x = "-", -x
	}
	m, e, _ := strings.Cut(strconv.FormatFloat(x, 'e', -1, 64), "e")
	ex, _ := strconv.Atoi(e)
	i, f, _ := strings.Cut(m, ".")
	s := i + f
	k, n := len(s), ex+1
	switch {
	case k <= n && n <= 21:
		return neg + s + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return neg + s[:n] + "." + s[n:]
	case -6 < n && n <= 0:
		return neg + "0." + strings.Repeat("0", -n) + s
	}
	sign, a := "+", n-1
	if a < 0 {
		sign, a = "-", -a
	}
	if k > 1 {
		s = s[:1] + "." + s[1:]
	}
	return neg + s + "e" + sign + strconv.Itoa(a)
}

var wrong = 0

func ask(x float64) {
	if math.IsInf(x, 0) || math.IsNaN(x) {
		return
	}
	if g, w := XText(x), ecma(x); g != w && wrong < 5 {
		wrong++
		fmt.Printf("%x is written %q, and it is %q\n", math.Float64bits(x), g, w)
	}
}

func near(x float64) {
	b := math.Float64bits(x)
	for i := -2; i <= 2; i++ {
		ask(math.Float64frombits(b + uint64(i)))
		ask(-math.Float64frombits(b + uint64(i)))
	}
}

func main() {
	ask(0)
	ask(math.Copysign(0, -1))
	for e := -1074; e <= 1023; e++ {
		near(math.Ldexp(1, e))
	}
	for e := -323; e <= 308; e++ {
		x, _ := strconv.ParseFloat("1e"+strconv.Itoa(e), 64)
		for j := 1; j < 10; j++ {
			near(x * float64(j))
		}
	}
	for b := uint64(1); b < 20000; b++ {
		ask(math.Float64frombits(b))
		ask(float64(b))
	}
	draw := rand.New(rand.NewPCG(SEED, 1))
	for i := 0; i < 1000000; i++ {
		ask(math.Float64frombits(draw.Uint64()))
		ask(float64(draw.IntN(1000000000)) / math.Pow10(draw.IntN(16)))
	}
	if wrong == 0 {
		fmt.Println("all as asked")
	}
}
`

// THE GAUNTLET'S PROGRAM 5 RUNS ON WINDOWS: its three lines, once each, in the order written.
func TestTheReportIsPrintedOnWindows(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../examples/native/report-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := runOn(t, string(b), "windows"); err != nil || got != "report 1000 332833500" {
		t.Errorf("%v: %q", err, got)
	}
}

// A CALL OF CONSTANTS IS ITS VALUE, and no code (eval.ofConstants): the size dial shares a definition's code between calls at different constants, and here there is no code to share.
func TestACallOfConstantsIsItsValue(t *testing.T) {
	const src = "use io\nuse num\nexport fn main() (Int) { io.print_line(num.sexagesimal(num.base(60, array { 1, 24, 51, 10 }, 3), 3)); 0 }\n"
	if g := emittedFor(t, src, "windows", ""); !strings.Contains(g, "1;24,51,10") {
		t.Errorf("the numeral is worked out as the program runs, in %d lines", strings.Count(g, "\n"))
	}
	if !planted.Due(t) {
		return
	}
	if g := emittedFor(t, src, "windows", "eval.PlantConstantCallsAreCode"); strings.Contains(g, "1;24,51,10") {
		t.Error("shared as any other call, it is a constant all the same")
	}
}
