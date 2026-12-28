package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SIGNED SUM IS THE GROUP COMPLETION'S (ADR 0098): on windows, which has no
// bignum, a + b with a = 3^100 and b = -(5^60) is a's sign and |a| - |b|, the
// numeral the hosts' bignums print. THE PLANTED FAULT (ir.PlantSignFault) takes the
// magnitude's sum, ignoring the signs, and must print another.
func TestASignedSumIsTheGroupCompletions(t *testing.T) {
	planted.Beside(t)
	// k is 1, and only the run knows it: of constants the sums were folded, and no sum of the group's was made
	const src = "use win/print\nuse os\n" +
		"fn calc(n ∈ 0..1, k ∈ 0..1) (0 - pow(2, 200)..2^200) {\n" +
		"    a = if k == 1 { 3^100 } else { 7 }\n" +
		"    b = if k == 1 { 0 - 5^60 } else { 0 - 9 }\n" +
		"    if n == 0 { a + b } else { b + b }\n}\n" +
		"export fn main() {\n    k = len(os.Args()) % 2\n" +
		"    print.print_str(decimal(calc(0, k)))\n" +
		"    print.print_str(decimal(calc(1, k)))\n}\n"
	want := "515376653370273342632913923803380576748738381376 -1734723475976807094411924481391906738281250"
	out, err := buildAndRun(t, src, "windows", "")
	if err != nil || strings.Join(strings.Fields(out), " ") != want {
		t.Errorf("signed sums on windows: %q, %v; want %s", out, err, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSignFault = true
	out, err = buildAndRun(t, src, "windows", "")
	ir.PlantSignFault = false
	if err == nil && strings.Join(strings.Fields(out), " ") == want {
		t.Errorf("the magnitudes' sum whatever the signs, and windows prints the same: %q", out)
	}
}

// AN UNBOUNDED DIFFERENCE IS K(ℕ*)'s (ADR 0099): on windows, with ℤ as the set,
// 3^200 − 7^90 is a numeral of any length, and prints Python's. THE PLANTED
// FAULT takes the library's sum for the difference, and must print another.
// The operands are opaque, z a loop's 0: closed, the difference is a point the
// decision computes exactly since ADR 0179, and the library would not run.
func TestAnUnboundedDifferenceIsTheNumeralsOfAnyLength(t *testing.T) {
	planted.Beside(t)
	const src = "use win/print\n" +
		"fn calc(n ∈ 0..1, z ∈ 0..1) (Int) {\n" +
		"    a = 3^200 + z\n" +
		"    b = 7^90 + z\n" +
		"    if n == 0 { a - b } else { 0 - b - a }\n}\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 2 -> { print.print_str(decimal(calc(i, i - i))); again(i + 1) }\n" +
		"        else -> ()\n" +
		"    }\n}\n"
	want := "265613988875874769327330844441458582469893325939849349897520956915807512043087616622264459016752 " +
		"-265613988875874769350231799630100671188573579366939642051628966562377469759516749366504939071250"
	out, err := buildAndRun(t, src, "windows", "")
	if err != nil || strings.Join(strings.Fields(out), " ") != want {
		t.Errorf("unbounded differences on windows: %q, %v; want %s", out, err, want)
	}
	if !planted.Due(t) {
		return
	}
}

// A QUOTIENT BY A NUMERAL IS ALGORITHM D's (ADR 0099, R3c): on windows, x / y
// and x % y take the add-back, D6, and print Python's numerals. At B = 2⁶⁴ an
// add-back is about 2/B likely, so the pair is CONSTRUCTED: y = (v_t, v₂, B − 1)
// normalized, and x = q·(v_t·B² + v₂·B), whose top digits give q̂ = q and pass
// D3's two-digit test while x − q·y = −q·(B − 1) < 0 (an exact model of the
// library's loop counts the add-back). THE PLANTED FAULT drops the add-back,
// so q̂ one too large stays, and must print others. The operands are opaque, z
// a loop's 0 the reducer does not see: on literals the reducer divides them
// itself, exactly (ADR 0156), and Algorithm D would not run.
func TestAQuotientByANumeralIsAlgorithmDs(t *testing.T) {
	planted.Beside(t)
	const src = "use win/print\n" +
		"fn calc(n ∈ 0..1, z ∈ 0..1) (Int) {\n" +
		"    x = 9415652603080021145753684134811499624153533166696051769344 + z\n" +
		"    y = 3138550867693340381917894711603833208069624466305726808063 + z\n" +
		"    if n == 0 { x / y } else { x % y }\n}\n" +
		"export fn main() {\n" +
		"    loop i = 0 {\n" +
		"        i < 2 -> { print.print_str(decimal(calc(i, i - i))); again(i + 1) }\n" +
		"        else -> ()\n" +
		"    }\n}\n"
	want := "2 3138550867693340381917894711603833208014284234084598153218"
	out, err := buildAndRun(t, src, "windows", "")
	if err != nil || strings.Join(strings.Fields(out), " ") != want {
		t.Errorf("Algorithm D on windows: %q, %v; want %s", out, err, want)
	}
	if !planted.Due(t) {
		return
	}
	// y = 3.1·10⁵⁷ + z is not 0, which `/` owes: its exact form is past the
	// linear fragment's int64, so the fragment holds its weakening, y ≥ 2⁶³ − 1
	// (assumeBigOffset, ADR 0179); without it the division is refused
	emit.PlantNoAddBack = true
	defer func() { emit.PlantNoAddBack = false }()
	out, err = buildAndRun(t, src, "windows", "")
	if err == nil && strings.Join(strings.Fields(out), " ") == want {
		t.Errorf("without the add-back the numerals are still right: the witness cannot fail")
	}
}

// A BOUNDED QUOTIENT MOVES TO THE NUMERALS OF ANY LENGTH (ADR 0099, R3c): on
// windows, which has no bignum, a program in 0..2^460 that divides by a big
// value is beyond the fixed limbs, and K(ℕ*) takes it whole: the quotients
// print Python's numerals. Its claim is decided at the definition (ADR 0179):
// 3³⁶⁰ / 7⁴⁰ has 459 bits, so 0..2^460 holds, where the case first claimed
// 0..2^300, false at n = 2, and relied on the run-time check's crash. Under
// the old rule that claim is refused now (cmd/build's
// TestAClaimAboveTheWordIsDecided covers the rule). THE PLANTED FAULT keeps the
// program on the fixed limbs, where it must not run.
func TestABoundedQuotientMovesToTheNumeralsOfAnyLength(t *testing.T) {
	t.Parallel()
	const src = "use win/print\n" +
		"fn calc(n ∈ 0..2) (0..2^460) {\n" +
		"    a = 3^180\n" +
		"    b = 7^40 + n\n" +
		"    if n == 2 { a * a / b } else { a / b + a % b }\n}\n" +
		"export fn main() {\n" +
		"    print.print_str(decimal(calc(0)))\n" +
		"    print.print_str(decimal(calc(1)))\n" +
		"    print.print_str(decimal(calc(2)))\n}\n"
	want := "11964767091463786734584556628644403953403431640331601 " +
		"11964767091463786734582602581825694949127182091174155 " +
		"911444227014165413108911169253664278574575681004616403909795251904164104773714505631712260392445266208660746134844992344224483943039240123"
	out, err := buildAndRun(t, src, "windows", "")
	if err != nil || strings.Join(strings.Fields(out), " ") != want {
		t.Errorf("a bounded quotient on windows: %q, %v; want %s", out, err, want)
	}
	if _, err := buildAndRunNoExec(t, strings.Replace(src, "(0..2^460)", "(0..2^300)", 1), "windows"); err == nil ||
		!strings.Contains(err.Error(), "does not establish") {
		t.Errorf("the claim 0..2^300, false at n = 2, should be refused at the definition: %v", err)
	}
}
