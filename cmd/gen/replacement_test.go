package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A REPLACEMENT IS ITS IMAGE (ADR 0229; core/image.go): {e : x̄ ∈ S̄} is {y ∈ B : ∃ x̄ ∈ S̄ : y = e}, B the least set that holds the image: a range, a
// grid, or a hull with what divides.
func TestAReplacementIsItsImage(t *testing.T) {
	gen := func(src string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src + "\n"})
		return err
	}
	// g of a set, and a call of it
	of := func(set, call, params string) string {
		return "fn g(y ∈ " + set + ") (Int) { y }\nexport fn f(" + params + ") (Int) { " + call + " }"
	}
	price := func(m, arg string) string {
		return "set Price = set { m * 0.01 : m ∈ 0.." + m + " }\nfn twice(p ∈ Price) (fixed(100, 0..40)) { p * 2 }\n" +
			"export fn f(p ∈ fixed(100, 0.." + arg + ")) (fixed(100, 0..40)) { twice(p) }"
	}
	const even = "set Even = set { 2 * k : k ∈ 0..49 }\n"
	const square = "set { k * k : k ∈ 0..9 }"
	const threes = "set { 3 * k : k ∈ 0..33 }"
	cases := []struct{ what, src, want string }{
		{"a multiple", of(threes, "g(3 * k)", "k ∈ 0..33"), ""},
		{"no multiple", of(threes, "g(3 * k + 1)", "k ∈ 0..32"), "g requires y % 3 == 0, which does not hold"},
		{"a multiple by a guard", of(threes, "if n % 3 == 0 { g(n) } else { 0 }", "n ∈ 0..99"), ""},
		{"and what it says", "fn g(y ∈ " + threes + ") (Int) { assert y % 3 == 0; y / 3 }\nexport fn f() (Int) { g(9) }", ""},
		{"a shifted range is a range", of("set { 5 - k : k ∈ 0..9 }", "g(k)", "k ∈ -4..5"), ""},
		{"and no more", of("set { k + 1 : k ∈ 0..9 }", "g(k)", "k ∈ 0..10"), "parameter y is in 1..10"},
		{"negative steps", of("set { 1 - 4 * k : k ∈ 0..5 }", "g(1 - 4 * k)", "k ∈ 0..5"), ""},
		{"two binders", "fn g(y ∈ set { 10 * a + b : a ∈ 0..9, b ∈ 0..4 }) (Int) { assert y % 10 < 5; y }\nexport fn f(a ∈ 0..9) (Int) { g(10 * a + 4) }", ""},
		{"two binders, past", of("set { 10 * a + b : a ∈ 0..9, b ∈ 0..4 }", "g(10 * a + 5)", "a ∈ 0..8"), "∃ a ∈ 0..9 : ∃ b ∈ 0..4 : y == 10 * a + b"},
		{"a square", of(square, "g(49)", ""), ""},
		{"no square", of(square, "g(50)", ""), "which is false, with y = 50"},
		{"a square by its root", of(square, "g(k * k)", "k ∈ 0..9"), ""},
		{"a square by a sum's", of(square, "g((k + 1) * (k + 1))", "k ∈ 0..8"), ""},
		{"a square and one", of(square, "g(k * k + 1)", "k ∈ 0..8"), "∃ k ∈ 0..9 : y == k * k, which does not follow"},
		{"a sum of two squares", of("set { a * a + b * b : a ∈ 0..9, b ∈ 0..9 }", "g(a * a + b * b)", "a ∈ 0..9, b ∈ 0..9"), ""},
		{"of a replacement", even + of("set { 3 * e : e ∈ Even }", "g(12)", ""), ""},
		{"of a replacement, not in it", even + of("set { 3 * e : e ∈ Even }", "g(9)", ""), "which is false, with y = 9"},
		{"by a header's parameter", "fn g(n ∈ 1..9, y ∈ set { n * k : k ∈ 0..9 }) (Int) { y }\nexport fn f(k ∈ 0..9) (Int) { g(4, 4 * k) }", ""},
		{"a set-valued function's", "set Times(n) = set { n * k : k ∈ 0..9 }\n" + of("Times(7)", "g(7 * k)", "k ∈ 0..9"), ""},
		{"a result", "fn g(k ∈ 0..33) (" + threes + ") { 3 * k }\nexport fn f(k ∈ 0..33) (Int) { x = g(k); assert x % 3 == 0; x }", ""},
		{"a result that is not", "fn g(k ∈ 0..33) (set { 3 * j : j ∈ 0..34 }) { 3 * k + 1 }\nexport fn f(k ∈ 0..33) (Int) { g(k) }", "result % 3 == 0"},
		{"a table of them", "fn g(t ∈ Array(" + threes + ")) (Int) where len(t) > 0 { t[0] }\nexport fn f(n ∈ 0..9) (Int) { g(array { 3 * n, 6 }) }", ""},
		{"a table not of them", "fn g(t ∈ Array(" + threes + ")) (Int) where len(t) > 0 { t[0] }\nexport fn f(n ∈ 0..9) (Int) { g(array { n, 6 }) }", "t ∈ Array(set { y ∈ 0..99 : y % 3 == 0 })"},
		{"whole cents", price("1000", "10"), ""},
		{"more than its cents", price("1000", "11"), "p ∈ D(2, 0..10)"},
		{"an end between integers", price("999", "9"), ""},
		{"past an end between integers", price("999", "10"), "p <= 9.99"},
		{"a test", "export fn f(n ∈ 0..99) (Int) { if n ∈ " + threes + " { assert n % 3 == 0; n / 3 } else { 0 } }", ""},
		{"a quantifier over a named set", even + "export fn f() (Int) { assert ∀ e ∈ Even : e % 2 == 0; assert ∃ e ∈ Even : e == 8; 1 }", ""},
		{"and a false one", even + "export fn f() (Int) { assert ∃ e ∈ Even : e == 7; 1 }", "an `assert` is false"},
		{"no grid", of("set { k * 0.15 : k ∈ 0..9 }", "1", ""), "write the grid and its condition"},
		{"no integers", of("set { (k, k) : k ∈ 0..9 }", "1", ""), "is not found from its formula"},
		{"no set", of("set { 2 * 3 }", "1", ""), "by its values, `set { e : x ∈ S }`"},
	}
	for _, c := range cases {
		switch err := gen(c.src); {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.what, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", c.what, c.want, err)
		}
	}
	planted := func(p *bool, what, src, want string) {
		t.Helper()
		if !planted.Due(t) { // the package's: the closure's own name is in scope only after its statement
			return
		}
		*p = true
		defer func() { *p = false }()
		if err := gen(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want it refused with %q, got %v", what, want, err)
		}
	}
	planted(&ir.PlantNoWitness, "with no value tried", of(square, "g(k * k)", "k ∈ 0..9"), "∃ k ∈ 0..9 : y == k * k")
	planted(&core.PlantSeparationUntested, "with a separation untested", "export fn f(n ∈ 0..99) (Bool) { n ∈ "+threes+" }", "`∈` is membership")
	planted(&core.PlantQuantifierSetUnread, "with a quantifier's set unread", even+"export fn f() (Int) { assert ∃ e ∈ Even : e == 8; 1 }", "Even")
}

// THE DECIMALS ARE THEIR DEFINITION (numbers.md §2): D(k, lo..hi) = {m ÷ 10^k : m ∈ 10^k·lo..10^k·hi}, one type by either spelling.
func TestTheDecimalsAreTheirDefinition(t *testing.T) {
	t.Parallel()
	src := "set Dec(k, lo, hi) = set { m ÷ 10^k : m ∈ lo..hi }\nfn g(p ∈ Dec(2, 0, 1000)) (D(2, 0..10)) { p }\nfn h(p ∈ D(2, 0..10)) (Dec(2, 0, 1000)) { p }\n" +
		"export fn f(p ∈ D(2, 0..10)) (D(2, 0..10)) { g(h(p)) }\n"
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
		t.Errorf("D(2, 0..10) and its definition: %v", err)
	}
}

// A BINDER CLAIMS THE SET ITS DEFINITION IS GIVEN (set-aside-2026-12-12 §3): E is a static value (ADR 0213), and `x ∈ E = v` a claim of it.
func TestABinderClaimsTheSetItsDefinitionIsGiven(t *testing.T) {
	const at = "fn at(t, E) { i ∈ E = len(t) - 1; t[i] }\nexport fn f(t ∈ Array(0..9)) (Int) where len(t) == 5 { "
	gen := func(src string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src + "\n"})
		return err
	}
	for _, c := range []struct{ src, want string }{
		{at + "at(t, 0..9) }", ""},
		{at + "at(t, 0..3) }", "∈ 0..3"},
		{at + "at(t, 5) }", "which is no set"},
		{"fn id(E) { fn(v) { x ∈ E = v; x } }\nexport fn f(n ∈ 0..10) (Int) { id(0..9)(n) }", "∈ 0..9 is not proven"},
		{"fn id(E, v) { x ∈ E = v; x }\nexport fn f(n ∈ 0..9) (Int) { id(String, n) }", "String is required here"},
	} {
		if err := gen(c.src); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s\n  want %q, got %v", c.src, c.want, err)
		}
	}
	core.PlantStaticSetUnread = true
	defer func() { core.PlantStaticSetUnread = false }()
	if err := gen(at + "at(t, 0..9) }"); err == nil || !strings.Contains(err.Error(), "which is no set") {
		t.Errorf("with the given set unread, want E refused as no set, got %v", err)
	}
}

// A CLAIM IS DECIDED BY WHAT IT IS COMPUTED FROM (ir/prove.go, cone; image-2026-12-12): printing two prices puts a division and a remainder a digit
// beside a claim of the same amount, and past a size the exact decision was not asked.
func TestAClaimIsDecidedByWhatItIsComputedFrom(t *testing.T) {
	src := func(want string) string {
		return `use io
use num
set Cash = set { 5 * n : n ∈ 0..20000 }
fn rounded(c ∈ 0..100000) (Cash) { (c + 2) / 5 * 5 }
fn francs(c ∈ Cash) (set { 100 * f : f ∈ 0..1000 }, set { 5 * n : n ∈ 0..19 }) { (c - c % 100, c % 100) }
fn price(c ∈ 0..100000) (D(2, 0..1000)) { c ÷ 100 }
fn coin(n ∈ 0..1000) { if n > 0 { () } else { () } }
fn pay(c ∈ Cash) {
    (f, rest) = francs(c)
    assert f % 500 % 200 % 100 == ` + want + `
    coin(rest % 50 % 20 % 10 / 5)
}
export fn receipt(total ∈ 0..100000) {
    c = rounded(total)
    io.print_line("total " ++ num.decimal(price(total), 2))
    io.print_line("cash  " ++ num.decimal(price(c), 2))
    io.print_line("half  " ++ num.decimal(price(total / 2), 2))
    io.print_line("third " ++ num.decimal(price(total / 3), 2))
    pay(c)
}
`
	}
	gen := func(want string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src(want)})
		return err
	}
	if err := gen("0"); err != nil {
		t.Errorf("the claim beside the prices: %v", err)
	}
	if err := gen("1"); err == nil || !strings.Contains(err.Error(), "`assert`") {
		t.Errorf("a false one: want it refused, got %v", err)
	}
	ir.PlantNoCone = true
	defer func() { ir.PlantNoCone = false }()
	if err := gen("0"); err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("with the cone not decided, want the claim unproven, got %v", err)
	}
}
