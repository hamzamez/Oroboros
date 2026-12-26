package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// MAX + 1 IS NEARER MAX THAN WHAT COMES AFTER, so it rounds to a number and is no overflow: the bound 2^1024 - 2^970 lies between two ends a double can be, and is decided on ℚ (the book's finding 387).
func TestTheLargestDoublePlusOneRounds(t *testing.T) {
	up := func(most, sum string) string {
		return "set S = set { y ∈ F64 : 0 <= y && y <= " + most + " }\nexport fn f(x ∈ F64, y ∈ S) (F64) { round(F64, " + sum + ") }"
	}
	logicAsk(t, []logicCase{
		{"one more", up("1", "x + 1"), ""},
		{"one less", up("1", "x - 1"), ""},
		{"less than half of what comes after", up("2^969", "x + y"), ""},
		{"half of it, which rounds up", up("2^970", "x + y"), "may overflow F64"},
		{"and below", up("2^970", "x - y"), "may overflow F64"},
		{"twice", up("1", "x * 2"), "may overflow F64"},
	})
	logicPlanted(t, &ir.PlantTermEndRounded, "the end as the double above it", up("1", "x + 1"), "may overflow F64")
}

// WHAT IS LENT AND HANDED ON IS NAMED: the refusal spoke of a buffer `…` used after, where the parameter is what was given away (the book's finding 388).
func TestWhatIsLentAndHandedOnIsNamed(t *testing.T) {
	files := map[string]string{"p.oro": "use held\nuse go/bytes\nexport fn wrap(line ∈ Array(0..255) inout) (b ∈ bytes.Buffer) ensure line' ↦ _ { held.over(line) }\n",
		"held/go.oro": "provides go held {\n    use go/bytes\n    pub fn over(buf ∈ Array(0..255)) (b ∈ bytes.Buffer) ensure b ↦ _ { host expr \"bytes.NewBuffer(${buf})\" import \"bytes\" }\n}\n"}
	const want = "wrap is lent line, which its caller has again after it, and gives it to held.over"
	if _, err := surfaceGen(t, "go", files); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a buffer lent and given away: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLentHandedUnnamed = true
	defer func() { eval.PlantLentHandedUnnamed = false }()
	if _, err := surfaceGen(t, "go", files); err == nil || strings.Contains(err.Error(), want) {
		t.Errorf("with the fault: %v", err)
	}
}

// A TABLE'S STORAGE IS OWED NO SET (cmd/build's TestATableFilledHasItsClaimedSet): it held zeros before it was filled, and the claim is of what it holds where it is given.
func TestATablesStorageIsNoClaimOfIt(t *testing.T) {
	fill := func(value string) string {
		return "export fn s(n ∈ 0..100) (Array(1..9)) { var t := array { 1 : _ ∈ 0..n }; loop i = 0 { i > n -> t; else -> { t[i] := " + value + "; again(i + 1) } } }"
	}
	logicAsk(t, []logicCase{{"filled with ones and more", fill("1 + i / 20"), ""}, {"and with zeros", fill("i / 20"), "does not establish that its result is in Array(1..9)"},
		{"a part not filled", strings.Replace(fill("1"), "0..n }", "0..n + 1 }", 1), ""},
		{"zeros left", strings.Replace(strings.Replace(fill("1"), "1 : _", "0 : _", 1), "i > n", "i >= n", 1), "does not establish"}})
	logicPlanted(t, &ir.PlantStorageOwedTheSet, "the storage asked", fill("1 + i / 20"), "its elements are only known to lie in [0, 6]")
}

// A BLOCK WITH NO VALUE SAYS ITS LINE and what to write. It said "a block ends in a assert, not a value", of no line.
func TestABlockWithNoValueSaysItsLine(t *testing.T) {
	t.Parallel()
	const head = "export fn f(n ∈ Nat) () {\n    "
	logicAsk(t, []logicCase{
		{"an assert", head + "assert n >= 0\n}", "line 2: a block's value is its last line, and this block ends in an `assert`, which has none: end it with `()`"},
		{"a binding", head + "ignore(n)\n    m = n + 1\n}", "line 3: a block's value is its last line, and this block ends in a binding"},
		{"and ended", head + "assert n >= 0\n    ()\n}", ""},
	})
}
