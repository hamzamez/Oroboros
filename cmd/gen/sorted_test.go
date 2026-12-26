package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// verdict is whether each program compiles, and that one refused is refused for its reason.
func verdicts(t *testing.T, cases []struct{ what, src, why string }) {
	t.Helper()
	for _, c := range cases {
		_, err := genGo(t, c.src)
		if c.why == "" && err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		if c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want %q, got %v", c.what, c.why, err)
		}
	}
}

// refusedWith reports whether a program that compiles is refused with a fault on.
func refusedWith(t *testing.T, fault *bool, src string) bool {
	t.Helper()
	*fault = true
	_, err := genGo(t, src)
	*fault = false
	return err != nil
}

// A SORT'S ANSWER HOLDS WHAT IT WAS GIVEN, AND IN ORDER (sort.Ints' own promise): what is so of each element before is so of each after, whatever is known of them, by their set, by a claim, or by how the table was made; of a segment, of its elements alone; and nothing that ties an
// element to its place.
func TestASortedTableHoldsWhatItWasGiven(t *testing.T) {
	const (
		made  = "use go/sort\nexport fn f(a ∈ 0..9, b ∈ 0..9, c ∈ 0..9) (r ∈ Int) {\n    var t := array { a, b, c }\n    sort.Ints(t)\n    assert CLAIM\n    t[0]\n}\n"
		told  = "use go\nuse go/sort\nexport fn f(t ∈ Array(go.Word) inout) (r ∈ Int) where len(t) >= 2 && (∀ i ∈ 0..len(t) - 1 : t[i] >= 5) {\n    sort.Ints(t)\n    assert CLAIM\n    7\n}\n"
		part  = "use go\nuse go/sort\nexport fn f(t ∈ Array(go.Word) inout, n ∈ 1..100) (r ∈ Int) where n < len(t) && (∀ i ∈ 0..n - 1 : t[i] >= 5) {\n    sort.Ints(t[0:n])\n    assert CLAIM\n    7\n}\n"
		place = "use go\nuse go/sort\nexport fn f(t ∈ Array(go.Word) inout) (r ∈ Int) where len(t) >= 2 && len(t) <= 100 && (∀ i ∈ 0..len(t) - 1 : t[i] >= i) {\n    sort.Ints(t)\n    assert CLAIM\n    7\n}\n"
	)
	of := func(src, claim string) string { return strings.Replace(src, "CLAIM", claim, 1) }
	const open = "an `assert` "
	verdicts(t, []struct{ what, src, why string }{
		{"its elements' set", of(made, "0 <= t[1] && t[1] <= 9"), ""},
		{"one of three", of(made, "t[2] == a || t[2] == b || t[2] == c"), ""},
		{"in order", of(made, "t[0] <= t[1] && t[1] <= t[2]"), ""},
		{"told of each", of(told, "t[1] >= 5"), ""},
		{"told of each, of every one after", of(told, "∀ i ∈ 0..len(t) - 1 : t[i] >= 5"), ""},
		{"a segment's", of(part, "t[n - 1] >= 5"), ""},

		{"the first is not a", of(made, "t[0] == a"), open},
		{"a bound one of them passes", of(made, "t[2] <= 8"), open},
		{"strictly in order", of(made, "t[0] < t[1]"), open},
		{"a bound too high", of(told, "t[0] >= 6"), open},
		{"past the segment", of(part, "t[n] >= 5"), open},
		{"what ties an element to its place", of(place, "t[1] >= 1 && t[0] == 0"), open},
	})
	often := "use go\nuse go/sort as gs\nuse sort\nexport fn f(a ∈ 0..9, b ∈ 0..9, x ∈ 0..9) (r ∈ Int) where a != x && b == x {\n    var c := array { a, b }\n    assert sort.count(c, 2, x) == 1\n    gs.Ints(c)\n    assert CLAIM\n    7\n}\n"
	verdicts(t, []struct{ what, src, why string }{
		{"each as often as before", of(often, "sort.count(c, 2, x) == 1"), ""},
		{"more often than before", of(often, "sort.count(c, 2, x) == 2"), open},
	})
	lookup, err := os.ReadFile("../../examples/logic/lookup.oro")
	if err != nil {
		t.Fatal(err)
	}
	stored := ir.NoCache
	ir.NoCache = true // a stored proof says nothing
	defer func() { ir.NoCache = stored }()
	said := func() int { // of members in a program that sorts by a comparator, whose order is its fact of several variables
		was := ir.MembersSaid.Get()
		if _, err := genGo(t, string(lookup)); err != nil {
			t.Error(err)
		}
		return ir.MembersSaid.Get() - was
	}
	few := said()
	if few > 100 {
		t.Errorf("%d formulas are said of members in a sort by a comparator", few)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantMembersOfPairs = true
	many := said()
	ir.PlantMembersOfPairs = false
	if many < few+300 {
		t.Errorf("with each instance of a fact of several variables said of a member, %d formulas, and %d without: the count is of nothing", many, few)
	}
	if !refusedWith(t, &ir.PlantMembersOpaque, of(told, "t[1] >= 5")) {
		t.Error("with nothing said of a member, a sort's answer should be of any number")
	}
	if !refusedWith(t, &ir.PlantMembersUnmade, of(made, "t[2] == a || t[2] == b || t[2] == c")) {
		t.Error("with nothing said of a table's making, its member should be any of its set")
	}
	if !refusedWith(t, &emit.PlantSegmentElemsWhole, of(part, "t[n - 1] >= 5")) {
		t.Error("with a segment's elements the whole table's, one past it should be among them")
	}
}

// A NAMED RANGE IS ITS RANGE in an export's header (ADR 0073): go.Word is -2^63..2^63-1, of a number, a result, and a table's elements.
func TestANamedRangeIsItsRange(t *testing.T) {
	planted.Beside(t)
	const table = "use go\nexport fn g(t ∈ Array(go.Word) inout) () where len(t) == 3 { t[0] := 1 }\n"
	const result = "use go\nexport fn g(n ∈ 0..9) (r ∈ go.Word) { n + 1 }\n"
	verdicts(t, []struct{ what, src, why string }{
		{"a table", table, ""},
		{"a table by a name of the program's", strings.Replace(strings.Replace(table, "go.Word", "W", 1), "use go\n", "use go\nset W = go.Word\n", 1), ""},
		{"a result", result, ""},
		{"an element", "use go\nexport fn g(t ∈ Array(go.Word)) (r ∈ go.Word) where len(t) == 3 { t[0] }\n", ""},
		{"a result past a named range", "set W = 0..9\nexport fn g(n ∈ 0..9) (r ∈ W) { n + 1 }\n", "the body does not establish"},
	})
	if !planted.Due(t) {
		return
	}
	if !refusedWith(t, &emit.PlantRangeNameOpaque, result) {
		t.Error("with the name left, no integer should be of it")
	}
	eval.PlantOtherNameDeclared = true // which declares the range all the same
	defer func() { eval.PlantOtherNameDeclared = false }()
	if !refusedWith(t, &eval.PlantTableOfRangeByName, table) {
		t.Error("with a table declared by the name, a store of 1 should be refused")
	}
}

// A LENT NAME IS WHAT IT WAS, and primed what the call left (ADR 0070): sort.Ints says that its answer holds what it was given, elems(x) of x before, so a bound of the elements before is one after, and the table before is not in order for having been sorted.
func TestALentNameIsWhatItWas(t *testing.T) {
	planted.Beside(t)
	const src = "use go\nuse go/sort\nexport fn f(t ∈ Array(go.Word) inout) (r ∈ Int) where len(t) >= 2 && t[0] == 7 && (∀ i ∈ 0..len(t) - 1 : t[i] >= 5) {\n    sort.Ints(t)\n    assert t[1] >= 5\n    7\n}\n"
	if _, err := genGo(t, src); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	if !refusedWith(t, &eval.PlantLentNameIsAfter, src) {
		t.Error("with x what the call left, its elements are among themselves, and nothing is known of them")
	}
}
