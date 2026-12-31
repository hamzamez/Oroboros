package build

import (
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const f32 = "set F32 = float(2, 24, -126, 127)\nuse io\nuse double\nfn f(x ∈ F32) (F64) { x }\nfn say(x ∈ F64) () { io.print_line(double.decimal(x)) }\n"

func f32Says(t *testing.T, target, body string) string {
	t.Helper()
	return ownedRun(t, target, f32+"export fn main() {\n  "+body+"\n}\n", "")
}

// A FORMAT IS ASKED OF A DOUBLE (ADR 0291): a number is given where a float(2, 24, -126, 127) is wanted when it is one, by the format of what it is made from, and the interval alone does not say so.
func TestAFormatIsAsked(t *testing.T) {
	planted.Beside(t)
	takes := []struct{ e, prints string }{
		{"say(f(0.5))", "0.5"},
		{"say(f(16777216))", "16777216"},
		{"say(f(round(F32, 0.1)))", "0.10000000149011612"},
		{"say(f(round(F64, -round(F32, 0.1))))", "-0.10000000149011612"},
		{"say(f(-round(F32, 0.1)))", "-0.10000000149011612"},
		{"{ t = array { round(F32, 0.1), 0.25 }; loop i = 0 { i < len(t) -> { say(f(t[i])); again(i + 1) }; else -> () } }", "0.10000000149011612\n0.25"},
		{"{ var x := round(F32, 1); loop i = 0 { i < 9 -> { x := round(F32, x ÷ 3); again(i + 1) }; else -> say(f(x)) } }", "0.0000508052617078647"},
	}
	for _, c := range takes {
		if got := f32Says(t, "go", c.e); got != c.prints {
			t.Errorf("%s prints %q, want %q", c.e, got, c.prints)
		}
	}
	const near = "{ x = round(F64, 0.1); say(f(x)) }"
	refused := func(e, why string) {
		t.Helper()
		if got := f32Says(t, "go", e); !strings.HasPrefix(got, "refused") || !strings.Contains(got, why) {
			t.Errorf("%s: want a refusal saying %q, got\n%s", e, why, got)
		}
	}
	refused(near, "f's value inside its set: not proven")
	refused("say(f(16777217))", "is declared in float(2, 24, -126, 127)")
	refused("say(round(F32, 2^130))", "overflows float(2, 24, -126, 127)")
	const minus = "say(round(F64, 0.1) + round(F64, 0.2))"
	refused(minus, "is a number of N made from doubles and not rounded")
	if !planted.Due(t) {
		return
	}
	ir.PlantFormatUnasked = true
	if got := f32Says(t, "go", near); strings.HasPrefix(got, "refused") {
		t.Errorf("PlantFormatUnasked: 0.1 lies between float's ends and is none of its values, and nothing said so; here\n%s", got)
	}
	ir.PlantFormatUnasked = false
	eval.PlantNumbersAreHostsInts = true
	if got := f32Says(t, "go", minus); !strings.Contains(got, "the host's Int") {
		t.Errorf("PlantNumbersAreHostsInts: -x is said to be the host's integer, and here\n%s", got)
	}
	eval.PlantNumbersAreHostsInts = false
}

// A ROUNDING ONTO A FLOAT IS ONE ROUNDING (Figueroa 1995): of + − × ÷ on two of its elements, the double's operation rounded again is the float's own, on each target; of any other two it is not always, and it is refused.
func TestARoundingOntoAFloatIsOne(t *testing.T) {
	planted.Beside(t)
	// k/7 and its neighbours, by each operation, against Go's own float32
	const over = `loop i = 1 { i < 60 -> { a = t[i]; b = t[61 - i]; say(round(F32, a + b)); say(round(F32, a - b)); say(round(F32, a * b)); say(round(F32, a ÷ b)); say(round(F32, i * 100003)); again(i + 1) }; else -> () }`
	at := func(set string) string {
		return "t = array { round(" + set + ", (k * k + 1) ÷ 7) : k ∈ 0..61 }\n  " + over
	}
	var want []float32
	in := func(k int) float32 { return float32(float64(k*k+1) / 7) }
	for i := 1; i < 60; i++ {
		a, b := in(i), in(61-i)
		want = append(want, a+b, a-b, a*b, a/b, float32(i*100003))
	}
	for _, target := range []string{"go", "browser", "windows"} {
		got := strings.Fields(f32Says(t, target, at("F32")+map[bool]string{true: "\n  io.print_int(0)"}[target == "windows"]))
		if target == "windows" && len(got) > 0 {
			got = got[:len(got)-1]
		}
		if len(got) != len(want) {
			t.Errorf("%s: %d answers, want %d: %.600s", target, len(got), len(want), strings.Join(got, " "))
			continue
		}
		for i, w := range want {
			if g, err := strconv.ParseFloat(got[i], 64); err != nil || g != float64(w) {
				t.Errorf("%s: answer %d is %s, want %v", target, i, got[i], float64(w))
			}
		}
	}
	// a double that is no float: its operation is rounded twice
	if got := f32Says(t, "go", at("F64")); !strings.Contains(got, "is one rounding only where both its operands are in the set it rounds onto") {
		t.Errorf("round(F32, a * b) of two doubles of F64 is two roundings, and it gives\n%.600s", got)
	}
	if !planted.Due(t) {
		return
	}
	// 1 + 2^-24 lies between two floats, and what is added is under half a double's last place: once rounded it is above the half, twice rounded on it
	const pair = "s = array { round(F64, (2^24 + k) ÷ 2^24) : k ∈ 0..3 }\n  u = array { round(F64, k ÷ 2^54) : k ∈ 0..3 }\n  loop i = 1 { i < 2 -> { say(round(F32, s[i] + u[i])); again(i + 1) }; else -> () }"
	ir.PlantDoubleRounding = true
	if got := f32Says(t, "go", pair); got != "1" {
		t.Errorf("PlantDoubleRounding: 1 + 2^-24 + 2^-54 rounded twice is 1, and once 1.00000012; it prints\n%s", got)
	}
	ir.PlantDoubleRounding = false
}

// THE SET A ROUNDING NAMES IS READ AS A SET IS, so a name the program gave it is one: round(P, …) of `set P = fixed(…)` was refused as no set a rounding takes, and of a float likewise.
func TestARoundingNamesASet(t *testing.T) {
	planted.Beside(t)
	run := func() string {
		return ownedRun(t, "go", "use io\nuse num\nset P = fixed(100, 0..1000)\nexport fn main() { io.print_line(num.decimal(round(P, 10 ÷ 3), 2)) }\n", "")
	}
	if got := run(); got != "3.33" {
		t.Errorf("10 ÷ 3 to the nearest hundredth prints %q, want 3.33", got)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantRoundedSetUnread = true
	if got := run(); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantRoundedSetUnread: a rounding reads its set's name alone, and it prints %q", got)
	}
	core.PlantRoundedSetUnread = false
}

// numbersRun is a program whose f takes a double of -1000..1000 and answers another, which it prints of 0.2.
func numbersRun(t *testing.T, target, defs string) string {
	t.Helper()
	return ownedRun(t, target, "use io\nuse num\nuse double\nset S = set { y ∈ F64 : -1000 <= y && y <= 1000 }\nset C = fixed(100, 0..1000)\nset M = fixed(1000, 0..1000)\nset R = record { a ∈ C, n ∈ 0..9 }\n"+
		"fn r(x ∈ S) (num.F32) { round(num.F32, x) }\n"+defs+"\nexport fn main() { io.print_line(double.decimal(f(round(F64, 0.2)))) }\n", "")
}

// A RESULT IN A SET OF NUMBERS IS OWED at its definition (ADR 0072, 0291; the book's finding 376), as a range of integers is: a double said to be a `float`, to lie between two ends, or a number of thousandths said to be of
// hundredths was believed. So is what is in a tuple, a record, an option and a table, written, by a rule or lent.
func TestAResultInASetOfNumbersIsOwed(t *testing.T) {
	planted.Beside(t)
	const opened = "fn f(x ∈ S) (F64) { t = g(x); if len(t) > 0 { t[0] } else { 0 } }"
	const chosen = "fn f(x ∈ S) (F64) { case g(x) { 'some(y) -> y; 'none -> 0 } }"
	const hundredths = "fn f(x ∈ S) (F64) { round(F64, g(0.255)) }"
	const float = "0.20000000298023224"
	for _, c := range []struct{ right, prints, wrong string }{
		{"fn f(x ∈ S) (num.F32) { r(x) }", float, "fn f(x ∈ S) (num.F32) { x }"},
		{"fn f(x ∈ S) (S) { x }", "0.2", "fn f(x ∈ F64) (S) { x }"},
		{"fn g(n ∈ 0..3) (num.F32) { n }\nfn f(x ∈ S) (F64) { g(3) }", "3", "fn g(n ∈ 0..2^30) (num.F32) { n }\nfn f(x ∈ S) (F64) { g(3) }"},
		{"fn g(x ∈ S) (num.F32, Int) { (r(x), 1) }\nfn f(x ∈ S) (F64) { (a, _) = g(x); a }", float, "fn g(x ∈ S) (num.F32, Int) { (x, 1) }\nfn f(x ∈ S) (F64) { (a, _) = g(x); a }"},
		{"fn g(x ∈ S) (record { a ∈ num.F32 }) { record { a : r(x) } }\nfn f(x ∈ S) (F64) { g(x).a }", float, "fn g(x ∈ S) (record { a ∈ num.F32 }) { record { a : x } }\nfn f(x ∈ S) (F64) { g(x).a }"},
		{"fn g(x ∈ S) (Option(num.F32)) { if x > 3 { 'none } else { 'some(r(x)) } }\n" + chosen, float, "fn g(x ∈ S) (Option(num.F32)) { if x > 3 { 'none } else { 'some(x) } }\n" + chosen},
		{"fn g(x ∈ S) (Array(num.F32)) { array { r(x), 0.5 } }\n" + opened, float, "fn g(x ∈ S) (Array(num.F32)) { array { x, 0.5 } }\n" + opened},
		{"fn g(x ∈ S) (Array(num.F32)) { array { r(x) : k ∈ 0..4 } }\n" + opened, float, "fn g(x ∈ S) (Array(num.F32)) { array { x : k ∈ 0..4 } }\n" + opened},
		{"fn g(b ∈ Array(num.F32) inout, x ∈ S) () { if len(b) > 0 { b[0] := r(x) } }\nfn f(x ∈ S) (F64) { var b := array { 0.5, 0.25 }; g(b, x); b[0] }", float,
			"fn g(b ∈ Array(num.F32) inout, x ∈ S) () { if len(b) > 0 { b[0] := x } }\nfn f(x ∈ S) (F64) { var b := array { 0.5, 0.25 }; g(b, x); b[0] }"},
		{"fn g(t ∈ Array(num.F32)) (F64) { if len(t) > 0 { t[0] } else { 0 } }\nfn f(x ∈ S) (F64) { g(array { r(x) }) }", float, "fn g(t ∈ Array(num.F32)) (F64) { if len(t) > 0 { t[0] } else { 0 } }\nfn f(x ∈ S) (F64) { g(array { x }) }"},
		{"fn g(x ∈ M) (M) { x }\n" + hundredths, "0.255", "fn g(x ∈ M) (C) { x }\n" + hundredths},
		{"fn g(x ∈ C) (Array(R)) { array { record { a : x, n : k } : k ∈ 0..4 } }\nfn f(x ∈ S) (F64) { t = g(0.25); if len(t) > 0 { round(F64, t[0].a) } else { 0 } }", "0.25",
			"fn g(x ∈ M) (Array(R)) { array { record { a : x, n : k } : k ∈ 0..4 } }\nfn f(x ∈ S) (F64) { t = g(0.255); if len(t) > 0 { round(F64, t[0].a) } else { 0 } }"},
	} {
		if got := numbersRun(t, "go", c.right); got != c.prints {
			t.Errorf("%s\nprints %q, want %q", c.right, got, c.prints)
		}
		if got := numbersRun(t, "go", c.wrong); !strings.HasPrefix(got, "refused") || !strings.Contains(got, "does not establish") && !strings.Contains(got, "value inside its set: not proven") {
			t.Errorf("%s\nis to be refused for its claim, and here\n%s", c.wrong, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	const answers = "fn f(x ∈ S) (num.F32) { x }"
	eval.PlantNumbersSayNothing = true
	if got := numbersRun(t, "go", answers); got != "0.2" {
		t.Errorf("PlantNumbersSayNothing: the double was believed to be a float, and here\n%s", got)
	}
	eval.PlantNumbersSayNothing = false
	const element = "fn g(b ∈ Array(num.F32) inout, x ∈ S) () { if len(b) > 0 { b[0] := x } }\nfn f(x ∈ S) (F64) { var b := array { 0.5, 0.25 }; g(b, x); b[0] }"
	eval.PlantElementOfNumbersTaken = true
	if got := numbersRun(t, "go", element); got != "0.2" {
		t.Errorf("PlantElementOfNumbersTaken: what is left in the table was believed to be a float, and here\n%s", got)
	}
	eval.PlantElementOfNumbersTaken = false
}

// What a function answers is a double where `-x` is, on each target (the book's finding 380).
func TestAFunctionAnswersANegation(t *testing.T) {
	const export = "use num\nexport fn back(x ∈ num.F32) (num.F32) { -x }\nexport fn turn(x ∈ F64) (F64) { if x < 0 { x } else { -x } }\n" +
		"set S = set { y ∈ F64 : -1000 <= y && y <= 1000 }\nexport fn next(x ∈ S) (F64) { y = -x; round(F64, y + 1) }\n"
	if out, err := genOut(t, export, ""); err != nil || strings.Contains(out, "num?") || strings.Count(out, ") float64 {") != 3 {
		t.Errorf("a function that answers -x: %v\n%s", err, out)
	}
	if _, err := genFor(t, "windows", export, ""); err != nil {
		t.Errorf("on windows: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	if out, err := genOut(t, export, "ir.PlantNegationUnanswered"); err != nil || !strings.Contains(out, "num?") {
		t.Errorf("PlantNegationUnanswered: the answer is of no type of Go's, and here %v\n%s", err, out)
	}
	if _, err := genOut(t, export, "ir.PlantNegationInItsTerm"); err == nil || !strings.Contains(err.Error(), "no declaration of target go realizes it") {
		t.Errorf("PlantNegationInItsTerm: the sum has a negation in it, and here %v", err)
	}
}

// A NEGATION OF A DOUBLE IS ONE, F64 and each format in it being closed under it: `-x` was refused as an exact number no representation holds.
func TestANegationOfADoubleIsOne(t *testing.T) {
	planted.Beside(t)
	const minus = "fn f(x ∈ S) (num.F32) { -r(x) }"
	const sum = "fn f(x ∈ S) (F64) { y = -x; round(F64, y + 1) }"
	for _, target := range []string{"go", "browser", "windows"} {
		for body, want := range map[string]string{minus: "-0.20000000298023224", "fn f(x ∈ S) (F64) { z = x - x; y = round(F64, z); -y }": "0", "fn f(x ∈ S) (F64) { round(F64, -x * 3) }": "-0.6000000000000001",
			sum: "0.8", "fn f(x ∈ S) (F64) { round(F64, (-x) ÷ 4) }": "-0.05"} {
			if got := numbersRun(t, target, body); got != want {
				t.Errorf("%s on %s prints %q, want %q", body, target, got, want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNegationUnheld = true
	if got := numbersRun(t, "go", minus); !strings.Contains(got, "made from doubles and not rounded") {
		t.Errorf("PlantNegationUnheld: no representation holds it, and here\n%s", got)
	}
	ir.PlantNegationUnheld = false
}

// A NUMBER BY A POWER OF TWO IS EXACT, so `640 - x * 0.5` is one rounding of a number of F32 (raylib's wall 51), against Go's own float32 with a fused step's exact half; two of them in a sum are not, nor is x · 0.3.
func TestAHalfInARoundingIsExact(t *testing.T) {
	planted.Beside(t)
	const over = `loop i = 1 { i < 60 -> { a = t[i]; b = t[61 - i]; loop j = 0 { j < 6 -> {
    say(case { j == 0 -> round(F32, a - b * 0.5); j == 1 -> round(F32, b * 0.5 + a); j == 2 -> round(F32, a * (b * 0.25)); j == 3 -> round(F32, a ÷ (b * 1024)); j == 4 -> round(F32, a * 2 - b); else -> round(F32, 640 - a * 0.5) })
    again(j + 1) }; else -> () }; again(i + 1) }; else -> () }`
	const table = "t = array { round(F32, (k * k + 1) ÷ 7) : k ∈ 0..61 }\n  "
	var want []float64
	in := func(k int) float64 { return float64(float32(float64(k*k+1) / 7)) }
	for i := 1; i < 60; i++ {
		a, b := in(i), in(61-i)
		for _, x := range []float64{a - b*0.5, b*0.5 + a, a * (b * 0.25), a / (b * 1024), a*2 - b, 640 - a*0.5} { // F64's, whose rounding onto F32 is the one (ir's TestAScaledOperandIsRoundedOnce)
			want = append(want, float64(float32(x)))
		}
	}
	for _, target := range []string{"go", "browser", "windows"} {
		got := strings.Fields(f32Says(t, target, table+over+map[bool]string{true: "\n  io.print_int(0)"}[target == "windows"]))
		if target == "windows" && len(got) > 0 {
			got = got[:len(got)-1]
		}
		if len(got) != len(want) {
			t.Errorf("%s: %d answers, want %d: %.600s", target, len(got), len(want), strings.Join(got, " "))
			continue
		}
		for i, w := range want {
			if g, err := strconv.ParseFloat(got[i], 64); err != nil || g != w {
				t.Errorf("%s: answer %d is %s, want %v", target, i, got[i], w)
			}
		}
	}
	one := func(e string) string {
		return "least = round(F32, 1 ÷ 2^149)\n  up = round(F32, 2^70)\n  t = array { round(F32, (k + 1) * least) : k ∈ 0..3 }\n  loop i = 0 { i < 1 -> { say(round(F32, up * round(F32, up * round(F32, " + e + ")))); again(i + 1) }; else -> () }"
	}
	for _, e := range []string{"t[i] * 0.3 + 1", "t[i] * 0.5 + t[i] * 0.25", "t[i] * 0.5 * 0.5 + 1", "t[i] * 2^70 + 1"} {
		if got := f32Says(t, "go", one(e)); !strings.Contains(got, "no declaration of target go realizes it") {
			t.Errorf("round(F32, %s) is more than one rounding or unread, and it gives\n%.400s", e, got)
		}
	}
	if got := f32Says(t, "go", one("t[i] * 0.5 + t[i]")); got != "0.00390625" { // one and a half of the least number, to the even one above it
		t.Errorf("the least number and its half: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	// 2^-150 lies between 0 and F32's least number, and with 2^-210 above it is nearer that: once rounded it is 2^-149, twice rounded 0
	ir.PlantBothScaled = true
	if got := f32Says(t, "go", one("t[i] * 0.5 + t[i] ÷ 2^61")); got != "0" {
		t.Errorf("PlantBothScaled: 2^-150 + 2^-210 rounded twice is 0, and it prints\n%s", got)
	}
	ir.PlantBothScaled = false
}
