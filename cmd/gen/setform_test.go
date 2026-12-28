package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// THE OPERATORS ON SETS ARE MEMBERSHIP (ADR 0308 item 3; core/setform.go), whatever the sets are of. Each row is a set, a value that is in it and one that is not, and what the refusal
// of the second says is asked: found by hand from χ(A ∩ B) = χ(A) ∧ χ(B), χ(A ∪ B) = χ(A) ∨ χ(B), χ(A ∖ B) = χ(A) ∧ ¬χ(B).
func TestTheOperatorsOnSetsAreMembership(t *testing.T) {
	planted.Beside(t)
	const (
		even   = "set Even = set { n ∈ Int : n mod 2 == 0 }\nset Third = set { n ∈ Int : n mod 3 == 0 }\n"
		color  = "set Color = 'red ∪ 'green ∪ 'blue\n"
		shape  = "set Shape = 'dot ∪ 'line ∪ 'circle(Nat)\n"
		pairs  = "set Rising = set { r ∈ record { a ∈ Int, b ∈ Int } : r.a < r.b }\nset Above = set { r ∈ record { a ∈ Int, b ∈ Int } : r.a > 0 }\n"
		sorted = "set Sorted = set { t ∈ Array(Int) : ∀ i ∈ 0..len(t) - 2 : t[i] <= t[i + 1] }\n"
		grows  = "set Grows = set { f ∈ fn(u ∈ Int) (Int) pure : ∀ a ∈ Int : f(a) >= a }\nset Fixes = set { f ∈ fn(u ∈ Int) (Int) pure : f(0) == 0 }\n"
		text   = "set Named = set { s ∈ String : s != \"\" }\nset NotX = set { s ∈ String : s != \"x\" }\n"
	)
	// which of the three faults each is seen by
	const unread, base, tags = 1, 2, 4
	rows := []struct {
		decls, set, in, out, asks string
		by                        int
	}{
		{even, "Even ∩ Third", "6", "4", "x mod 3 == 0", unread | base},
		{even, "Even ∪ Third", "3", "5", "x mod 2 == 0 || x mod 3 == 0", unread | base},
		{even, "Even ∖ Third", "4", "6", "x mod 3 != 0", unread | base},
		{even, "0..100 ∩ Even", "8", "7", "x mod 2 == 0", unread | base},
		{even, "0..100 ∩ Even", "8", "102", "in 0..100", unread},
		{even, "(Even ∪ Third) ∖ 0..5", "9", "4", "!(0 <= x && x <= 5)", unread | base},
		{color, "Color ∖ 'blue", "'red", "'blue", "x != 'blue", unread | base | tags},
		{color, "Color ∩ ('red ∪ 'green)", "'red", "'blue", "x == 'red || x == 'green", unread | base | tags},
		{color, "Color ∖ ('blue ∪ 'red)", "'green", "'blue", "x != 'blue", unread | base | tags},
		{shape, "Shape ∖ 'dot", "'circle(3)", "'dot", "x != 'dot", unread | base | tags},
		{shape, "Shape ∩ 'dot", "'dot", "'circle(3)", "x == 'dot", unread | base | tags},
		{"", "(0..9 × 0..9) ∩ (5..29 × 0..3)", "(7, 2)", "(3, 2)", "in 5..9", unread},
		{"", "(0..3 × 0..3) ∪ (7..9 × 0..1)", "(8, 1)", "(8, 2)", "within requires", unread | base},
		{"", "record { a ∈ 0..9 } ∩ record { a ∈ 5..29 }", "record { a : 7 }", "record { a : 3 }", "in 5..9", unread},
		{"", "record { a ∈ 0..9 } ∖ record { a ∈ 5..20 }", "record { a : 3 }", "record { a : 7 }", "within requires !(", unread | base},
		{pairs, "Rising ∩ Above", "record { a : 1, b : 2 }", "record { a : 0, b : 2 }", "x.a > 0", unread | base},
		{pairs, "Rising ∖ Above", "record { a : 0, b : 2 }", "record { a : 1, b : 2 }", "!(x.a > 0)", unread | base},
		{"", "Array(0..9) ∩ Array(5..29)", "array { 7, 8 }", "array { 3, 8 }", "Array(5..9)", unread},
		{"", "Array(0..3) ∪ Array(7..9)", "array { 7, 8 }", "array { 1, 8 }", "within requires", unread | base},
		{sorted, "Array(Int) ∖ Sorted", "array { 2, 1 }", "array { 1, 2 }", "within requires !(", unread | base},
		{text, "Named ∩ NotX", "\"a\"", "\"x\"", "x != \"x\"", unread | base},
		{text, "String ∖ Named", "\"\"", "\"x\"", "x != \"\"", unread | base},
		{grows, "Grows ∩ Fixes", "fn(u) { u + u * u }", "fn(u) { u + 1 }", "x(0) == 0", unread | base},
		{grows, "Grows ∪ Fixes", "fn(u) { u + 1 }", "fn(u) { u - 1 }", "|| x(0) == 0", unread | base},
		// inside a set that is made of others
		{even, "record { a ∈ Even ∩ Third }", "record { a : 6 }", "record { a : 4 }", "set { n ∈ Int : n mod 2 == 0 && n mod 3 == 0 }", unread | base},
		{color, "Array(Color ∖ 'blue)", "array { 'red }", "array { 'red, 'blue }", "set { n ∈ Color : n != 'blue }", unread | base | tags},
	}
	ask := func(decls, set, v string) error {
		_, err := genSets(t, decls+"fn within(x ∈ "+set+") () { }\nexport fn f() (Int) { within("+v+"); 1 }\n")
		return err
	}
	says := func(err error, what string) bool { return err != nil && strings.Contains(err.Error(), what) }
	for _, r := range rows {
		if err := ask(r.decls, r.set, r.in); err != nil {
			t.Errorf("%s is in %s: %v", r.in, r.set, err)
		}
		if err := ask(r.decls, r.set, r.out); !says(err, r.asks) {
			t.Errorf("%s is not in %s: want %q, got %v", r.out, r.set, r.asks, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	each := func(name string, by int) {
		for _, r := range rows {
			if r.by&by != 0 && says(ask(r.decls, r.set, r.out), r.asks) {
				t.Errorf("%s: %s is still refused of %s", name, r.out, r.set)
			}
		}
	}
	core.PlantSetOperatorsOfRanges = true
	each("PlantSetOperatorsOfRanges", unread)
	core.PlantSetOperatorsOfRanges = false
	core.PlantOperatorsBaseAlone = true
	each("PlantOperatorsBaseAlone", base)
	core.PlantOperatorsBaseAlone = false
	core.PlantConstructorIsNoSet = true
	defer func() { core.PlantConstructorIsNoSet = false }()
	each("PlantConstructorIsNoSet", tags)
}

// TWO SETS OF DIFFERENT KINDS HAVE NO ELEMENT IN COMMON, and a value of one or the other needs a constructor: each refusal says which it is and what to write.
func TestSetsOfDifferentKindsAreRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ set, says string }{
		{"Int ∪ String", "is a value of Int or of String, and those are sets of different kinds"},
		{"Int ∩ String", "is in both Int and String, and nothing is"},
		{"record { a ∈ Int } ∩ record { b ∈ Int }", "and nothing is"},
		{"record { a ∈ Int } ∪ record { a ∈ String }", "by a constructor each"},
		{"record { a ∈ Int } ∖ record { a ∈ Int }", "takes nothing away or leaves nothing"},
		{"Int ∩ Nosuch", "names Nosuch, which is no set"},
		{"Array(Int ∩ String)", "is in both Int and String"},
	} {
		if _, err := genSets(t, "fn within(x ∈ "+c.set+") () { }\nexport fn f() (Int) { 1 }\n"); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want %q, got %v", c.set, c.says, err)
		}
	}
}

// A SET WITH LAWS IS NARROWED BY ONE MORE, a record of functions as anything else is: a commutative way is a monoid and one law, and what is given owes the laws of both.
func TestASetWithLawsIsNarrowed(t *testing.T) {
	planted.Beside(t)
	const decls = `set Way = record { unit ∈ Int, op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure }
set Monoid = set { m ∈ Way : (∀ a ∈ Int : m.op(m.unit, a) == a && m.op(a, m.unit) == a) && (∀ a ∈ Int : ∀ b ∈ Int : ∀ c ∈ Int : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }
set Commutative = set { way ∈ Monoid : ∀ a ∈ Int : ∀ b ∈ Int : way.op(a, b) == way.op(b, a) }
fn twice(m ∈ Commutative, x ∈ 0..9) (Int) { m.op(x, x) }
`
	ask := func(record string) error {
		_, err := genSets(t, decls+"export fn f() (Int) { twice("+record+", 3) }\n")
		return err
	}
	rows := []struct{ what, record, asks string }{
		{"a sum", "record { unit : 0, op : fn(a, b) { a + b } }", ""},
		{"the first of two, which is not commutative", "record { unit : 0, op : fn(a, b) { if a == 0 { b } else { a } } }", "m.op(b, a)"},
		{"a mean, which is no monoid", "record { unit : 0, op : fn(a, b) { a * b + a + b + 1 } }", "m.op(m.unit, a) == a"},
	}
	for _, r := range rows {
		if err := ask(r.record); r.asks == "" && err != nil || r.asks != "" && (err == nil || !strings.Contains(err.Error(), r.asks)) {
			t.Errorf("%s: want %q, got %v", r.what, r.asks, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantLawfulSetOnce = true
	defer func() { core.PlantLawfulSetOnce = false }()
	if err := ask(rows[0].record); err == nil {
		t.Error("PlantLawfulSetOnce: a set with laws is narrowed all the same")
	}
}
