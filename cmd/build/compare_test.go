package build

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// comparedSrc sorts thirty rows of a set by its parts and writes them, one a line, then how the first compares with itself.
func comparedSrc(set, row string) string {
	return `use io
use int
use time
use sort
use next/compare
use next/show
set Row = ` + set + `
fn row(i ∈ 0..99) (Row) { ` + row + ` }
export fn main() () {
    z = time.unix() mod 1
    t = array { row(i + z) : i ∈ 0..29 }
    s = sort.by(Row, t, compare.by(Row))
    loop i = 0 { i >= len(s) -> (); else -> { io.print_line(show.text(Row, s[i])); again(i + 1) } }
    io.print_line(int.decimal(compare.values(Row, s[0], s[0])))
}
`
}

// ANY TWO OF ONE SET ARE COMPARED BY THEIR PARTS (lib/next/compare.oro; comparing-2026-12-30): a table of records is sorted by its fields in the order of their names, a pair by its first and then its second, and here Go says which order that is.
func TestCompareIsTheOrderOfTheParts(t *testing.T) {
	t.Parallel()
	truth := map[bool]int{true: 1}
	type item struct {
		cost float64
		name string
		sold bool
	}
	var items []item
	for i := range 30 {
		items = append(items, item{float64(i*5%4) + 0.25, []string{"b", "ba", "é"}[i%3], i%2 == 0})
	}
	slices.SortFunc(items, func(u, v item) int {
		return cmp.Or(cmp.Compare(u.cost, v.cost), strings.Compare(u.name, v.name), cmp.Compare(truth[u.sold], truth[v.sold]))
	})
	var want []string
	for _, r := range items {
		want = append(want, fmt.Sprintf("record { cost : %.2f, name : %q, sold : %t }", r.cost, r.name, r.sold))
	}
	answersOn(t, comparedSrc("record { cost ∈ D(2, 0..1000), name ∈ String, sold ∈ Bool }",
		`record { cost : ((i * 5) mod 4) + 0.25, name : if i mod 3 == 0 { "b" } else if i mod 3 == 1 { "ba" } else { "é" }, sold : i mod 2 == 0 }`),
		strings.Join(append(want, "0"), " "), "go", "browser", "java", "windows")

	type spot struct {
		x    int
		b    bool
		size float64
	}
	var spots []spot
	for i := range 30 {
		spots = append(spots, spot{i * 7 % 3, i%2 == 0, map[bool]float64{true: 1.5, false: 0.1}[i%5 < 2]})
	}
	slices.SortFunc(spots, func(u, v spot) int {
		return cmp.Or(cmp.Compare(u.x, v.x), cmp.Compare(truth[u.b], truth[v.b]), cmp.Compare(u.size, v.size))
	})
	want = nil
	for _, r := range spots {
		want = append(want, fmt.Sprintf("record { at : (%d, %t), size : %v }", r.x, r.b, r.size))
	}
	answersOn(t, comparedSrc("record { at ∈ 0..2 × Bool, size ∈ F64 }", `record { at : ((i * 7) mod 3, i mod 2 == 0), size : if i mod 5 < 2 { 1.5 } else { round(F64, 0.1) } }`),
		strings.Join(append(want, "0"), " "), "go", "windows")
}

// A COMPARE THAT IS NO ORDER IS REFUSED WHERE IT IS GIVEN TO A SORT: the module says nothing of itself that a program must trust. Two truth values each after the other are no order.
func TestACompareThatIsNoOrderIsRefused(t *testing.T) {
	t.Parallel()
	src := comparedSrc("Bool", "i mod 2 == 0")
	oneBroken(t, "compare", src, [][3]string{
		{"if u == v { 0 } else if u { 1 } else { -1 }", "if u == v { 0 } else { 1 }", "sort.by(Bool) requires ∀ u ∈ elems(t) : ∀ v ∈ elems(t) : c(u, v) == 0 - c(v, u)"},
	})
	answersOn(t, src, strings.Repeat("false ", 15)+strings.Repeat("true ", 15)+"0", "go")
}
