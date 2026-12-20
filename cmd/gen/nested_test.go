package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A TABLE OF TABLES KEEPS ITS CELLS' RANGE, AND ITS ROWS THEIR LENGTH (ir/interval.go innermost, ir/prove.go lengthAt and innerRange;
// nested-2026-12-12): [0, n) → ([0, m) → S) is a function of two indices into S, so what is known of its image is known of every row's.
func TestATableOfTablesKeepsItsCellsRange(t *testing.T) {
	gen := func(src string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src + "\n"})
		return err
	}
	const square = "t = array { array { 8, 1, 6 }, array { 3, 5, 7 }, array { 4, 9, 2 } }; t[i][j] }"
	const times = "t = alloc(array { array { r * c : c ∈ 0..4 } : r ∈ 0..2 }); t[i][j] }"
	const steps = "t = alloc(array { array { r * c : c ∈ 0..r } : r ∈ 0..9 }); t[i][j] }"
	const grid = "set Row = set { r ∈ Array(0..9) : len(r) == 9 }\nset Grid = set { g ∈ Array(Row) : len(g) == 9 }\n" +
		"fn cell(g ∈ Grid, i ∈ 0..80) (0..9) { g[i / 9][i % 9] }\n"
	const param = "export fn f(p ∈ Array(Array(0..255))) (Int) where len(p) > 0 { if len(p[0]) > 3 { assert p[0][3] <= "
	cases := []struct{ what, src, want string }{
		{"a literal's", "export fn f(i ∈ 0..2, j ∈ 0..2) (1..9) { " + square, ""},
		{"a literal's, narrower", "export fn f(i ∈ 0..2, j ∈ 0..2) (1..8) { " + square, "its result is [1, 9]"},
		{"a rule's", "export fn f(i ∈ 0..2, j ∈ 0..4) (0..8) { " + times, ""},
		{"a rule's, narrower", "export fn f(i ∈ 0..2, j ∈ 0..4) (0..7) { " + times, "its result is [0, 8]"},
		{"a row's end", "export fn f(i ∈ 0..2, j ∈ 0..5) (Int) { " + times, "j < len(t[i]) does not follow"},
		{"rows of growing length", "export fn f(i ∈ 0..9, j ∈ 0..9) (Int) where j <= i { " + steps, ""},
		{"a growing row's end", "export fn f(i ∈ 0..9, j ∈ 0..9) (Int) where j <= i + 1 { " + steps, "j < len(t[i]) does not follow"},
		{"rows of two lengths", "export fn f(i ∈ 0..1, j ∈ 0..1) (Int) { t = array { array { 1, 2 }, array { 3 } }; t[i][j] }", "does not follow"},
		{"a parameter's, in a claim", param + "255; 1 } else { 0 } }", ""},
		{"a parameter's, in a false claim", param + "254; 1 } else { 0 } }", "p(0)(3) <= 254"},
		{"a grid", grid + "export fn f(b ∈ Array(0..9), i ∈ 0..80) (Int) where len(b) == 9 { cell(array { b : r ∈ 0..8 }, i) }", ""},
		{"a grid of short rows", grid + "export fn f(b ∈ Array(0..9), i ∈ 0..80) (Int) where len(b) == 8 { cell(array { b : r ∈ 0..8 }, i) }", "cell requires g ∈ Array("},
	}
	ask := func(what, want string, err error) {
		t.Helper()
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: want %q, got %v", what, want, err)
		}
	}
	for _, c := range cases {
		ask(c.what, c.want, gen(c.src))
	}
	ir.PlantInnerRangeUnread = true
	ask("a rule's, its range unread", "its result is", gen(cases[2].src)) // a literal's cells the logic reads one by one
	ir.PlantInnerRangeUnread = false
	ir.PlantInnerLengthUnread = true
	ask("a rule's, its length unread", "does not follow", gen(cases[2].src))
	ir.PlantInnerLengthUnread = false
}
