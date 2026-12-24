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

const f32 = "set F32 = float(2, 24, -126, 127)\nuse io\nuse double\nfn f(x ∈ F32) (F64) { x }\nfn say(x ∈ F64) () { ignore(io.print_line(double.decimal(x))) }\n"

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
	const minus = "say(-round(F64, 0.1))"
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
		return ownedRun(t, "go", "use io\nuse num\nset P = fixed(100, 0..1000)\nexport fn main() { ignore(io.print_line(num.decimal(round(P, 10 ÷ 3), 2))) }\n", "")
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
