package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// single is a target with floats and no doubles, as GLSL is, that Node runs: each operation is of two numbers of F32 and rounded onto it. Its own name of the format is in its declarations, and its conversion takes any integer.
const single = `backend js
set Int = host "number"
set Bool = host "boolean"
set F64 = host "number"
repr -2^53+1..2^53-1 word
module single {
    pub set F32 = float(2, 24, -126, 127)
    fn iadd(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} + ${b}" }
    fn ilt(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} < ${b}" }
    fn plus(a ∈ F32, b ∈ F32) (r ∈ F32) pure ensure r == round(F32, a + b) { host expr "Math.fround(${a} + ${b})" }
    fn times(a ∈ F32, b ∈ F32) (r ∈ F32) pure ensure r == round(float(2, 24, -126, 127), a * b) { host expr "Math.fround(${a} * ${b})" }
    fn of_int(n ∈ Int) (r ∈ F32) pure ensure r == round(F32, n) { host expr "Math.fround(${n})" }
    pub fn half(x ∈ F32) (F32) pure { host expr "${x} * 0.5" }
}
realize ` + "`+`" + ` = single.iadd
realize ` + "`<`" + ` = single.ilt
`

const setF32 = "set F32 = float(2, 24, -126, 127)\n"

// onSingle is what the program says on that target, or why it was refused.
func onSingle(t *testing.T, src, call string) string {
	t.Helper()
	code, err := surfaceGen(t, "single", map[string]string{"p.oro": src, "single/single.oro": single})
	if err != nil {
		return "refused: " + err.Error()
	}
	return calledOnNode(t, code, call)
}

// calledOnNode is what call says of the one function of code, F.
func calledOnNode(t *testing.T, code, call string) string {
	t.Helper()
	name := regexp.MustCompile(`export function (\w+)`).FindStringSubmatch(code)
	if name == nil {
		t.Fatalf("no function is exported:\n%s", code)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p.mjs"), []byte(code+"\nconst F = "+name[1]+"\nconsole.log("+call+")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(tool(t, dir, "node", "p.mjs"))
}

// AN INTEGER BESIDE A NUMBER OF A FORMAT IS THAT NUMBER, and is held in it by an inclusion that rounds nothing (ir/doubles.go): on a target whose floats are F32's alone too, within ±2^24, where every integer is one of its numbers. One that
// may lie past it is refused, for the target's conversion is a rounding there and the program wrote none.
func TestAnIntegerBesideAFloat(t *testing.T) {
	planted.Beside(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	beside := func(set string) string {
		return setF32 + "export fn f(x ∈ set { x ∈ F32 : 0 <= x && x <= 800 }, n ∈ " + set + ") (F32) { round(F32, x + n) }\n"
	}
	const chosen = setF32 + "export fn f(x ∈ set { x ∈ F32 : 0 <= x && x <= 800 }, n ∈ 0..9) (F32) { up = if n < 5 { -7 } else { 7 }; round(F32, x + up) }\n"
	for _, c := range []struct{ what, src, call, want string }{
		{"a small one", beside("0..1000"), "F(1.5, 41)", "42.5"},
		{"all that are one", beside("-2^24..2^24"), "F(2, 16777216)", "16777218"},
		{"one that may be none", beside("0..2^24+1"), "", "an integer made a double in round(float(2, 24, -126, 127), x + n) must be within ±2^24, where it is one: not proven"},
		{"rounded by the program", setF32 + "export fn f(x ∈ set { x ∈ F32 : 0 <= x && x <= 800 }, n ∈ 0..2^30) (F32) { round(F32, x + round(F32, n)) }\n", "F(1, 16777217)", "16777216"},
		{"one an `if` chose", chosen, "F(1, 2) + ' ' + F(1, 7)", "-6 8"},
		{"alone, onto F64", "export fn f(n ∈ -9..2^24) (F64) { round(F64, n) }\n", "F(-9)", "-9"},
		{"alone, onto F64, past the floats", "export fn f(n ∈ 0..2^24+1) (F64) { round(F64, n) }\n", "", "must be within ±2^24"},
	} {
		if got := onSingle(t, c.src, c.call); got != c.want && (c.call != "" || !strings.Contains(got, c.want)) {
			t.Errorf("%s: want %q, got %q", c.what, c.want, got)
		}
	}
	// and beside a double, on the compiler's own targets
	const f64 = "export fn f(x ∈ set { x ∈ F64 : 1 <= x && x <= 800 }, n ∈ 0..9) (F64) { up = if n < 5 { -7 } else { 7 }; "
	const byIf = f64 + "round(F64, x + up) }\n"
	const byLoop = f64 + "a = loop i = 0, a = 1 { i >= n -> a; else -> again(i + 1, 3) }; if x < up { round(F64, x * a) } else { round(F64, x ÷ a) } }\n"
	for _, target := range []string{"go", "browser", "windows"} {
		for what, src := range map[string]string{"an `if`'s": byIf, "a loop's, and a comparison": byLoop} {
			if _, err := surfaceGen(t, target, map[string]string{"p.oro": src}); err != nil {
				t.Errorf("%s, %s beside a double: %v", target, what, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantConversionF64Alone = true
	if got := onSingle(t, beside("0..1000"), "F(1.5, 41)"); !strings.Contains(got, "no declaration of target single realizes it") {
		t.Errorf("PlantConversionF64Alone: the target's conversion is onto F32, which was not looked for, and here %q", got)
	}
	ir.PlantConversionF64Alone = false
	ir.PlantConversionRounds = true
	if got := onSingle(t, beside("0..2^24+1"), "F(1, 16777217)"); got != "16777216" {
		t.Errorf("PlantConversionRounds: 1 + 16777217 is 16777218, a float, and with the integer rounded first it is 16777216; here %q", got)
	}
	ir.PlantConversionRounds = false
	ir.PlantChosenConstantOfN = true
	if _, err := onGo(t, byIf); err == nil || !strings.Contains(err.Error(), "no declaration of target go realizes it") {
		t.Errorf("PlantChosenConstantOfN: a number of N beside a double is no operand of the target's, and here %v", err)
	}
	ir.PlantChosenConstantOfN = false
}

// AN INTEGER WHERE A FLOAT IS ASKED IS THAT NUMBER TOO (ir/include.go): given to a host's function, answered, chosen by an `if` or a loop, or an entry of a table. It was the verifier's to refuse, W5, with no line of the program.
func TestAnIntegerIsADoubleWhereOneIsAsked(t *testing.T) {
	planted.Beside(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	given := func(set string) string {
		return "use single\nexport fn f(n ∈ " + set + ") (single.F32) {\n    single.half(n)\n}\n"
	}
	for _, c := range []struct{ what, src, call, want string }{
		{"given to the host", given("0..9"), "F(9)", "4.5"},
		{"and one that may be none", given("0..2^24+1"), "", "f, line 3: n, an integer where a double is asked, must be within ±2^24, where it is one: not proven"},
		{"answered", setF32 + "export fn f(n ∈ 0..9) (F32) { n }\n", "F(9)", "9"},
	} {
		if got := onSingle(t, c.src, c.call); got != c.want && (c.call != "" || !strings.Contains(got, c.want)) {
			t.Errorf("%s: want %q, got %q", c.what, c.want, got)
		}
	}
	const all = `export fn f(x ∈ F64, n ∈ 0..9, k ∈ 0..3) (F64) {
    j = if x < 1 { n } else { 3 }
    y = if x < 1 { n } else { x }
    s = loop i = 0, s = n { i >= k -> s; else -> again(i + 1, round(F64, s * 0.5)) }
    t = array { s, n, 7, y }
    if j < 4 { t[j] } else { j }
}
`
	logicAsk(t, []logicCase{
		{"a table's entry, a loop's first and what is answered", all, ""},
		{"stored", "export fn f(x ∈ F64, n ∈ 0..9, i ∈ 0..1) (F64) { var b := array { x, x }; b[i] := n; b[0] }\n", ""},
		{"among several", "export fn f(x ∈ F64, n ∈ 0..9) (F64, Int, F64) { (n, n, x) }\n", ""},
		{"chosen, and it may be none", "export fn f(x ∈ F64, n ∈ 0..2^60) (F64) {\n    if x < 1 {\n        n\n    } else { x }\n}\n", "f, line 2: what is chosen here, an integer where a double is asked, must be within ±2^53, where it is one: not proven"},
		{"answered, and it may be no float", setF32 + "export fn f(n ∈ 0..2^30) (F32) { n }\n", "f, line 2: f's value inside its set: not proven"},
	})
	code, err := surfaceGen(t, "browser", map[string]string{"p.oro": all})
	if err != nil {
		t.Fatal(err)
	}
	// j, and so what is read: n where x < 1, its half's half, n itself, 7, y; and 5 answered as it is
	const calls = "[F(0, 0, 0), F(0, 1, 2), F(0, 2, 1), F(0.5, 3, 1), F(2.25, 8, 1), F(0, 5, 1)].join(' ')"
	if got := calledOnNode(t, code, calls); got != "0 1 7 3 2.25 5" {
		t.Errorf("it says %q", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantIntegerNotIncluded = true
	if _, err := onGo(t, all); err == nil || strings.Contains(err.Error(), "line") {
		t.Errorf("PlantIntegerNotIncluded: it is refused, and with no line of the program; here %v", err)
	}
	ir.PlantIntegerNotIncluded = false
	// the staging's inclusion, and the one of an integer whose kind it did not know (TestAChosenIntegerIsOneBesideADouble)
	eval.PlantIntegerNoFloat = true
	ir.PlantCallsIntegerLeft = true
	if got := onSingle(t, given("0..9"), "F(9)"); !strings.Contains(got, "W5") {
		t.Errorf("PlantIntegerNoFloat: the verifier refuses it, and here %q", got)
	}
	eval.PlantIntegerNoFloat = false
	ir.PlantCallsIntegerLeft = false
}

// A ROUNDING IS ONTO A SET, HOWEVER THE PROGRAM NAMES IT: by a target's module, by the name a file gives that module, in a scope, and in the target's own declarations, whose `ensure` says F32 above.
func TestARoundingOntoATargetsSet(t *testing.T) {
	planted.Beside(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const named = "use single\nexport fn f(x ∈ set { x ∈ single.F32 : 0 <= x && x <= 800 }) (single.F32) { round(single.F32, x + 1) }\n"
	renamed := strings.NewReplacer("use single", "use single as s", "single.F32", "s.F32").Replace(named)
	scoped := strings.Replace(named, "round(single.F32, x + 1)", "round(single.F32) { x + 1 }", 1)
	for what, src := range map[string]string{"by its module": named, "by the file's name of it": renamed, "in a scope": scoped} {
		if got := onSingle(t, src, "F(0.1)"); got != "1.100000023841858" {
			t.Errorf("%s: it says %q, and 1.1's float is 1.100000023841858", what, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantRoundedNameUnread = true
	if got := onSingle(t, named, ""); !strings.Contains(got, "is a number of N made from doubles and not rounded") {
		t.Errorf("PlantRoundedNameUnread: the rounding was of a set nobody knew, and here %q", got)
	}
	emit.PlantRoundedNameUnread = false
	core.PlantRoundedAtNoSet = true
	if got := onSingle(t, renamed, ""); !strings.Contains(got, "is a number of N made from doubles and not rounded") {
		t.Errorf("PlantRoundedAtNoSet: s.F32 is no set outside its file, and here %q", got)
	}
	core.PlantRoundedAtNoSet = false
}

// A TABLE OF C's `float` IS OF FLOATS IN MEMORY ON WINDOWS, four bytes an element, at a boundary and inside, and one the program says is of doubles is not (ADR 0291 item 5).
func TestATableOfFloatsIsHeldInFloats(t *testing.T) {
	planted.Beside(t)
	gen := func(src string) string {
		code, err := surfaceGen(t, "windows", map[string]string{"p.oro": setF32 + src})
		if err != nil {
			return "refused: " + err.Error()
		}
		return code
	}
	const made = "export fn f(n ∈ 0..100) (Array(F32)) { array { round(F32, k ÷ 10) : k ∈ 0..n } }\n"
	const inside = "export fn f(n ∈ 0..100) (F64) { var t := array { round(F32, k ÷ 10) : k ∈ 0..n }; loop i = 1 { i < len(t) -> { t[i] := t[i - 1]; again(i + 1) }; else -> () }; if n < len(t) { t[n] } else { 0 } }\n"
	const lent = "export fn f(b ∈ Array(F32) inout) () { if len(b) > 0 { b[0] := round(F32, b[0] ÷ 2) } }\n"
	const doubles = "export fn f(n ∈ 0..100) (F64) { var t := array { round(F64, k ÷ 10) : k ∈ 0..n }; loop i = 1 { i < len(t) -> { t[i] := t[i - 1]; again(i + 1) }; else -> () }; if n < len(t) { t[n] } else { 0 } }\n"
	const constants = "export fn f(n ∈ 0..1) (F64) { t = array { 0.5, 0.25 }; t[n] }\n"
	floats := func(code string) bool { return strings.Contains(code, "store float") }
	for what, src := range map[string]string{"answered": made, "inside": inside, "lent": lent} {
		if got := gen(src); !floats(got) || strings.Contains(got, "store double") {
			t.Errorf("%s: a table of floats is stored as floats, and here\n%s", what, got)
		}
	}
	for what, src := range map[string]string{"doubles": doubles, "constants": constants} {
		if got := gen(src); floats(got) || !strings.Contains(got, "store double") {
			t.Errorf("%s: nothing says it is of floats, and here\n%s", what, got)
		}
	}
	// one table, said to be of both by the two sides of its boundary
	const both = "export fn f(t ∈ Array(F32)) (Array(F64)) { t }\n"
	if got := gen(both); !strings.Contains(got, "one table is held in two ways") {
		t.Errorf("a table of floats answered as one of doubles is read at the wrong width, and here\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantFloatTableWide = true
	if got := gen(made); floats(got) {
		t.Errorf("PlantFloatTableWide: it is held in doubles, and here\n%s", got)
	}
	emit.PlantFloatTableWide = false
}

// WHAT A SET SAYS OF ITS DOUBLE IS KNOWN TO A CLAIM, at an entry point, where it is of any double of the set, and no more than it says.
func TestAClaimKnowsADoublesSet(t *testing.T) {
	planted.Beside(t)
	of := func(e string) error {
		_, err := onGo(t, "export fn g(x ∈ set { x ∈ F64 : -8 <= x && x <= 8 }) (F64) { assert "+e+"; x }\n")
		return err
	}
	for _, e := range []string{"x <= 9", "x <= 8", "!(x > 8)", "-8 <= x && x < 8.5", "x < 9 || x > 10"} {
		if err := of(e); err != nil {
			t.Errorf("assert %s of any x in -8..8: %v", e, err)
		}
	}
	for _, e := range []string{"x <= 7", "x < 8", "!(x <= 9)", "x < 7.5 && x < 9", "x > 9 || x < 0"} {
		if err := of(e); err == nil || !strings.Contains(err.Error(), "`assert`") {
			t.Errorf("assert %s is false of some x in -8..8, and here %v", e, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantDoubleComparedByTheGrid = true
	if err := of("x <= 9"); err == nil {
		t.Error("PlantDoubleComparedByTheGrid: the prover knows no interval of a double, and it is proven")
	}
	ir.PlantDoubleComparedByTheGrid = false
}
