package build

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// EACH OF LLVM'S FLOATING OPERATIONS IS CALLED, on x86-64 and on i686, and answers what the operation is (ADR 0291 item 7): Go's math where it has the function, IEEE 754 where the answer is a rule's. A declaration this test does not call is an error,
// since a path nothing runs is a path nothing checks: each may become an instruction or ucrtbase's function, by the triple.
func TestLLVMsFloatingOperationsAnswer(t *testing.T) {
	planted.Beside(t)
	src, err := os.ReadFile("../../targets/llvm/floating.oro")
	if err != nil {
		t.Fatal(err)
	}
	nan, inf := math.NaN(), math.Inf(1)
	type ask struct {
		e    string
		want float64 // of a double or a float; near says how near
		near float64
	}
	var asks []ask
	f := func(e string, want, near float64) { asks = append(asks, ask{e, want, near}) }
	// a and b are doubles near a program's own, x is in every function's domain, and NaN and -0 are made of their bits
	const a, b, x = 2.75, -1.5, 0.625
	one := map[string]float64{"fneg": -x, "fabs": x, "floor": 0, "ceil": 1, "trunc": 0, "rint": 1, "nearbyint": 1, "round": 1, "canonicalize": x,
		"sqrt": math.Sqrt(x), "sin": math.Sin(x), "cos": math.Cos(x), "tan": math.Tan(x), "asin": math.Asin(x), "acos": math.Acos(x), "atan": math.Atan(x), "sinh": math.Sinh(x), "cosh": math.Cosh(x), "tanh": math.Tanh(x),
		"exp": math.Exp(x), "exp2": math.Exp2(x), "log": math.Log(x), "log10": math.Log10(x), "log2": math.Log2(x)}
	two := map[string]float64{"fadd": a + b, "fsub": a - b, "fmul": a * b, "fdiv": a / b, "frem": math.Mod(a, b), "copysign": -a, "minnum": b, "maxnum": a, "minimum": b, "maximum": a, "minimumnum": b, "maximumnum": a,
		"pow": math.Pow(a, b), "atan2": math.Atan2(a, b)}
	for _, at := range []struct {
		suffix, v string // the operation's, and its operands': xd or xf
		near      float64
	}{{"", "d", 4e-16}, {"_float", "f", 2e-7}} {
		for n, w := range one {
			f(fmt.Sprintf("bits(llvm.%s%s(x%s))", n, at.suffix, at.v), w, at.near)
		}
		for n, w := range two {
			f(fmt.Sprintf("bits(llvm.%s%s(a%s, b%[3]s))", n, at.suffix, at.v), w, at.near)
		}
		for _, n := range []string{"fma", "fmuladd"} {
			f(fmt.Sprintf("bits(llvm.%s%s(a%s, b%[3]s, x%[3]s))", n, at.suffix, at.v), a*b+x, at.near)
		}
		f("bits(llvm.powi"+at.suffix+"(a"+at.v+", -3))", math.Pow(a, -3), at.near)
		f("bits(llvm.ldexp"+at.suffix+"(a"+at.v+", -3))", a/8, 0)
	}
	// what a float cannot hold is rounded once, to the nearest of its values
	f("bits(llvm.fdiv_float(1, held.s(3)))", float64(float32(1)/3), 0)
	f("bits(llvm.fptrunc(round(F64, 0.1)))", float64(float32(0.1)), 0)
	f("bits(llvm.sitofp_float(16777217))", 16777216, 0)
	f("bits(llvm.uitofp_float(2^64-1))", 1<<64, 0)
	f("bits(llvm.sitofp(-2^62-1))", -(1 << 62), 0)
	f("bits(llvm.uitofp(2^64-1))", 1<<64, 0)
	// NaN, ±0 and the infinities, which no number is
	f("bits(llvm.fdiv(xd, zero))", inf, 0)
	f("bits(llvm.sqrt(bd))", nan, 0)
	f("bits(llvm.fadd(nan, 1))", nan, 0)
	f("bits(llvm.minnum(nan, 1))", 1, 0)
	f("bits(llvm.minimum(nan, 1))", nan, 0)
	f("bits(llvm.minimumnum(nan, 1))", 1, 0)
	f("bits(llvm.minimum(0, llvm.fneg(zero)))", math.Copysign(0, -1), 0)
	f("bits(llvm.from_bits(4613937818241073152))", 3, 0)
	f("bits(llvm.from_bits_float(1077936128))", 3, 0)
	// pairs
	part, exponent := math.Frexp(a)
	f("bits(llvm.frexp_part(ad))", part, 0)
	f("bits({ (p, _) = llvm.modf(ad); p })", 0.75, 0)
	f("bits({ (_, w) = llvm.modf(ad); w })", 2, 0)
	f("bits({ (s, _) = llvm.sincos(xd); s })", math.Sin(x), 4e-16)
	f("bits({ (_, c) = llvm.sincos(xd); c })", math.Cos(x), 4e-16)
	f("bits(llvm.uitofp(llvm.fptoui(held.n(2.75))))", 2, 0)
	f("bits(llvm.uitofp(llvm.fptoui_sat(-1)))", 0, 0)
	f("bits(llvm.uitofp(llvm.fptoui_sat(2^70)))", 1<<64, 0)
	numbers := len(asks)

	// what LLVM cannot see through, or it would work each answer out itself while compiling and call nothing
	const hidden = ` held {
    use llvm
    pub fn d(x ∈ llvm.double) (llvm.double) { host expr "call double asm sideeffect \"\", \"=x,0\"(${x})" }
    pub fn s(x ∈ llvm.float) (llvm.float) { host expr "call double asm sideeffect \"\", \"=x,0\"(${x})" }
    pub fn n(x ∈ F64) (r ∈ F64) ensure r == x { host expr "call double asm sideeffect \"\", \"=x,0\"(${x})" }
    pub fn w(b ∈ 0..2^64-1) (0..2^64-1) { host expr "bitcast ${b} to i64" }
}
`
	var ints []ask
	i := func(e string, want float64) { ints = append(ints, ask{e: e, want: want}) }
	i("llvm.frexp_exponent(ad)", float64(exponent))
	i("llvm.fptosi(held.n(-2.75))", -2)
	i("llvm.fptosi_sat(llvm.fneg(llvm.fdiv(xd, zero)))", math.MinInt64)
	i("llvm.fptosi_sat(nan)", 0)
	i("llvm.llround(held.n(2.5))", 3)
	i("llvm.llrint(held.n(2.5))", 2)
	i("llvm.to_bits_float(held.s(3))", 1077936128)
	yes := func(e string, want bool) { i("if "+e+" { 1 } else { 0 }", map[bool]float64{true: 1}[want]) }
	for _, c := range []struct {
		p          string
		less, same bool
		none       bool // where one is NaN
	}{{"oeq", false, true, false}, {"ogt", false, false, false}, {"oge", false, true, false}, {"olt", true, false, false}, {"ole", true, true, false}, {"one", true, false, false}, {"ord", true, true, false},
		{"ueq", false, true, true}, {"ugt", false, false, true}, {"uge", false, true, true}, {"ult", true, false, true}, {"ule", true, true, true}, {"une", true, false, true}, {"uno", false, false, true}} {
		yes("llvm.fcmp_"+c.p+"(bd, ad)", c.less)
		yes("llvm.fcmp_"+c.p+"(ad, ad)", c.same)
		yes("llvm.fcmp_"+c.p+"(ad, nan)", c.none)
	}
	// each class of a value of it, and of 1, which is a normal one
	for _, c := range []struct{ class, bits string }{{"signaling_nan", "9218868437227405313"}, {"quiet_nan", "9221120237041090560"}, {"negative_infinity", "18442240474082181120"}, {"negative_normal", "13830554455654793216"},
		{"negative_subnormal", "9223372036854775809"}, {"negative_zero", "9223372036854775808"}, {"positive_zero", "0"}, {"positive_subnormal", "1"}, {"positive_normal", "4607182418800017408"}, {"positive_infinity", "9218868437227405312"}} {
		yes("llvm.is_"+c.class+"(llvm.from_bits(held.w("+c.bits+")))", true)
		yes("llvm.is_"+c.class+"(1)", c.class == "positive_normal")
	}

	// one table of them all, printed by one loop: a print of each is a program of two hundred loops
	var body []string
	for _, k := range asks {
		body = append(body, k.e)
	}
	for _, k := range ints { // read back signed
		body = append(body, "llvm.to_bits(llvm.sitofp("+k.e+"))")
	}
	text := strings.Join(body, ",\n    ")
	for _, m := range regexp.MustCompile(`pub fn (\w+)\(`).FindAllStringSubmatch(string(src), -1) {
		if !strings.Contains(text, "llvm."+m[1]+"(") {
			t.Errorf("llvm.%s is declared and nothing here calls it", m[1])
		}
	}
	program := "use held\nuse llvm\nuse io\nuse int\nfn bits(x) (Int) { llvm.to_bits(x) }\nexport fn main() {\n" +
		"  xd = held.d(0.625); ad = held.d(2.75); bd = held.d(-1.5); xf = held.s(0.625); af = held.s(2.75); bf = held.s(-1.5); zero = held.d(0); nan = llvm.from_bits(held.w(9221120237041090560))\n  t = array {\n    " + text +
		" }\n  loop i = 0 { i < len(t) -> { ignore(io.print_line(int.decimal(t[i]))); again(i + 1) }; else -> io.print_int(0) }\n}\n"
	for _, target := range []string{"windows", "windows32"} {
		got := strings.Split(ownedRun(t, target, program, "provides "+target+hidden), "\n")
		if len(got) != len(asks)+len(ints)+1 {
			t.Errorf("%s: %d lines, want %d:\n%.3000s", target, len(got), len(asks)+len(ints)+1, strings.Join(got, "\n"))
			continue
		}
		for j, k := range append(append([]ask(nil), asks...), ints...) {
			if j >= numbers {
				if u, err := strconv.ParseUint(got[j], 10, 64); err != nil || math.Float64frombits(u) != k.want {
					t.Errorf("%s: %s is %v, want %v", target, k.e, math.Float64frombits(u), k.want)
				}
				continue
			}
			u, err := strconv.ParseUint(got[j], 10, 64)
			g := math.Float64frombits(u)
			same := g == k.want && math.Signbit(g) == math.Signbit(k.want) || g != g && k.want != k.want
			if err != nil || !same && !(k.near > 0 && math.Abs(g-k.want) <= k.near*math.Abs(k.want)) {
				t.Errorf("%s: %s is %v, want %v", target, k.e, g, k.want)
			}
		}
	}
}
