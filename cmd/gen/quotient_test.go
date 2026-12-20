package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// genGo is the Go file cmd/gen writes for src, in this process, so a planted fault reaches it.
func genGo(t *testing.T, src string) (string, error) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "quotienttest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "p.oro"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "p.go")
	if err := run("../../targets", filepath.Join(dir, "p.oro"), "go", out, "", "../../lib", false, ""); err != nil {
		return "", err
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

// A QUOTIENT'S BOUND IS ITS OPERAND'S (ir/interval.go, narrowAssumed; the book's finding 311): y / c and y >> k are
// monotone, so an assumption bounding one bounds y by its preimage, [l·c, h·c + c − 1] where the quotient's ends are
// non-negative, h·c at a negative top and l·c − (c − 1) at a non-positive bottom of a truncating `/`. Each claim below
// needs its preimage's end exactly: one value wider holds, one narrower is refused. Chapter 14's table of pairs, whose
// length is its flat table's over 2, sums in the word again (the old compiler's proof). THE PLANTED FAULT drops the
// c − 1 values whose quotient is the top, and a claim one value too narrow is then proven.
func TestAQuotientsBoundIsItsOperands(t *testing.T) {
	cases := []struct {
		name, src string
		holds     bool
	}{
		{"half", "export fn f(t ∈ Array(0..9)) (0..7) where len(t) / 2 <= 3 { len(t) }", true},
		{"half-narrow", "export fn f(t ∈ Array(0..9)) (0..6) where len(t) / 2 <= 3 { len(t) }", false},
		{"shift", "export fn f(x ∈ 0..100) (0..15) where x >> 2 <= 3 { x }", true},
		{"shift-narrow", "export fn f(x ∈ 0..100) (0..14) where x >> 2 <= 3 { x }", false},
		{"negative-top", "export fn f(x ∈ -100..100) (-100..-3) where x / 3 <= -1 { x }", true},
		{"negative-top-narrow", "export fn f(x ∈ -100..100) (-100..-4) where x / 3 <= -1 { x }", false},
		{"negative-bottom", "export fn f(x ∈ -100..100) (-5..100) where x / 3 >= -1 { x }", true},
		{"negative-bottom-narrow", "export fn f(x ∈ -100..100) (-4..100) where x / 3 >= -1 { x }", false},
	}
	for _, c := range cases {
		_, err := genGo(t, c.src)
		if c.holds && err != nil {
			t.Errorf("%s: refused: %v", c.name, err)
		}
		if !c.holds && err == nil {
			t.Errorf("%s: a claim one value narrower than the preimage was proven", c.name)
		}
	}
	pairs, err := os.ReadFile("../../docs/book/code/tables/pairs.oro")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := genGo(t, string(pairs)); err != nil || strings.Contains(out, "big.Int") {
		t.Errorf("a table of pairs' sum: %v, held past the word: %v", err, strings.Contains(out, "big.Int"))
	}
	ir.PlantQuotientPreimageNarrow = true
	defer func() { ir.PlantQuotientPreimageNarrow = false }()
	for _, c := range cases {
		if c.name != "half-narrow" && c.name != "shift-narrow" {
			continue
		}
		if _, err := genGo(t, c.src); err != nil {
			t.Errorf("%s: with the preimage narrowed, still refused: %v", c.name, err)
		}
	}
}
